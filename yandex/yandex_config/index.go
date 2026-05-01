package config

import (
	"fmt"
	"net/http"
	"os"
	"runtime"
	"strconv"
)

type YandexConfig struct {
	URL		string		`json:"url"`
	Token	string		`json:"token"`
	Address string		`json:"address"`
	Long	float64		`json:"long"`
	Lat		float64		`json:"lat"`
	Client	*http.Client
}

func NewClient() *YandexConfig {
	return LoadConfig()
}

func LoadConfig() *YandexConfig {
	conf := &YandexConfig{
		URL: 		os.Getenv("YANDEX_API"),
		Token: 		os.Getenv("YANDEX_KEY"),
		Address: 	os.Getenv("ADDRESS"),
		Long: 		FtoS(os.Getenv("LONG")),
		Lat: 		FtoS(os.Getenv("LAT")),
		Client: 	&http.Client{},
	}
	Check(conf)
	return conf
}

func Check(conf *YandexConfig) {
	if conf.URL == "" || conf.Token == "" {
		_, file, line, _ := runtime.Caller(0)
		panic(fmt.Errorf("\n%s:%d\nconfiglar bilan bogliq muammo:", file, line))
	}
}

func FtoS(a string) float64 {
	l, _ := strconv.ParseFloat(a, 64)
	return l
}