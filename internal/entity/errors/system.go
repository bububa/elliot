package errors

import (
	"context"

	"github.com/bububa/elliot/pkg/i18n"
)

type ErrorCode int

func (e ErrorCode) String() string {
	switch e {
	case DBErrorCode:
		return "ErrDB"
	case MissingParametersErrorCode:
		return "ErrMissingParameters"
	case NotFoundErrorCode:
		return "ErrNotFound"
	case ExternalAPIErrorCode:
		return "ErrExternalAPI"
	case AuthErrorCode:
		return "ErrAuth"
	case InvalidSignatureErrorCode:
		return "ErrInvalidSignature"
	case UnauthorizedErrorCode:
		return "ErrUnauthorized"
	case BadRequestErrorCode:
		return "ErrBadRequest"
	case NotImplementedErrorCode:
		return "ErrNotImplemented"
	case InvalidPermissionErrorCode:
		return "ErrInvalidPermission"
	case ConstraintErrorCode:
		return "ErrConstraint"
	case AIAgentErrorCode:
		return "ErrAIAgent"
	case SLSErrorCode:
		return "ErrSLS"
	case OSSErrorCode:
		return "ErrOSS"
	case OTSErrorCode:
		return "ErrOTS"
	}
	return "ErrUnknown"
}

const (
	// UnexpectedErrorCode
	UnexpectedErrorCode ErrorCode = 10000
	// DBErrorCode 数据库错误
	DBErrorCode ErrorCode = 10001
	// MissingParametersErrorCode 缺少参数错误
	MissingParametersErrorCode ErrorCode = 10002
	// NotFoundErrorCode 数据不存在错误
	NotFoundErrorCode ErrorCode = 10003
	// ExternalAPIErrorCode 外部API错误
	ExternalAPIErrorCode ErrorCode = 10004
	// AuthErrorCode 授权错误
	AuthErrorCode ErrorCode = 10005
	// InvalidSignatureErrorCode 签名错误
	InvalidSignatureErrorCode ErrorCode = 10006
	// UnauthorizedErrorCode 未登录错误
	UnauthorizedErrorCode ErrorCode = 10007
	// BadRequestErrorCode 请求错误
	BadRequestErrorCode ErrorCode = 10010
	// ConstraintErrorCode 约束错误
	ConstraintErrorCode ErrorCode = 10100
	// AIAgentErrorCode OpenAI API错误
	AIAgentErrorCode ErrorCode = 10110
	// NotImplementedErrorCode
	NotImplementedErrorCode ErrorCode = 10012
	// InvalidPermissionErrorCode 权限错误
	InvalidPermissionErrorCode ErrorCode = 10013
	// OSSError OSS错误
	OSSErrorCode ErrorCode = 10016
	// SLSError SLS错误
	SLSErrorCode ErrorCode = 10017
	// OTSError OTS错误
	OTSErrorCode ErrorCode = 10018
)

var (
	// ErrUnauthorized 未登录错误
	ErrUnauthorized = ErrorWithCode(UnauthorizedErrorCode)
	// ErrNotImplemented 未实现功能
	ErrNotImplemented = ErrorWithCode(NotImplementedErrorCode)
)

// ErrUnexpected 其他错误
func ErrUnexpected(msg string, e error) error {
	err := ErrorWithMessage(UnexpectedErrorCode, msg)
	if e != nil {
		return err.WithError(e)
	}
	return err
}

// ErrDB 数据库错误
func ErrDB(e error) error {
	if e == nil {
		return ErrorWithCode(DBErrorCode)
	}
	return ErrorWithErr(DBErrorCode, e)
}

// ErrInvalidPermission 权限错误
func ErrInvalidPermission(msg string) *Error {
	return ErrorWithMessage(InvalidPermissionErrorCode, msg)
}

// ErrMissingParameters 缺少参数错误
func ErrMissingParameters(msg string) *Error {
	return ErrorWithMessage(MissingParametersErrorCode, msg)
}

// ErrBadRequest 请求错误
func ErrBadRequest(msg string, e error) error {
	err := ErrorWithMessage(BadRequestErrorCode, msg)
	if e != nil {
		return err.WithError(e)
	}
	return err
}

// ErrNotFound 缺少参数错误
func ErrNotFound(msg string) *Error {
	return ErrorWithMessage(NotFoundErrorCode, msg)
}

// ErrExternalAPI 外部API错误
func ErrExternalAPI(e error) *Error {
	if e == nil {
		return ErrorWithCode(ExternalAPIErrorCode)
	}
	return ErrorWithErr(ExternalAPIErrorCode, e)
}

// ErrAIAgent AIAgent错误
func ErrAIAgent(e error) *Error {
	if e == nil {
		return ErrorWithCode(AIAgentErrorCode)
	}
	return ErrorWithErr(AIAgentErrorCode, e)
}

// ErrOSS OSS错误
func ErrOSS(e error) *Error {
	if e == nil {
		return ErrorWithCode(OSSErrorCode)
	}
	return ErrorWithErr(OSSErrorCode, e)
}

// ErrSLS SLS错误
func ErrSLS(e error) *Error {
	if e == nil {
		return ErrorWithCode(SLSErrorCode)
	}
	return ErrorWithErr(SLSErrorCode, e)
}

// ErrOTS OTS错误
func ErrOTS(e error) *Error {
	if e == nil {
		return ErrorWithCode(OTSErrorCode)
	}
	return ErrorWithErr(OTSErrorCode, e)
}

// ErrAuth 授权错误
func ErrAuth(msg string, e error) *Error {
	err := ErrorWithMessage(AuthErrorCode, msg)
	if e != nil {
		return err.WithError(e)
	}
	return err
}

// ErrInvalidSignature 授权错误
func ErrInvalidSignature(msg string, e error) *Error {
	err := ErrorWithMessage(InvalidSignatureErrorCode, msg)
	if e != nil {
		return err.WithError(e)
	}
	return err
}

// ErrConstraint 约束错误
func ErrConstraint(msg string) *Error {
	return ErrorWithMessage(ConstraintErrorCode, msg)
}

// ErrorMessage 默认错误信息
func ErrorMessage(code ErrorCode) string {
	switch code {
	case DBErrorCode:
		return "database error"
	case MissingParametersErrorCode:
		return "missing required parameters"
	case NotFoundErrorCode:
		return "data not exists"
	case ExternalAPIErrorCode:
		return "external api error"
	case AuthErrorCode:
		return "auth failed"
	case InvalidSignatureErrorCode:
		return "invalid token"
	case UnauthorizedErrorCode:
		return "unauthorized"
	case BadRequestErrorCode:
		return "bad request"
	case NotImplementedErrorCode:
		return "not implement"
	case InvalidPermissionErrorCode:
		return "invalid permission"
	case ConstraintErrorCode:
		return "invaid constraint"
	case AIAgentErrorCode:
		return "AI Agent error"
	case SLSErrorCode:
		return "SLS error"
	case OSSErrorCode:
		return "OSS error"
	case OTSErrorCode:
		return "OTS error"
	}
	return "unknown error"
}

func ErrorMessageCtx(ctx context.Context, code ErrorCode) string {
	return i18n.MsgFromContext(ctx, code.String())
}
