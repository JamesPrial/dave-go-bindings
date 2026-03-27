package dave

// EncryptorStats contains encryption performance statistics.
type EncryptorStats struct {
	PassthroughCount       uint64
	EncryptSuccessCount    uint64
	EncryptFailureCount    uint64
	EncryptDuration        uint64
	EncryptAttempts        uint64
	EncryptMaxAttempts     uint64
	EncryptMissingKeyCount uint64
}

// DecryptorStats contains decryption performance statistics.
type DecryptorStats struct {
	PassthroughCount         uint64
	DecryptSuccessCount      uint64
	DecryptFailureCount      uint64
	DecryptDuration          uint64
	DecryptAttempts          uint64
	DecryptMissingKeyCount   uint64
	DecryptInvalidNonceCount uint64
}
