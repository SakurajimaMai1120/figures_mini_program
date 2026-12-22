package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"my_golang_demo/config"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

type sqlDatabase struct {
	db_name      string
	conn_handler *sqlx.DB
}

type sqlxExecutor interface {
	ExecContext(ctx context.Context, sql_cmd string, args ...any) (sql.Result, error)
	NamedExecContext(ctx context.Context, sql_cmd string, arg interface{}) (sql.Result, error)
	NamedQueryContext(ctx context.Context, query_cmd string, arg interface{}) (*sqlx.Rows, error)
	QueryRowxContext(ctx context.Context, query_cmd string, args ...any) *sqlx.Row
}

func (dms *sqlDatabase) Init(dms_config *config.SQLConfig) error {
	if dms.conn_handler != nil {
		if err := dms.conn_handler.Close(); err != nil {
			return fmt.Errorf("close previous conn fail: %w", err)
		}
		dms.conn_handler = nil
	}

	dns := fmt.Sprintf(config.MYSQL_DNS_PATTERN, dms_config.Db_name)
	conn, err := sqlx.Open("mysql", dns)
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
	dms.db_name = dms_config.Db_name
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

func (dms *sqlDatabase) GetSQLExecutor() (sqlxExecutor, error) {
	if dms.conn_handler == nil {
		return nil, errors.New("SQLExecutor is nil")
	}
	return dms.conn_handler, nil
}

func (dms *sqlDatabase) BeginTx(ctx context.Context) (*sqlx.Tx, error) {

	if dms.conn_handler == nil {
		return nil, errors.New("db is not initialized")
	}

	return dms.conn_handler.BeginTxx(ctx, nil)
}
