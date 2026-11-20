package database

import (
	"context"
	"database/sql"
	"fmt"
	"my_golang_demo/config"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type sqlDatabase struct {
	db_name      string
	conn_handler *sql.DB
}

func (db sqlDatabase) ExecContext(ctx context.Context, sql_cmd string, args ...any) (sql.Result, error) {
	return db.conn_handler.ExecContext(ctx, sql_cmd, args...)
}

func (db sqlDatabase) ExecQueryContext(ctx context.Context, query_cmd string, args ...any) (*sql.Rows, error) {
	return db.conn_handler.QueryContext(ctx, query_cmd, args...)
}

func (db sqlDatabase) ExecQueryRowContext(ctx context.Context, query_cmd string, args ...any) *sql.Row {
	return db.conn_handler.QueryRowContext(ctx, query_cmd, args...)
}

func (db *sqlDatabase) Init(db_name string) error {
	if db.conn_handler != nil {
		db.db_name = db_name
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
