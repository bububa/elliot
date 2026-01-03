package errors

import (
	"context"
	"encoding/json"
	"strconv"
	"sync"
	"unsafe"

	pkgerrors "github.com/pkg/errors"

	"github.com/bububa/elliot/pkg/i18n"
	"github.com/bububa/elliot/pkg/strutil"
)

type stackTracer interface {
	StackTrace() []uintptr
}

type pkgStackTracer interface {
	StackTrace() pkgerrors.StackTrace
}

type goErrorsStackTracer interface {
	Callers() []uintptr
}

type erisStackTracer interface {
	StackFrames() []uintptr
}

type causer interface {
	Cause() error
}

type unwrapperJoined interface {
	Unwrap() []error
}

func getExistingStackTrace(err error) []uintptr {
	for err != nil {
		switch e := err.(type) { //nolint:errorlint
		case stackTracer:
			return e.StackTrace()
		case pkgStackTracer:
			st := e.StackTrace()
			return *(*[]uintptr)(unsafe.Pointer(&st))
		case goErrorsStackTracer:
			return e.Callers()
		case erisStackTracer:
			return e.StackFrames()
		}
		c, ok := err.(causer) //nolint:errorlint
		if ok && c.Cause() != nil {
			return nil
		}
		e, ok := err.(unwrapperJoined) //nolint:errorlint
		if ok && len(e.Unwrap()) > 0 {
			return nil
		}
		err = Unwrap(err)
	}
	return nil
}

var marshalableErrorPool = sync.Pool{
	New: func() any {
		return new(marshalableError)
	},
}

func getMarshalbleError() *marshalableError {
	return marshalableErrorPool.Get().(*marshalableError)
}

func recycleMarshalbleError(e *marshalableError) {
	e.Code = 0
	e.Msg = ""
	e.Details = ""
	marshalableErrorPool.Put(e)
}

type marshalableError struct {
	Code    int    `json:"code,omitempty"`
	Msg     string `json:"message,omitempty"`
	Details string `json:"details,omitempty"`
}

// WithStack annotates err with a stack trace at the point WithStack was called,
// if err does not already have a stack trace.
// If err is nil, WithStack returns nil.
//
// Use WithStack instead of Wrap when you just want to convert an existing error
// into one with a stack trace. Use it as close to where the error originated
// as you can get.
//
// You can also use WithStack when you have an err which implements stackTracer
// interface but does not implement detailer interface as well, but you cannot
// provide initial details like you can with WithDetails.
//
// WithStack is similar to Errorf("%w", err), but returns err as-is if err
// already satisfies interface E and has a stack trace,
// and it returns nil if err is nil.
func WithStack(err error) E {
	if err == nil {
		return nil
	}

	return withStack(err)
}

type E interface {
	error
	stackTracer
}

func withStack(err error) E {
	e, ok := err.(E) //nolint:errorlint
	if ok {
		if len(e.StackTrace()) == 0 {
			return &Error{
				cause: err,
				stack: callers(1),
			}
		}
		return e
	}

	st := getExistingStackTrace(err)
	if len(st) == 0 {
		st = callers(1)
	}

	return &Error{
		cause: err,
		stack: st,
	}
}

type Error struct {
	code  ErrorCode
	msg   string
	cause error
	stack []uintptr
}

func (e Error) Code() ErrorCode {
	return e.code
}

func (e Error) CodeString() string {
	return strconv.Itoa(int(e.code))
}

func (e Error) Message() string {
	if e.msg == "" {
		return ErrorMessage(e.code)
	}
	return e.msg
}

func (e Error) MessageCtx(ctx context.Context) string {
	if e.msg == "" {
		return ErrorMessageCtx(ctx, e.code)
	}
	return i18n.MsgFromContext(ctx, e.msg)
}

func (e Error) Details() string {
	if e.cause != nil {
		return e.cause.Error()
	}
	return ""
}

func (e Error) DetailsCtx(ctx context.Context) string {
	if cause := e.cause; cause != nil {
		if err, ok := cause.(*Error); ok {
			return err.ErrorCtx(ctx)
		} else {
			return cause.Error()
		}
	}
	return ""
}

func (e Error) MarshalJSON() ([]byte, error) {
	tmp := getMarshalbleError()
	defer recycleMarshalbleError(tmp)
	tmp.Code = int(e.code)
	tmp.Msg = e.Message()
	if e.cause != nil {
		if tmp.Msg == "" {
			tmp.Msg = e.cause.Error()
		} else {
			tmp.Details = e.cause.Error()
		}
	}
	return json.Marshal(tmp)
}

func (e Error) MarshalJSONCtx(ctx context.Context) ([]byte, error) {
	tmp := getMarshalbleError()
	defer recycleMarshalbleError(tmp)
	tmp.Code = int(e.code)
	tmp.Msg = e.MessageCtx(ctx)
	if e.cause != nil {
		if er, ok := e.cause.(*Error); ok {
			if tmp.Msg == "" {
				tmp.Msg = er.ErrorCtx(ctx)
			} else {
				tmp.Details = er.ErrorCtx(ctx)
			}
		} else {
			if tmp.Msg == "" {
				tmp.Msg = e.cause.Error()
			} else {
				tmp.Details = e.cause.Error()
			}
		}
	}
	return json.Marshal(tmp)
}

func (e *Error) Error() string {
	if e.cause != nil {
		return strutil.StringsJoin("code:", e.CodeString(), ", msg:", e.Message(), ", details:", e.cause.Error())
	}
	return strutil.StringsJoin("code:", e.CodeString(), ", msg:", e.Message())
}

func (e *Error) ErrorCtx(ctx context.Context) string {
	if e.cause != nil {
		return strutil.StringsJoin("code:", e.CodeString(), ", msg:", e.MessageCtx(ctx), ", details:", e.DetailsCtx(ctx))
	}
	return strutil.StringsJoin("code:", e.CodeString(), ", msg:", e.MessageCtx(ctx))
}

func (e *Error) WithMessage(msg string) *Error {
	e.msg = msg
	return e
}

func (e *Error) Cause() error {
	return e.cause
}

func (e *Error) StackTrace() []uintptr {
	return e.stack
}

func (e *Error) Unwrap() error {
	return e.cause
}

func (e *Error) WithError(err error) *Error {
	if err == nil {
		return e
	}
	e.cause = err
	st := getExistingStackTrace(err)
	if len(st) == 0 {
		st = callers(0)
	}
	e.stack = st
	return e
}

// ErrorWithCode returns a new Error with code and default message
func ErrorWithCode(code ErrorCode) *Error {
	return &Error{code: code, stack: callers(0)}
}

// ErrorWithErr returns a new Error with code and default message
func ErrorWithErr(code ErrorCode, e error) *Error {
	return ErrorWithCode(code).WithError(e)
}

// ErrorWithMessage returns a new Error with code and default message
func ErrorWithMessage(code ErrorCode, msg string) *Error {
	return ErrorWithCode(code).WithMessage(msg)
}
