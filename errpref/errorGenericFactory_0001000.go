package errpref

import (
	"errors"
	"fmt"
)

// ============================================================================
// 1. Core Configuration Types
// ============================================================================

// ErrorGenericFactory captures base identification elements describing
// the method or function currently processing an error, then generates
// specialized error types carrying that context.
//
// Create an instance via NewErrorGenericConfig at the start of each
// method or function that produces errors, then call the factory's
// Get* methods to build the specific error type for each failure
// condition.
type ErrorGenericFactory struct {
	sourceFile             string // Source file containing 'thisFunction'.
	thisFunctionType       string // Type in which 'thisFunction' resides.
	thisFunction           string // Function currently processing this error.
	standardLibraryPackage string // Package for Standard Library calls.
	calledFunctionType     string // Type of the called function or method.
	calledFunction         string // Function called by 'thisFunction'.
	parameter              string // Parameter associated with this error.
	path                   string // File path associated with this error.
	fileName               string // File name associated with this error.
	url                    string // URL associated with this error.
	okReturnValue          string // 'ok' return value
	errorContext           string // Error context associated with this error.
	errorMessage           string // Error message associated with this error.
}

// ============================================================================
// 2. Specialized Struct-Based Error Types
// ============================================================================

// ErrorPointerReceiverNilPointer identifies a nil pointer receiver
// error on a method configured with a pointer receiver.
type ErrorPointerReceiverNilPointer struct {
	ErrorGenericFactory // Value embedding ensures an isolated, safe snapshot.
}

// Error implements the error interface, returning a formatted
// multi-line string describing the nil pointer receiver error.
func (e *ErrorPointerReceiverNilPointer) Error() string {
	return e.buildErrorStr()
}

// ErrorInputParameterOutOfRange represents an input parameter whose
// value falls outside the acceptable bounds.
type ErrorInputParameterOutOfRange struct {
	ErrorGenericFactory // Value embedding ensures an isolated, safe snapshot.
}

// Error implements the error interface, returning a formatted
// multi-line string describing the out-of-range parameter error.
func (e *ErrorInputParameterOutOfRange) Error() string {
	return e.buildErrorStr()
}

// ErrorInputParameterNilPointer represents a required pointer
// argument that was passed with a nil value.
type ErrorInputParameterNilPointer struct {
	ErrorGenericFactory // Value embedding ensures an isolated, safe snapshot.
}

// Error implements the error interface, returning a formatted
// multi-line string describing the nil pointer argument error.
func (e *ErrorInputParameterNilPointer) Error() string {
	return e.buildErrorStr()
}

// ErrorNativeToFunction represents an internal operational failure
// originating within a function's own logic.
type ErrorNativeToFunction struct {
	ErrorGenericFactory // Value embedding ensures an isolated, safe snapshot.
}

// Error implements the error interface, returning a formatted
// multi-line string describing the native function error.
func (e *ErrorNativeToFunction) Error() string {
	return e.buildErrorStr()
}

// ErrorFromFunctionCall wraps a subordinate function's error with
// additional identification context, preserving the original error
// for inspection via errors.Is, errors.As, and errors.Unwrap.
type ErrorFromFunctionCall struct {
	ErrorGenericFactory       // Value embedding ensures an isolated, safe snapshot.
	unwrapped           error // Keeps track of the original wrapped error.
}

// Error implements the error interface, returning a formatted string
// combining this error's context with the wrapped subordinate error.
func (e *ErrorFromFunctionCall) Error() string {
	errorStr := e.buildErrorStr()
	if e.unwrapped == nil {
		return fmt.Sprintf("%s\nReturned error from called Function is nil!", errorStr)
	}
	return fmt.Sprintf("%s: %v", errorStr, e.unwrapped)
}

// Unwrap returns the wrapped subordinate error, enabling standard
// library error traversal via errors.Is and errors.As.
func (e *ErrorFromFunctionCall) Unwrap() error {
	return e.unwrapped
}

// ErrorFromStandardLibraryCall identifies an error as originating
// from a call to a Standard Library function residing in a Standard
// Library Package. Any errors resulting directly from the Standard
// Library function call may be wrapped with additional
// identification context, preserving the original error for
// inspection via errors.Is, errors.As, and errors.Unwrap.
type ErrorFromStandardLibraryCall struct {
	ErrorGenericFactory
	unwrapped error
}

// Error implements the error interface, returning a formatted string
// combining this error's context with the wrapped subordinate error.
func (e *ErrorFromStandardLibraryCall) Error() string {
	errorStr := e.buildErrorStr()
	if e.unwrapped == nil {
		return fmt.Sprintf("%s\nReturned error from called Function is nil!", errorStr)
	}
	return fmt.Sprintf("%s: %v", errorStr, e.unwrapped)
}

