package db

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestEffectiveSearchPath(t *testing.T) {
	tests := []struct {
		name   string
		config DBConfig
		want   string
	}{
		{
			name:   "defaults to frogshort and public",
			config: DBConfig{},
			want:   "frogshort,public",
		},
		{
			name: "prepends frogshort when SEARCH_PATH only has spendbaker",
			config: DBConfig{
				DBSchema:     "frogshort",
				DBSearchPath: "spendbaker, public",
			},
			want: "frogshort,spendbaker,public",
		},
		{
			name: "does not duplicate schema already in SEARCH_PATH",
			config: DBConfig{
				DBSchema:     "frogshort",
				DBSearchPath: "frogshort, spendbaker",
			},
			want: "frogshort,spendbaker",
		},
		{
			name: "respects custom DB_SCHEMA",
			config: DBConfig{
				DBSchema: "custom_schema",
			},
			want: "custom_schema,public",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.config.EffectiveSearchPath(); got != tt.want {
				t.Fatalf("EffectiveSearchPath() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildConnStringParsedByPgxPool(t *testing.T) {
	cfg := DBConfig{
		DBHost:            "127.0.0.1",
		DBPort:            "5433",
		DBUser:            "spendbaker",
		DBPass:            "p@ss#word?1/2",
		DBName:            "spendbaker",
		DBSchema:          "frogshort",
		DBSearchPath:      "spendbaker, public",
		DBTimeout:         5000,
		DBApplicationName: "frogshort",
	}

	dsn := BuildConnString(cfg)
	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("pgxpool.ParseConfig(%q) failed: %v", dsn, err)
	}

	if got := poolCfg.ConnConfig.Host; got != "127.0.0.1" {
		t.Errorf("Host = %q, want %q", got, "127.0.0.1")
	}
	if got := poolCfg.ConnConfig.Port; got != 5433 {
		t.Errorf("Port = %d, want %d", got, 5433)
	}
	if got := poolCfg.ConnConfig.User; got != "spendbaker" {
		t.Errorf("User = %q, want %q", got, "spendbaker")
	}
	if got := poolCfg.ConnConfig.Password; got != "p@ss#word?1/2" {
		t.Errorf("Password = %q, want %q", got, "p@ss#word?1/2")
	}
	if got := poolCfg.ConnConfig.Database; got != "spendbaker" {
		t.Errorf("Database = %q, want %q", got, "spendbaker")
	}
	if got := poolCfg.ConnConfig.RuntimeParams["search_path"]; got != "frogshort,spendbaker,public" {
		t.Errorf("search_path = %q, want %q", got, "frogshort,spendbaker,public")
	}
	if got := poolCfg.ConnConfig.RuntimeParams["statement_timeout"]; got != "5000" {
		t.Errorf("statement_timeout = %q, want %q", got, "5000")
	}
	if got := poolCfg.ConnConfig.RuntimeParams["application_name"]; got != "frogshort" {
		t.Errorf("application_name = %q, want %q", got, "frogshort")
	}
}

func TestGetDBSchema(t *testing.T) {
	t.Setenv("DB_SCHEMA", "")
	if got := GetDBSchema(); got != "frogshort" {
		t.Fatalf("GetDBSchema() with empty env = %q, want %q", got, "frogshort")
	}

	t.Setenv("DB_SCHEMA", "custom_urls")
	if got := GetDBSchema(); got != "custom_urls" {
		t.Fatalf("GetDBSchema() with env = %q, want %q", got, "custom_urls")
	}
}
