package database

import (
	"context"
	"database/sql"
	"fmt"
	"order-service-go/internal/model"

	_ "github.com/lib/pq"
)

type Database struct {
	databaseField *sql.DB
}

// инициализация бд
func InitDatabase(host string, port string, user string, password string, dbname string, sslmode string) (*Database, error) {

	connectionDbString := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode)
	db, err := sql.Open("postgres", connectionDbString)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	return &Database{databaseField: db}, nil
}

// получение информации о заказе
func (db *Database) GetOrderByOrderUid(ctx context.Context, orderUid string) (model.Order, error) {
	var order model.Order

	// получение данных заказа
	err := db.databaseField.QueryRowContext(ctx, `
        SELECT 
            order_uid, track_number, entry, locale, internal_signature, 
            customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard
        FROM orders 
        WHERE order_uid = $1`, orderUid).Scan(
		&order.OrderUid, &order.TrackNumber, &order.Entry, &order.Locale,
		&order.InternalSignature, &order.CustomerId, &order.DeliveryService,
		&order.Shardkey, &order.SmId, &order.DateCreated, &order.OofShard)
	if err != nil {
		return order, err
	}

	// получение данных доставки
	err = db.databaseField.QueryRowContext(ctx, `
        SELECT name, phone, zip, city, address, region, email
        FROM deliveries 
        WHERE order_uid = $1`, orderUid).Scan(
		&order.Delivery.Name, &order.Delivery.Phone, &order.Delivery.Zip,
		&order.Delivery.City, &order.Delivery.Address, &order.Delivery.Region,
		&order.Delivery.Email)
	if err != nil {
		return order, err
	}

	// получение данных оплаты
	err = db.databaseField.QueryRowContext(ctx, `
        SELECT 
            transaction, request_id, currency, provider, amount, payment_dt, 
            bank, delivery_cost, goods_total, custom_fee
        FROM payments 
        WHERE order_uid = $1`, orderUid).Scan(
		&order.Payment.Transaction, &order.Payment.RequestId,
		&order.Payment.Currency, &order.Payment.Provider,
		&order.Payment.Amount, &order.Payment.PaymentDt, &order.Payment.Bank,
		&order.Payment.DeliveryCost, &order.Payment.GoodsTotal,
		&order.Payment.CustomFee)
	if err != nil {
		return order, err
	}

	// получение данных элементов заказа
	rows, err := db.databaseField.QueryContext(ctx, `
        SELECT 
            chrt_id, track_number, price, rid, name, sale, size, 
            total_price, nm_id, brand, status
        FROM items 
        WHERE order_uid = $1`, orderUid)
	if err != nil {
		return order, err
	}
	defer rows.Close()

	for rows.Next() {
		var item model.Item
		err = rows.Scan(
			&item.ChrtId, &item.TrackNumber, &item.Price, &item.Rid,
			&item.Name, &item.Sale, &item.Size, &item.TotalPrice,
			&item.NmId, &item.Brand, &item.Status)
		if err != nil {
			return order, err
		}
		order.Items = append(order.Items, item)
	}

	return order, nil
}

// сохранение заказа
func (db *Database) SaveOrder(ctx context.Context, order model.Order) error {
	tx, err := db.databaseField.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// проверка на существование order_uid
	var exists bool
	tx.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM orders WHERE order_uid = $1)",
		order.OrderUid,
	).Scan(&exists)
	if exists {
		return fmt.Errorf("order with this order_uid already exists: %s", order.OrderUid)
	}

	// сохранение данных заказа
	_, err = tx.ExecContext(ctx, `
        INSERT INTO orders (
            order_uid, track_number, entry, locale, internal_signature, 
            customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		order.OrderUid, order.TrackNumber, order.Entry, order.Locale,
		order.InternalSignature, order.CustomerId, order.DeliveryService,
		order.Shardkey, order.SmId, order.DateCreated, order.OofShard)
	if err != nil {
		return err
	}

	// сохранение данных доставки
	_, err = tx.ExecContext(ctx, `
        INSERT INTO deliveries (
            order_uid, name, phone, zip, city, address, region, email
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		order.OrderUid, order.Delivery.Name, order.Delivery.Phone,
		order.Delivery.Zip, order.Delivery.City, order.Delivery.Address,
		order.Delivery.Region, order.Delivery.Email)
	if err != nil {
		return err
	}

	// сохранение данных оплаты
	_, err = tx.ExecContext(ctx, `
        INSERT INTO payments (
            order_uid, transaction, request_id, currency, provider, 
            amount, payment_dt, bank, delivery_cost, goods_total, custom_fee
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		order.OrderUid, order.Payment.Transaction, order.Payment.RequestId,
		order.Payment.Currency, order.Payment.Provider, order.Payment.Amount,
		order.Payment.PaymentDt, order.Payment.Bank, order.Payment.DeliveryCost,
		order.Payment.GoodsTotal, order.Payment.CustomFee)
	if err != nil {
		return err
	}

	// сохранение данных элементов заказа
	for _, item := range order.Items {
		_, err = tx.ExecContext(ctx, `
            INSERT INTO items (
                order_uid, chrt_id, track_number, price, rid, name, 
                sale, size, total_price, nm_id, brand, status
            ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
			order.OrderUid, item.ChrtId, item.TrackNumber, item.Price,
			item.Rid, item.Name, item.Sale, item.Size, item.TotalPrice,
			item.NmId, item.Brand, item.Status)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// получение определенного количества заказов
func (db *Database) GetNOrders(ctx context.Context, n int) (map[string]model.Order, error) {
	orders := make(map[string]model.Order)

	if n < 0 {
		return orders, fmt.Errorf("number of returned orders cannot be < 0: %d", n)
	}

	// получение order_uid заказов с определенным лимитом
	rows, err := db.databaseField.QueryContext(ctx, fmt.Sprintf("SELECT order_uid FROM orders LIMIT %d", n))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// получение данных каждого заказа и сохранение их в map
	for rows.Next() {
		var orderUID string
		if err := rows.Scan(&orderUID); err != nil {
			return nil, err
		}

		order, err := db.GetOrderByOrderUid(ctx, orderUID)
		if err != nil {
			return nil, err
		}

		orders[orderUID] = order
	}

	return orders, nil
}

// закрытие бд
func (db *Database) Close() error {
	return db.databaseField.Close()
}
