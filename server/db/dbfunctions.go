package db

import (
	"errors"
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func CanInitializeSystem() (bool, error) {
	users, err := GetAllUsers()
	if err != nil {
		// Not being able to read the users does not mean there are none.
		return false, err
	}
	if len(*users) != 0 {
		return false,
			fmt.Errorf("there are already users in the database. Migration can only be done on an empty database")
	}
	return true, nil
}

func CreateUser(user *User) error {
	tx := DB.Create(&user)
	return tx.Error
}
func UpdateUser(user *User) error {
	tx := DB.Omit(clause.Associations).Save(&user)
	return tx.Error
}
func FindOneUser(condition interface{}) (User, error) {

	var model User
	err := DB.Where(condition).First(&model).Error
	return model, err
}
func SetDisabledStatusForUser(userId string, isDisabled bool) error {
	//Cannot do this for admin
	tx := DB.Model(&User{}).Where("id= ? and role=?", userId, USER).Update("is_disabled", isDisabled)
	return tx.Error
}
func CountOtherAdmins(userId string) (int64, error) {
	var count int64
	err := DB.Model(&User{}).Where("id <> ? AND role = ? AND is_disabled = ?", userId, ADMIN, false).Count(&count).Error
	return count, err
}
func GetAllUsers() (*[]User, error) {

	sorting := "created_at desc"
	var users []User
	result := DB.Order(sorting).Find(&users)
	return &users, result.Error
}

func GetAllVehicles(sorting string) (*[]Vehicle, error) {
	if sorting == "" {
		sorting = "created_at desc"
	}
	var vehicles []Vehicle
	result := DB.Preload("Fillups", func(db *gorm.DB) *gorm.DB {
		return db.Order("fillups.date DESC, fillups.odo_reading DESC")
	}).Preload("Expenses", func(db *gorm.DB) *gorm.DB {
		return db.Order("expenses.date DESC")
	}).Order(sorting).Find(&vehicles)
	return &vehicles, result.Error
}

func GetVehicleOwner(vehicleId string) (string, error) {
	var mapping UserVehicle

	tx := DB.Where("vehicle_id = ? AND is_owner = 1", vehicleId).First(&mapping)

	if tx.Error != nil {
		return "", tx.Error
	}
	return mapping.UserID, nil
}

// IsVehicleUser tells whether the vehicle is linked to the user, as owner or shared.
func IsVehicleUser(vehicleId, userId string) (bool, error) {
	var count int64
	err := DB.Model(&UserVehicle{}).Where("vehicle_id = ? AND user_id = ?", vehicleId, userId).Count(&count).Error
	return count > 0, err
}

// EntryDistanceUnit is the unit stored with a new entry: engine hours are kept
// as they are (no mile conversion), so the unit is kilometres for them.
func EntryDistanceUnit(vehicleId string, userUnit DistanceUnit) DistanceUnit {
	var vehicle Vehicle
	if DB.Select("uses_hours").First(&vehicle, "id = ?", vehicleId).Error == nil && vehicle.UsesHours {
		return KILOMETERS
	}
	return userUnit
}

// GetVehicleAccess returns what the user may change on the vehicle; the owner may change everything.
func GetVehicleAccess(vehicleId, userId string) (string, error) {
	var mapping UserVehicle
	err := DB.Where("vehicle_id = ? AND user_id = ?", vehicleId, userId).First(&mapping).Error
	if err != nil || mapping.IsOwner {
		return AccessFull, err
	}
	return mapping.Access, nil
}

func IsVehicleOwner(vehicleId, userId string) (bool, error) {
	var count int64
	err := DB.Model(&UserVehicle{}).Where("vehicle_id = ? AND user_id = ? AND is_owner = 1", vehicleId, userId).Count(&count).Error
	return count > 0, err
}

// IsAttachmentSharedWith tells whether the attachment is on a vehicle the user uses.
func IsAttachmentSharedWith(attachmentId, userId string) (bool, error) {
	var count int64
	err := DB.Model(&VehicleAttachment{}).
		Joins("JOIN user_vehicles ON user_vehicles.vehicle_id = vehicle_attachments.vehicle_id").
		Where("vehicle_attachments.attachment_id = ? AND user_vehicles.user_id = ?", attachmentId, userId).
		Count(&count).Error
	return count > 0, err
}

func GetVehicleUsers(vehicleId string) (*[]UserVehicle, error) {
	var mapping []UserVehicle

	tx := DB.Preload("User").Where("vehicle_id = ?", vehicleId).Find(&mapping)

	if tx.Error != nil {
		return nil, tx.Error
	}
	return &mapping, nil
}

func ShareVehicle(vehicleId, userId, access string) error {
	var mapping UserVehicle

	tx := DB.Where("vehicle_id = ? AND user_id = ?", vehicleId, userId).First(&mapping)

	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		newMapping := UserVehicle{
			UserID:    userId,
			VehicleID: vehicleId,
			IsOwner:   false,
			Access:    access,
		}
		tx = DB.Create(&newMapping)
		return tx.Error
	}
	if tx.Error != nil {
		return tx.Error
	}
	return DB.Model(&UserVehicle{}).Where("vehicle_id = ? AND user_id = ?", vehicleId, userId).Update("access", access).Error
}
// TransferVehicle moves ownership atomically: if the new owner's share was
// removed between the caller's check and this call, the vehicle keeps its
// current owner instead of being left with none.
func TransferVehicle(vehicleId, ownerId, newUserID string) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&UserVehicle{}).Where("vehicle_id = ? AND user_id = ?", vehicleId, ownerId).Update("is_owner", false)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("the current owner is no longer shared with the vehicle")
		}
		result = tx.Model(&UserVehicle{}).Where("vehicle_id = ? AND user_id = ?", vehicleId, newUserID).Update("is_owner", true)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("the new owner is no longer shared with the vehicle")
		}
		return nil
	})
}

