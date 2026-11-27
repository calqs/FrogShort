package db

import (
	"context"
	"log"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/calqs/gopkg/env"
	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultSchema = "frogshort"

var dbpool *pgxpool.Pool = nil
var onceDB sync.Once

type DBConfig struct {
	DBHost            string `env:"DB_HOST,?0.0.0.0"`
	DBPort            string `env:"DB_PORT,?5432"`
	DBUser            string `env:"DB_USER"`
	DBPass            string `env:"DB_PASS"`
	DBName            string `env:"DB_NAME"`
	DBSchema          string `env:"DB_SCHEMA,?frogshort"`
	DBTimeout         int    `env:"DB_TIMEOUT,?5000"`
	DBApplicationName string `env:"APP_NAME,?frogshort"`
	DBSearchPath      string `env:"SEARCH_PATH"`
}

func (c DBConfig) EffectiveSchema() string {
	schema := strings.TrimSpace(c.DBSchema)
	if schema == "" {
		return defaultSchema
	}
	return schema
}

func (c DBConfig) EffectiveSearchPath() string {
	schema := c.EffectiveSchema()
	if strings.TrimSpace(c.DBSearchPath) == "" {
		return schema + ",public"
	}
	parts := strings.Split(c.DBSearchPath, ",")
	cleaned := make([]string, 0, len(parts)+1)
	hasSchema := false
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if p == schema {
			hasSchema = true
		}
		cleaned = append(cleaned, p)
	}
	if !hasSchema {
		cleaned = append([]string{schema}, cleaned...)
	}
	return strings.Join(cleaned, ",")
}

func BuildConnString(config DBConfig) string {
	host := strings.TrimSpace(config.DBHost)
	if host == "" {
		host = "0.0.0.0"
	}
	port := strings.TrimSpace(config.DBPort)
	if port == "" {
		port = "5432"
	}

	q := url.Values{}
	q.Set("search_path", config.EffectiveSearchPath())
	if config.DBTimeout > 0 {
		q.Set("statement_timeout", strconv.Itoa(config.DBTimeout))
	}
	if config.DBApplicationName != "" {
		q.Set("application_name", config.DBApplicationName)
	}

	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(config.DBUser, config.DBPass),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + config.DBName,
		RawQuery: q.Encode(),
	}
	return u.String()
}

func GetDBSchema() string {
	config, err := env.ParseEnv[DBConfig]()
	if err != nil {
		return defaultSchema
	}
	return config.EffectiveSchema()
}

func GetDBPool() *pgxpool.Pool {
	return getPoolInstance()
}

func getPoolInstance() *pgxpool.Pool {
	onceDB.Do(func() {
		config, err := env.ParseEnv[DBConfig]()
		if err != nil {
			log.Fatal(err.Error())
		}
		_dbpool, err := pgxpool.New(
			context.Background(),
			BuildConnString(config),
		)
		if err != nil {
			log.Fatalf("dbpool.init: %s", err.Error())
		}
		dbpool = _dbpool
	})
	return dbpool
}
