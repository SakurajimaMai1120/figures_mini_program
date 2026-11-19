package database

import (
	"context"
	"database/sql"
	"fmt"
	"my_golang_demo/config"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type SQLDatabase struct {
	conn_handler *sql.DB
}

func (db *SQLDatabase) ExecContext(ctx context.Context, sql_cmd string, args ...any) (sql.Result, error) {
	return db.conn_handler.ExecContext(ctx, sql_cmd, args)
}

func (db *SQLDatabase) ExecQueryContext(ctx context.Context, query_cmd string, args ...any) (*sql.Rows, error) {
	return db.conn_handler.QueryContext(ctx, query_cmd, args...)
}

func (db *SQLDatabase) ExecQueryRowContext(ctx context.Context, query_cmd string, args ...any) *sql.Row {
	return db.conn_handler.QueryRowContext(ctx, query_cmd, args...)
}

func (db *SQLDatabase) Init(db_name string) error {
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

	db.conn_handler = conn
	return nil
}

func (db *SQLDatabase) Close() error {
	if db.conn_handler == nil {
		return fmt.Errorf("conn_handler is nil")
	}

	if err := db.conn_handler.Close(); err != nil {
		return err
	}

	return nil
}
