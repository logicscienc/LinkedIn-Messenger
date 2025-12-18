package auth

type AuthResult string

const (
	AuthSuccess            AuthResult = "AUTH_SUCCESS"
	AuthInvalidCredentials AuthResult = "AUTH_INVALID_CREDENTIALS"
	AuthCheckpoint         AuthResult = "AUTH_SECURITY_CHECKPOINT"
	AuthUnknownFailure     AuthResult = "AUTH_UNKNOWN_FAILURE"
)
