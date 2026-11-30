# Go → Python `when` interop

This gate proves the CA-SL 1.6.0 Compiler output is consumable by the Python
Runtime without recompiling CEL.

## Fixed environment

- CPython 3.14.6
- cel-expr-python 0.1.4
- protobuf 7.36.2

## What runs

1. `interop_test.go` builds a real `/2` artifact with the Go core (`internal/sl16`).
2. It extracts `when.checked.pb` (google.protobuf.Any wrapping the standard
   `cel.expr.CheckedExpr`) and `when.types.pb` (standard `google.protobuf.FileDescriptorSet`).
3. `verify_when.py` registers the descriptor set in a Python `DescriptorPool`,
   calls `Env.deserialize(Any)` — never the CEL source — and evaluates three
   activations against the same program.

The Any type URL is asserted to be `type.googleapis.com/cel.expr.CheckedExpr`.

## Command

```bash
python -m venv .venv-interop
.venv-interop/bin/pip install protobuf==7.36.2 cel-expr-python==0.1.4
GOWORK=off CEL_INTEROP_PYTHON="$PWD/.venv-interop/bin/python" \
  go test ./tests/interop -count=1 -v
```

Without `CEL_INTEROP_PYTHON` the test is **skipped / NOT_RUN**, never PASS.

## Nullable three-state gate (`verify_nullable.py`)

The Go Compiler lowers a nullable `[T, "null"]` field to a proto2 wrapper
message whose oneof carries `value` (field 1) and `is_null` (field 2); Missing
stays the absence of the wrapper (EC02 §3.5, physical encoding per the
AC-013-01 validated algorithm).

`TestGoPythonNullableThreeStateInterop` builds three real `/2` artifacts whose
`when` are `has(input.optionalField)`, `input.optionalField == null` and
`input.optionalField != null && input.optionalField == "INITIAL_REQUEST"`.
`verify_nullable.py` discovers the wrapper from the descriptor set, builds the
Missing / Explicit Null / Concrete Value input messages, and evaluates all 9
combinations without recompiling CEL:

```text
{"status": "PASS", "python": "3.14.6", "protobuf": "7.36.2",
 "field": "optionalField", "wrapper": "connectionagent.ca.sl.v1.Input_1",
 "evaluations": 9}
```

## Observed local result (2026-11-30)

```text
{"status": "PASS", "python": "3.14.6", "protobuf": "7.36.2",
 "typeUrl": "type.googleapis.com/cel.expr.CheckedExpr",
 "cases": [
   {"case": "guarded matching requestType", "expected": true, "actual": true},
   {"case": "guarded missing optional", "expected": false, "actual": false},
   {"case": "event type mismatch", "expected": false, "actual": false}]}
```

This is local interop evidence only. It is not a Compiler Release, a Provider
Package acceptance, or a G0 PASS.