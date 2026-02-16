# percentile-engine

Three streaming percentile algorithms implemented from scratch in Go, with zero external dependencies.

Built as companion code for the blog post: [Streaming Percentiles from Scratch: HDR Histograms, t-Digests, and DDSketch in Go](https://deveshshetty.com/blog/streaming-percentile-engine/)

## Algorithms

| Algorithm | Insert | Query | Memory (1M samples) | Error type |
|-----------|--------|-------|---------------------|------------|
| **HDR Histogram** | ~4 ns/op | ~415 ns/op | 184 KB (fixed) | Relative (value) |
| **t-Digest** | ~57 ns/op | ~45 ns/op | 5 KB | Rank-based |
| **DDSketch** | ~20 ns/op | ~14 us | 10 KB | Relative (guaranteed) |

Benchmarked on Apple M3 Pro, Go 1.25.7. Expect ±15% variance between runs.

## Quick start

```bash
git clone https://github.com/devesh-shetty/percentile-engine.git
cd percentile-engine
go run ./cmd/demo/
```

## Run tests

```bash
go test ./... -v
```

## Run benchmarks

```bash
go test -bench=. -benchmem
```

## Project structure

```
percentile.go       Common Sketch interface
naive.go            Exact baseline (sorted slice)
hdr.go              HDR Histogram (~157 lines)
tdigest.go          t-Digest (~199 lines)
ddsketch.go         DDSketch (~116 lines)
percentile_test.go  Accuracy tests
bench_test.go       Benchmarks
cmd/demo/main.go    Head-to-head comparison demo
```

~530 lines of core algorithm code. Zero external dependencies.

## License

MIT