// Unwrap returns the wrapped subordinate error, enabling standard
// library error traversal via errors.Is and errors.As.
func (e *ErrorFromStandardLibraryCall) Unwrap() error {
	return e.unwrapped
}

// ============================================================================
// 3. Factory Constructors and Builders
// ============================================================================

// NewErrorGenericConfig constructs a new ErrorGenericFactory instance
// configured with base identification elements for the calling
// method or function. Call at the start of each method or function
// that produces errors. Subsequent Get* calls on the returned
// factory add specific error information.
//
// # Input Parameters
//
// sourceFile string
// Name of the source file in which the calling method or function
// is located.
//
// parentType string
// Name of the parent type on which the calling method resides.
// Use an empty string for global functions.
//
// thisFunction string
// Name of the current or calling function or method. This parameter
// is key to identifying the source of any errors that occur.
//
// # Return Parameters
//
// *ErrorGenericFactory
// Pointer to a new ErrorGenericFactory instance configured with the
// provided identification elements.
func (egc *ErrorGenericFactory) NewErrorGenericConfig(
	sourceFile string,
	parentType string,
	thisFunction string) *ErrorGenericFactory {

	return &ErrorGenericFactory{
		sourceFile:       sourceFile,
		thisFunctionType: parentType,
		thisFunction:     thisFunction,
	}
}

// GetErrorInputParameterOutOfRange constructs an
// [ErrorInputParameterOutOfRange] error carrying the provided
// identification and context parameters.
//
// # Input Parameters
//
// parameter string
// Name or description of the out-of-range parameter.
//
// path string
// File path associated with the error. Use an empty string if not
// applicable.
//
// fileName string
// File name associated with the error. Use an empty string if not
// applicable.
//
// url string
// URL associated with the error. Use an empty string if not
// applicable.
//
// errorContext string
// Description of the context in which the error occurred.
//
// errorMessage string
// The error message describing the out-of-range condition.
//
// # Return Parameters
//
// error
// An [ErrorInputParameterOutOfRange] error instance.
func (egc *ErrorGenericFactory) GetErrorInputParameterOutOfRange(
	parameter string,
	path string,
	fileName string,
	url string,
	errorContext string,
	errorMessage string) error {

	egc.parameter = parameter
	egc.path = path
	egc.fileName = fileName
	egc.url = url
	egc.errorContext = errorContext
	egc.errorMessage = errorMessage

	// Dereferencing (*egc) makes a clean, isolated value copy for this
	//instance
	return &ErrorInputParameterOutOfRange{ErrorGenericFactory: *egc}
}

// GetPointerReceiverNilError constructs an
// [ErrorPointerReceiverNilPointer] error for methods configured
// with pointer receivers where the receiver is nil.
//
// # Input Parameters
//
// parameter string
// Name of the nil pointer parameter or receiver. For a method
// signature like:
//
//	func (copyStrUtil *CopyMyString)
//
// the parameter in this example is 'copyStrUtil'.
//
// errorContext string
// Description of the context in which the nil pointer was detected.
//
// errorMessage string
// The error message describing the nil pointer condition.
//
// # Return Parameters
//
// error
// An [ErrorPointerReceiverNilPointer] error instance.
func (egc *ErrorGenericFactory) GetPointerReceiverNilError(
	parameter string,
	errorContext string,
	errorMessage string) error {

	egc.parameter = parameter
	egc.errorContext = errorContext
	egc.errorMessage = errorMessage

	// Dereferencing (*egc) makes a clean, isolated value copy for this
	//instance
	return &ErrorPointerReceiverNilPointer{ErrorGenericFactory: *egc}
}

// GetErrorInputParameterNilPointer constructs an
// [ErrorInputParameterNilPointer] error carrying the provided
// identification and context parameters.
//
// # Input Parameters
//
// parameter string
// Name or description of the nil pointer input parameter.
//
// path string
// File path associated with the error. Use an empty string if not
// applicable.
//
// fileName string
// File name associated with the error. Use an empty string if not
// applicable.
//
// url string
// URL associated with the error. Use an empty string if not
// applicable.
//
// errorContext string
// Description of the context in which the nil pointer was detected.
//
// errorMessage string
// The error message describing the nil pointer condition.
//
// # Return Parameters
//
// error
// An [ErrorInputParameterNilPointer] error instance.
func (egc *ErrorGenericFactory) GetErrorInputParameterNilPointer(
	parameter string,
	path string,
	fileName string,
	url string,
	errorContext string,
	errorMessage string) error {

	egc.parameter = parameter
	egc.path = path
	egc.fileName = fileName
	egc.url = url
	egc.errorContext = errorContext
	egc.errorMessage = errorMessage

	return &ErrorInputParameterNilPointer{ErrorGenericFactory: *egc}
}

