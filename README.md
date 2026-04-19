# regex-vs-parser

A small benchmark comparing three ways to extract US phone numbers from a
block of text in Go:

1. A **regular expression** (`regexp`)
2. A **hand-written parser** in pure Go
3. A **hand-written AMD64 assembly** routine using AVX2

All three match the same two formats:

```
NNN-NNN-NNNN
(NNN) NNN-NNNN
```

## Results (10 KB of lorem-ipsum with embedded phone numbers)

CPU: Intel Core Ultra 9 285K, Go 1.26.1, Linux/amd64.

| Implementation | Time per op | Throughput | Allocs | vs regex |
| --- | --- | --- | --- | --- |
| Regex  | 176 µs   |  59 MB/s   | 59 | 1× |
| Parser | 0.94 µs  | 10.9 GB/s  |  1 | **186×** |
| Asm    | 0.94 µs  | 11.0 GB/s  |  2 | **187×** |

At 100 KB the gap widens slightly — regex stays at ~58 MB/s while both
hand-written matchers hit 11–12 GB/s, a ~200× speedup.

Full benchmark output:

```
BenchmarkRegex/1KB-24       12148 ns/op   84.4 MB/s   256 B/op    7 allocs/op
BenchmarkRegex/10KB-24     176061 ns/op   58.7 MB/s  3475 B/op   59 allocs/op
BenchmarkRegex/100KB-24   1774353 ns/op   57.7 MB/s 30478 B/op  492 allocs/op
BenchmarkParser/1KB-24        111 ns/op 9242.5 MB/s   192 B/op    1 allocs/op
BenchmarkParser/10KB-24       944 ns/op 10941.0 MB/s 1408 B/op    1 allocs/op
BenchmarkParser/100KB-24     9119 ns/op 11235.3 MB/s 13568 B/op   1 allocs/op
BenchmarkAsm/1KB-24           128 ns/op 7997.6 MB/s   480 B/op    2 allocs/op
BenchmarkAsm/10KB-24          943 ns/op 10951.3 MB/s 3968 B/op    2 allocs/op
BenchmarkAsm/100KB-24        8360 ns/op 12256.4 MB/s 35456 B/op   2 allocs/op
```

## How each matcher works

### Regex — [regex.go](regex.go)

```go
var phoneRegex = regexp.MustCompile(`\(\d{3}\) \d{3}-\d{4}|\d{3}-\d{3}-\d{4}`)
```

Go's `regexp` uses an RE2 state machine that guarantees linear time but has
per-byte overhead (bytecode dispatch, UTF-8 handling, capture bookkeeping).
That overhead dominates for a pattern this simple — the engine ends up doing
hundreds of times more work than it needs to.

### Parser — [parser.go](parser.go)

Key insight: both formats end in `-NNNN`, so the `-` immediately before the
trailing four digits is a perfect anchor.

```
NNN-NNN-NNNN      <- anchor dash at offset 7
(NNN) NNN-NNNN    <- anchor dash at offset 9
```

The parser uses `strings.IndexByte` (SIMD-accelerated in the Go runtime) to
jump to the next `-` in one step, then validates the bytes around it. This
means we skip over arbitrarily long runs of prose text per iteration instead
of examining every byte.

### Assembly — [asm_amd64.s](asm_amd64.s)

The same algorithm, written directly in AMD64 assembly using AVX2:

- `VPBROADCASTB` loads a 32-byte vector full of `'-'`.
- `VPCMPEQB` + `VPMOVMSKB` scans 32 input bytes per iteration and produces a
  32-bit mask of dash positions.
- `BSFL` jumps the cursor to the first dash in the mask.
- For each dash, ~15 scalar compares validate the surrounding phone-number
  pattern using the `SUB '0'; CMP 9` digit-range trick.

On non-AMD64 builds, [asm_other.go](asm_other.go) falls back to the pure-Go
parser so the package still compiles everywhere.

## Why isn't the assembly dramatically faster than Go?

Because `strings.IndexByte` in the Go runtime is *already* hand-written AVX2
assembly. The Go parser spends essentially all its time there, and our
hand-rolled assembly is doing the same SIMD scan with slightly more bookkeeping
for validation. At this point both implementations are limited by memory
bandwidth and the density of `'-'` bytes in the input.

The assembly version does edge out the parser at larger sizes (~9% at 100 KB)
because it fuses the scan and the validation into a single pass and avoids
the Go call overhead into `strings.IndexByte`.

## Running

```
go test ./...                    # correctness
go test -run '^$' -bench . -benchtime=3s
```

## Project layout

- [testdata.go](testdata.go) — deterministic generator that produces a lorem-ipsum-style string with embedded phone numbers of both formats.
- [regex.go](regex.go) — regex matcher.
- [parser.go](parser.go) — pure-Go matcher.
- [asm.go](asm.go) / [asm_amd64.s](asm_amd64.s) — assembly matcher (AMD64).
- [asm_other.go](asm_other.go) — pure-Go fallback on non-AMD64 platforms.
- [matchers_test.go](matchers_test.go) — correctness tests that run against every implementation.
- [bench_test.go](bench_test.go) — benchmarks at 1 KB, 10 KB, 100 KB.
