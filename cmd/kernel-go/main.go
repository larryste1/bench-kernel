// Go kernel — Conway B3/S23, flat array, ping-pong buffers, precomputed neighbor table.
//
// CLI: kernel-go <rows> <cols> <seed-file> <steps> <output-file>
//
// Reads seed-file (raw binary, rows*cols bytes). Computes neighbor index table.
// Runs <steps> generations. Writes elapsed microseconds to output-file.
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) != 6 {
		fmt.Fprintf(os.Stderr, "usage: %s <rows> <cols> <seed-file> <steps> <output-file>\n", os.Args[0])
		os.Exit(1)
	}

	rows, err := strconv.Atoi(os.Args[1])
	if err != nil || rows <= 0 {
		fmt.Fprintln(os.Stderr, "bad rows")
		os.Exit(1)
	}
	cols, err := strconv.Atoi(os.Args[2])
	if err != nil || cols <= 0 {
		fmt.Fprintln(os.Stderr, "bad cols")
		os.Exit(1)
	}
	steps, err := strconv.Atoi(os.Args[4])
	if err != nil || steps <= 0 {
		fmt.Fprintln(os.Stderr, "bad steps")
		os.Exit(1)
	}
	seedFile := os.Args[3]
	outFile := os.Args[5]

	// Read seed state.
	seedData, err := os.ReadFile(seedFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read seed: %v\n", err)
		os.Exit(1)
	}
	total := rows * cols
	if len(seedData) != total {
		fmt.Fprintf(os.Stderr, "seed size %d, want %d\n", len(seedData), total)
		os.Exit(1)
	}

	// Allocate ping-pong buffers.
	cur := make([]byte, total)
	copy(cur, seedData)
	next := make([]byte, total)

	// Precompute neighbor index table.
	// Each cell has 8 neighbors. neighborIdx[cell*8 + k] = index of k-th neighbor.
	neighborIdx := make([]int32, total*8)
	calcNeighbors(neighborIdx, rows, cols)

	// Benchmark.
	start := time.Now()
	for step := 0; step < steps; step++ {
		stepOne(cur, next, neighborIdx, total)
		cur, next = next, cur
	}
	elapsed := time.Since(start).Microseconds()

	if err := os.WriteFile(outFile, []byte(strconv.FormatInt(elapsed, 10)+"\n"), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "write output: %v\n", err)
		os.Exit(1)
	}
}

// calcNeighbors fills neighborIdx with precomputed wrapped neighbor indices.
func calcNeighbors(neighborIdx []int32, rows, cols int) {
	dirs := [8][2]int{
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1}, {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	}
	total := rows * cols
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			base := (r*cols + c) * 8
			for k, d := range dirs {
				nr := (r + d[0] + rows) % rows
				nc := (c + d[1] + cols) % cols
				neighborIdx[base+k] = int32(nr*cols + nc)
			}
		}
	}
	_ = total
}

// stepOne computes one generation: reads cur, writes next, uses neighborIdx.
func stepOne(cur, next []byte, neighborIdx []int32, total int) {
	for i := 0; i < total; i++ {
		count := 0
		base := i * 8
		for k := 0; k < 8; k++ {
			count += int(cur[neighborIdx[base+k]])
		}
		if cur[i] == 1 {
			if count == 2 || count == 3 {
				next[i] = 1
			} else {
				next[i] = 0
			}
		} else {
			if count == 3 {
				next[i] = 1
			} else {
				next[i] = 0
			}
		}
	}
}
