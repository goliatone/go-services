package core

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"strings"
	"testing"

	goerrors "github.com/goliatone/go-errors"
)

type testConvertibleError struct {
	message string
}

var _ serviceErrorConvertible = testConvertibleError{}

func (e testConvertibleError) Error() string {
	if strings.TrimSpace(e.message) == "" {
		return "convertible error"
	}
	return e.message
}

func (e testConvertibleError) ToServiceError() *goerrors.Error {
	return goerrors.New(e.Error(), goerrors.CategoryRateLimit).
		WithCode(429).
		WithTextCode(ServiceErrorRateLimited)
}

func errorChainContainsMessage(err error, expected string) bool {
	if err == nil {
		return false
	}

	expected = strings.ToLower(expected)
	if rich, ok := err.(*goerrors.Error); ok && strings.Contains(strings.ToLower(rich.Message), expected) {
		return true
	}

	switch wrapped := err.(type) {
	case interface{ Unwrap() []error }:
		for _, source := range wrapped.Unwrap() {
			if errorChainContainsMessage(source, expected) {
				return true
			}
		}
		return false
	case interface{ Unwrap() error }:
		return errorChainContainsMessage(wrapped.Unwrap(), expected)
	default:
		return strings.Contains(strings.ToLower(err.Error()), expected)
	}
}

func requireServiceError(t *testing.T, err error, textCode, diagnostic string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected service error %q", textCode)
	}
	var richErr *goerrors.Error
	if !goerrors.As(err, &richErr) {
		t.Fatalf("expected structured service error, got %T: %v", err, err)
	}
	if richErr.TextCode != textCode {
		t.Fatalf("expected service error text code %q, got %q", textCode, richErr.TextCode)
	}
	if !errorChainContainsMessage(err, diagnostic) {
		t.Fatalf("expected diagnostic %q in error chain, got %v", diagnostic, err)
	}
}

func TestServiceErrorMapper_AssignsStableCodes(t *testing.T) {
	mapped := serviceErrorMapper(stderrors.New("core: oauth callback state mismatch"))
	if mapped.TextCode != ServiceErrorOAuthStateInvalid {
		t.Fatalf("expected oauth state text code, got %q", mapped.TextCode)
	}
	if mapped.Code == 0 {
		t.Fatalf("expected http status code on mapped error")
	}

	mapped = serviceErrorMapper(stderrors.New("core: refresh lock already held for connection"))
	if mapped.TextCode != ServiceErrorRefreshLocked {
		t.Fatalf("expected refresh lock code, got %q", mapped.TextCode)
	}
	if mapped.Category != goerrors.CategoryConflict {
		t.Fatalf("expected conflict category, got %q", mapped.Category)
	}

	mapped = serviceErrorMapper(fmt.Errorf("%w: id %q", ErrSyncJobNotFound, "job_1"))
	if mapped.TextCode != ServiceErrorSyncJobNotFound {
		t.Fatalf("expected sync job not found code, got %q", mapped.TextCode)
	}
	if mapped.Category != goerrors.CategoryNotFound {
		t.Fatalf("expected not found category, got %q", mapped.Category)
	}

	mapped = serviceErrorMapper(fmt.Errorf("%w: %q", ErrInvalidSyncJobMode, "other"))
	if mapped.TextCode != ServiceErrorBadInput {
		t.Fatalf("expected bad input code for invalid sync job mode, got %q", mapped.TextCode)
	}

	mapped = serviceErrorMapper(ErrSyncCursorConflict)
	if mapped.TextCode != ServiceErrorSyncCursorConflict {
		t.Fatalf("expected sync cursor conflict code, got %q", mapped.TextCode)
	}
	if mapped.Category != goerrors.CategoryConflict {
		t.Fatalf("expected conflict category, got %q", mapped.Category)
	}
}

func TestServiceErrorMapper_PreservesCredentialCausesAndPublicOutput(t *testing.T) {
	for _, tc := range []struct {
		name     string
		cause    error
		sentinel error
	}{
		{"no credential", fmt.Errorf("sqlstore: %w for connection %q", ErrActiveCredentialNotFound, "test"), ErrActiveCredentialNotFound},
		{"bad input", &OAuthTokenError{Code: "invalid_grant", StatusCode: 400, Description: "refresh token is invalid"}, ErrOAuthInvalidGrant},
		{"auth mapper", &OAuthTokenError{Code: "invalid_grant", StatusCode: 400, Description: "token expired"}, ErrOAuthInvalidGrant},
		{"unknown description", &OAuthTokenError{Code: "invalid_grant", StatusCode: 400, Description: "private diagnostic"}, ErrOAuthInvalidGrant},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := fmt.Errorf("wrapped: %w", tc.cause)
			legacy := serviceErrorMapper(stderrors.New(err.Error()))
			mapped := serviceErrorMapper(err)
			if !stderrors.Is(mapped, tc.sentinel) || !stderrors.Is(mapped, tc.cause) {
				t.Fatal("lost original credential error")
			}
			if mapped.Category != legacy.Category || mapped.Code != legacy.Code || mapped.TextCode != legacy.TextCode ||
				mapped.Message != legacy.Message || mapped.Error() != legacy.Error() {
				t.Fatal("changed existing service error classification or message")
			}
			before, encodeErr := json.Marshal(legacy)
			if encodeErr != nil {
				t.Fatal(encodeErr)
			}
			after, encodeErr := json.Marshal(mapped)
			if encodeErr != nil {
				t.Fatal(encodeErr)
			}
			if string(before) != string(after) || strings.Contains(string(after), "private diagnostic") {
				t.Fatalf("unexpected public error: %s", after)
			}
		})
	}
}

