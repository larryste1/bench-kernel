# bench-kernel

Identical Conway B3/S23 kernel implemented in C, Go, Rust, and Zig.
Single file per language. Zero dependencies. Precomputed neighbor table.
Benchmarked at 128², 512², and 1500² grid sizes.

## Results

```
Binary sizes (stripped):
  c        11 KB
  zig      38 KB
  rs      370 KB
  go    1,700 KB

128² (16,384 cells, 100 steps):
  zig     2,478 us
  rs      4,511 us
  c       4,717 us
  go      8,697 us

512² (262,144 cells, 50 steps):
  zig    22,707 us
  rs     39,493 us
  c      42,721 us
  go     80,211 us

1500² (2.25M cells, 20 steps):
  zig    69,562 us
  rs    147,149 us
  c     151,962 us
  go    266,245 us
```

## Quick Start

```bash
# Run full benchmark (requires gcc, go, rustc, zig)
go run ./cmd/bench/

# Build and run individual kernels
go build -o kernel-go ./cmd/kernel-go/
gcc -O2 -o kernel-c cmd/kernel-c/main.c
rustc -C opt-level=3 -o kernel-rs cmd/kernel-rs/main.rs
zig build-exe -O ReleaseFast cmd/kernel-zig/main.zig --name kernel-zig

# Usage (all kernels): <rows> <cols> <seed-file> <steps> <output-file>
./kernel-go 128 128 results/seed_128x128.dat 100 results/time.txt
```

## Kernel Spec (identical across all languages)

- Conway B3/S23 binary rule (birth on 3, survive on 2-3)
- Flat uint8 array (0=dead, 1=alive), single pointer
- Ping-pong double buffer (zero allocation per step)
- Precomputed neighbor index table (int32, 8 neighbors per cell)
- Toroidal edge wrapping
- Single-threaded, no SIMD, no external dependencies

## Why Zig Wins

2x over C and 3.5x over Go. Zig's `ReleaseFast` mode enables aggressive
inlining and loop unrolling on the inner `stepOne` loop. The flat array +
precomputed index table is cache-friendly; Zig's optimizer exploits this
better than gcc's `-O2` or rustc's LLVM passes at `opt-level=3`.

Go's relative performance (1.8x behind C) is expected for a garbage-collected
language on a tight integer loop — the GC never runs, but bounds-check
elimination and escape analysis overhead persists.

## Pascal

Pascal was planned but excluded. Free Pascal 3.2.x runtime crashes on
Fedora 44+ kernels (error 216 at startup — known incompatibility with
newer memory protection). The source is in `cmd/kernel-pas/main.pas`.
FPC 3.3.1 may resolve this when released.

## Project Layout

```
├── cmd/
│   ├── bench/          Go benchmark harness
│   ├── kernel-go/      Go kernel (4 tests)
│   ├── kernel-c/       C kernel (gcc -O2)
│   ├── kernel-rs/      Rust kernel (rustc -O3)
│   ├── kernel-zig/     Zig kernel (ReleaseFast)
│   └── kernel-pas/     Pascal kernel (excluded — FPC runtime bug)
├── results/
│   ├── results.csv
│   └── seed_*.dat
├── go.mod
└── README.md
```
