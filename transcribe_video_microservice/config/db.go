package config

import (
	"fmt"
	"os"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "password"
	dbname   = "app_db"
	sslmode  = "disable"
)

func ImportDbEnv() {
	os.Setenv("psqlInfo",
		fmt.Sprintf(
			"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			host, port, user, password, dbname, sslmode,
		),
	)
}
