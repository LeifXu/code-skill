package model

// Order stores the unique business order number.
type Order struct {
	OrderNo string `gorm:"primaryKey"`
}

// OrderStatus records one transition in an order's status history.
type OrderStatus struct {
	ID      uint64 `gorm:"primaryKey"`
	OrderNo string `gorm:"not null;index"`
	Status  string `gorm:"not null"`
}
