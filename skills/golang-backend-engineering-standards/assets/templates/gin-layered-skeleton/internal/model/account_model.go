package model

// Account represents the persistence model.
type Account struct {
	ID        uint64 `gorm:"column:id;primaryKey"`
	AccountNo string `gorm:"column:account_no"`
	Currency  string `gorm:"column:currency"`
	Balance   string `gorm:"column:balance"`
}
