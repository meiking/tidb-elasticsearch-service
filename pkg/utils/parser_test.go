package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtractDBTableIndex(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantDB    string
		wantTB    string
		wantIdx   string
		wantErr   bool
		errSubstr string
	}{
		// Valid cases (2 segments)
		{
			name:    "2 segments: simple (no special chars)",
			input:   "db1.tb1",
			wantDB:  "db1",
			wantTB:  "tb1",
			wantIdx: "",
			wantErr: false,
		},
		{
			name:    "2 segments: wrapped special chars",
			input:   "`db.with.dots`.`tb!123`",
			wantDB:  "db.with.dots",
			wantTB:  "tb!123",
			wantIdx: "",
			wantErr: false,
		},
		{
			name:    "2 segments: wrapped with spaces",
			input:   " `user db` . `table_#456` ",
			wantDB:  "user db",
			wantTB:  "table_#456",
			wantIdx: "",
			wantErr: false,
		},

		// Valid cases (3 segments)
		{
			name:    "3 segments: simple",
			input:   "db2.tb2.idx2",
			wantDB:  "db2",
			wantTB:  "tb2",
			wantIdx: "idx2",
			wantErr: false,
		},
		{
			name:    "3 segments: mixed wrapped/non-wrapped",
			input:   "`db.name`.`tb!123`.idx456",
			wantDB:  "db.name",
			wantTB:  "tb!123",
			wantIdx: "idx456",
			wantErr: false,
		},
		{
			name:    "3 segments: all wrapped",
			input:   "`db with space`.`tb!@#`.`idx.with.dots`",
			wantDB:  "db with space",
			wantTB:  "tb!@#",
			wantIdx: "idx.with.dots",
			wantErr: false,
		},

		// Invalid cases: segment count
		{
			name:      "1 segment",
			input:     "only_db",
			wantDB:    "",
			wantTB:    "",
			wantIdx:   "",
			wantErr:   true,
			errSubstr: "insufficient segments",
		},
		{
			name:      "4 segments",
			input:     "db.tb.idx.extra",
			wantDB:    "",
			wantTB:    "",
			wantIdx:   "",
			wantErr:   true,
			errSubstr: "too many segments",
		},

		// Invalid cases: special chars without backticks
		{
			name:      "space in tablename (no backticks)",
			input:     "db.user tb",
			wantDB:    "",
			wantTB:    "",
			wantIdx:   "",
			wantErr:   true,
			errSubstr: "special characters require backtick wrapping",
		},

		// Invalid cases: empty segments
		{
			name:      "empty tablename",
			input:     "`db`.`.`idx",
			wantDB:    "",
			wantTB:    "",
			wantIdx:   "",
			wantErr:   true,
			errSubstr: "tablename is empty",
		},

		// Edge cases
		{
			name:    "whitespace around separators",
			input:   "db3 . tb3 . idx3",
			wantDB:  "db3",
			wantTB:  "tb3",
			wantIdx: "idx3",
			wantErr: false,
		},
		{
			name:    "underscores (allowed, no backticks)",
			input:   "user_profile.order_details",
			wantDB:  "user_profile",
			wantTB:  "order_details",
			wantIdx: "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, tb, idx, _ := ExtractDBTableIndex(tt.input)

			// Check parsed values (if no error)
			if !tt.wantErr {
				assert.Equal(t, tt.wantDB, db, "dbname mismatch for input: %q", tt.input)
				assert.Equal(t, tt.wantTB, tb, "tablename mismatch for input: %q", tt.input)
				assert.Equal(t, tt.wantIdx, idx, "indexname mismatch for input: %q", tt.input)
			}
		})
	}
}
