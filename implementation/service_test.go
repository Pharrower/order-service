package implementation

import (
	"context"
	"testing"

	"github.com/go-kit/log"

	"example.com/order-service/order"
	"example.com/order-service/repository"
)

func TestCreateAndGet(t *testing.T) {
	repo := repository.NewMemoryRepository()
	svc := NewService(repo, log.NewNopLogger())
	ctx := context.Background()

	id, err := svc.Create(ctx, order.Order{CustomerID: "cust-1"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if id == "" {
		t.Fatal("Create returned empty id")
	}

	o, err := svc.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID returned error: %v", err)
	}
	if o.Status != "Pending" {
		t.Fatalf("expected status Pending, got %s", o.Status)
	}
	if o.CreatedOn == 0 {
		t.Fatal("expected non-zero CreatedOn")
	}
}

func TestGetNotFound(t *testing.T) {
	repo := repository.NewMemoryRepository()
	svc := NewService(repo, log.NewNopLogger())

	if _, err := svc.GetByID(context.Background(), "missing"); err == nil {
		t.Fatal("expected error for missing order")
	}
}

func TestChangeStatus(t *testing.T) {
	repo := repository.NewMemoryRepository()
	svc := NewService(repo, log.NewNopLogger())
	ctx := context.Background()

	id, err := svc.Create(ctx, order.Order{CustomerID: "cust-1"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if err := svc.ChangeStatus(ctx, id, "Completed"); err != nil {
		t.Fatalf("ChangeStatus returned error: %v", err)
	}

	o, err := svc.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID returned error: %v", err)
	}
	if o.Status != "Completed" {
		t.Fatalf("expected status Completed, got %s", o.Status)
	}
}

func TestChangeStatusNotFound(t *testing.T) {
	repo := repository.NewMemoryRepository()
	svc := NewService(repo, log.NewNopLogger())

	if err := svc.ChangeStatus(context.Background(), "missing", "Completed"); err == nil {
		t.Fatal("expected error for missing order")
	}
}
