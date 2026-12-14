package service

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"hammond/db"

	"github.com/mattn/go-sqlite3"
)

// A backup is a .tar.gz with a snapshot of the database and the attachments:
//
//	hammond.db
//	assets/<file>
//
// Backups made before 1.1.0 only have the database, stored as config/hammond.db.
const (
	backupDBName      = "hammond.db"
	backupAssetsDir   = "assets/"
	backupTimeLayout  = "2006.01.02_150405"
	backupExtension   = ".tar.gz"
	backupBusyTimeout = 15 * time.Second
)

// Kinds of backup, part of the file name. Uploaded ones are never removed
// automatically.
const (
	BackupRegular       = "backup"
	BackupBeforeRestore = "before_restore"
	BackupUploaded      = "uploaded"
)

var backupNameRegex = regexp.MustCompile(`^hammond_(backup|before_restore|uploaded)_(\d{4}\.\d{2}\.\d{2}_\d{6})\.tar\.gz$`)

var (
	ErrBackupNotFound = errors.New("backup not found")
	// ErrInvalidBackup wraps every reason to refuse a file as a backup.
	ErrInvalidBackup = errors.New("not a valid Hammond backup")
)

// One backup or restore at a time.
var backupMutex sync.Mutex

type Backup struct {
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"createdAt"`
}

type BackupConfig struct {
	Folder        string `json:"folder"`
	DefaultFolder bool   `json:"defaultFolder"`
	Scheduled     bool   `json:"scheduled"`
	IntervalHours int    `json:"intervalHours"`
	Keep          int    `json:"keep"`
}

func envPositiveInt(name string, def int) int {
	value := os.Getenv(name)
	if value == "" {
		return def
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 {
		log.Printf("%s=%q is not a positive number, using %d", name, value, def)
		return def
	}
	return n
}

func GetBackupConfig() BackupConfig {
	folder := os.Getenv("BACKUP_DIR")
	isDefault := folder == ""
	if isDefault {
		folder = filepath.Join(os.Getenv("CONFIG"), "backups")
	}
	return BackupConfig{
		Folder:        folder,
		DefaultFolder: isDefault,
		Scheduled:     os.Getenv("DISABLE_BACKUPS") != "true",
		IntervalHours: envPositiveInt("BACKUP_INTERVAL_HOURS", 48),
		Keep:          envPositiveInt("BACKUP_KEEP", 5),
	}
}

func parseBackupName(name string) (Backup, bool) {
	match := backupNameRegex.FindStringSubmatch(name)
	if match == nil {
		return Backup{}, false
	}
	created, err := time.ParseInLocation(backupTimeLayout, match[2], time.Local)
	if err != nil {
		return Backup{}, false
	}
	return Backup{Name: name, Kind: match[1], CreatedAt: created}, true
}

// ListBackups returns the backups in the folder, newest first.
func ListBackups() ([]Backup, error) {
	backups := []Backup{}
	entries, err := os.ReadDir(GetBackupConfig().Folder)
	if errors.Is(err, os.ErrNotExist) {
		return backups, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		backup, ok := parseBackupName(entry.Name())
		if !ok || !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		backup.Size = info.Size()
		backups = append(backups, backup)
	}
	sort.SliceStable(backups, func(i, j int) bool { return backups[i].CreatedAt.After(backups[j].CreatedAt) })
	return backups, nil
}

// GetBackupPath returns the file of an existing backup. Only names made by
// Hammond are accepted, so a name can never point outside the folder.
func GetBackupPath(name string) (string, error) {
	if _, ok := parseBackupName(name); !ok {
		return "", ErrBackupNotFound
	}
	file := filepath.Join(GetBackupConfig().Folder, name)
	if info, err := os.Stat(file); err != nil || !info.Mode().IsRegular() {
		return "", ErrBackupNotFound
	}
	return file, nil
}

func DeleteBackup(name string) error {
	backupMutex.Lock()
	defer backupMutex.Unlock()
	file, err := GetBackupPath(name)
	if err != nil {
		return err
	}
	return os.Remove(file)
}

func CreateBackup() (*Backup, error) {
	backupMutex.Lock()
	defer backupMutex.Unlock()
	return createBackup(BackupRegular)
}

// CreateScheduledBackup makes a backup when the last one is older than the
// configured interval. Looking at the files instead of at how long Hammond has
// been running means restarts do not postpone it.
func CreateScheduledBackup() error {
	backupMutex.Lock()
	defer backupMutex.Unlock()

	backups, err := ListBackups()
	if err != nil {
		return err
	}
	interval := time.Duration(GetBackupConfig().IntervalHours) * time.Hour
	for _, backup := range backups {
		if backup.Kind == BackupRegular && time.Since(backup.CreatedAt) < interval {
			return nil
		}
	}
	// Nothing to save on a system that is not set up yet.
	if canInitialize, err := db.CanInitializeSystem(); canInitialize {
		return err
	}
	backup, err := createBackup(BackupRegular)
	if err == nil {
		log.Printf("Backup created: %s", backup.Name)
	}
	return err
}

// newBackupFile creates a temporary file in the backup folder and returns it
// with the function that gives it its final name.
func newBackupFile(kind string) (*os.File, func() (*Backup, error), error) {
	folder := GetBackupConfig().Folder
	if err := os.MkdirAll(folder, 0o750); err != nil {
		return nil, nil, fmt.Errorf("cannot write in the backup folder: %w", err)
	}
	file, err := os.CreateTemp(folder, ".hammond_*.tmp")
	if err != nil {
		return nil, nil, fmt.Errorf("cannot write in the backup folder: %w", err)
	}
	finish := func() (*Backup, error) {
		if err := file.Sync(); err != nil {
			return nil, err
		}
		if err := file.Close(); err != nil {
			return nil, err
		}
		// Names have a resolution of one second: take the first free one.
		for created := time.Now(); ; created = created.Add(time.Second) {
			name := "hammond_" + kind + "_" + created.Format(backupTimeLayout) + backupExtension
			target := filepath.Join(folder, name)
			if _, err := os.Lstat(target); err == nil {
				continue
			}
			if err := os.Rename(file.Name(), target); err != nil {
				return nil, err
			}
			backup, _ := parseBackupName(name)
			if info, err := os.Stat(target); err == nil {
				backup.Size = info.Size()
			}
			return &backup, nil
		}
	}
	return file, finish, nil
}

func createBackup(kind string) (*Backup, error) {
	file, finish, err := newBackupFile(kind)
	if err != nil {
		return nil, err
	}
	// Both do nothing once the backup has its final name.
	defer os.Remove(file.Name())
	defer file.Close()

	// VACUUM INTO gives a consistent copy while Hammond is in use.
	snapshotDir, err := os.MkdirTemp(GetBackupConfig().Folder, ".hammond_")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(snapshotDir)
	snapshot := filepath.Join(snapshotDir, backupDBName)
	if err := db.DB.Exec("VACUUM INTO ?", snapshot).Error; err != nil {
		return nil, fmt.Errorf("cannot copy the database: %w", err)
	}

	gzipWriter := gzip.NewWriter(file)
	tarWriter := tar.NewWriter(gzipWriter)
	if err := addToTar(tarWriter, snapshot, backupDBName); err != nil {
		return nil, err
	}
	if err := addAssetsToTar(tarWriter); err != nil {
		return nil, err
	}
	if err := tarWriter.Close(); err != nil {
		return nil, err
	}
	if err := gzipWriter.Close(); err != nil {
		return nil, err
	}
	backup, err := finish()
	if err != nil {
		return nil, err
	}
	removeOldBackups(kind)
	return backup, nil
}

// addAssetsToTar adds the uploaded files, which are all directly in DATA.
func addAssetsToTar(tarWriter *tar.Writer) error {
	dataPath := os.Getenv("DATA")
	if dataPath == "" {
		return nil
	}
	entries, err := os.ReadDir(dataPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		// DATA could also be the backup folder: do not put backups into backups.
		if _, isBackup := parseBackupName(entry.Name()); isBackup || !entry.Type().IsRegular() || strings.HasPrefix(entry.Name(), ".hammond_") {
			continue
		}
		err := addToTar(tarWriter, filepath.Join(dataPath, entry.Name()), backupAssetsDir+entry.Name())
		if errors.Is(err, os.ErrNotExist) {
			continue // deleted in the meantime
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func addToTar(tarWriter *tar.Writer, filePath, name string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	header := &tar.Header{Name: name, Size: info.Size(), Mode: 0o640, ModTime: info.ModTime()}
	if err := tarWriter.WriteHeader(header); err != nil {
		return err
	}
	// Exactly the size in the header, even if the file is still being uploaded.
	_, err = io.CopyN(tarWriter, file, info.Size())
	return err
}

func removeOldBackups(kind string) {
	backups, err := ListBackups()
	if err != nil {
		return
	}
	kept := 0
	for _, backup := range backups {
		if backup.Kind != kind {
			continue
		}
		if kept++; kept <= GetBackupConfig().Keep {
			continue
		}
		if err := os.Remove(filepath.Join(GetBackupConfig().Folder, backup.Name)); err != nil {
			log.Printf("cannot remove old backup: %v", err)
		}
	}
}

// SaveUploadedBackup checks an uploaded file and adds it to the backups.
func SaveUploadedBackup(content io.Reader) (*Backup, error) {
	backupMutex.Lock()
	defer backupMutex.Unlock()

	file, finish, err := newBackupFile(BackupUploaded)
	if err != nil {
		return nil, err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if _, err := io.Copy(file, content); err != nil {
		return nil, err
	}
	extracted, err := extractBackup(file.Name())
	if err != nil {
		return nil, err
	}
	extracted.remove()
	return finish()
}

// RestoreBackup replaces all the data with the one in the backup, after saving
// the current one in a new backup, which is returned.
func RestoreBackup(name string) (*Backup, error) {
	backupMutex.Lock()
	defer backupMutex.Unlock()

	file, err := GetBackupPath(name)
	if err != nil {
		return nil, err
	}
	extracted, err := extractBackup(file)
	if err != nil {
		return nil, err
	}
	defer extracted.remove()

	// The backup to restore is already extracted, so it does not matter if this
	// makes it one too many.
	previous, err := createBackup(BackupBeforeRestore)
	if err != nil {
		return nil, fmt.Errorf("nothing was changed, the current data could not be saved: %w", err)
	}
	// Attachments first: if this fails the database is untouched. Files that are
	// not in the backup stay, nothing refers to them any more.
	for _, asset := range extracted.assets {
		if err := os.Rename(filepath.Join(extracted.assetsDir, asset), filepath.Join(os.Getenv("DATA"), asset)); err != nil {
			return nil, fmt.Errorf("cannot restore the attachments: %w", err)
		}
	}
	if err := restoreDatabase(extracted.database); err != nil {
		return nil, fmt.Errorf("cannot restore the database: %w", err)
	}
	// The backup may come from an older version.
	db.Migrate()
	log.Printf("Restored %s, previous data saved in %s", name, previous.Name)
	return previous, nil
}

type extractedBackup struct {
	dir       string
	database  string
	assetsDir string
	assets    []string
}

func (e *extractedBackup) remove() {
	os.RemoveAll(e.dir)
	if e.assetsDir != "" {
		os.RemoveAll(e.assetsDir)
	}
}

func invalidBackup(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidBackup, fmt.Sprintf(format, args...))
}

// extractBackup unpacks a backup in temporary folders and checks that it can be
// restored. It changes no data.
func extractBackup(file string) (result *extractedBackup, err error) {
	in, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer in.Close()
	gzipReader, err := gzip.NewReader(in)
	if err != nil {
		return nil, invalidBackup("not a .tar.gz file")
	}

	extracted := &extractedBackup{}
	if extracted.dir, err = os.MkdirTemp(os.Getenv("CONFIG"), ".hammond_"); err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			extracted.remove()
		}
	}()

	tarReader := tar.NewReader(gzipReader)
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, invalidBackup("the file is damaged (%v)", err)
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		if asset, ok := strings.CutPrefix(header.Name, backupAssetsDir); ok {
			// Only plain names: a crafted archive must not write anywhere else.
			if asset == "" || asset != filepath.Base(asset) || !filepath.IsLocal(asset) || strings.ContainsAny(asset, `/\`) {
				return nil, invalidBackup("unexpected file %q", header.Name)
			}
			if extracted.assetsDir == "" {
				// In DATA, so that the files can then be moved in place.
				if extracted.assetsDir, err = os.MkdirTemp(os.Getenv("DATA"), ".hammond_"); err != nil {
					return nil, err
				}
			}
			if err := extractFile(tarReader, filepath.Join(extracted.assetsDir, asset)); err != nil {
				return nil, err
			}
			extracted.assets = append(extracted.assets, asset)
		} else if path.Base(header.Name) == backupDBName && extracted.database == "" {
			extracted.database = filepath.Join(extracted.dir, backupDBName)
			if err := extractFile(tarReader, extracted.database); err != nil {
				return nil, err
			}
		}
	}
	if extracted.database == "" {
		return nil, invalidBackup("there is no database in it")
	}
	if err := checkDatabase(extracted.database); err != nil {
		return nil, err
	}
	return extracted, nil
}

func extractFile(content io.Reader, target string) error {
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, content); err != nil {
		out.Close()
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, gzip.ErrChecksum) {
			return invalidBackup("the file is damaged (%v)", err)
		}
		return err
	}
	return out.Close()
}

func checkDatabase(file string) error {
	database, err := sql.Open("sqlite3", file)
	if err != nil {
		return err
	}
	defer database.Close()
	var result string
	if err := database.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil || result != "ok" {
		return invalidBackup("the database is damaged")
	}
	for _, table := range []string{"vehicles", "user_vehicles", "fillups", "expenses"} {
		if _, err := database.Exec("SELECT 1 FROM " + table + " LIMIT 1"); err != nil {
			return invalidBackup("the database is not a Hammond one")
		}
	}
	// Without users anybody could set the system up again, and without an admin
	// nobody could manage it.
	var admins int
	if err := database.QueryRow("SELECT COUNT(*) FROM users WHERE role = ? AND COALESCE(is_disabled, 0) = 0", db.ADMIN).Scan(&admins); err != nil {
		return invalidBackup("the database is not a Hammond one")
	}
	if admins == 0 {
		return invalidBackup("there is no admin in it")
	}
	return nil
}

// restoreDatabase copies a database over the one in use through SQLite's online
// backup: in one transaction, without closing the open connections.
func restoreDatabase(file string) error {
	source, err := sql.Open("sqlite3", file)
	if err != nil {
		return err
	}
	defer source.Close()
	target, err := db.DB.DB()
	if err != nil {
		return err
	}
	ctx := context.Background()
	sourceConn, err := source.Conn(ctx)
	if err != nil {
		return err
	}
	defer sourceConn.Close()
	targetConn, err := target.Conn(ctx)
	if err != nil {
		return err
	}
	defer targetConn.Close()

	return sourceConn.Raw(func(from any) error {
		return targetConn.Raw(func(to any) error {
			fromSQLite, ok1 := from.(*sqlite3.SQLiteConn)
			toSQLite, ok2 := to.(*sqlite3.SQLiteConn)
			if !ok1 || !ok2 {
				return errors.New("unexpected database driver")
			}
			backup, err := toSQLite.Backup("main", fromSQLite, "main")
			if err != nil {
				return err
			}
			// While others are using the database nothing is copied: try again.
			deadline := time.Now().Add(backupBusyTimeout)
			for {
				done, err := backup.Step(-1)
				if err != nil {
					backup.Finish()
					return err
				}
				if done {
					return backup.Finish()
				}
				if time.Now().After(deadline) {
					backup.Finish()
					return errors.New("the database is busy, try again")
				}
				time.Sleep(50 * time.Millisecond)
			}
		})
	})
}
