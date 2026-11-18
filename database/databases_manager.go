package database

import (
	"fmt"
	"sync"
	"database/sql"
)

type DatabaseManager struct {
	db_list map[string]*sql.DB
}

var (
	db_manager *DatabaseManager
	once sync.Once
)

func GetDatabaseManager() *DatabaseManager {
	once.Do(func(){
		db_manager = &DatabaseManager{db_list: make(map[string]*sql.DB)}
	})

	return db_manager
}

func (dm *DatabaseManager) ConnectToDatabase(db_name string, driver_name string, dns string) (*sql.DB, error) {
	if db, _ := dm.GetDatabase(db_name); db != nil {
		return db, nil
	}

	db, err := sql.Open(driver_name, dns)

	if err != nil {
		return nil, fmt.Errorf("[Err] open %s fail\n Detail:%w\n", db_name, err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("[Err] connect %s fail\n Detail:%w\n", db_name, err)
	}

	fmt.Printf("[info] connect %s success\n", db_name)
	
	dm.db_list[db_name] = db
	return db, nil
}

func (dm *DatabaseManager) GetDatabase(db_name string) (*sql.DB, error) {
	if db, ok :=  dm.db_list[db_name]; ok && (db != nil) {
		return db, nil
	}

	delete(dm.db_list, db_name)
	return nil, fmt.Errorf("[Err] do not establish a connection with db_name: %s", db_name)
}

func (dm *DatabaseManager) DisconnWithDatabase(db_name string) error {
	if db, ok := dm.db_list[db_name]; ok {
		if db != nil {
			db.Close()
		}

		delete(dm.db_list, db_name)
		return nil
	}
	
	return fmt.Errorf("[Err] close unknown db_name: %s", db_name)
}

func (dm *DatabaseManager) DisconnWithAllDatabases() {
	for db_name, _ := range dm.db_list {
		dm.DisconnWithDatabase(db_name)
	}

	fmt.Println("[info] all databases close")
}

