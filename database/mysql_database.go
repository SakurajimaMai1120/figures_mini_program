package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"my_golang_demo/config"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type sqlDatabase struct {
	db_name      string
	conn_handler *sql.DB
}

type sqlExecutor interface {
	ExecContext(ctx context.Context, sql_cmd string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query_cmd string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query_cmd string, args ...any) *sql.Row
}

func (db *sqlDatabase) Init(db_name string) error {
	if db.conn_handler != nil {
		return nil
	}

	dns := fmt.Sprintf(config.MYSQL_DNS_PATTERN, db_name)
	conn, err := sql.Open("mysql", dns)
	if err != nil {
		return fmt.Errorf("connect fail: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := conn.PingContext(ctx); err != nil {
		conn.Close()
		return fmt.Errorf("ping timeout: %w", err)
	}

	dm := GetDatabaseManager()
	if err := dm.RegisterDatabase(db_name, db); err != nil {
		return fmt.Errorf("%s reg to dm fail: %w", db_name, err)
	}

	db.conn_handler = conn
	db.db_name = db_name
	return nil
}

func (db *sqlDatabase) Close() error {
	if db.conn_handler == nil {
		return fmt.Errorf("conn_handler is nil")
	}

	if err := db.conn_handler.Close(); err != nil {
		return err
	}

	db.conn_handler = nil
	return nil
}

func (db *sqlDatabase) GetSQLExecutor() (sqlExecutor, error) {
	if db.conn_handler == nil {
		return nil, errors.New("SQLExecutor is nil")
	}
	return db.conn_handler, nil
}
