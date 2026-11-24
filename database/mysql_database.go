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

type sqlConfig struct {
	db_name string
}

func (config *sqlConfig) LoadConfig() error {
	return nil
}

type sqlExecutor interface {
	ExecContext(ctx context.Context, sql_cmd string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query_cmd string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query_cmd string, args ...any) *sql.Row
}

func (dms *sqlDatabase) Init(dms_config *sqlConfig) error {
	if dms.conn_handler != nil {
		if err := dms.conn_handler.Close(); err != nil {
			return fmt.Errorf("close previous conn fail: %w", err)
		}
		dms.conn_handler = nil
	}

	dns := fmt.Sprintf(config.MYSQL_DNS_PATTERN, dms_config.db_name)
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

	dms.conn_handler = conn
	dms.db_name = dms_config.db_name
	return nil
}

func (dms *sqlDatabase) Close() error {
	if dms.conn_handler == nil {
		return fmt.Errorf("conn_handler is nil")
	}

	if err := dms.conn_handler.Close(); err != nil {
		return err
	}

	dms.conn_handler = nil
	return nil
}

func (dms *sqlDatabase) GetSQLExecutor() (sqlExecutor, error) {
	if dms.conn_handler == nil {
		return nil, errors.New("SQLExecutor is nil")
	}
	return dms.conn_handler, nil
}
