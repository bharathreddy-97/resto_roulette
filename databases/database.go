package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

type dBConfig struct {
	userName string
	password string
	dBHost   string
	dBPort   string
	dBName   string
}

func (config *dBConfig) connectToDb() (*sql.DB, error) {
	connectionString := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", config.userName, config.password, config.dBHost, config.dBPort, config.dBName)
	fmt.Println("connection string is ", connectionString)
	db, err := sql.Open("mysql", connectionString)
	if err != nil {
		//log the db error
		return nil, err
	}

	return db, err
}
