package env

import (
	"os"
	"strconv"
)

func GetBool(key string) bool {
	s := os.Getenv(key)
	if s == "true" || s == "1" {
		return true
	}
	return false
}

func GetFloat64(key string) float64 {
	s := os.Getenv(key)

	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic(err)
	}

	return val
}

func GetInt(key string) int {
	s := os.Getenv(key)

	val, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}

	return val
}