func UnshareVehicle(vehicleId, userId string) error {
	var mapping UserVehicle

	tx := DB.Where("vehicle_id = ? AND user_id = ?", vehicleId, userId).First(&mapping)

	if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
		return nil
	}
	if mapping.IsOwner {
		return fmt.Errorf("cannot unshare owner")
	}
	result := DB.Where("id=?", mapping.ID).Delete(&UserVehicle{})
	return result.Error
}

// newest keeps the first rows of each vehicle in the given order; all of them when limit is 0.
func newest(tx *gorm.DB, table, order string, limit int) *gorm.DB {
	if limit > 0 {
		ranked := DB.Table(table).Select("id, ROW_NUMBER() OVER (PARTITION BY vehicle_id ORDER BY " + order + ") AS position")
		tx = tx.Where("id IN (?)", DB.Table("(?) AS ranked", ranked).Select("id").Where("position <= ?", limit))
	}
	return tx.Order(order)
}

// GetUserVehicles returns the vehicles of a user, each with its newest fillups
// and expenses, up to entries of both; 0 for all of them.
func GetUserVehicles(id string, entries int) (*[]Vehicle, error) {
	var toReturn []Vehicle
	user, err := GetUserById(id)
	if err != nil {
		return nil, err
	}
	err = DB.Preload("Fillups", func(db *gorm.DB) *gorm.DB {
		return newest(db, "fillups", "date DESC, odo_reading DESC", entries)
	}).Preload("Expenses", func(db *gorm.DB) *gorm.DB {
		return newest(db, "expenses", "date DESC", entries)
	}).Model(user).Select("vehicles.*,user_vehicles.is_owner").Association("Vehicles").Find(&toReturn)
	if err != nil {
		return nil, err
	}
	return &toReturn, nil
}
func GetUserById(id string) (*User, error) {
	var data User
	result := DB.Preload(clause.Associations).First(&data, "id=?", id)
	return &data, result.Error
}
// onlyName loads what other users of a vehicle may see of a user.
func onlyName(tx *gorm.DB) *gorm.DB {
	return tx.Select("id", "name")
}

