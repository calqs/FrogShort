package urls

import "testing"

func TestNewRepositoryWithSchema(t *testing.T) {
	tests := []struct {
		name   string
		schema string
		want   string
	}{
		{
			name:   "empty defaults to frogshort",
			schema: "",
			want:   `"frogshort"."urls"`,
		},
		{
			name:   "explicit frogshort",
			schema: "frogshort",
			want:   `"frogshort"."urls"`,
		},
		{
			name:   "custom schema trimmed and quoted",
			schema: " custom_schema ",
			want:   `"custom_schema"."urls"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewRepositoryWithSchema(nil, tt.schema)
			if repo.table != tt.want {
				t.Fatalf("table = %q, want %q", repo.table, tt.want)
			}
		})
	}
}

func TestNewRepositoryUsesDBSchemaEnv(t *testing.T) {
	t.Setenv("DB_SCHEMA", "")
	if got := NewRepository(nil).table; got != `"frogshort"."urls"` {
		t.Fatalf("default table = %q, want %q", got, `"frogshort"."urls"`)
	}

	t.Setenv("DB_SCHEMA", "alt_schema")
	if got := NewRepository(nil).table; got != `"alt_schema"."urls"` {
		t.Fatalf("env table = %q, want %q", got, `"alt_schema"."urls"`)
	}
}
