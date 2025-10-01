package env

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func GetString(key string, fallback string) string {
	err := godotenv.Load()
	if err != nil {
		return fallback
	}
	val := os.Getenv(key)

	if val == "" {
		return fallback
	}

	return val
}

func GetInt(key string, fallback int) int {
	err := godotenv.Load()
	if err != nil {
		return fallback
	}
	val, ok := os.LookupEnv(key)

	if !ok {
		return fallback
	}

	res, err := strconv.Atoi(val)

	if err != nil {
		return fallback
	}

	return res
}
