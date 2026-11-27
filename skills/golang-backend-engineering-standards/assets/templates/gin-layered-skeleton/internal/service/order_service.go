package service

import "context"

// OrderStatus is the persisted lifecycle state of an order.
type OrderStatus string

// OrderCreated marks an accepted order awaiting further processing.
const OrderCreated OrderStatus = "CREATED"

// OrderWriter performs the writes required to create an order.
type OrderWriter interface {
	CreateOrder(ctx context.Context, orderNo string) error
	AppendStatus(ctx context.Context, orderNo string, status OrderStatus) error
}

// OrderTransactions supplies a writer scoped to the callback's transaction.
type OrderTransactions interface {
	WithinTx(ctx context.Context, fn func(OrderWriter) error) error
}

// OrderService coordinates order creation and its initial status.
type OrderService struct{ tx OrderTransactions }

func NewOrderService(tx OrderTransactions) *OrderService {
	return &OrderService{tx: tx}
}

// Create records the order and its initial status atomically.
func (s *OrderService) Create(ctx context.Context, orderNo string) error {
	return s.tx.WithinTx(ctx, func(writer OrderWriter) error {
		if err := writer.CreateOrder(ctx, orderNo); err != nil {
			return err
		}
		return writer.AppendStatus(ctx, orderNo, OrderCreated)
	})
}