// GetErrorNativeToFunction constructs an [ErrorNativeToFunction]
// error carrying the provided identification and context parameters.
// This error type is intended to identify errors that occur in the
// currently executing function which are not the return result of
// calls to external custom functions or external standard library
// functions.
//
// For errors resulting from calls to other custom functions or
// standard library functions see [errpref.ErrorFromFunctionCall] or
// [errpref.ErrorFromStandardLibraryCall].
//
// # Input Parameters
//
// parameter string
// Name or description of the parameter associated with the error.
//
// path string
// File path associated with the error. Use an empty string if not
// applicable.
//
// fileName string
// File name associated with the error. Use an empty string if not
// applicable.
//
// url string
// URL associated with the error. Use an empty string if not
// applicable.
//
// errorContext string
// Description of the context in which the error occurred.
//
// errorMessage string
// The error message describing the native function error.
//
// # Return Parameters
//
// error
// An [ErrorNativeToFunction] error instance.
func (egc *ErrorGenericFactory) GetErrorNativeToFunction(
	parameter string,
	path string,
	fileName string,
	url string,
	errorContext string,
	errorMessage string) error {

	egc.parameter = parameter
	egc.path = path
	egc.fileName = fileName
	egc.url = url
	egc.errorContext = errorContext
	egc.errorMessage = errorMessage

	return &ErrorNativeToFunction{ErrorGenericFactory: *egc}
}

// GetErrorFromFunctionCall constructs an [ErrorFromFunctionCall]
// that wraps a subordinate function's error with additional
// identification context.
//
// # Input Parameters
//
// calledFunctionType string
// Name of the type on which the called function or method resides.
// Use an empty string for global functions.
//
// calledFunction string
// Name of the subordinate function or method that returned the error.
//
// errorContext string
// Description of the context in which the subordinate function was
// called.
//
// errorMessage string
// The error message describing the wrapping context.
//
// returnedCalledFunctionError error
// The error returned by the subordinate function call, wrapped for
// inspection via errors.Is, errors.As, and errors.Unwrap.
//
// # Return Parameters
//
// error
// An [ErrorFromFunctionCall] error instance.
func (egc *ErrorGenericFactory) GetErrorFromFunctionCall(
	calledFunctionType string,
	calledFunction string,
	errorContext string,
	errorMessage string,
	returnedCalledFunctionError error) error {

	egc.calledFunctionType = calledFunctionType
	egc.calledFunction = calledFunction
	egc.errorContext = errorContext
	egc.errorMessage = errorMessage

	return &ErrorFromFunctionCall{
		ErrorGenericFactory: *egc,
		unwrapped:           returnedCalledFunctionError,
	}
}

// GetErrorFromStandardLibraryCall constructs an [ErrorFromStandardLibraryCall].
// This error type is intended to identify errors resulting from calls
// to Standard Library Functions.
func (egc *ErrorGenericFactory) GetErrorFromStandardLibraryCall(
	standardLibraryPackage string,
	calledFunctionType string,
	calledFunction string,
	path string,
	fileName string,
	url string,
	parameter string,
	okReturnValue string,
	errorContext string,
	errorMessage string,
	returnedStdLibFunctionError error) error {

	egc.standardLibraryPackage = standardLibraryPackage
	egc.calledFunctionType = calledFunctionType
	egc.calledFunction = calledFunction
	egc.parameter = parameter
	egc.path = path
	egc.fileName = fileName
	egc.url = url
	egc.okReturnValue = okReturnValue
	egc.errorContext = errorContext
	egc.errorMessage = errorMessage

	return &ErrorFromStandardLibraryCall{
		ErrorGenericFactory: *egc,
		unwrapped:           returnedStdLibFunctionError,
	}
}

// GetInnerMostError traverses a chain of wrapped errors and returns
// the innermost (root cause) error.
//
// # Input Parameters
//
// wrappedErrors error
// The outermost error in a chain of wrapped errors. Must not be nil.
//
// # Return Parameters
//
// error
// The innermost error in the wrapped chain. If the input is nil, a
// plain error describing the nil input is returned instead.
func (egc *ErrorGenericFactory) GetInnerMostError(
	wrappedErrors error) error {

	if wrappedErrors == nil {
		return errors.New("ErrorGenericConfig.GetInnerMostError()\n" +
			"Input parameter 'wrappedErrors' is nil")
	}

	innerMostError := wrappedErrors

	for {

		unwrappedErr := errors.Unwrap(innerMostError)

		if unwrappedErr == nil {
			break
		}

		innerMostError = unwrappedErr
	}

	return innerMostError
}

// ============================================================================
// 4. Utility Context Setters
// ============================================================================

