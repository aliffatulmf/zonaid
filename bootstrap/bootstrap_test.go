package bootstrap

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDsn_TableDriven(t *testing.T) {
	tests := []struct {
		name      string
		env       map[string]string
		want      string
		wantError bool
	}{
		{
			name: "All env set",
			env: map[string]string{
				"DB_HOST": "localhost",
				"DB_PORT": "5432",
				"DB_USER": "user",
				"DB_PASS": "pass",
				"DB_NAME": "dbname",
			},
			want:      "host=localhost port=5432 user=user password=pass dbname=dbname",
			wantError: false,
		},
		{
			name: "Missing DB_HOST",
			env: map[string]string{
				"DB_PORT": "5432",
				"DB_USER": "user",
				"DB_PASS": "pass",
				"DB_NAME": "dbname",
			},
			want:      "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Unsetenv("DB_HOST")
			os.Unsetenv("DB_PORT")
			os.Unsetenv("DB_USER")
			os.Unsetenv("DB_PASS")
			os.Unsetenv("DB_NAME")

			for k, v := range tt.env {
				os.Setenv(k, v)
			}

			got, err := buildDSN()
			if tt.wantError {
				assert.Error(t, err)
				assert.Empty(t, got)
			} else {
				assert.NoError(t, err)
				for _, part := range []string{"host=localhost", "port=5432", "user=user", "password=pass", "dbname=dbname"} {
					assert.Contains(t, got, part)
				}
			}
		})
	}
}
