// Package decimal provides exact decimal arithmetic for ECMA-402 mathematical
// values without external dependencies.
//
// Finite non-zero values are stored as (-1)^negative × 0.d₁d₂…dₙ × 10^exp with
// trimmed ASCII digits (no leading or trailing zeros). Up to 24 significant
// digits live inline inside the value struct so ordinary int64, uint64,
// float64, and short decimal string inputs never heap-allocate.
package decimal
