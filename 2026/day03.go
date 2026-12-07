package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {

	//
	// we love boilerplate
	//

	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("ERROR: [e]xample / [a]ctual is required")
		return
	}

	var runType string
	if args[0] == "a" {
		runType = "actual"
	} else if args[0] == "e" {
		runType = "example"
	}

	if len(runType) == 0 {
		fmt.Println("ERROR: unknown run type")
		return
	}

	// open the file
	file, err := os.Open(fmt.Sprintf("2026/input/day03-%s", runType))
	if err != nil {
		fmt.Printf("ERROR (open): %v\n", err)
		return
	}
	defer file.Close()

	grid := make(map[string]int)

	row := 0
	col := 0

	// scan the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		col = 0
		for _, r := range line {
			tree := 0
			if string(r) == "#" {
				tree = 1
			}
			grid[fmt.Sprintf("%d-%d", row, col)] = tree
			col++
		}
		row++
	}

	//
	//
	//

	total := 0

	for x := 0; x <= col; x++ {
		for y := 0; y <= row; y++ {
			key := fmt.Sprintf("%d-%d", x, y)
			if grid[key] == 1 {
				total += findSquares(grid, x, y, col, row)
			}
		}
	}

	fmt.Printf("Part 1: %d\n", total)

	// part 2

	total = 0

	found := map[string]bool{}

	for x := 0; x <= col; x++ {
		for y := 0; y <= row; y++ {
			key := fmt.Sprintf("%d-%d", x, y)
			if grid[key] == 1 {
				total += findAnySquares(grid, x, y, col, row, found)
			}
		}
	}

	fmt.Printf("Part 2: %d\n", total)
}


func findSquares(grid map[string]int, xOrigin int, yOrigin int, xMax int, yMax int) int {
	//originKey := fmt.Sprintf("%d-%d", xOrigin, yOrigin)
	squares := 0
	for x := xOrigin + 1; x <= xMax; x++ {
		key := fmt.Sprintf("%d-%d", x, yOrigin)
		if grid[key] == 1 {
			dist := x - xOrigin
			bRight := fmt.Sprintf("%d-%d", xOrigin, yOrigin + dist)
			bLeft := fmt.Sprintf("%d-%d", x, yOrigin + dist)

			if grid[bRight] == 1 && grid[bLeft] == 1 {
				squares++
			}
		}
	}

	return squares
}

// X---X
// -----
// -----
// -----
// X---X

// (0,0) - (4,0) -> x: 4, y: 0
// (0,4) - (4,4)

// -x-
// x-x
// -x-

// (1,0) + (0,1) --> xd: 1 , yd: 1
// (2,1)|(1,2)

// same idea, except any two points can be a side of a square, so we have to iterate the full grid
func findAnySquares(grid map[string]int, xOrigin int, yOrigin int, xMax int, yMax int, found map[string]bool) int {
	squares := 0
	for y := yOrigin; y <= yMax; y++ {
		for x := 0; x <= xMax; x++ {
			if x == xOrigin && y == yOrigin {
				continue
			}

			key := fmt.Sprintf("%d-%d", x, y)
			if grid[key] == 1 {
				xDist := x - xOrigin
				yDist := y - yOrigin

				pt1 := fmt.Sprintf("%d-%d", xOrigin - yDist, yOrigin + xDist)
				pt2 := fmt.Sprintf("%d-%d", x - yDist, y + xDist)

				corners := []string{
					pt1,
					pt2,
					key,
					fmt.Sprintf("%d-%d", xOrigin, yOrigin),
				}

				slices.Sort(corners)
				corners = slices.Compact(corners)
				if len(corners) != 4 {
					continue
				}

				fkey := strings.Join(corners, "-")
				if _, ok := found[fkey]; ok {
					continue
				}

				if g, ok := grid[pt1]; !ok || g != 1 {
					continue
				}
				if g, ok := grid[pt2]; !ok || g != 1 {
					continue
				}

				squares++
				found[fkey] = true
			}
		}
	}

	return squares
}
