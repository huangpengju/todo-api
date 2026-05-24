package errx

const (
	CodeOK         = 0   // 200
	CodeBadRequest = 400 // 400
	CodeNotFound   = 404 // 404
	CodeInternal   = 500 // 500
)

type CodeError struct {
	Code int
	Msg  string
}

func (e *CodeError) Error() string {
	return e.Msg
}

func New(code int, msg string) *CodeError {
	return &CodeError{Code: code, Msg: msg}
}

func BadRequest(msg string) *CodeError {
	return New(CodeBadRequest, msg)
}

func NotFound(msg string) *CodeError {
	return New(CodeNotFound, msg)
}

func Internal(msg string) *CodeError {
	return New(CodeInternal, msg)
}
