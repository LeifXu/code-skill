package storage

import (
	"context"

	"gin-layered-skeleton/internal/model"
	"gin-layered-skeleton/internal/service"

	"gorm.io/gorm"
)

// OrderStorage starts database transactions for order use cases.
type OrderStorage struct{ db *gorm.DB }

func NewOrderStorage(db *gorm.DB) *OrderStorage { return &OrderStorage{db: db} }

// WithinTx commits only when every write in fn succeeds.
func (s *OrderStorage) WithinTx(ctx context.Context, fn func(service.OrderWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(orderWriter{tx: tx})
	})
}

type orderWriter struct{ tx *gorm.DB }

func (w orderWriter) CreateOrder(ctx context.Context, orderNo string) error {
	return w.tx.WithContext(ctx).Create(&model.Order{OrderNo: orderNo}).Error
}

func (w orderWriter) AppendStatus(ctx context.Context, orderNo string, status service.OrderStatus) error {
	return w.tx.WithContext(ctx).Create(&model.OrderStatus{OrderNo: orderNo, Status: string(status)}).Error
}
