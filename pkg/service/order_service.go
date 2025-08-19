package service

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/SharpWKBM/L0/pkg/cache"
	"github.com/SharpWKBM/L0/pkg/models"
)

type OrderService struct {
	db    *sql.DB
	cache *cache.Cache
}

func NewOrderService(db *sql.DB) *OrderService {
	s := &OrderService{
		db:    db,
		cache: cache.NewCache(),
	}
	_ = s.loadCacheFromDB()
	return s
}

func (s *OrderService) loadCacheFromDB() error {
	rows, err := s.db.Query(`SELECT order_uid, track_number, entry, delivery, payment, items,
		locale, internal_signature, customer_id, delivery_service, shardkey,
		sm_id, date_created, oof_shard FROM orders`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var o models.Order
		var deliveryJSON, paymentJSON, itemsJSON []byte
		if err := rows.Scan(&o.OrderUID, &o.TrackNumber, &o.Entry, &deliveryJSON, &paymentJSON, &itemsJSON,
			&o.Locale, &o.InternalSignature, &o.CustomerID, &o.DeliveryService, &o.ShardKey,
			&o.SmID, &o.DateCreated, &o.OofShard); err != nil {
			fmt.Println("Scan error:", err)
			continue
		}
		_ = json.Unmarshal(deliveryJSON, &o.Delivery)
		_ = json.Unmarshal(paymentJSON, &o.Payment)
		_ = json.Unmarshal(itemsJSON, &o.Items)
		s.cache.Set(o.OrderUID, o)
	}
	return nil
}

func (s *OrderService) GetOrder(id string) (models.Order, bool) {
	if o, ok := s.cache.Get(id); ok {
		return o, true
	}

	var o models.Order
	var deliveryJSON, paymentJSON, itemsJSON []byte
	err := s.db.QueryRow(`SELECT order_uid, track_number, entry, delivery, payment, items,
		locale, internal_signature, customer_id, delivery_service, shardkey,
		sm_id, date_created, oof_shard FROM orders WHERE order_uid=$1`, id).
		Scan(&o.OrderUID, &o.TrackNumber, &o.Entry, &deliveryJSON, &paymentJSON, &itemsJSON,
			&o.Locale, &o.InternalSignature, &o.CustomerID, &o.DeliveryService, &o.ShardKey,
			&o.SmID, &o.DateCreated, &o.OofShard)
	if err != nil {
		return o, false
	}
	_ = json.Unmarshal(deliveryJSON, &o.Delivery)
	_ = json.Unmarshal(paymentJSON, &o.Payment)
	_ = json.Unmarshal(itemsJSON, &o.Items)
	s.cache.Set(id, o)
	return o, true
}

func (s *OrderService) CreateOrder(o models.Order) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	deliveryJSON, _ := json.Marshal(o.Delivery)
	paymentJSON, _ := json.Marshal(o.Payment)
	itemsJSON, _ := json.Marshal(o.Items)

	_, err = tx.Exec(`INSERT INTO orders (
		order_uid, track_number, entry, delivery, payment, items,
		locale, internal_signature, customer_id, delivery_service, shardkey,
		sm_id, date_created, oof_shard
	) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		o.OrderUID, o.TrackNumber, o.Entry, deliveryJSON, paymentJSON, itemsJSON,
		o.Locale, o.InternalSignature, o.CustomerID, o.DeliveryService, o.ShardKey,
		o.SmID, o.DateCreated, o.OofShard)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	s.cache.Set(o.OrderUID, o)
	return nil
}
