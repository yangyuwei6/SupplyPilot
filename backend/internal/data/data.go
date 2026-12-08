package data

import (
	"context"
	"errors"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"supplypilot/internal/config"
	"supplypilot/internal/data/query"
)

type Data struct {
	db    *gorm.DB
	query *query.Query
}

func NewData(db *gorm.DB) *Data {
	return &Data{db: db, query: query.Use(db)}
}

func NewMySQL(cfg config.DatabaseConfig) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return db, nil
}

type transactionKey struct{}

// InTx 把同一事务的查询对象绑定到回调上下文中。
func (d *Data) InTx(ctx context.Context, fn func(context.Context) error) error {
	return query.Use(d.db.WithContext(ctx)).Transaction(func(tx *query.Query) error {
		return fn(context.WithValue(ctx, transactionKey{}, tx))
	})
}

func (d *Data) queryForContext(ctx context.Context) *query.Query {
	if tx, ok := ctx.Value(transactionKey{}).(*query.Query); ok {
		return tx
	}
	return d.query
}

func requireTransaction(ctx context.Context) (*query.Query, error) {
	tx, ok := ctx.Value(transactionKey{}).(*query.Query)
	if !ok {
		return nil, errors.New("database transaction is required")
	}
	return tx, nil
}
