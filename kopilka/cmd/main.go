package main

import (
	"kapilka/kopilka/config/regos"
	StoreConfig "kapilka/kopilka/config/store"
	"kapilka/kopilka/infrastructe/dependencies"
	"kapilka/kopilka/infrastructe/store"
	"kapilka/kopilka/internal/server"
	"log"
)

// This is function main point to start the project
// @title KAPILKA API
// @version v1.0
// @description KAPILKA mobil ilovasining qisqa API hujjatlari.
// @securityDefinitions.apikey BearerAuthJWT
// @in header
// @name Authorization

// @securityDefinitions.apikey DeviceID
// @in header
// @name DeviceID
func main() {
	cfg, err := StoreConfig.LoadConfig()
	if err != nil {
		log.Fatalf("konfiglarni yuklashda xatolik: %v", err)
	}
	db := store.ConnectToDB(cfg)
	regos.WorkWithREGOS(db)
	dependencies := dependencies.NewDependencies(db)
	server := server.NewServer(dependencies)

	if err := server.Start(":8080"); err != nil {
		log.Fatalf("Serverni ishlatishda xatolik: %v", err)
	}
}