// SetDetailErrorContext updates the factory's detail fields only
// when the corresponding argument is non-empty. Empty arguments
// leave existing field values unchanged.
//
// # Input Parameters
//
// parameter string
// Parameter name to store. If non-empty, replaces the existing value.
//
// path string
// File path to store. If non-empty, replaces the existing value.
//
// fileName string
// File name to store. If non-empty, replaces the existing value.
//
// url string
// URL to store. If non-empty, replaces the existing value.
//
// # Return Parameters
//
// None.
func (egc *ErrorGenericFactory) SetDetailErrorContext(
	parameter string,
	path string,
	fileName string,
	url string) {

	if parameter != "" {
		egc.parameter = parameter
	}
	if path != "" {
		egc.path = path
	}
	if fileName != "" {
		egc.fileName = fileName
	}
	if url != "" {
		egc.url = url
	}
}

// SetErrorMessageElements updates the factory's error context and
// message fields only when the corresponding argument is non-empty.
// Empty arguments leave existing field values unchanged.
//
// # Input Parameters
//
// errorContext string
// Error context to store. If non-empty, replaces the existing value.
//
// errorMessage string
// Error message to store. If non-empty, replaces the existing value.
//
// # Return Parameters
//
// None.
func (egc *ErrorGenericFactory) SetErrorMessageElements(
	errorContext string,
	errorMessage string) {

	if errorContext != "" {
		egc.errorContext = errorContext
	}
	if errorMessage != "" {
		egc.errorMessage = errorMessage
	}
}

// buildErrorStr constructs a multi-line string representation of all
// non-empty identification and context fields in this factory.
//
// # Input Parameters
//
// None.
//
// # Return Parameters
//
// string
// Formatted string listing each populated field and its value. If no
// fields are populated, a message indicating no parameters were found
// is returned.
func (egc *ErrorGenericFactory) buildErrorStr() string {
	errStr := ""
	foundParametersCount := 0

	if egc.sourceFile != "" {
		errStr = "\n"
		errStr += fmt.Sprintf("Source File: %s\n", egc.sourceFile)
		foundParametersCount++
	}

	if egc.thisFunctionType != "" {
		if foundParametersCount == 0 {
			errStr = "\n"
		}

		errStr += fmt.Sprintf("This Function Type: %s\n", egc.thisFunctionType)
		foundParametersCount++
	}

	if egc.thisFunction != "" {
		if foundParametersCount == 0 {
			errStr = "\n"
		}

		errStr += fmt.Sprintf("This Function: %s\n", egc.thisFunction)
		foundParametersCount++
	}

	if egc.standardLibraryPackage != "" {
		if foundParametersCount == 0 {
			errStr = "\n"
		}

		errStr += fmt.Sprintf("Standard Library Package: %s\n", egc.standardLibraryPackage)
		foundParametersCount++
	}

	if egc.calledFunctionType != "" {
		if foundParametersCount == 0 {
			errStr = "\n"
		}

		errStr += fmt.Sprintf("Called Function Type: %s\n", egc.calledFunctionType)
		foundParametersCount++
	}

	if egc.calledFunction != "" {
		if foundParametersCount == 0 {
			errStr = "\n"
		}

		errStr += fmt.Sprintf("Called Function: %s\n", egc.calledFunction)
		foundParametersCount++
	}

	if egc.parameter != "" {
		if foundParametersCount == 0 {
			errStr = "\n"
		}

		errStr += fmt.Sprintf("Parameter: %s\n", egc.parameter)
		foundParametersCount++
	}

	if egc.path != "" {
		if foundParametersCount == 0 {
			errStr = "\n"
		}

		errStr += fmt.Sprintf("Path: %s\n", egc.path)
		foundParametersCount++
	}

	if egc.fileName != "" {
		if foundParametersCount == 0 {
			errStr = "\n"
		}

		errStr += fmt.Sprintf("FileName: %s\n", egc.fileName)
		foundParametersCount++
	}

	if egc.url != "" {
		if foundParametersCount == 0 {
			errStr = "\n"
		}

		errStr += fmt.Sprintf("URL: %s\n", egc.url)
		foundParametersCount++
	}

	if egc.okReturnValue != "" {

		if foundParametersCount == 0 {
			errStr = "\n"
		}

		errStr += fmt.Sprintf("okReturn: %s\n", egc.okReturnValue)
		foundParametersCount++
	}

	if egc.errorContext != "" {
		if foundParametersCount == 0 {
			errStr = "\n"
		}

		errStr += fmt.Sprintf("Error Context: %s\n", egc.errorContext)
		foundParametersCount++
	}

	if egc.errorMessage != "" {
		if foundParametersCount == 0 {
			errStr = "\n"
		}

		errStr += fmt.Sprintf("Error Message: %s\n", egc.errorMessage)
		foundParametersCount++
	}

	if foundParametersCount == 0 {
		errStr += "\nNo parameters found for this ErrorFunctionCall instance\n"
	}

	return errStr
}