func GetVehicleById(id string) (*Vehicle, error) {
	var vehicle Vehicle
	result := DB.Preload("Users", onlyName).Preload("Fillups").Preload("Expenses").Preload("Attachments").First(&vehicle, "id=?", id)
	return &vehicle, result.Error
}
func GetFillupById(id string) (*Fillup, error) {
	var obj Fillup
	result := DB.Preload("User", onlyName).First(&obj, "id=?", id)
	return &obj, result.Error
}

func GetFillupsByVehicleId(id string) (*[]Fillup, error) {
	var obj []Fillup
	result := DB.Preload("User", onlyName).Order("date desc, odo_reading desc").Find(&obj, &Fillup{VehicleID: id})
	return &obj, result.Error
}
func GetFillupsByVehicleIdSince(id string, since time.Time) (*[]Fillup, error) {
	var obj []Fillup
	result := DB.Where("date >= ? AND vehicle_id = ?", since, id).Preload("User", onlyName).Order("date desc, odo_reading desc").Find(&obj)
	return &obj, result.Error
}
func FindFillups(condition interface{}) (*[]Fillup, error) {

	var model []Fillup
	err := DB.Where(condition).Find(&model).Error
	return &model, err
}

func FindFillupsForDateRange(vehicleIds []string, start, end time.Time) (*[]Fillup, error) {

	var model []Fillup
	err := DB.Where("date <= ? AND date >= ? AND vehicle_id in ?", end, start, vehicleIds).Find(&model).Error
	return &model, err
}
func FindExpensesForDateRange(vehicleIds []string, start, end time.Time) (*[]Expense, error) {

	var model []Expense
	err := DB.Where("date <= ? AND date >= ? AND vehicle_id in ?", end, start, vehicleIds).Find(&model).Error
	return &model, err
}

func GetExpensesByVehicleId(id string) (*[]Expense, error) {
	var obj []Expense
	result := DB.Preload("User", onlyName).Order("date desc").Find(&obj, &Expense{VehicleID: id})
	return &obj, result.Error
}
func GetExpenseById(id string) (*Expense, error) {
	var obj Expense
	result := DB.Preload("User", onlyName).First(&obj, "id=?", id)
	return &obj, result.Error
}

// DeleteVehicleById removes the vehicle together with every share and
// attachment of it, so neither survives it; the caller still removes the
// returned attachment files once this has committed.
func DeleteVehicleById(id string) (files []string, err error) {
	err = DB.Transaction(func(tx *gorm.DB) error {
		attachments := tx.Model(&VehicleAttachment{}).Select("attachment_id").Where("vehicle_id = ?", id)
		if err := tx.Model(&Attachment{}).Where("id IN (?)", attachments).Pluck("path", &files).Error; err != nil {
			return err
		}
		for _, err := range []error{
			tx.Where("id IN (?)", attachments).Delete(&Attachment{}).Error,
			tx.Where("vehicle_id = ?", id).Delete(&VehicleAttachment{}).Error,
			tx.Where("vehicle_id = ?", id).Delete(&UserVehicle{}).Error,
			tx.Where("id = ?", id).Delete(&Vehicle{}).Error,
		} {
			if err != nil {
				return err
			}
		}
		return nil
	})
	return files, err
}
func DeleteFillupById(id string) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := detachEntry(tx, id); err != nil {
			return err
		}
		return tx.Where("id=?", id).Delete(&Fillup{}).Error
	})
}
func DeleteExpenseById(id string) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := detachEntry(tx, id); err != nil {
			return err
		}
		return tx.Where("id=?", id).Delete(&Expense{}).Error
	})
}

func DeleteFillupByVehicleId(id string) error {

	result := DB.Where("vehicle_id=?", id).Delete(&Fillup{})
	return result.Error
}
func DeleteRemindersByVehicleId(id string) error {
	return DB.Where("vehicle_id = ?", id).Delete(&Reminder{}).Error
}

