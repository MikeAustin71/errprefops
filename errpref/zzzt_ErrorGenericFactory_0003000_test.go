package errpref

import (
	"errors"
	"fmt"
	"math/big"
)

// ============================================================================
// Simulated Function Chain (Deep Call Stack)
// ============================================================================

func testSeries10Func00() error {

	errGenericCfg := new(ErrorGenericFactory).NewErrorGenericConfig(
		"zzzt_ErrorGenericFactory_0003000_test.go",
		"",
		"testSeries10Func00()")

	err := testSeries10Func01()

	if err == nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"",                     // calledFunctionType
			"testSeries10Func01()", // calledFunction
			"",                     // errorContext
			"",                     // errorMessage
			err)                    // wrapped error

	}

	return nil
}

func testSeries10Func01() error {

	errGenericCfg := new(ErrorGenericFactory).NewErrorGenericConfig(
		"zzzt_ErrorGenericFactory_0003000_test.go",
		"",
		"testSeries10Func01()")

	err := testSeries10Func02()

	if err == nil {

		return errGenericCfg.GetErrorFromFunctionCall(
			"",
			"testSeries10Func02()",
			"",
			"",
			err)

	}

	return nil
}

func testSeries10Func02() error {

	errGenericCfg := new(ErrorGenericFactory).NewErrorGenericConfig(
		"zzzt_ErrorGenericFactory_0003000_test.go",
		"",
		"testSeries10Func02()")

	err := testSeries10Func03()

	if err != nil {
		return errGenericCfg.GetErrorFromFunctionCall(
			"",
			"testSeries10Func03()",
			"",
			"",
			err)
	}

	return nil
}

func testSeries10Func03() error {

	errGenericCfg := new(ErrorGenericFactory).NewErrorGenericConfig(
		"zzzt_ErrorGenericFactory_0003000_test.go",
		"",
		"testSeries10Func02()")

	s := "Some bad value"
	var ok bool

	_, ok = big.NewFloat(0).SetString(s)

	if !ok {

		return errGenericCfg.GetErrorFromStandardLibraryCall(
			"big",                          // standardLibraryPackage
			"Float",                        // calledFunctionType
			"SetString(s)",                 //calledFunction
			"",                             // path
			"",                             // fileName
			"",                             // url
			fmt.Sprintf("s = %s", s),       // parameter
			"ok == false",                  // okReturnValue
			"big.NewFloat(0).SetString(s)", // errorContext
			"SetString() Failed",           // errorMessage
			errors.New("big.NewFloat(0).SetString(s) return 'false'"))
		// returnedStdLibFunctionError
	}

	return nil
}
