package dave

// Codec represents a media codec type.
type Codec int

const (
	CodecUnknown Codec = 0 // DAVE_CODEC_UNKNOWN
	CodecOpus    Codec = 1 // DAVE_CODEC_OPUS
	CodecVP8     Codec = 2 // DAVE_CODEC_VP8
	CodecVP9     Codec = 3 // DAVE_CODEC_VP9
	CodecH264    Codec = 4 // DAVE_CODEC_H264
	CodecH265    Codec = 5 // DAVE_CODEC_H265
	CodecAV1     Codec = 6 // DAVE_CODEC_AV1
)

// MediaType represents audio or video media.
type MediaType int

const (
	MediaTypeAudio MediaType = 0 // DAVE_MEDIA_TYPE_AUDIO
	MediaTypeVideo MediaType = 1 // DAVE_MEDIA_TYPE_VIDEO
)

// EncryptorResultCode represents the result of an encrypt operation.
type EncryptorResultCode int

const (
	EncryptorSuccess           EncryptorResultCode = 0 // DAVE_ENCRYPTOR_RESULT_CODE_SUCCESS
	EncryptorEncryptionFailure EncryptorResultCode = 1 // DAVE_ENCRYPTOR_RESULT_CODE_ENCRYPTION_FAILURE
	EncryptorMissingKeyRatchet EncryptorResultCode = 2 // DAVE_ENCRYPTOR_RESULT_CODE_MISSING_KEY_RATCHET
	EncryptorMissingCryptor    EncryptorResultCode = 3 // DAVE_ENCRYPTOR_RESULT_CODE_MISSING_CRYPTOR
	EncryptorTooManyAttempts   EncryptorResultCode = 4 // DAVE_ENCRYPTOR_RESULT_CODE_TOO_MANY_ATTEMPTS
)

// DecryptorResultCode represents the result of a decrypt operation.
type DecryptorResultCode int

const (
	DecryptorSuccess           DecryptorResultCode = 0 // DAVE_DECRYPTOR_RESULT_CODE_SUCCESS
	DecryptorDecryptionFailure DecryptorResultCode = 1 // DAVE_DECRYPTOR_RESULT_CODE_DECRYPTION_FAILURE
	DecryptorMissingKeyRatchet DecryptorResultCode = 2 // DAVE_DECRYPTOR_RESULT_CODE_MISSING_KEY_RATCHET
	DecryptorInvalidNonce      DecryptorResultCode = 3 // DAVE_DECRYPTOR_RESULT_CODE_INVALID_NONCE
	DecryptorMissingCryptor    DecryptorResultCode = 4 // DAVE_DECRYPTOR_RESULT_CODE_MISSING_CRYPTOR
)

// LoggingSeverity controls log output level.
type LoggingSeverity int

const (
	LogVerbose LoggingSeverity = 0 // DAVE_LOGGING_SEVERITY_VERBOSE
	LogInfo    LoggingSeverity = 1 // DAVE_LOGGING_SEVERITY_INFO
	LogWarning LoggingSeverity = 2 // DAVE_LOGGING_SEVERITY_WARNING
	LogError   LoggingSeverity = 3 // DAVE_LOGGING_SEVERITY_ERROR
	LogNone    LoggingSeverity = 4 // DAVE_LOGGING_SEVERITY_NONE
)
