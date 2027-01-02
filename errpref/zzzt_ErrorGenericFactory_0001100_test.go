package errpref

import (
	"errors"
	"fmt"
	"testing"
)

// ============================================================================
// Simulated Function Chain (Deep Call Stack)
// ============================================================================

type ErrorGenFacTestSeries05 struct{}

// TestSeries05Func01 calls testCustomType06.SetMyString() and adds
// context if it fails.
//
// Note that testCustomType06.SetMyString is being called with a 'nil'
// pointer receiver.
func (errGetFacTS05 *ErrorGenFacTestSeries05) TestSeries05Func01() error {

	errGenFactory := new(ErrorGenericFactory).NewErrorGenericConfig(
		"series05.go",
		"ErrorGenFacTestSeries05",
		"testSeries05Func01")

	if errGetFacTS05 == nil {

		return errGenFactory.GetPointerReceiverNilError(
			"errGetFacTS05",
			"errGetFacTS05 == nil",
			"Error: pointer receiver 'errGetFacTS05' is a nil pointer")
	}

	var custType06 *testCustomType06

	err := custType06.SetMyString("MyNewString")

	if err != nil {
		return errGenFactory.GetErrorFromFunctionCall(
			"testCustomType06",
			"SetMyString",
			"SetMyString(\"MyNewString\")",
			"Call to SetMyString failed",
			err,
		)
	}

	return nil
}

type testCustomType06 struct {
	setMe string
}

// SetMyString is a test method designed to fail if the pointer
// receiver is a nil pointer.
//
// Note that if the pointer receiver is 'nil' a type
// ErrorPointerReceiverNilPointer is returned.
func (tCustType06 *testCustomType06) SetMyString(someString string) error {

	errGenericCfg := new(ErrorGenericFactory).NewErrorGenericConfig(
		"series04.go",
		"testCustomType06",
		"SetMyString")

	if tCustType06 == nil {

		return errGenericCfg.GetPointerReceiverNilError(
			"tCustType06",
			"tCustType06 == nil",
			"Error: pointer receiver 'tCustType06' is a nil pointer")

	}

	tCustType06.setMe = someString

	return nil
}

// ============================================================================
// Test Execution (TestFunc04)
// ============================================================================

func TestErrorInputParameterNilPointerReceiverFunc05(t *testing.T) {

	testSeriesType05 := new(ErrorGenFacTestSeries05)

	err := testSeriesType05.TestSeries05Func01()

	if err == nil {

		t.Fatal("Expected an error from:\n" +
			"ErrorGenFacTestSeries05.TestSeries05Func01(), but got nil")
	}
	// 1. Print the entire combined error string to visualize the stack trace
	fmt.Println("--- zzzt_ErrorGenericFactory_0001100_test.go ---")
	fmt.Println("--- ErrorGenericFactoryTestSeries05_01 ---")
	fmt.Println("--- Testing Error Type: ErrorInputParameterNilPointer ---")
	fmt.Println("--- FULL COMBINED ERROR OUTPUT ---")
	fmt.Println(err.Error())
	fmt.Println("---------------------------------")

	var nativeErr *ErrorPointerReceiverNilPointer

	if errors.As(err, &nativeErr) {

		t.Log("✅ Success: Target ErrorPointerReceiverNilPointer was found in the error chain!")

		// You can directly access the promoted inner data fields on the cast type
		fmt.Printf("Root Cause parameters identified at top:\n")
		// (Assuming fields were exported, or using accessors if they remain lowercase)
		// For private struct fields inside the same package, you can read them.
		// If testing externally, your struct fields would need to be Capitalized (Exported).
	} else {

		t.Error("❌ Failure: Could not find ErrorPointerReceiverNilPointer in the returned error chain.")

		return
	}

	if _, ok := errors.AsType[*ErrorFromFunctionCall](err); ok {
		t.Logf("✅ Success: Intercepted intermediate wrapper showing called function: %s", err)
	} else {

		t.Error("❌ Failure: Could not find intermediate error ErrorFromFunctionCall\n" +
			"in the returned error chain.")
	}

	return
}
