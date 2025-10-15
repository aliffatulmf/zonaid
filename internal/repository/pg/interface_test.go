package pg_test

import (
	"testing"

	"github.com/aliffatulmf/zonaid/internal/repository/pg"
	"github.com/stretchr/testify/assert"
)

func TestBuildCountQuery_ValidQueries(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Simple SELECT",
			input:    "SELECT id, name FROM provinces",
			expected: "SELECT COUNT(*) FROM provinces",
		},
		{
			name:     "SELECT with ORDER BY",
			input:    "SELECT id FROM cities ORDER BY name ASC",
			expected: "SELECT COUNT(*) FROM cities",
		},
		{
			name:     "SELECT with extra spaces",
			input:    "  SELECT  *  FROM   villages   ",
			expected: "SELECT COUNT(*) FROM villages",
		},
		{
			name:     "SELECT with lowercase",
			input:    "select id from districts",
			expected: "SELECT COUNT(*) FROM districts",
		},
		{
			name:     "SELECT with mixed case and ORDER BY",
			input:    "SeLeCt id, code FROM postal_codes ORDER BY code DESC",
			expected: "SELECT COUNT(*) FROM postal_codes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := pg.BuildCountQuery(tt.input)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestBuildCountQuery_InvalidQueries(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "Missing FROM clause",
			input: "SELECT id, name",
		},
		{
			name:  "Empty string",
			input: "",
		},
		{
			name:  "Non-SELECT query",
			input: "UPDATE provinces SET name = 'A'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := pg.BuildCountQuery(tt.input)
			assert.ErrorIs(t, err, pg.ErrBadQueryFormat)
			assert.Empty(t, got)
		})
	}
}