func TestServiceErrorMapper_PreservesSentinelSources(t *testing.T) {
	mapped := serviceErrorMapper(fmt.Errorf("%w: %q", ErrSyncJobNotFound, "job_1"))
	if !stderrors.Is(mapped, ErrSyncJobNotFound) {
		t.Fatalf("expected mapped sync job error to preserve ErrSyncJobNotFound source")
	}

	mapped = serviceErrorMapper(fmt.Errorf("%w: %q", ErrInvalidSyncJobMode, "other"))
	if !stderrors.Is(mapped, ErrInvalidSyncJobMode) {
		t.Fatalf("expected mapped sync mode error to preserve ErrInvalidSyncJobMode source")
	}

	mapped = serviceErrorMapper(ErrEmbeddedAuthUnsupported)
	if !stderrors.Is(mapped, ErrEmbeddedAuthUnsupported) {
		t.Fatalf("expected mapped embedded auth error to preserve ErrEmbeddedAuthUnsupported source")
	}
}

func TestServiceMethods_MapErrorsToStableServiceCodes(t *testing.T) {
	ctx := context.Background()
	svc, err := NewService(Config{})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	_, err = svc.Refresh(ctx, RefreshRequest{
		ProviderID:   "github",
		ConnectionID: "",
	})
	if err == nil {
		t.Fatalf("expected refresh validation error")
	}
	var richErr *goerrors.Error
	if !goerrors.As(err, &richErr) {
		t.Fatalf("expected go-errors type, got %T", err)
	}
	if richErr.TextCode != ServiceErrorBadInput {
		t.Fatalf("expected bad input text code, got %q", richErr.TextCode)
	}

	_, err = svc.Connect(ctx, ConnectRequest{
		ProviderID: "github",
		Scope:      ScopeRef{Type: "user", ID: "u1"},
	})
	if err == nil {
		t.Fatalf("expected provider not found")
	}
	if !goerrors.As(err, &richErr) {
		t.Fatalf("expected go-errors type, got %T", err)
	}
	if richErr.TextCode != ServiceErrorProviderNotFound {
		t.Fatalf("expected provider not found code, got %q", richErr.TextCode)
	}
}

func TestRefresh_RejectsProviderConnectionMismatch(t *testing.T) {
	ctx := context.Background()
	registry := NewProviderRegistry()
	if err := registry.Register(testProvider{id: "github"}); err != nil {
		t.Fatalf("register github provider: %v", err)
	}
	if err := registry.Register(testProvider{id: "slack"}); err != nil {
		t.Fatalf("register slack provider: %v", err)
	}

	connectionStore := newMemoryConnectionStore()
	connection, err := connectionStore.Create(ctx, CreateConnectionInput{
		ProviderID:        "github",
		Scope:             ScopeRef{Type: "user", ID: "u_mismatch"},
		ExternalAccountID: "acct",
		Status:            ConnectionStatusActive,
	})
	if err != nil {
		t.Fatalf("create connection: %v", err)
	}

	svc, err := NewService(
		Config{},
		WithRegistry(registry),
		WithConnectionStore(connectionStore),
	)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	_, err = svc.Refresh(ctx, RefreshRequest{
		ProviderID:   "slack",
		ConnectionID: connection.ID,
		Credential: &ActiveCredential{
			TokenType:   "bearer",
			AccessToken: "token",
			Refreshable: true,
		},
	})
	requireServiceError(t, err, ServiceErrorBadInput, "provider mismatch")
}

func TestServiceErrorMapper_UsesTypedServiceConversion(t *testing.T) {
	mapped := serviceErrorMapper(fmt.Errorf("wrap: %w", testConvertibleError{message: "rate limited"}))
	if mapped == nil {
		t.Fatalf("expected mapped error")
	}
	if mapped.TextCode != ServiceErrorRateLimited {
		t.Fatalf("expected %q text code, got %q", ServiceErrorRateLimited, mapped.TextCode)
	}
	if mapped.Category != goerrors.CategoryRateLimit {
		t.Fatalf("expected rate_limit category, got %q", mapped.Category)
	}
}

func TestDefaultServiceTextCode_UsesCatalogDefaults(t *testing.T) {
	cases := []struct {
		category goerrors.Category
		want     string
	}{
		{category: goerrors.CategoryBadInput, want: ServiceErrorBadInput},
		{category: goerrors.CategoryValidation, want: ServiceErrorBadInput},
		{category: goerrors.CategoryNotFound, want: ServiceErrorNotFound},
		{category: goerrors.CategoryAuth, want: ServiceErrorUnauthorized},
		{category: goerrors.CategoryAuthz, want: ServiceErrorForbidden},
		{category: goerrors.CategoryConflict, want: ServiceErrorConflict},
		{category: goerrors.CategoryRateLimit, want: ServiceErrorRateLimited},
		{category: goerrors.CategoryOperation, want: ServiceErrorOperationFailed},
		{category: goerrors.CategoryExternal, want: ServiceErrorExternalFailure},
		{category: goerrors.CategoryInternal, want: ServiceErrorInternal},
	}

	for _, tc := range cases {
		mapped := ensureServiceErrorEnvelope(goerrors.New("test", tc.category))
		if mapped.TextCode != tc.want {
			t.Fatalf("category %q: expected text code %q, got %q", tc.category, tc.want, mapped.TextCode)
		}
	}
}
