package invariants_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/formancehq/invariants"
)

func TestValidateLedgerAccountTypeName(t *testing.T) {
	t.Parallel()

	require.Equal(t, 256, invariants.LedgerAccountTypeNameMaxLength)

	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "empty", wantErr: invariants.ErrLedgerAccountTypeNameRequired},
		{name: "ASCII 256 bytes", input: strings.Repeat("a", 256)},
		{name: "ASCII 257 bytes", input: strings.Repeat("a", 257), wantErr: invariants.ErrLedgerAccountTypeNameTooLong},
		{name: "Unicode 256 bytes", input: strings.Repeat("é", 128)},
		{name: "Unicode 258 bytes", input: strings.Repeat("é", 129), wantErr: invariants.ErrLedgerAccountTypeNameTooLong},
		{name: "spaces only", input: "   "},
		{name: "surrounding spaces", input: " Current Assets "},
		{name: "spaces count toward limit", input: " " + strings.Repeat("a", 256), wantErr: invariants.ErrLedgerAccountTypeNameTooLong},
		{name: "punctuation and mixed case", input: "Assets.Current/Receivables:EU_2026-!?"},
		{name: "composed spelling", input: "Crédit"},
		{name: "decomposed spelling", input: "Cre\u0301dit"},
		// NFC normalization would shrink this below the byte limit.
		{name: "decomposed bytes count unchanged", input: strings.Repeat("e\u0301", 86), wantErr: invariants.ErrLedgerAccountTypeNameTooLong},
		{name: "null byte", input: "\x00"},
		{name: "control characters", input: "\t\n\r"},
		// Wire encodings may impose additional constraints; this validator does not.
		{name: "invalid UTF8", input: "\xff"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := invariants.ValidateLedgerAccountTypeName(tt.input)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
