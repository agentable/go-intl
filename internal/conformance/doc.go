// Package conformance loads and filters ECMA-402 conformance fixtures.
//
// An accepted divergence must point to an independent, executable fixture
// for the same call. Resolved entries retain history without skipping tests.
// Skipped fixtures do not satisfy required Node coverage topics.
//
// Only tests and conformance tools should use this package.
package conformance
