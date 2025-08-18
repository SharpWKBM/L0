package service

import (
	"database/sql"
	"github.com/SharpWKBM/L0/pkg/cache"
	"github.com/SharpWKBM/L0/pkg/models"
)

type Service struct {
	db    *sql.DB
	cache *cache.Cache
}

func NewService(db *sql.DB) *Service {
	s := &Service{
		db:    db,
		cache: cache.NewCache(),
	}
	s.loadCacheFromDB()
	return s
}

func (s *Service) loadCacheFromDB() {
	rows, err := s.db.Query(`SELECT order_uid, track_number, entry, locale,
		internal_signature, customer_id, delivery_service, shardkey,
		sm_id, date_created, oof_shard FROM orders`)
	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() {
		var o models.Order
		rows.Scan(&o.OrderUID, &o.TrackNumber, &o.Entry, &o.Locale,
			&o.InternalSignature, &o.CustomerID, &o.DeliveryService,
			&o.ShardKey, &o.SmID, &o.DateCreated, &o.OofShard)
		s.cache.Set(o.OrderUID, o)
	}
}

func (s *Service) GetOrder(id string) (models.Order, bool) {
	if o, ok := s.cache.Get(id); ok {
		return o, true
	}

	var o models.Order
	err := s.db.QueryRow(`SELECT order_uid, track_number, entry, locale,
		internal_signature, customer_id, delivery_service, shardkey,
		sm_id, date_created, oof_shard FROM orders WHERE order_uid=$1`, id).
		Scan(&o.OrderUID, &o.TrackNumber, &o.Entry, &o.Locale,
			&o.InternalSignature, &o.CustomerID, &o.DeliveryService,
			&o.ShardKey, &o.SmID, &o.DateCreated, &o.OofShard)
	if err != nil {
		return o, false
	}

	s.cache.Set(id, o)
	return o, true
}
