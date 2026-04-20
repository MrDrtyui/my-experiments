package config

import (
	"log"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	App      App
	Kafka    Kafka
	DataBase DataBase
}

type App struct {
	Name string `env:"APP_NAME" env-default:"gokafka"`
	Port string `env:"PORT" env-default:":8080"`
}

type Kafka struct {
	Brokers []string `env:"KAFKA_BROKERS" env-default:"localhost:9092"`
	Topic   string   `env:"KAFKA_TOPIC" env-default:"test"`
	Group   string   `env:"KAFKA_GROUP" env-default:"my-group"`
}

type DataBase struct {
	DataBaseUrl string `env:"DATABASE_URL" env-default:"uri"`
}

func MustLoad() *Config {
	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		log.Fatalln("Failed to read environment variables:", err)
	}

	return &cfg
}
