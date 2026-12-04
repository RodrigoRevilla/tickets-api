package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func abrirDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetConnMaxLifetime(3 * time.Minute)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	for intento := 1; intento <= 10; intento++ {
		if err = db.Ping(); err == nil {
			return db, nil
		}
		time.Sleep(time.Duration(intento) * time.Second)
	}
	return nil, fmt.Errorf("no se pudo conectar a MariaDB: %w", err)
}