func DeleteOdoReadingsByVehicleId(id string) error {
	return DB.Where("vehicle_id = ?", id).Delete(&OdoReading{}).Error
}

func GetOdoReadings(vehicleId string) (readings []OdoReading, err error) {
	err = DB.Where("vehicle_id = ?", vehicleId).Order("date desc, odo_reading desc").Find(&readings).Error
	return readings, err
}

func CreateOdoReading(reading *OdoReading) error {
	return DB.Create(reading).Error
}

// DeleteOdoReading reports gorm.ErrRecordNotFound for a reading of another vehicle.
func DeleteOdoReading(vehicleId, id string) error {
	tx := DB.Where("vehicle_id = ? AND id = ?", vehicleId, id).Delete(&OdoReading{})
	if tx.Error == nil && tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return tx.Error
}
func DeleteExpenseByVehicleId(id string) error {
	result := DB.Where("vehicle_id=?", id).Delete(&Expense{})
	return result.Error
}

func GetAllQuickEntries(sorting string) (*[]QuickEntry, error) {
	if sorting == "" {
		sorting = "created_at desc"
	}
	var quickEntries []QuickEntry
	result := DB.Preload(clause.Associations).Order(sorting).Find(&quickEntries)
	return &quickEntries, result.Error
}
func GetQuickEntriesForUser(userId, sorting string) (*[]QuickEntry, error) {
	if sorting == "" {
		sorting = "created_at desc"
	}
	var quickEntries []QuickEntry
	result := DB.Preload(clause.Associations).Where("user_id = ?", userId).Order(sorting).Find(&quickEntries)
	return &quickEntries, result.Error
}
func GetQuickEntryById(id string) (*QuickEntry, error) {
	var quickEntry QuickEntry
	result := DB.Preload(clause.Associations).First(&quickEntry, "id=?", id)
	return &quickEntry, result.Error
}
func DeleteQuickEntryById(id string) error {
	result := DB.Where("id=?", id).Delete(&QuickEntry{})
	return result.Error
}
func UpdateQuickEntry(entry *QuickEntry) error {
	return DB.Save(entry).Error
}
func SetQuickEntryAsProcessed(id string, processDate time.Time) error {
	result := DB.Model(QuickEntry{}).Where("id=?", id).Update("process_date", processDate)
	return result.Error
}

func GetAttachmentById(id string) (*Attachment, error) {
	var entry Attachment
	result := DB.Preload("User", onlyName).First(&entry, "id=?", id)
	return &entry, result.Error
}
func GetVehicleAttachments(vehicleId string) (*[]Attachment, error) {
	var attachments []Attachment
	vehicle, err := GetVehicleById(vehicleId)
	if err != nil {
		return nil, err
	}
	err = DB.Model(vehicle).Select("attachments.*,vehicle_attachments.title,vehicle_attachments.entry_id,vehicle_attachments.doc_type,vehicle_attachments.expires_on").Preload("User", onlyName).Association("Attachments").Find(&attachments)
	if err != nil {
		return nil, err
	}
	return &attachments, nil
}
func GetVehicleAttachment(vehicleId, attachmentId string) (*Attachment, error) {
	var attachment Attachment
	err := DB.Joins("JOIN vehicle_attachments ON vehicle_attachments.attachment_id = attachments.id").
		Where("vehicle_attachments.vehicle_id = ? AND attachments.id = ?", vehicleId, attachmentId).
		First(&attachment).Error
	return &attachment, err
}

// IsVehicleEntry tells whether the id is of a fillup or an expense of the vehicle.
func IsVehicleEntry(vehicleId, entryId string) (bool, error) {
	var count int64
	err := DB.Raw(`SELECT COUNT(*) FROM (
		SELECT id FROM fillups WHERE vehicle_id = ? AND id = ?
		UNION ALL SELECT id FROM expenses WHERE vehicle_id = ? AND id = ?)`, vehicleId, entryId, vehicleId, entryId).Scan(&count).Error
	return count > 0, err
}

