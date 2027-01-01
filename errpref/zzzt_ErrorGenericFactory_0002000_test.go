package errpref

import (
	"errors"
	"fmt"
	"testing"
)

// TestErrorGenericFactory_GetInnerMostError_00010 exercises the
// GetInnerMostError() method across five scenarios:
//
//  1. nil_input                    - a nil error input produces a plain
//     descriptive error.
//
//  2. single_error_no_wrap         - an unwrapped error is returned
//     as-is (it is its own innermost error).
//
//  3. factory_wrapped_native_chain - a chain built by the factory
//     (ErrorFromFunctionCall wrappers over an ErrorNativeToFunction
//     root) unwinds to the ErrorNativeToFunction root cause.
//
//  4. deep_fmt_wrap_chain          - a chain built with
//     fmt.Errorf("%w") wrappers unwinds to the original error.
//
//  5. stdlib_join_chain            - an errors.Join chain unwinds to
//     the first wrapped error, since Join has no single Unwrap target.
func TestErrorGenericFactory_GetInnerMostError_00010(t *testing.T) {

	// sentinelErr is a plain error used as the root cause in the
	// fmt.Errorf and errors.Join scenarios.
	sentinelErr := errors.New("sentinel root cause error")

	// Build a factory-generated wrapped chain for the factory scenario.
	factory := new(ErrorGenericFactory).NewErrorGenericConfig(
		"zzzt_ErrorGenericFactory_0002000_test.go",
		"ErrorGenericFactory",
		"TestErrorGenericFactory_GetInnerMostError_00010")

	nativeRootErr := factory.GetErrorNativeToFunction(
		"userID",
		"/var/log/app",
		"data.bin",
		"https://example.com",
		"internal buffer alignment",
		"native calculation error: value out of bounds")

	factoryWrappedChainErr := factory.GetErrorFromFunctionCall(
		"",
		"GetErrorNativeToFunction",
		"orchestrating downstream sequence",
		"top-level operation failed",
		nativeRootErr)

	tests := []struct {
		name             string
		inputErr         error
		expectErr        bool
		expectedErrIdent error
	}{
		{
			name:             "nil_input",
			inputErr:         nil,
			expectErr:        true,
			expectedErrIdent: nil,
		},
		{
			name:             "single_error_no_wrap",
			inputErr:         errors.New("plain error"),
			expectErr:        false,
			expectedErrIdent: nil,
		},
		{
			name:             "factory_wrapped_native_chain",
			inputErr:         factoryWrappedChainErr,
			expectErr:        false,
			expectedErrIdent: nativeRootErr,
		},
		{
			name: "deep_fmt_wrap_chain",
			inputErr: fmt.Errorf("outer wrap: %w",
				fmt.Errorf("inner wrap: %w", sentinelErr)),
			expectErr:        false,
			expectedErrIdent: sentinelErr,
		},
		{
			name:             "stdlib_join_chain",
			inputErr:         errors.Join(sentinelErr, errors.New("second joined error")),
			expectErr:        false,
			expectedErrIdent: nil,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			actualInnerMostErr :=
				factory.GetInnerMostError(tt.inputErr)

			if tt.expectErr && actualInnerMostErr == nil {
				t.Errorf("%s: expected error, got nil", tt.name)
				return
			}

			if !tt.expectErr && actualInnerMostErr == nil {
				t.Errorf("%s: unexpected nil result", tt.name)
				return
			}

			if tt.expectedErrIdent != nil &&
				!errors.Is(actualInnerMostErr, tt.expectedErrIdent) {

				t.Errorf("%s: expected innermost error %v, got %v",
					tt.name, tt.expectedErrIdent, actualInnerMostErr)
				return
			}
		})
	}
}
