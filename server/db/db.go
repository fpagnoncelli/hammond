package db

import (
	"log"
	"os"
	"path"
	"time"

	"gorm.io/driver/sqlite"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

//DB is
var DB *gorm.DB

//Init is used to Initialize Database
func Init() (*gorm.DB, error) {
	// github.com/mattn/go-sqlite3
	configPath := os.Getenv("CONFIG")
	dbPath := path.Join(configPath, "hammond.db")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger: logger.New(log.New(os.Stdout, "", log.LstdFlags), logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			// Queries without their values, which are personal data.
			ParameterizedQueries: true,
		}),
	})
	if err != nil {
		return nil, err
	}

	localDB, _ := db.DB()
	localDB.SetMaxIdleConns(10)
	//db.LogMode(true)
	DB = db
	return DB, nil
}

//Migrate Database
func Migrate() {
	err := DB.AutoMigrate(&Attachment{}, &QuickEntry{}, &User{}, &Vehicle{}, &UserVehicle{}, &VehicleAttachment{}, &Fillup{}, &Expense{}, &Reminder{}, &OdoReading{}, &ChangeLog{}, &PasswordReset{}, &ReminderNotice{}, &PushDevice{}, &ApiKey{}, &Setting{}, &JobLock{}, &Migration{})
	if err != nil {
		log.Printf("cannot update the tables: %v", err)
	}
	err = DB.SetupJoinTable(&User{}, "Vehicles", &UserVehicle{})
	if err != nil {
		log.Printf("cannot set up a join table: %v", err)
	}
	err = DB.SetupJoinTable(&Vehicle{}, "Attachments", &VehicleAttachment{})
	if err != nil {
		log.Printf("cannot set up a join table: %v", err)
	}
	RunMigrations()
}

// Using this function to get a connection, you can create your connection pool here.
func GetDB() *gorm.DB {
	return DB
}
