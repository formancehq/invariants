package invariants

// ValidateLedgerAccountTypeName checks that a ledger account type name is
// non-empty and at most LedgerAccountTypeNameMaxLength Go string bytes.
// It imposes no character or UTF-8 restrictions and performs no trimming or
// Unicode normalization. Wire serialization constraints are separate.
func ValidateLedgerAccountTypeName(name string) error {
	if name == "" {
		return ErrLedgerAccountTypeNameRequired
	}

	if len(name) > LedgerAccountTypeNameMaxLength {
		return ErrLedgerAccountTypeNameTooLong
	}

	return nil
}
