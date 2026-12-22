package db

import (
	"errors"
	"log"
	"time"

	"gorm.io/gorm"
)

type localMigration struct {
	Name  string
	Query string
}

var migrations = []localMigration{
	{
		Name:  "2021_06_24_04_42_SetUserDisabledFalse",
		Query: "update users set is_disabled=0",
	},
	{
		Name:  "2021_02_07_00_09_LowerCaseEmails",
		Query: "update users set email=lower(email)",

	},
	{
		// Older UIs stored the currency label, e.g. "Euros (EUR)", instead of the code.
		Name:  "2026_12_11_00_00_CurrencyCode_Users",
		Query: "UPDATE users SET currency = UPPER(SUBSTR(currency, INSTR(currency, '(') + 1, 3)) WHERE currency LIKE '%(___)%'",
	},
	{
		// Older UIs stored the currency label, e.g. "Euros (EUR)", instead of the code.
		Name:  "2026_12_11_00_00_CurrencyCode_Settings",
		Query: "UPDATE settings SET currency = UPPER(SUBSTR(currency, INSTR(currency, '(') + 1, 3)) WHERE currency LIKE '%(___)%'",
	},
	{
		// Older UIs stored the currency label, e.g. "Euros (EUR)", instead of the code.
		Name:  "2026_12_11_00_00_CurrencyCode_Fillups",
		Query: "UPDATE fillups SET currency = UPPER(SUBSTR(currency, INSTR(currency, '(') + 1, 3)) WHERE currency LIKE '%(___)%'",
	},
	{
		// Older UIs stored the currency label, e.g. "Euros (EUR)", instead of the code.
		Name:  "2026_12_11_00_00_CurrencyCode_Expenses",
		Query: "UPDATE expenses SET currency = UPPER(SUBSTR(currency, INSTR(currency, '(') + 1, 3)) WHERE currency LIKE '%(___)%'",
	},
	{
		// This was the default: without a format, dates follow the browser.
		Name:  "2026_12_22_00_00_AutomaticDateFormat",
		Query: "UPDATE users SET date_format = '' WHERE date_format = 'MM/dd/yyyy'",
	},
}

func RunMigrations() {
	for _, mig := range migrations {
		if err := ExecuteAndSaveMigration(mig.Name, mig.Query); err != nil {
			log.Printf("migration %s failed: %v", mig.Name, err)
		}
	}
}
func ExecuteAndSaveMigration(name string, query string) error {
	var migration Migration
	result := DB.Where("name=?", name).First(&migration)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		log.Printf("Running migration %s", name)
		result = DB.Exec(query)
		if result.Error == nil {
			DB.Save(&Migration{
				Date: time.Now(),
				Name: name,
			})
		}
		return result.Error
	}
	return nil
}
