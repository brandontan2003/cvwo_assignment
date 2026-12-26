package api

// ErrorCode is the machine-readable part of an error response. Values are
// SCREAMING_SNAKE_CASE and must never change once the frontend relies on them:
// add a new code instead of renaming one.
type ErrorCode string

const (
	// Generic
	CodeInvalidRequestBody ErrorCode = "INVALID_REQUEST_BODY" // malformed JSON, unknown field, wrong type
	CodeBodyTooLarge       ErrorCode = "REQUEST_BODY_TOO_LARGE"
	CodeValidationFailed   ErrorCode = "VALIDATION_FAILED"
	CodeInternalError      ErrorCode = "INTERNAL_ERROR"
	CodeInvalidPagination  ErrorCode = "INVALID_PAGINATION"   // bad ?page= or ?pageSize=
	CodeNotFound           ErrorCode = "NOT_FOUND"            // no route matches the URL
	CodeMethodNotAllowed   ErrorCode = "METHOD_NOT_ALLOWED"   // the URL exists, but not for this method
	CodeCrossOriginRequest ErrorCode = "CROSS_ORIGIN_REQUEST" // sent by another website

	// Auth
	CodeNotLoggedIn        ErrorCode = "NOT_LOGGED_IN"
	CodeSessionExpired     ErrorCode = "SESSION_EXPIRED"
	CodeInvalidCredentials ErrorCode = "INVALID_CREDENTIALS"
	CodeAccountNotFound    ErrorCode = "ACCOUNT_NOT_FOUND" // valid token, but the account was deleted

	// Users
	CodeUsernameTaken ErrorCode = "USERNAME_TAKEN"
	CodeInvalidUserID ErrorCode = "INVALID_USER_ID"
	CodeUserNotFound  ErrorCode = "USER_NOT_FOUND"
)
