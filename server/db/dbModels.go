package db

import (
	"encoding/json"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Base
	Email        string       `gorm:"unique" json:"email"`
	Password     string       `json:"-"`
	Currency     string       `json:"currency"`
	DistanceUnit DistanceUnit `json:"distanceUnit"`
	DateFormat   string       `json:"dateFormat"`
	Language     string       `json:"language"`
	Role         Role         `json:"role"`
	Name         string       `json:"name"`
	Vehicles     []Vehicle    `gorm:"many2many:user_vehicles;" json:"vehicles"`
	IsDisabled   bool         `json:"isDisabled"`
	// Shown first on the home page; empty for none.
	DefaultVehicleID string `json:"defaultVehicleId"`
	// Set the first time the user logs in through OIDC; later logins match on these.
	OidcIssuer  string `json:"-"`
	OidcSubject string `json:"-" gorm:"index"`
	// Name of the identity provider that manages this user, empty for local users.
	ManagedBy   string `json:"managedBy" gorm:"-"`
	ManagedRole bool   `json:"managedRole" gorm:"-"`
	// Where to send reminders. Who knows the ntfy topic can read it.
	NotifyEmail    bool   `json:"-"`
	NtfyTopic      string `json:"-"`
	NotifyLanguage string `json:"-"` // for users who follow the browser
	// Two-step login with an authenticator app.
	TotpEnabled  bool   `json:"totpEnabled"`
	TotpSecret   string `json:"-"`
	TotpRecovery string `json:"-"` // hashes of the unused recovery codes
	TotpLastStep int64  `json:"-"` // a code is accepted only once
	// Raised with every new password: tokens of another version are refused.
	TokenVersion int `json:"-" gorm:"not null;default:0"`
}

func (b *User) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		User
		RoleDetail         EnumDetail `json:"roleDetail"`
		DistanceUnitDetail EnumDetail `json:"distanceUnitDetail"`
	}{
		User:               *b,
		RoleDetail:         b.RoleDetail(),
		DistanceUnitDetail: b.DistanceUnitDetail(),
	})
}
func (v *User) RoleDetail() EnumDetail {
	return RoleDetails[v.Role]
}
func (v *User) DistanceUnitDetail() EnumDetail {
	return DistanceUnitDetails[v.DistanceUnit]
}

func (u *User) SetPassword(password string) error {
	if len(password) == 0 {
		return errors.New("password should not be empty")
	}
	bytePassword := []byte(password)
	// Make sure the second param `bcrypt generator cost` between [4, 32)
	passwordHash, _ := bcrypt.GenerateFromPassword(bytePassword, bcrypt.DefaultCost)
	u.Password = string(passwordHash)
	return nil
}

func (u *User) CheckPassword(password string) error {
	bytePassword := []byte(password)
	byteHashedPassword := []byte(u.Password)
	return bcrypt.CompareHashAndPassword(byteHashedPassword, bytePassword)
}

type Vehicle struct {
	Base
	Nickname          string   `json:"nickname"`
	Registration      string   `json:"registration"`
	VIN               string   `json:"vin"`
	Make              string   `json:"make"`
	Model             string   `json:"model"`
	YearOfManufacture int      `json:"yearOfManufacture"`
	EngineSize        float32  `json:"engineSize"`
	FuelUnit          FuelUnit `json:"fuelUnit"`
	FuelType          FuelType `json:"fuelType"`
	// Each fuel subtype has its own tank, e.g. petrol and LPG, or fuel and electricity.
	SeparateTanks bool         `json:"separateTanks"`
	Notes         string       `json:"notes"`
	IsArchived    bool         `json:"isArchived"`
	Photo         string       `json:"photo"` // a small one, as a data URL
	// Litres (or the fuel unit) per tank: "" for the only tank, else the lowercase fuel subtype.
	TankCapacities map[string]float32 `gorm:"serializer:json" json:"tankCapacities"`
	// Machines whose meter counts engine hours instead of distance.
	UsesHours bool `json:"usesHours"`
	// For the total cost of ownership; 0 when unknown or not sold.
	PurchasePrice float32 `json:"purchasePrice"`
	PurchaseOdo   int     `json:"purchaseOdo"`
	SalePrice     float32 `json:"salePrice"`
	Users         []User       `gorm:"many2many:user_vehicles;" json:"users"`
	Fillups       []Fillup     `json:"fillups"`
	Expenses      []Expense    `json:"expenses"`
	Attachments   []Attachment `gorm:"many2many:vehicle_attachments;" json:"attachments"`
	IsOwner       bool         `gorm:"->" json:"isOwner"`
}

