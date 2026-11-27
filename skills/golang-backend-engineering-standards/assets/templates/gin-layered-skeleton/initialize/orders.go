package initialize

import (
	"gin-layered-skeleton/internal/service"
	"gin-layered-skeleton/internal/storage"

	"gorm.io/gorm"
)

// NewOrderService wires the order use case to an initialized database.
func NewOrderService(db *gorm.DB) *service.OrderService {
	return service.NewOrderService(storage.NewOrderStorage(db))
}
