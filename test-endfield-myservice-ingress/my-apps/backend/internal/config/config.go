package config

import "github.com/ilyakaznacheev/cleanenv"

type Config struct {
	Name     string `env:"NAME" env-default:"testbackend"`
	Http     Http
	DataBase DataBase
}

type Http struct {
	Port string `env:"HTTP_PORT" env-default:":8080"`
}

type DataBase struct {
	Url string `env:"DATABASE_URL" env-default:""`
}

func MustLoad() *Config {
	var cfg Config

	err := cleanenv.ReadEnv(&cfg)
	if err != nil {
		panic(err)
	}

	return &cfg
}
