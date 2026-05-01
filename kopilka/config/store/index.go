package store

import (
	"fmt"
	"os"
	"runtime"

	"github.com/joho/godotenv"
)

type StoreConfig struct {
	DBHost		string
	DBUser		string
	DBPassword	string
	DBName		string
	DBPort		string
	DBSslmode	string
	JWTkey		string
	URL			string
	TOKEN		string
	Payme		string
	PaymeID		string
	PaymeKey	string
}

func LoadConfig() (*StoreConfig, error) {
	_ = godotenv.Load()
	cfg := &StoreConfig{
		DBHost: 	os.Getenv("DB_HOST"),
		DBUser: 	os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName: 	os.Getenv("DB_NAME"),
		DBPort: 	os.Getenv("DB_PORT"),
		DBSslmode: 	os.Getenv("DB_SSLMODE"),
		JWTkey: 	os.Getenv("JWT_KEY"),
		URL: 		os.Getenv("URL"),
		TOKEN:		os.Getenv("TOKEN"),
		Payme:		os.Getenv("PAYME_API"),
		PaymeID: 	os.Getenv("PAYME_ID"),
		PaymeKey: 	os.Getenv("PAYME_KEY"),
	}
	checkConfig(cfg)
	return cfg, nil
}

func checkConfig(cfg *StoreConfig) {
	if cfg.JWTkey == "" || cfg.URL == "" || cfg.TOKEN == "" {
		_, file, line, _ := runtime.Caller(0)
		panic(fmt.Errorf("\n%s:%d\nTokenlarni yuklashda xatolik", file, line))
	}
	if cfg.DBHost == "" || cfg.DBUser == "" || cfg.DBPassword == "" || cfg.DBName == "" || cfg.DBPort == "" || cfg.DBSslmode == "" {
		_, file, line, _ := runtime.Caller(0)
		panic(fmt.Errorf("\n%s:%d\nTokenlarni yuklashda xatolik", file, line))
	}
	if cfg.Payme == "" || cfg.PaymeID == "" || cfg.PaymeKey == "" {
		_, file, line, _ := runtime.Caller(0)
		panic(fmt.Errorf("\n%s:%d\nTokenlarni yuklashda xatolik", file, line))
	}
}

func (s *StoreConfig) GetHost() string { return s.DBHost }
func (s *StoreConfig) GetUser() string { return s.DBUser }
func (s *StoreConfig) GetPassword() string { return s.DBPassword }
func (s *StoreConfig) GetName() string { return s.DBName }
func (s *StoreConfig) GetPort() string { return s.DBPort }
func (s *StoreConfig) GetSslmode() string { return s.DBSslmode }
func (s *StoreConfig) GetJwtkey() string { return s.JWTkey }
func (s *StoreConfig) GetUrl() string { return s.URL }
func (s *StoreConfig) GetPaymeAPI() string { return s.Payme }
func (s *StoreConfig) GetPaymeID() string { return s.PaymeID }
func (s *StoreConfig) GetPaymeKey() string { return s.PaymeKey }