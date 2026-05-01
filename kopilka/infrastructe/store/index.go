package store

import (
	"fmt"
	"kapilka/kopilka/config/store"
	"log"
	"runtime"
	// "time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)


func ConnectToDB(cfg *store.StoreConfig) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
	cfg.GetHost(),
	cfg.GetUser(),
	cfg.GetPassword(),
	cfg.GetName(),
	cfg.GetPort(),
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		_, file, line, _ := runtime.Caller(0)
		log.Fatalf("\n%s:%d\nLOG ERRRO { DB ga ulana olinmadi } \n: %v", file, line, err)
	}

	// sqlDB, err := db.DB()
	// if err != nil {
	// 	_, file, line, _ := runtime.Caller(0)
	// 	log.Fatalf("\n%s:%d\nLOG ERRRO { DB ga ulana olinmadi } \n: %v", file, line, err)
	// }
	// sqlDB.SetMaxOpenConns(50)            // максимум 50 подключений
	// sqlDB.SetMaxIdleConns(25)            // 25 могут простаивать
	// sqlDB.SetConnMaxLifetime(time.Hour)  // обновлять соединение раз в час
	// sqlDB.SetConnMaxIdleTime(time.Minute * 10)
	log.Println("Connected to DB")
	return db
}