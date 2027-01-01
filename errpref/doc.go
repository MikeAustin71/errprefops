// Package errpref contains custom types designed to facilitate and
// improve the process of identifying, tracing and understanding
// errors generated in code.
//
// errpref offers two basic solutions.
//
// The modern strategy based on error wrapping and bottom up error
// flow provides structured error types and a generic error factory,
// [errpref.ErrorGenericFactory], for creating descriptive errors in
// multi-layer applications.
//
// This [errpref.ErrorGenericFactory] factory generates specialized
// error types for nil pointer receivers, out-of-range input
// parameters, nil pointer arguments, and internal function failures.
// Subordinate function errors are wrapped in inspectable error
// chains traversable by errors.Is and errors.As.
//
// An earlier strategy focused on a top-down error information flow
// using types [errpref.ErrPref] and [errpref.ErrPrefixDto] to pass
// error context information down the function call chain.
//
// [errpref.ErrPrefixDto] utilizes a series of interfaces to receive
// and exchange data with external sources. In addition,
// [errpref.ErrPrefixDto] implements a variable or custom string
// delimiter feature which allows the user to process error prefix
// strings received from external sources in a variety of formats.
package errpref
