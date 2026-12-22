package core

import (
	"errors"
	"net/http"
	"strings"

	goerrors "github.com/goliatone/go-errors"
)

const (
	// Generic service text codes.
	ServiceErrorBadInput        = "SERVICE_BAD_INPUT"
	ServiceErrorNotFound        = "SERVICE_NOT_FOUND"
	ServiceErrorUnauthorized    = "SERVICE_UNAUTHORIZED"
	ServiceErrorForbidden       = "SERVICE_FORBIDDEN"
	ServiceErrorConflict        = "SERVICE_CONFLICT"
	ServiceErrorOperationFailed = "SERVICE_OPERATION_FAILED"
	ServiceErrorExternalFailure = "SERVICE_EXTERNAL_FAILURE"
	// Service/domain specific text codes.
	ServiceErrorProviderNotFound        = "SERVICE_PROVIDER_NOT_FOUND"
	ServiceErrorCapabilityUnsupported   = "SERVICE_CAPABILITY_UNSUPPORTED"
	ServiceErrorOAuthStateInvalid       = "SERVICE_OAUTH_STATE_INVALID"
	ServiceErrorEmbeddedAuthUnsupported = "SERVICE_EMBEDDED_AUTH_UNSUPPORTED"
	ServiceErrorEmbeddedSessionInvalid  = "SERVICE_EMBEDDED_SESSION_INVALID"
	ServiceErrorEmbeddedExchangeFailed  = "SERVICE_EMBEDDED_EXCHANGE_FAILED"
	ServiceErrorReplayDetected          = "SERVICE_REPLAY_DETECTED"
	ServiceErrorRefreshLocked           = "SERVICE_REFRESH_LOCKED"
	ServiceErrorPermissionDenied        = "SERVICE_PERMISSION_DENIED"
	ServiceErrorRateLimited             = "SERVICE_RATE_LIMITED"
	ServiceErrorProviderOperationFailed = "SERVICE_PROVIDER_OPERATION_FAILED"
	ServiceErrorSyncJobNotFound         = "SERVICE_SYNC_JOB_NOT_FOUND"
	ServiceErrorSyncCursorConflict      = "SERVICE_SYNC_CURSOR_CONFLICT"
	ServiceErrorProfileNotFound         = "SERVICE_PROFILE_NOT_FOUND"
	ServiceErrorInternal                = "SERVICE_INTERNAL_ERROR"
)

var (
	// ErrActiveCredentialNotFound indicates a successful lookup with no active credential.
	ErrActiveCredentialNotFound = errors.New("active credential not found")
	// ErrOAuthInvalidGrant identifies an explicit invalid_grant token response.
	ErrOAuthInvalidGrant = errors.New("invalid_grant")
)

// OAuthTokenError preserves the token endpoint's machine-readable error independently
// of its diagnostic description. The fields are internal to the error chain.
type OAuthTokenError struct {
	Code        string `json:"-"`
	StatusCode  int    `json:"-"`
	Description string `json:"-"`
}

func (e *OAuthTokenError) Error() string {
	if e == nil {
		return "unknown error"
	}
	if description := strings.TrimSpace(e.Description); description != "" {
		return description
	}
	if code := strings.TrimSpace(e.Code); code != "" {
		return code
	}
	return "unknown error"
}

func (e *OAuthTokenError) Is(target error) bool {
	return e != nil && target == ErrOAuthInvalidGrant && e.Code == "invalid_grant"
}

func (e *OAuthTokenError) isTransient() bool {
	return e.StatusCode == http.StatusRequestTimeout || e.StatusCode == http.StatusTooManyRequests ||
		e.StatusCode >= http.StatusInternalServerError ||
		e.Code == "temporarily_unavailable" || e.Code == "server_error"
}

type serviceErrorConvertible interface {
	error
	ToServiceError() *goerrors.Error
}

func serviceErrorMapper(err error) *goerrors.Error {
	if err == nil {
		return nil
	}
	if mapped, ok := mapStructuredServiceError(err); ok {
		return mapped
	}
	mapped := mapServiceErrorMessage(err)
	if mapped == nil {
		mapped = ensureServiceErrorEnvelope(goerrors.MapToError(err, goerrors.DefaultErrorMappers()))
	}
	// Keep existing public codes and messages. Some legacy mappers classify
	// by text and construct a new error without retaining its cause.
	if mapped.Source == nil && isCredentialError(err) {
		mapped.Source = err
	}
	return mapped
}

func isCredentialError(err error) bool {
	_, tokenError := errors.AsType[*OAuthTokenError](err)
	return tokenError || errors.Is(err, ErrActiveCredentialNotFound) || errors.Is(err, ErrOAuthInvalidGrant)
}

