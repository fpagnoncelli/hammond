package controllers

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hammond/db"
	"hammond/service"

	"github.com/gin-gonic/gin"
)

func (a *testApp) backups(u *db.User) []service.Backup {
	a.t.Helper()
	var out struct{ Backups []service.Backup }
	if err := json.Unmarshal(a.want(200, u, "GET", "/backups", nil).Body.Bytes(), &out); err != nil {
		a.t.Fatal(err)
	}
	return out.Backups
}

func (a *testApp) newBackup(u *db.User) string {
	a.t.Helper()
	var backup service.Backup
	json.Unmarshal(a.want(201, u, "POST", "/backups", nil).Body.Bytes(), &backup)
	return backup.Name
}

func (a *testApp) uploadBytes(u *db.User, content []byte) *httptest.ResponseRecorder {
	a.t.Helper()
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, _ := form.CreateFormFile("file", "../../whatever.tar.gz")
	part.Write(content)
	form.Close()
	req := httptest.NewRequest("POST", "/api/backups/upload", &buf)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return a.send(u, req)
}

func archive(files ...[2]string) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, f := range files {
		tw.WriteHeader(&tar.Header{Name: f[0], Size: int64(len(f[1])), Mode: 0o600})
		tw.Write([]byte(f[1]))
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func archiveContent(t *testing.T, content []byte) map[string]string {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for tr := tar.NewReader(gz); ; {
		header, err := tr.Next()
		if err == io.EOF {
			return files
		}
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(tr)
		files[header.Name] = string(data)
	}
}

// noLeftovers checks that temporary files were removed.
func noLeftovers(t *testing.T, dirs ...string) {
	t.Helper()
	for _, dir := range dirs {
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".hammond_") {
				t.Errorf("left behind: %s", filepath.Join(dir, entry.Name()))
			}
		}
	}
}

