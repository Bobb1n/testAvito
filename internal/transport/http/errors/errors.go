package errors

type ErrorCode string

const (
	ErrorCodeBadRequest    ErrorCode = "BAD_REQUEST"
	ErrorCodeTeamExists    ErrorCode = "TEAM_EXISTS"
	ErrorCodePRExists      ErrorCode = "PR_EXISTS"
	ErrorCodePRMerged      ErrorCode = "PR_MERGED"
	ErrorCodeNotAssigned   ErrorCode = "NOT_ASSIGNED"
	ErrorCodeNoCandidate   ErrorCode = "NO_CANDIDATE"
	ErrorCodeNotFound      ErrorCode = "NOT_FOUND"
	ErrorCodeUserHasOpenPR ErrorCode = "USER_HAS_OPEN_PR"
)

type ErrorDetail struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

func NewErrorResponse(code ErrorCode, message string) *ErrorResponse {
	return &ErrorResponse{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
		},
	}
}

type HTTPError interface {
	error
	StatusCode() int
	Code() ErrorCode
	Message() string
}

type httpError struct {
	err        error
	statusCode int
	code       ErrorCode
	message    string
}

func (e *httpError) Error() string {
	return e.err.Error()
}

func (e *httpError) StatusCode() int {
	return e.statusCode
}

func (e *httpError) Code() ErrorCode {
	return e.code
}

func (e *httpError) Message() string {
	return e.message
}

func NewHTTPError(err error, statusCode int, code ErrorCode, message string) HTTPError {
	return &httpError{
		err:        err,
		statusCode: statusCode,
		code:       code,
		message:    message,
	}
}
