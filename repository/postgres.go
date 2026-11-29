package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"time"

	// драйвер PostgreSQL для database/sql
	_ "github.com/lib/pq"

	"example.com/order-service/order"
)

const (
	connectAttempts = 10
	connectInterval = time.Second
)

type postgresRepo struct {
	db *sql.DB
}

// NewPostgresRepository подключается к PostgreSQL и создаёт нужные таблицы.
// Параметры подключения читаются из переменных окружения, чтобы один и тот же
// образ работал в разных окружениях (локально, в Compose, в Kubernetes).
func NewPostgresRepository() (order.Repository, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnv("DB_HOST", "db"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", ""),
		getEnv("DB_NAME", "orders"),
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("cannot connect to db: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	if err := waitForDB(db); err != nil {
		return nil, fmt.Errorf("cannot connect to db: %w", err)
	}

	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("cannot migrate db: %w", err)
	}

	return &postgresRepo{db: db}, nil
}

// waitForDB повторяет ping, пока база не начнёт отвечать.
func waitForDB(db *sql.DB) error {
	var err error
	for i := 1; i <= connectAttempts; i++ {
		if err = db.Ping(); err == nil {
			return nil
		}
		if i < connectAttempts {
			time.Sleep(connectInterval)
		}
	}

	return err
}

func migrate(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS orders (
			id            TEXT PRIMARY KEY,
			customer_id   TEXT NOT NULL,
			restaurant_id TEXT NOT NULL,
			status        TEXT NOT NULL,
			created_on    BIGINT NOT NULL,
			order_items   JSONB NOT NULL DEFAULT '[]'::jsonb
		)`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`CREATE INDEX IF NOT EXISTS orders_customer_id_idx ON orders (customer_id)`)

	return err
}

func (r *postgresRepo) CreateOrder(ctx context.Context, o order.Order) error {
	items, err := json.Marshal(o.OrderItems)
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO orders (id, customer_id, restaurant_id, status, created_on, order_items)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		o.ID, o.CustomerID, o.RestaurantID, o.Status, o.CreatedOn, items,
	)

	return err
}

func (r *postgresRepo) GetOrderByID(ctx context.Context, id string) (order.Order, error) {
	var (
		o     order.Order
		items []byte
	)

	err := r.db.QueryRowContext(ctx, `
		SELECT id, customer_id, restaurant_id, status, created_on, order_items
		FROM orders WHERE id = $1`, id).
		Scan(&o.ID, &o.CustomerID, &o.RestaurantID, &o.Status, &o.CreatedOn, &items)
	if err != nil {
		if err == sql.ErrNoRows {
			return order.Order{}, order.ErrOrderNotFound
		}

		return order.Order{}, err
	}

	if len(items) > 0 {
		if err := json.Unmarshal(items, &o.OrderItems); err != nil {
			return order.Order{}, err
		}
	}

	return o, nil
}

func (r *postgresRepo) ChangeOrderStatus(ctx context.Context, id, status string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE orders SET status = $1 WHERE id = $2`, status, id)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return order.ErrOrderNotFound
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}

	return defaultValue
}
