package config

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"os"
	"strconv"
)

type Config struct {
	DBDSN      string
	BcryptCost int
	Addr       string
}

func Load() (Config, error) {
	c := Config{DBDSN: os.Getenv("DB_DSN"), BcryptCost: 12, Addr: os.Getenv("APP_ADDR")}
	if c.DBDSN == "" {
		return c, fmt.Errorf("DB_DSN is required")
	}
	if c.Addr == "" {
		c.Addr = ":8080"
	}
	if s := os.Getenv("BCRYPT_COST"); s != "" {
		v, e := strconv.Atoi(s)
		if e != nil || v < bcrypt.MinCost || v > bcrypt.MaxCost {
			return c, fmt.Errorf("bad BCRYPT_COST")
		}
		c.BcryptCost = v
	}
	return c, nil
}
