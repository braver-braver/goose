package testdb

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateOracle19cTarget(t *testing.T) {
	tests := []struct {
		name    string
		version string
		user    string
		schema  string
		isDBA   string
		objects int
		wantErr string
	}{
		{"Oracle 19c", "19.27.0.0.0", "GOOSE_TEST", "GOOSE_TEST", "FALSE", 0, ""},
		{"Oracle Free", "23.8.0.0.0", "GOOSE_TEST", "GOOSE_TEST", "FALSE", 0, "expected Oracle Database 19c"},
		{"other login", "19.27.0.0.0", "APP", "GOOSE_TEST", "FALSE", 0, "dedicated, non-SYSDBA"},
		{"other current schema", "19.27.0.0.0", "GOOSE_TEST", "APP", "FALSE", 0, "dedicated, non-SYSDBA"},
		{"SYSDBA", "19.27.0.0.0", "GOOSE_TEST", "GOOSE_TEST", "TRUE", 0, "dedicated, non-SYSDBA"},
		{"nonempty schema", "19.27.0.0.0", "GOOSE_TEST", "GOOSE_TEST", "FALSE", 1, "not empty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateOracle19cTarget(tt.version, tt.user, tt.schema, tt.isDBA, tt.objects)
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}