func TestBackupAndRestore(t *testing.T) {
	a := newTestApp(t)
	data, folder := t.TempDir(), filepath.Join(t.TempDir(), "elsewhere")
	t.Setenv("DATA", data)
	t.Setenv("BACKUP_DIR", folder)
	admin, bob := a.user("admin", db.ADMIN), a.user("bob", db.USER)

	if list := a.backups(admin); len(list) != 0 {
		t.Fatalf("backups before making any: %v", list)
	}
	car := idOf(t, a.want(201, bob, "POST", "/vehicles", vehicleBody("car")))
	a.upload(bob, "/vehicles/"+car+"/attachments", "doc.pdf", map[string]string{"title": "t"})
	var file db.Attachment
	db.DB.First(&file)

	name := a.newBackup(admin)
	content := a.want(200, admin, "GET", "/backups/"+name+"/file", nil).Body.Bytes()
	files := archiveContent(t, content)
	if len(files) != 2 || files["assets/"+filepath.Base(file.Path)] != "content" || !strings.HasPrefix(files["hammond.db"], "SQLite format 3") {
		t.Fatalf("backup has %d files", len(files))
	}

	// Lose things, add things, then go back.
	a.want(200, bob, "DELETE", "/vehicles/"+car, nil)
	os.Remove(file.Path)
	a.want(201, bob, "POST", "/vehicles", vehicleBody("later"))
	a.want(200, admin, "POST", "/backups/"+name+"/restore", nil)

	body := a.want(200, bob, "GET", "/me/vehicles", nil).Body.String()
	if !strings.Contains(body, car) || strings.Contains(body, "later") {
		t.Errorf("after the restore: %s", body)
	}
	if w := a.want(200, bob, "GET", "/attachments/"+file.ID+"/file", nil); w.Body.String() != "content" {
		t.Errorf("restored attachment: %q", w.Body)
	}

	// The restore can be undone.
	var before string
	for _, backup := range a.backups(admin) {
		if backup.Kind == service.BackupBeforeRestore {
			before = backup.Name
		}
	}
	a.want(200, admin, "POST", "/backups/"+before+"/restore", nil)
	if body := a.want(200, bob, "GET", "/me/vehicles", nil).Body.String(); !strings.Contains(body, "later") {
		t.Errorf("after undoing the restore: %s", body)
	}

	// A downloaded backup can be uploaded again and restored.
	a.want(200, admin, "DELETE", "/backups/"+name, nil)
	a.want(404, admin, "GET", "/backups/"+name+"/file", nil)
	var uploaded service.Backup
	w := a.uploadBytes(admin, content)
	json.Unmarshal(w.Body.Bytes(), &uploaded)
	if w.Code != 201 || uploaded.Kind != service.BackupUploaded {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	a.want(200, admin, "POST", "/backups/"+uploaded.Name+"/restore", nil)
	if body := a.want(200, bob, "GET", "/me/vehicles", nil).Body.String(); !strings.Contains(body, car) {
		t.Errorf("after restoring the upload: %s", body)
	}

	// Backups made before 1.1.0 have only the database, under its full path.
	w = a.uploadBytes(admin, archive([2]string{"/config/hammond.db", files["hammond.db"]}))
	json.Unmarshal(w.Body.Bytes(), &uploaded)
	a.want(200, admin, "POST", "/backups/"+uploaded.Name+"/restore", nil)
	a.want(200, bob, "GET", "/attachments/"+file.ID+"/file", nil)

	noLeftovers(t, data, folder, os.Getenv("CONFIG"))
}

func TestBackupRefusesBadFiles(t *testing.T) {
	a := newTestApp(t)
	admin := a.user("admin", db.ADMIN)
	name := a.newBackup(admin)
	good := a.want(200, admin, "GET", "/backups/"+name+"/file", nil).Body.Bytes()
	database := archiveContent(t, good)["hammond.db"]

	db.DB.Model(&db.User{}).Where("1 = 1").Update("role", db.USER)
	backup, err := service.CreateBackup()
	if err != nil {
		t.Fatal(err)
	}
	path, _ := service.GetBackupPath(backup.Name)
	noAdmin, _ := os.ReadFile(path)
	db.DB.Model(&db.User{}).Where("1 = 1").Update("role", db.ADMIN)

	for what, content := range map[string][]byte{
		"not an archive":    []byte("hello"),
		"empty archive":     archive(),
		"truncated":         good[:len(good)/2],
		"not a database":    archive([2]string{"hammond.db", "hello"}),
		"no admin":          noAdmin,
		"path traversal":    archive([2]string{"hammond.db", database}, [2]string{"assets/../../evil", "x"}),
		"windows traversal": archive([2]string{"hammond.db", database}, [2]string{`assets/..\evil`, "x"}),
		"parent folder":     archive([2]string{"hammond.db", database}, [2]string{"assets/..", "x"}),
	} {
		if w := a.uploadBytes(admin, content); w.Code != 422 {
			t.Errorf("%s: %d %s", what, w.Code, w.Body)
		}
	}
	for _, bad := range []string{"hammond.db", "..%2Fhammond.db", "hammond_backup_2020.01.01_000000.tar.gz"} {
		a.want(404, admin, "GET", "/backups/"+bad+"/file", nil)
		a.want(404, admin, "POST", "/backups/"+bad+"/restore", nil)
		a.want(404, admin, "DELETE", "/backups/"+bad, nil)
	}
	if n := len(a.backups(admin)); n != 2 {
		t.Errorf("%d backups, want 2", n)
	}
	noLeftovers(t, os.Getenv("CONFIG"), service.GetBackupConfig().Folder)
}

func TestBackupsAreForAdmins(t *testing.T) {
	a := newTestApp(t)
	admin, bob := a.user("admin", db.ADMIN), a.user("bob", db.USER)
	name := a.newBackup(admin)
	for _, r := range [][2]string{{"GET", "/backups"}, {"POST", "/backups"}, {"POST", "/backups/upload"},
		{"GET", "/backups/" + name + "/file"}, {"POST", "/backups/" + name + "/restore"}, {"DELETE", "/backups/" + name}} {
		a.want(403, bob, r[0], r[1], gin.H{})
		a.want(401, nil, r[0], r[1], gin.H{})
	}
}

func TestScheduledBackups(t *testing.T) {
	a := newTestApp(t)
	folder := t.TempDir()
	t.Setenv("BACKUP_DIR", folder)
	t.Setenv("BACKUP_KEEP", "2")
	t.Setenv("BACKUP_INTERVAL_HOURS", "24")
	add := func(kind string, age time.Duration) {
		name := "hammond_" + kind + "_" + time.Now().Add(-age).Format("2006.01.02_150405") + ".tar.gz"
		os.WriteFile(filepath.Join(folder, name), nil, 0o600)
	}
	run := func(want int) {
		t.Helper()
		if err := service.CreateScheduledBackup(); err != nil {
			t.Fatal(err)
		}
		list, err := service.ListBackups()
		if err != nil || len(list) != want {
			t.Errorf("%d backups (%v), want %d", len(list), err, want)
		}
	}

	run(0) // not set up yet
	a.user("admin", db.ADMIN)
	run(1)
	run(1) // too early for another one

	os.RemoveAll(folder)
	os.Mkdir(folder, 0o750)
	for _, days := range []time.Duration{2, 3, 4} {
		add("backup", days*24*time.Hour)
	}
	add("uploaded", 400*24*time.Hour)
	add("before_restore", time.Hour)
	os.WriteFile(filepath.Join(folder, "notes.txt"), nil, 0o600)
	// One new and one old regular backup, the other kinds are left alone.
	run(4)
	if _, err := os.Stat(filepath.Join(folder, "notes.txt")); err != nil {
		t.Error("a file that is not a backup was removed")
	}
}