func (b *Vehicle) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Vehicle
		FuelTypeDetail EnumDetail `json:"fuelTypeDetail"`
		FuelUnitDetail EnumDetail `json:"fuelUnitDetail"`
	}{
		Vehicle:        *b,
		FuelTypeDetail: b.FuelTypeDetail(),
		FuelUnitDetail: b.FuelUnitDetail(),
	})
}
func (v *Vehicle) FuelTypeDetail() EnumDetail {
	return FuelTypeDetails[v.FuelType]
}

func (v *Vehicle) FuelUnitDetail() EnumDetail {
	return FuelUnitDetails[v.FuelUnit]
}

// PasswordReset is a pending reset link; only the hash of its token is kept.
type PasswordReset struct {
	Base
	UserID    string    `gorm:"index"`
	Hash      string    `gorm:"uniqueIndex"`
	ExpiresAt time.Time `gorm:"index"`
}

// ChangeLog records who changed what on a vehicle. Kept until the vehicle is deleted.
type ChangeLog struct {
	Base
	VehicleID string `gorm:"index" json:"vehicleId"`
	UserID    string `json:"userId"`
	UserName  string `json:"userName"`
	Action    string `json:"action"` // create, update, delete
	Entity    string `json:"entity"` // vehicle, fillups, expenses, reminders, ...
}

type UserVehicle struct {
	Base
	UserID    string `gorm:"primaryKey"`
	User      User   `json:"user"`
	VehicleID string `gorm:"primaryKey"`
	IsOwner   bool   `json:"isOwner"`
	// What a user who is not the owner may change: "" everything,
	// "read" nothing, "fillups" only fillups.
	Access string `json:"access"`
}

const (
	AccessFull    = ""
	AccessRead    = "read"
	AccessFillups = "fillups"
)

type Fillup struct {
	Base
	VehicleID       string       `json:"vehicleId"`
	Vehicle         Vehicle      `json:"-"`
	FuelUnit        FuelUnit     `json:"fuelUnit"`
	FuelQuantity    float32      `json:"fuelQuantity"`
	PerUnitPrice    float32      `json:"perUnitPrice"`
	TotalAmount     float32      `json:"totalAmount"` // paid, after the discount
	Discount        float32      `json:"discount"`
	OdoReading      int          `json:"odoReading"`
	IsTankFull      *bool        `json:"isTankFull"`
	HasMissedFillup *bool        `json:"hasMissedFillup"`
	Comments        string       `json:"comments"`
	FillingStation  string       `json:"fillingStation"`
	// For charging: "home" or "public"; empty otherwise.
	ChargeLocation string `json:"chargeLocation"`
	UserID          string       `json:"userId"`
	User            User         `json:"user"`
	Date            time.Time    `json:"date"`
	Currency        string       `json:"currency"`
	DistanceUnit    DistanceUnit `json:"distanceUnit"`
	Source          string       `json:"source"`
	FuelSubType     string       `json:"fuelSubType"`
}

func (v *Fillup) FuelUnitDetail() EnumDetail {
	return FuelUnitDetails[v.FuelUnit]
}
func (b *Fillup) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Fillup
		FuelUnitDetail EnumDetail `json:"fuelUnitDetail"`
	}{
		Fillup:         *b,
		FuelUnitDetail: b.FuelUnitDetail(),
	})
}

type Expense struct {
	Base
	VehicleID    string       `json:"vehicleId"`
	Vehicle      Vehicle      `json:"-"`
	Amount       float32      `json:"amount"`
	OdoReading   int          `json:"odoReading"`
	Comments     string       `json:"comments"`
	ExpenseType  string       `json:"expenseType"`
	// Optional fixed category next to the free text type (see CreateExpenseRequest).
	Category     string       `json:"category"`
	UserID       string       `json:"userId"`
	User         User         `json:"user"`
	Date         time.Time    `json:"date"`
	Currency     string       `json:"currency"`
	DistanceUnit DistanceUnit `json:"distanceUnit"`
	Source       string       `json:"source"`
}

