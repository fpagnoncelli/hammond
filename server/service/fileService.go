package service

import (
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"hammond/db"
	"hammond/models"

	"github.com/google/uuid"
)

func CreateAttachment(path, originalName string, size int64, contentType, userId string) (*db.Attachment, error) {
	model := &db.Attachment{
		Path:         path,
		OriginalName: originalName,
		Size:         size,
		ContentType:  contentType,
		UserID:       userId,
	}
	tx := db.DB.Create(&model)

	if tx.Error != nil {
		return nil, tx.Error
	}
	return model, nil
}

func CreateQuickEntry(model models.CreateQuickEntryModel, attachmentId, userId string) (*db.QuickEntry, error) {
	toCreate := &db.QuickEntry{
		AttachmentID: attachmentId,
		UserID:       userId,
		Comments:     model.Comments,
	}
	tx := db.DB.Create(&toCreate)

	if tx.Error != nil {
		return nil, tx.Error
	}
	return toCreate, nil
}
func GetAllQuickEntries(sorting string) (*[]db.QuickEntry, error) {
	return db.GetAllQuickEntries(sorting)
}
func GetQuickEntriesForUser(userId, sorting string) (*[]db.QuickEntry, error) {
	return db.GetQuickEntriesForUser(userId, sorting)
}
func GetQuickEntryById(id string) (*db.QuickEntry, error) {
	return db.GetQuickEntryById(id)
}
func DeleteQuickEntryById(id string) error {
	return db.DeleteQuickEntryById(id)
}
func SetQuickEntryAsProcessed(id string) error {
	return db.SetQuickEntryAsProcessed(id, time.Now())

}

func GetAttachmentById(id string) (*db.Attachment, error) {
	return db.GetAttachmentById(id)
}

// CanAccessAttachment lets in who uploaded the file and whoever uses a vehicle
// it is attached to.
func CanAccessAttachment(attachment *db.Attachment, userId string) (bool, error) {
	if attachment.UserID == userId {
		return true, nil
	}
	return db.IsAttachmentSharedWith(attachment.ID, userId)
}

func GetVehicleAttachment(vehicleId, attachmentId string) (*db.Attachment, error) {
	return db.GetVehicleAttachment(vehicleId, attachmentId)
}

// DeleteAttachment removes the attachment and its file.
func DeleteAttachment(attachment *db.Attachment) error {
	if err := db.DeleteAttachment(attachment.ID); err != nil {
		return err
	}
	removeFile(attachment.Path)
	return nil
}

// removeFile deletes an uploaded file nothing refers to any more. Failing only
// leaves it behind.
func removeFile(stored string) {
	file, ok := AttachmentFile(stored)
	if !ok {
		return
	}
	if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
		log.Printf("cannot delete %s: %v", file, err)
	}
}

// AttachmentFile maps a stored attachment path to its file in DATA. Only the
// file name is used, so a path from a restored database cannot point elsewhere.
func AttachmentFile(stored string) (string, bool) {
	name := path.Base(filepath.ToSlash(stored))
	if name == "." || name == "/" || name == ".." || strings.HasPrefix(name, ".") {
		return "", false
	}
	return filepath.Join(os.Getenv("DATA"), name), true
}

func GetFilePath(originalName string) string {
	dataPath := os.Getenv("DATA")
	return path.Join(dataPath, getFileName(originalName))
}
func getFileName(orig string) string {

	ext := filepath.Ext(orig)
	return uuid.NewString() + ext

}
