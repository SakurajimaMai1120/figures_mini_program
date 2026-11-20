package database

import (
	"errors"
	"fmt"
	"os"
	"sync"
)

type database interface {
	Init(db_name string) error
	Close() error
}

type Database_Manager struct {
	db_list map[string]database
}

var (
	db_manager *Database_Manager
	once       sync.Once
)

func GetDatabase_Manager() *Database_Manager {
	once.Do(func() {
		dm := &Database_Manager{db_list: make(map[string]database)}
		if err := dm.Init(); err != nil {
			fmt.Printf("database manager init fail: %v", err)
			os.Exit(1)
		}
		db_manager = dm
		fmt.Println("dm init succ")
	})

	return db_manager
}

func (dm *Database_Manager) Init() error {
	return nil
}

func (dm *Database_Manager) GetDatabase(db_name string) (database, error) {
	if db, ok := dm.db_list[db_name]; ok && (db != nil) {
		return db, nil
	}

	delete(dm.db_list, db_name)
	return nil, fmt.Errorf("[Err] do not establish a connection with %s", db_name)
}

func (dm *Database_Manager) RegisterDatabase(db_name string, db database) error {
	if db == nil || db_name == "" {
		return errors.New("db pointer is nil or db name is null")
	}

	dm.db_list[db_name] = db
	return nil
}

func (dm *Database_Manager) CloseDatabase(db_name string) error {
	if db, ok := dm.db_list[db_name]; ok {
		if db != nil {
			db.Close()
		}

		delete(dm.db_list, db_name)
		return nil
	}

	return fmt.Errorf("[Err] close unknown db_name: %s", db_name)
}

func (dm *Database_Manager) CloseAllDatabases() {
	for db_name, _ := range dm.db_list {
		dm.CloseDatabase(db_name)
	}

	fmt.Println("[info] all databases close")
}
