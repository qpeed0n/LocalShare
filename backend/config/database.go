package config

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)

const (
	DBUser     = "root"
	DBPassword = ""
	DBHost     = "127.0.0.1"
	DBPort     = "3306"
	DBName     = "localshare"

	ServerPort    = ":8080"
	// Пути указаны относительно папки backend, из которой запускается сервер.
	StorageDir    = "../storage"
	FrontendDir   = "../frontend"
	MaxUploadSize = 500 << 20
)

func ConnectDB() (*sql.DB, error) {
	dsn := DBUser + ":" + DBPassword + "@tcp(" + DBHost + ":" + DBPort + ")/" + DBName + "?parseTime=true&charset=utf8mb4&loc=Local"

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
