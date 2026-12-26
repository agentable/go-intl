// Package datetimeformat implements the ECMA-402 Intl.DateTimeFormat constructor.
//
//	format, _ := datetimeformat.New("en-US", datetimeformat.Options{DateStyle: datetimeformat.LongStyle})
//	out := format.Format(time.Now())
//	_ = out
//
// See README.md for usage examples and SPECS/30-datetimeformat.md for the contract.
package datetimeformat
