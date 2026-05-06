// bench — multi-language cellular automaton kernel benchmark harness.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Kernel struct {
	Name      string
	Binary    string
	Source    string
	BuildCmd  []string
	BinarySize int64
}

type GridSize struct {
	Name  string
	Rows  int
	Cols  int
	Steps int
}

type Result struct {
	Language   string
	Grid       string
	Rows       int
	Cols       int
	Steps      int
	TimeUs     int64
	BinarySize int64
}

var kernels = []Kernel{
	{
		Name: "go", Binary: "./kernel-go",
		BuildCmd: []string{"go", "build", "-o", "kernel-go", "./cmd/kernel-go/"},
	},
	{
		Name: "c", Binary: "./kernel-c",
		BuildCmd: []string{"gcc", "-O2", "-std=c11", "-D_POSIX_C_SOURCE=199309L", "-o", "kernel-c", "cmd/kernel-c/main.c"},
	},
	{
		Name: "rs", Binary: "./kernel-rs",
		BuildCmd: []string{"rustc", "-C", "opt-level=3", "-o", "kernel-rs", "cmd/kernel-rs/main.rs"},
	},
	{
		Name: "zig", Binary: "./kernel-zig",
		BuildCmd: []string{"zig", "build-exe", "-O", "ReleaseFast", "-fstrip", "cmd/kernel-zig/main.zig", "--name", "kernel-zig"},
	},
}

var gridSizes = []GridSize{
	{Name: "128^2", Rows: 128, Cols: 128, Steps: 100},
	{Name: "512^2", Rows: 512, Cols: 512, Steps: 50},
	{Name: "1500^2", Rows: 1500, Cols: 1500, Steps: 20},
}

func main() {
	os.MkdirAll("results", 0755)

	fmt.Println("=== BUILDING ===")
	var available []*Kernel
	for i := range kernels {
		k := &kernels[i]
		cmd := exec.Command(k.BuildCmd[0], k.BuildCmd[1:]...)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Printf("  SKIP %s: build failed (%v)\n", k.Name, err)
			continue
		}
		fmt.Printf("  OK   %s\n", k.Name)
		available = append(available, k)
	}
	if len(available) == 0 {
		fmt.Fprintln(os.Stderr, "no kernels built")
		os.Exit(1)
	}

	stripAll(available)

	for _, k := range available {
		if info, err := os.Stat(k.Binary); err == nil {
			k.BinarySize = info.Size()
		}
	}

	fmt.Println("\n=== SEEDS ===")
	for _, g := range gridSizes {
		seedPath := fmt.Sprintf("results/seed_%dx%d.dat", g.Rows, g.Cols)
		fmt.Printf("  %dx%d -> %s\n", g.Rows, g.Cols, seedPath)
		generateSeed(seedPath, g.Rows*g.Cols)
	}

	var results []Result
	fmt.Println("\n=== RUNNING ===")
	for _, g := range gridSizes {
		seedPath := fmt.Sprintf("results/seed_%dx%d.dat", g.Rows, g.Cols)
		warmupSteps := g.Steps / 2
		if warmupSteps < 1 {
			warmupSteps = 1
		}
		tmpPath := filepath.Join("results", "warm_tmp.txt")

		for _, k := range available {
			timePath := fmt.Sprintf("results/time_%s_%dx%d.txt", k.Name, g.Rows, g.Cols)

			// Warmup.
			warmCmd := exec.Command(k.Binary,
				strconv.Itoa(g.Rows), strconv.Itoa(g.Cols),
				seedPath, strconv.Itoa(warmupSteps), tmpPath)
			if err := warmCmd.Run(); err != nil {
				fmt.Printf("  SKIP %s/%s warmup: %v\n", k.Name, g.Name, err)
				continue
			}

			// 3 benchmark runs, median.
			var times []int64
			for i := 0; i < 3; i++ {
				benchCmd := exec.Command(k.Binary,
					strconv.Itoa(g.Rows), strconv.Itoa(g.Cols),
					seedPath, strconv.Itoa(g.Steps), timePath)
				if err := benchCmd.Run(); err != nil {
					fmt.Printf("  SKIP %s/%s run %d: %v\n", k.Name, g.Name, i+1, err)
					continue
				}
				t, err := readTime(timePath)
				if err != nil {
					fmt.Printf("  SKIP %s/%s run %d: %v\n", k.Name, g.Name, i+1, err)
					continue
				}
				times = append(times, t)
			}
			if len(times) == 0 {
				continue
			}
			sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
			median := times[len(times)/2]

			results = append(results, Result{
				Language: k.Name, Grid: g.Name,
				Rows: g.Rows, Cols: g.Cols, Steps: g.Steps,
				TimeUs: median, BinarySize: k.BinarySize,
			})
			fmt.Printf("  %-5s %-8s %8d us (%d steps)\n", k.Name, g.Name, median, g.Steps)
		}
	}

	if len(results) > 0 {
		writeCSV("results/results.csv", results)
		fmt.Println("\n=> results/results.csv written")
	}
	printSummary(results)
}

func generateSeed(path string, total int) {
	buf := make([]byte, total)
	var seed int64 = 42
	for i := 0; i < total; i++ {
		seed = seed*1664525 + 1013904223
		if (seed>>16)&0xFF < 128 {
			buf[i] = 1
		} else {
			buf[i] = 0
		}
	}
	os.WriteFile(path, buf, 0644)
}

func readTime(path string) (int64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
}

func stripAll(ks []*Kernel) {
	for _, k := range ks {
		exec.Command("strip", k.Binary).Run()
	}
}

func writeCSV(path string, results []Result) {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "language,grid,rows,cols,steps,time_us,binary_size_bytes\n")
	for _, r := range results {
		fmt.Fprintf(&buf, "%s,%s,%d,%d,%d,%d,%d\n",
			r.Language, r.Grid, r.Rows, r.Cols, r.Steps, r.TimeUs, r.BinarySize)
	}
	os.WriteFile(path, buf.Bytes(), 0644)
}

func printSummary(results []Result) {
	fmt.Println("\n=== SUMMARY ===")
	fmt.Println("\nBinary sizes (stripped):")
	for _, r := range results {
		if r.Grid == results[0].Grid {
			fmt.Printf("  %-5s %8d bytes\n", r.Language, r.BinarySize)
		}
	}
	for _, g := range gridSizes {
		fmt.Printf("\n%s (%d cells, %d steps):\n", g.Name, g.Rows*g.Cols, g.Steps)
		fmt.Printf("  %-5s %10s\n", "Lang", "Time (us)")
		fmt.Printf("  %-5s %10s\n", "----", "--------")
		for _, r := range results {
			if r.Grid == g.Name {
				fmt.Printf("  %-5s %10d\n", r.Language, r.TimeUs)
			}
		}
	}
}
