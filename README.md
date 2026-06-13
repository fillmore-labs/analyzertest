# AnalysisTest Ordering Bug Demo

This repository is a minimal demonstration showing that
[`analysistest`](https://pkg.go.dev/golang.org/x/tools@v0.46.0/go/analysis/analysistest)
merges suggested fixes in alphabetical order of their `SuggestedFix.Message`,
while
[`singlechecker`](https://pkg.go.dev/golang.org/x/tools@v0.46.0/go/analysis/singlechecker)
merges them in the order the diagnostics are reported.

`singlechecker`, `unitchecker`, and `multichecker` share a single
fix-application path,
[`driverutil.ApplyFixes`](https://pkg.go.dev/golang.org/x/tools@v0.46.0/internal/analysis/driverutil#ApplyFixes),
so they agree with each other but disagree with `analysistest`.

## The Bug

In
[`analysistest.go:292`](https://cs.opensource.google/go/x/tools/+/refs/tags/v0.46.0:go/analysis/analysistest/analysistest.go;l=292),
when applying suggested fixes to verify them against a single `.golden` file,
the runner groups fixes by their message and then merges them using
alphabetically sorted keys:

```go
for _, message := range slices.Sorted(maps.Keys(fixEdits)) {
    // ...
}
```

This applies fixes in alphabetical order of their `SuggestedFix.Message`. In
contrast, `driverutil.ApplyFixes` builds its fix list in diagnostic-report order
(the order in which `pass.Report` is called, usually source order) and applies
in that order.

The discrepancy only surfaces when two fixes produce edits whose merge is
order-sensitive; most simply, insertions at the _same_ offset (as in this demo).
Edits at distinct offsets are sorted by position before being applied, so their
merge order does not matter.

When such fixes target the same position, this ordering difference leads to
differing results, causing golden files that match the command-line tool's
output to fail under `analysistest.RunWithSuggestedFixes`.

Note: this affects only the single-file golden form. The txtar archive form (one
section per `fix.Message`) checks each message independently and is not
affected.

## Demonstration

The repository contains:

- `analyzer.go`: A minimal analyzer that reports each constant name with a fix
  that inserts a _“`name` is a constant”_ comment before the enclosing `const`
  block. All fixes for a block target the same position, so merge order
  determines the final comment order.
- `testdata/a.go`: A test file declaring two constants, `b` and `a`, in that
  order.
- `testdata/b.go`: A test file declaring two constants, `d` and `c`, in that
  order. Its `.golden` file uses the txtar archive form and passes, showing that
  form is immune to the ordering bug.

### 1. Observing `singlechecker` (Report Order)

By declaring constant `b` before `a`, the report order (here in source order) is
(`b`, `a`).

To see the application of fixes, run:

```sh
go run . -fix -diff ./testdata
```

This merges the fix for `b` first, then `a`, resulting in:

```diff
--- .../testdata/a.go (old)
+++ .../testdata/a.go (new)
@@ -1,5 +1,7 @@
 package testdata

+// b is a constant.
+// a is a constant.
 const (
  b = 2 // want `Constant "b"`
  a = 1 // want `Constant "a"`
```

### 2. Observing `analysistest` (Alphabetical Order)

To see the alphabetically-ordered behavior of `analysistest`, run the test
suite:

```sh
go test
```

The test fails because `analysistest` merges the fix with message `Comment "b"`
**after** `Comment "a"`, resulting in a mismatch against the expected golden
file:

```diff
-- diff fixed want --
--- testdata/a.go (fixed)
+++ testdata/a.go (want)
@@ -1,7 +1,7 @@
 package testdata

+// b is a constant.
 // a is a constant.
-// b is a constant.
 const (
    b = 2 // want `Constant "b"`
    a = 1 // want `Constant "a"`
```
