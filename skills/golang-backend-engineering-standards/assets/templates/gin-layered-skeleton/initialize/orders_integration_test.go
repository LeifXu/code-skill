//go:build integration

package initialize

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"gin-layered-skeleton/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestCreateOrderTransaction(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "orders.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	if err := db.AutoMigrate(&model.Order{}, &model.OrderStatus{}); err != nil {
		t.Fatal(err)
	}

	orders := NewOrderService(db)
	ctx := context.Background()
	if err := orders.Create(ctx, "A1"); err != nil {
		t.Fatal(err)
	}
	var records []model.Order
	if err := db.Find(&records).Error; err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].OrderNo != "A1" {
		t.Fatalf("orders: %+v", records)
	}
	var history []model.OrderStatus
	if err := db.Find(&history).Error; err != nil {
		t.Fatal(err)
	}
	if len(history) != 1 || history[0].OrderNo != "A1" || history[0].Status != "CREATED" {
		t.Fatalf("history: %+v", history)
	}

	// Reject the second write at the database boundary after the order insert succeeds.
	if err := db.Exec(`CREATE TRIGGER reject_status BEFORE INSERT ON order_statuses
        BEGIN SELECT RAISE(ABORT, 'status write rejected'); END`).Error; err != nil {
		t.Fatal(err)
	}
	err = orders.Create(ctx, "A2")
	if err == nil || !strings.Contains(err.Error(), "status write rejected") {
		t.Fatalf("expected status insert failure, got %v", err)
	}

	for _, record := range []any{&model.Order{}, &model.OrderStatus{}} {
		var count int64
		if err := db.Model(record).Where("order_no = ?", "A2").Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Errorf("found %d rolled-back rows for %T", count, record)
		}
	}
}
