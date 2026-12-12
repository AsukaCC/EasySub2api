package service

// Retired account presets must not be reintroduced by imports or stale clients.
func removeRetiredProtectionSettings(extra map[string]any) {
	delete(extra, "anti_degrade")
	delete(extra, "anti_degradation")
	delete(extra, "protection_scope")
}

// PrepareNewAccountExtra covers every creation path, including sync, imports
// and duplicates. Never inherit a different account's seed or apply a preset.
func PrepareNewAccountExtra(a *Account) {
	a.Extra = prepareCodexFingerprintExtraForCreate(a.Platform, a.Type, a.Extra)
}

// PreserveAccountFingerprintSeed runs under the account row lock. The stored
// seed wins over a concurrent edit, but the mode remains independently editable.
func PreserveAccountFingerprintSeed(current, updated *Account) {
	stored := &Account{Platform: updated.Platform, Type: updated.Type, Extra: current.Extra}
	updated.Extra = prepareCodexFingerprintExtraForUpdate(stored, updated.Extra)
}

func ValidateAccountProtectionConfiguration(a *Account) error {
	if a == nil {
		return nil
	}
	return validateRequestIntegrityExtra(a.Extra)
}