// MoveEntryAttachments keeps the files with a fillup or expense that changes vehicle.
func MoveEntryAttachments(entryId, vehicleId string) error {
	return DB.Model(&VehicleAttachment{}).Where("entry_id = ?", entryId).Update("vehicle_id", vehicleId).Error
}

// The files of a deleted fillup or expense stay on the vehicle.
func detachEntry(tx *gorm.DB, entryId string) error {
	return tx.Model(&VehicleAttachment{}).Where("entry_id = ?", entryId).Update("entry_id", "").Error
}

func DeleteAttachment(id string) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("attachment_id = ?", id).Delete(&VehicleAttachment{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&Attachment{}).Error
	})
}

// CountOwnedVehicles ignores the links left by vehicles that no longer exist.
func CountOwnedVehicles(userId string) (count int64, err error) {
	err = DB.Model(&UserVehicle{}).
		Joins("JOIN vehicles ON vehicles.id = user_vehicles.vehicle_id").
		Where("user_vehicles.user_id = ? AND user_vehicles.is_owner = 1", userId).
		Count(&count).Error
	return count, err
}

// DeleteUser removes the user with their quick entries, and returns the files of
// those. Fillups, expenses and attachments on shared vehicles stay.
func DeleteUser(id string) (files []string, err error) {
	err = DB.Transaction(func(tx *gorm.DB) error {
		photos := tx.Model(&QuickEntry{}).Select("attachment_id").Where("user_id = ?", id)
		if err := tx.Model(&Attachment{}).Where("id IN (?)", photos).Pluck("path", &files).Error; err != nil {
			return err
		}
		for _, err := range []error{
			tx.Where("id IN (?)", photos).Delete(&Attachment{}).Error,
			tx.Where("user_id = ?", id).Delete(&QuickEntry{}).Error,
			tx.Where("user_id = ?", id).Delete(&UserVehicle{}).Error,
			tx.Where("user_id = ?", id).Delete(&PushDevice{}).Error,
			tx.Where("user_id = ?", id).Delete(&ApiKey{}).Error,
			tx.Where("id = ?", id).Delete(&User{}).Error,
		} {
			if err != nil {
				return err
			}
		}
		return nil
	})
	return files, err
}

func GetReminders(vehicleId string) (reminders []Reminder, err error) {
	// Without a date last.
	err = DB.Where("vehicle_id = ?", vehicleId).Order("due_date = '', due_date, due_odo").Find(&reminders).Error
	return reminders, err
}

func GetReminder(vehicleId, id string) (*Reminder, error) {
	var reminder Reminder
	err := DB.Where("vehicle_id = ? AND id = ?", vehicleId, id).First(&reminder).Error
	return &reminder, err
}

// GetAutoExpenseReminders returns those due by the day, except for archived vehicles.
func GetAutoExpenseReminders(day string) (reminders []Reminder, err error) {
	err = DB.Where("auto_expense AND due_date <> '' AND due_date <= ?", day).
		Where("vehicle_id IN (?)", DB.Model(&Vehicle{}).Select("id").Where("NOT COALESCE(is_archived, 0)")).
		Find(&reminders).Error
	return reminders, err
}

func GetPushDevices(userId string) (devices []PushDevice, err error) {
	err = DB.Where("user_id = ?", userId).Find(&devices).Error
	return devices, err
}

// SavePushDevice gives the device to its last user.
func SavePushDevice(device PushDevice) error {
	return DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "endpoint"}},
		DoUpdates: clause.AssignmentColumns([]string{"user_id", "p256dh", "auth", "updated_at"}),
	}).Create(&device).Error
}

func DeletePushDevice(userId, endpoint string) error {
	return DB.Where("user_id = ? AND endpoint = ?", userId, endpoint).Delete(&PushDevice{}).Error
}

func GetReminderNotice(reminderId, target string) (string, error) {
	var notices []ReminderNotice
	err := DB.Where("reminder_id = ? AND target = ?", reminderId, target).Find(&notices).Error
	if err != nil || len(notices) == 0 {
		return "", err
	}
	return notices[0].Sent, nil
}

