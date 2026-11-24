package database

import (
	"errors"
	"fmt"
	"my_golang_demo/config"
	"sync"
)

type database interface {
	Init(config config.DmsConfig) error
	Close() error
}

type DatabaseManager struct {
	db_list map[string]database
}

var (
	db_manager *DatabaseManager
	once       sync.Once
)

func GetDatabaseManager() *DatabaseManager {
	once.Do(func() {
		db_manager = &DatabaseManager{db_list: make(map[string]database)}
	})

	return db_manager
}

func (dm *DatabaseManager) Init() error {
	return nil
}

func (dm *DatabaseManager) RegisterDatabase(db_name string, db database) error {
	if db == nil || db_name == "" {
		return errors.New("db pointer is nil or db name is null")
	}

	if db_in_list, ok := dm.db_list[db_name]; ok && db_in_list != nil {
		return fmt.Errorf("%s has been registered\n", db_name)
	}

	dm.db_list[db_name] = db
	return nil
}

func (dm *DatabaseManager) GetDatabase(db_name string) (database, error) {

	db_in_list, ok := dm.db_list[db_name]

	if !ok || db_in_list == nil {
		return nil, fmt.Errorf("%s is not registered\n", db_name)
	}

	return db_in_list, nil
}

func (dm *DatabaseManager) CloseDatabase(db_name string) error {
	if db, ok := dm.db_list[db_name]; ok {
		if db != nil {
			db.Close()
		}

		delete(dm.db_list, db_name)
		return nil
	}

	return fmt.Errorf("[Err] close unknown db_name: %s", db_name)
}

func (dm *DatabaseManager) CloseAllDatabases() {
	for db_name, _ := range dm.db_list {
		dm.CloseDatabase(db_name)
	}

	fmt.Println("[info] all databases close")
}