func mapStructuredServiceError(err error) (*goerrors.Error, bool) {
	var richErr *goerrors.Error
	if goerrors.As(err, &richErr) {
		return ensureServiceErrorEnvelope(richErr), true
	}
	if convertible, ok := errors.AsType[serviceErrorConvertible](err); ok {
		mapped := convertible.ToServiceError()
		if mapped != nil {
			return ensureServiceErrorEnvelope(mapped), true
		}
	}
	switch {
	case errors.Is(err, ErrSyncJobNotFound):
		return newServiceErrorFromSource(err, goerrors.CategoryNotFound, ServiceErrorSyncJobNotFound), true
	case errors.Is(err, ErrSyncCursorConflict):
		return newServiceErrorFromSource(err, goerrors.CategoryConflict, ServiceErrorSyncCursorConflict), true
	case errors.Is(err, ErrInvalidSyncJobMode), errors.Is(err, ErrInvalidSyncJobScope):
		return newServiceErrorFromSource(err, goerrors.CategoryBadInput, ServiceErrorBadInput), true
	case errors.Is(err, ErrEmbeddedAuthUnsupported):
		return newServiceErrorFromSource(err, goerrors.CategoryOperation, ServiceErrorEmbeddedAuthUnsupported), true
	}
	return nil, false
}

func mapServiceErrorMessage(err error) *goerrors.Error {
	msg := strings.ToLower(strings.TrimSpace(err.Error()))
	switch {
	case strings.Contains(msg, "provider") && strings.Contains(msg, "not registered"):
		return newServiceError(err.Error(), goerrors.CategoryNotFound, ServiceErrorProviderNotFound)
	case strings.Contains(msg, "capability") && strings.Contains(msg, "not supported"):
		return newServiceError(err.Error(), goerrors.CategoryOperation, ServiceErrorCapabilityUnsupported)
	case strings.Contains(msg, "oauth callback state"), strings.Contains(msg, "oauth state"):
		return newServiceError(err.Error(), goerrors.CategoryAuth, ServiceErrorOAuthStateInvalid)
	case strings.Contains(msg, "replay"):
		return newServiceError(err.Error(), goerrors.CategoryConflict, ServiceErrorReplayDetected)
	case strings.Contains(msg, "lock already held"), strings.Contains(msg, "refresh lock"):
		return newServiceError(err.Error(), goerrors.CategoryConflict, ServiceErrorRefreshLocked)
	case strings.Contains(msg, "throttl"), strings.Contains(msg, "rate limit"):
		return newServiceError(err.Error(), goerrors.CategoryRateLimit, ServiceErrorRateLimited)
	case strings.Contains(msg, "required"), strings.Contains(msg, "invalid"), strings.Contains(msg, "mismatch"), strings.Contains(msg, "must be"):
		return newServiceError(err.Error(), goerrors.CategoryBadInput, ServiceErrorBadInput)
	default:
		return nil
	}
}

func newServiceError(message string, category goerrors.Category, textCode string) *goerrors.Error {
	return ensureServiceErrorEnvelope(
		goerrors.New(message, category).
			WithTextCode(textCode),
	)
}

func newServiceErrorFromSource(source error, category goerrors.Category, textCode string) *goerrors.Error {
	if source == nil {
		return newServiceError("", category, textCode)
	}
	return ensureServiceErrorEnvelope(
		goerrors.Wrap(source, category, source.Error()).
			WithTextCode(textCode),
	)
}

func ensureServiceErrorEnvelope(err *goerrors.Error) *goerrors.Error {
	if err == nil {
		return nil
	}
	if err.Code == 0 {
		err.Code = serviceHTTPStatus(err.Category)
	}
	if strings.TrimSpace(err.TextCode) == "" ||
		(err.Category == goerrors.CategoryInternal && err.TextCode == "INTERNAL_ERROR") {
		err.TextCode = defaultServiceTextCode(err.Category)
	}
	if err.Category == goerrors.CategoryInternal && strings.TrimSpace(err.Message) == "" {
		err.Message = "An unexpected error occurred"
	}
	return err
}

func defaultServiceTextCode(category goerrors.Category) string {
	switch category {
	case goerrors.CategoryBadInput, goerrors.CategoryValidation:
		return ServiceErrorBadInput
	case goerrors.CategoryNotFound:
		return ServiceErrorNotFound
	case goerrors.CategoryAuth:
		return ServiceErrorUnauthorized
	case goerrors.CategoryAuthz:
		return ServiceErrorForbidden
	case goerrors.CategoryConflict:
		return ServiceErrorConflict
	case goerrors.CategoryRateLimit:
		return ServiceErrorRateLimited
	case goerrors.CategoryOperation:
		return ServiceErrorOperationFailed
	case goerrors.CategoryExternal:
		return ServiceErrorExternalFailure
	default:
		return ServiceErrorInternal
	}
}

func serviceHTTPStatus(category goerrors.Category) int {
	switch category {
	case goerrors.CategoryBadInput, goerrors.CategoryValidation:
		return http.StatusBadRequest
	case goerrors.CategoryNotFound:
		return http.StatusNotFound
	case goerrors.CategoryAuth:
		return http.StatusUnauthorized
	case goerrors.CategoryAuthz:
		return http.StatusForbidden
	case goerrors.CategoryConflict:
		return http.StatusConflict
	case goerrors.CategoryRateLimit:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}