func SaveReminderNotice(notice ReminderNotice) error {
	return DB.Save(&notice).Error
}

func DeleteOldReminderNotices() error {
	return DB.Where("reminder_id NOT IN (?)", DB.Model(&Reminder{}).Select("id")).Delete(&ReminderNotice{}).Error
}

func GetVehicleOwnerId(vehicleId string) (string, error) {
	var owner UserVehicle
	err := DB.Where("vehicle_id = ? AND is_owner", vehicleId).First(&owner).Error
	return owner.UserID, err
}

func DeleteReminder(id string) error {
	return DB.Where("id = ?", id).Delete(&Reminder{}).Error
}

// GetLatestOdoReading returns the highest reading of fillups, expenses and
// odometer readings, or 0.
func GetLatestOdoReading(vehicleId string) (odo int, err error) {
	err = DB.Raw(`SELECT COALESCE(MAX(odo_reading), 0) FROM (
		SELECT odo_reading FROM fillups WHERE vehicle_id = ?
		UNION ALL SELECT odo_reading FROM expenses WHERE vehicle_id = ?
		UNION ALL SELECT odo_reading FROM odo_readings WHERE vehicle_id = ?)`, vehicleId, vehicleId, vehicleId).Scan(&odo).Error
	return odo, err
}

func UpdateSettings(setting *Setting) error {
	tx := DB.Save(&setting)
	return tx.Error
}
func GetOrCreateSetting() *Setting {
	var setting Setting
	result := DB.First(&setting)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		DB.Save(&Setting{})
		DB.First(&setting)
	}
	return &setting
}

func GetLock(name string) *JobLock {
	var jobLock JobLock
	result := DB.Where("name = ?", name).First(&jobLock)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return &JobLock{
			Name: name,
		}
	}
	return &jobLock
}
func Lock(name string, duration int) {
	jobLock := GetLock(name)
	if jobLock == nil {
		jobLock = &JobLock{
			Name: name,
		}
	}
	jobLock.Duration = duration
	jobLock.Date = time.Now()
	if jobLock.ID == "" {
		DB.Create(&jobLock)
	} else {
		DB.Save(&jobLock)
	}
}
func Unlock(name string) {
	jobLock := GetLock(name)
	if jobLock == nil {
		return
	}
	jobLock.Duration = 0
	jobLock.Date = time.Time{}
	DB.Save(&jobLock)
}

func UnlockMissedJobs() {
	var jobLocks []JobLock

	result := DB.Find(&jobLocks)
	if result.Error != nil {
		return
	}
	for _, job := range jobLocks {
		if (job.Date == time.Time{}) {
			continue
		}
		var duration = time.Duration(job.Duration)
		d := job.Date.Add(time.Minute * duration)
		if d.Before(time.Now()) {
			log.Printf("%s is unlocked", job.Name)
			Unlock(job.Name)
		}
	}
}

func CreateApiKey(key *ApiKey) error {
	return DB.Create(key).Error
}

func GetApiKeys(userId string) (keys []ApiKey, err error) {
	err = DB.Where("user_id = ?", userId).Order("created_at").Find(&keys).Error
	return keys, err
}

func GetApiKeyByHash(hash string) (*ApiKey, error) {
	var key ApiKey
	err := DB.Where("hash = ?", hash).First(&key).Error
	return &key, err
}

func GetApiKeyById(id string) (*ApiKey, error) {
	var key ApiKey
	err := DB.Where("id = ?", id).First(&key).Error
	return &key, err
}

// DeleteApiKey reports gorm.ErrRecordNotFound for a key of another user.
func DeleteApiKey(userId, id string) error {
	tx := DB.Where("user_id = ? AND id = ?", userId, id).Delete(&ApiKey{})
	if tx.Error == nil && tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return tx.Error
}

func TouchApiKey(id string, at time.Time) {
	DB.Model(&ApiKey{}).Where("id = ?", id).Update("last_used_at", at)
}
