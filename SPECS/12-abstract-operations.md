# Options, errors and shared operations

Constructors accept one typed value `Options` struct. `Options{}` represents omitted properties. Use pointers only where Go's zero value has distinct meaning from omission (for example `MinimumFractionDigits`, `MaximumFractionDigits`, `FractionalDigits`, `Hour12`, `Numeric`, `BaseName` overrides). Dereference and copy caller-owned pointers during construction. Resolve options in ECMA-402 order so multiple bad fields produce the same first error across entry points.

Keep abstract operations private. Share locale resolution, option grammar, pure decimal formatting, and mathematical-value conversion across the formatters that need the same semantics. Each formatter retains its own public inputs and error-returning operations. Preserve immutable internal slots. Return fresh slices or copies of pointed-to results whenever a caller could otherwise mutate subsequent observations.

Match public errors with `errors.Is`. Invalid options, unsupported capabilities, and invalid argument values/codes have distinct categories (`ErrInvalidOption`, `ErrUnsupportedOption`, `ErrInvalidValue`). `ErrUnsupportedOption` also matches `errors.ErrUnsupported`. A non-unit rounding increment on the wrong rounding branch is distinguishable within `ErrInvalidOption`. Preserve the underlying cause and expose owner, field name, rejected value, expected input and relevant locale through `*intl.Error` (`errors.AsType[*intl.Error]`). Keep malformed syntax separate from legitimate negotiation fallback.

Render string and parts through a common partition. Package-specific parts preserve typed fields, literal boundaries and the exact localized bytes, including whitespace and directional marks. [Record shapes](73-json-records.md)
