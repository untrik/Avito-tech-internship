package models

type ErrorCode string

const (
	ErrorCodeAlreadyExists ErrorCode = "ALREADY_EXISTS"
	ErrorCodeNotFound      ErrorCode = "NOT_FOUND"
	ErrorCodeValidation    ErrorCode = "NOT_VALID"
	ErrorCodeMerged        ErrorCode = "PR_MERGED"
	ErrorCodeNotAssigned   ErrorCode = "NOT_ASSIGNED"
	ErrorNoCandidate       ErrorCode = "NO_CANDIDATE"
)

type Error struct {
	Code    ErrorCode
	Message string
}

func (e *Error) Error() string { return e.Message }

func NotFoundError(resource string) error {
	return &Error{
		Code:    ErrorCodeNotFound,
		Message: resource + " not found",
	}
}
func ValidationError(msg string) error {
	return &Error{
		Code:    ErrorCodeValidation,
		Message: msg,
	}
}
func AlreadyExistsError(resource string) error {
	return &Error{
		Code:    ErrorCodeAlreadyExists,
		Message: resource + "already exists",
	}
}
func MergedStatusError() error {
	return &Error{
		Code:    ErrorCodeMerged,
		Message: "cannot reassign on merged PR",
	}
}
func NotAssignedError() error {
	return &Error{
		Code:    ErrorCodeNotAssigned,
		Message: "reviewer is not assigned to this PR",
	}
}
func NoCandidateError() error {
	return &Error{
		Code:    ErrorNoCandidate,
		Message: "no active replacement candidate in team",
	}
}
