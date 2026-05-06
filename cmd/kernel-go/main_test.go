package main

import (
	"testing"
)

func TestCalcNeighbors(t *testing.T) {
	// 3x3 grid: cell (1,1) has 8 neighbors around it.
	rows, cols := 3, 3
	total := rows * cols
	ni := make([]int32, total*8)
	calcNeighbors(ni, rows, cols)

	// Cell (1,1) = index 1*3+1 = 4
	base := 4 * 8
	// Should include cell (0,0)=0, (0,1)=1, (0,2)=2, (1,0)=3, (1,2)=5, (2,0)=6, (2,1)=7, (2,2)=8
	expected := []int32{0, 1, 2, 3, 5, 6, 7, 8}
	for k, want := range expected {
		if got := ni[base+k]; got != want {
			t.Errorf("cell(1,1) neighbor[%d] = %d, want %d", k, got, want)
		}
	}
}

func TestCalcNeighborsWrap(t *testing.T) {
	// 3x3: cell (0,0) neighbors wrap around.
	rows, cols := 3, 3
	total := rows * cols
	ni := make([]int32, total*8)
	calcNeighbors(ni, rows, cols)

	// Cell (0,0) = index 0. Neighbors:
	// (-1,-1)→(2,2)=8, (-1,0)→(2,0)=6, (-1,1)→(2,1)=7
	// (0,-1)→(0,2)=2,  (0,1)→(0,1)=1
	// (1,-1)→(1,2)=5,  (1,0)→(1,0)=3,  (1,1)→(1,1)=4
	expected := []int32{8, 6, 7, 2, 1, 5, 3, 4}
	for k, want := range expected {
		if got := ni[k]; got != want {
			t.Errorf("cell(0,0) neighbor[%d] = %d, want %d", k, got, want)
		}
	}
}

func TestStepOne(t *testing.T) {
	// 3x3 block: stable.
	rows, cols := 3, 3
	total := rows * cols
	ni := make([]int32, total*8)
	calcNeighbors(ni, rows, cols)

	// Block pattern at (0,0),(0,1),(1,0),(1,1).
	cur := make([]byte, total)
	cur[0] = 1 // (0,0)
	cur[1] = 1 // (0,1)
	cur[3] = 1 // (1,0)
	cur[4] = 1 // (1,1)

	next := make([]byte, total)
	stepOne(cur, next, ni, total)

	// Block should be stable.
	for _, i := range []int{0, 1, 3, 4} {
		if next[i] != 1 {
			t.Errorf("block cell %d died", i)
		}
	}
	// Dead cells at (2,0)=6, (2,1)=7 should stay dead.
	if next[6] != 0 || next[7] != 0 {
		t.Error("dead cell revived")
	}
}

func TestStepOneBlinker(t *testing.T) {
	// 3x5: horizontal 3-cell blinker at row 1.
	rows, cols := 3, 5
	total := rows * cols
	ni := make([]int32, total*8)
	calcNeighbors(ni, rows, cols)

	cur := make([]byte, total)
	cur[1*5+1] = 1 // (1,1)
	cur[1*5+2] = 1 // (1,2)
	cur[1*5+3] = 1 // (1,3)

	next := make([]byte, total)
	stepOne(cur, next, ni, total)

	// Should become vertical at column 2: (0,2), (1,2), (2,2)
	if next[0*5+2] != 1 || next[1*5+2] != 1 || next[2*5+2] != 1 {
		t.Error("blinker didn't rotate to vertical")
	}
	// Horizontal cells should die.
	if next[1*5+1] != 0 || next[1*5+3] != 0 {
		t.Error("old horizontal cells didn't die")
	}
}
