package database

import (
	"fmt"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("database connection is nil")
	}

	return db.AutoMigrate(
		&User{},
		&Session{},
		&Account{},
		&Verification{},
		&Organization{},
		&Member{},
		&Invitation{},
		&Wallet{},
		&Category{},
		&Transaction{},
		&Budget{},
		&RecurringTransaction{},
		&FinancialGoal{},
	)
}
