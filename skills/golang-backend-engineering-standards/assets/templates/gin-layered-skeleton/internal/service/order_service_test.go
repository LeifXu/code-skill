package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type orderTxStub struct {
	writer OrderWriter
}

func (tx orderTxStub) WithinTx(_ context.Context, fn func(OrderWriter) error) error {
	return fn(tx.writer)
}

type recordingWriter struct {
	calls                []string
	createErr, statusErr error
}

func (w *recordingWriter) CreateOrder(_ context.Context, no string) error {
	w.calls = append(w.calls, "create "+no)
	return w.createErr
}
func (w *recordingWriter) AppendStatus(_ context.Context, no string, status OrderStatus) error {
	w.calls = append(w.calls, "status "+no+" "+string(status))
	return w.statusErr
}

func TestCreateOrderWorkflow(t *testing.T) {
	failure := errors.New("write failed")
	both := []string{"create A1", "status A1 CREATED"}
	for _, tc := range []struct {
		name                          string
		createErr, statusErr, wantErr error
		calls                         []string
	}{
		{"success", nil, nil, nil, both},
		{"create fails", failure, nil, failure, []string{"create A1"}},
		{"status fails", nil, failure, failure, both},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := &recordingWriter{createErr: tc.createErr, statusErr: tc.statusErr}
			err := NewOrderService(orderTxStub{writer: w}).Create(context.Background(), "A1")
			if !errors.Is(err, tc.wantErr) || !reflect.DeepEqual(w.calls, tc.calls) {
				t.Fatalf("got calls %v and error %v, want %v and %v", w.calls, err, tc.calls, tc.wantErr)
			}
		})
	}
}