type Setting struct {
	Base
	Currency     string       `json:"currency" gorm:"default:INR"`
	DistanceUnit DistanceUnit `json:"distanceUnit" gorm:"default:1"`
	// Identify this server to the push services; in the database so that they
	// are in the backups: devices only accept notifications signed with them.
	PushPublicKey  string `json:"-"`
	PushPrivateKey string `json:"-"`
}
type Migration struct {
	Base
	Date time.Time
	Name string
}
type JobLock struct {
	Base
	Date     time.Time
	Name     string
	Duration int
}

type Attachment struct {
	Base
	Path         string `json:"path"`
	OriginalName string `json:"originalName"`
	Size         int64  `json:"size"`
	ContentType  string `json:"contentType"`
	Title        string `gorm:"->" json:"title"`
	EntryID      string `gorm:"->" json:"entryId"`
	DocType      string `gorm:"->" json:"docType"`
	ExpiresOn    string `gorm:"->" json:"expiresOn"`
	UserID       string `json:"userId"`
	User         User   `json:"user"`
}

type QuickEntry struct {
	Base
	AttachmentID string     `json:"attachmentId"`
	Attachment   Attachment `json:"attachment"`
	ProcessDate  *time.Time `json:"processDate"`
	UserID       string     `json:"userId"`
	User         User       `json:"user"`
	Comments     string     `json:"comments"`
}

type VehicleAttachment struct {
	Base
	AttachmentID string `gorm:"primaryKey" json:"attachmentId"`
	VehicleID    string `gorm:"primaryKey" json:"vehicleId"`
	Title        string `json:"title"`
	// The fillup or expense it belongs to, if any.
	EntryID string `gorm:"index" json:"entryId"`
	// Vehicle documents: kind (registration, insurance, inspection, manual, other) and expiry date.
	DocType   string `json:"docType"`
	ExpiresOn string `json:"expiresOn"` // YYYY-MM-DD
}

// Reminder is something to do on a vehicle by a day, by an odometer reading or
// by whichever comes first. Zero values mean not set.
type Reminder struct {
	Base
	VehicleID      string `json:"vehicleId" gorm:"index"`
	Title          string `json:"title"`
	Comments       string `json:"comments"`
	DueDate        string `json:"dueDate"` // YYYY-MM-DD
	DueOdo         int    `json:"dueOdo"`
	DueDay         int    `json:"-"` // day of the month to go back to after a shorter one
	RepeatMonths   int    `json:"repeatMonths"`
	RepeatDistance int    `json:"repeatDistance"`
	RepeatUntil    string `json:"repeatUntil"` // last possible due date

	Amount      float32 `json:"amount"`
	AutoExpense bool    `json:"autoExpense"` // record the expense on the due date
	UserID      string  `json:"userId"`      // who pays, and whose currency it is
}

// OdoReading is an odometer reading taken without a fillup or an expense.
type OdoReading struct {
	Base
	VehicleID    string       `gorm:"index" json:"vehicleId"`
	UserID       string       `json:"userId"`
	Date         string       `json:"date"` // YYYY-MM-DD
	OdoReading   int          `json:"odoReading"`
	DistanceUnit DistanceUnit `json:"distanceUnit"`
	Comments     string       `json:"comments"`
}

// ApiKey lets a program use the API as its user. Only a hash of the key is kept.
type ApiKey struct {
	Base
	UserID     string     `gorm:"index" json:"-"`
	Name       string     `json:"name"`
	Hash       string     `gorm:"uniqueIndex" json:"-"`
	Hint       string     `json:"hint"` // the last characters, to tell keys apart
	CanWrite   bool       `json:"canWrite"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
}

// PushDevice is a browser where a user turned notifications on.
type PushDevice struct {
	Base
	UserID   string `gorm:"index"`
	Endpoint string `gorm:"unique"`
	P256dh   string
	Auth     string
}

// ReminderNotice is the last notification sent for a reminder to a target.
type ReminderNotice struct {
	ReminderID string `gorm:"primaryKey"`
	Target     string `gorm:"primaryKey"`
	Sent       string
}
