package main

import (
	"bufio"
	"fmt"
	"os"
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
	file, err := os.Open(fmt.Sprintf("2026/input/day10-%s", runType))
	if err != nil {
		fmt.Printf("ERROR (open): %v\n", err)
		return
	}
	defer file.Close()

	runeToType := map[rune]int{
		'.': 0,
		'@': 0,
		'#': 1,
		'S': 0,
	}

	runToScore := map[rune]int{
		'.': 9999,
		'@': 9999,
		'#': 9999,
		'S': 0,
	}

	grid := [][]Tile{}
	robots := []map[string]int{}
	lineNum := 0

	totals := []int{}

	// scan the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// this is here because I didn't realize the input was multiple maps
		// this will probably bite me for part 2...
		if len(line) == 0 {
			// fill out the data in the grid
			for y, row := range grid {
				for x, t := range row {
					t.x = x
					t.y = y
					grid[y][x] = t
				}
			}

			// build the map
			for {
				c := applyMap(grid)
				if c == 0 {
					break
				}
			}

			// total
			total := 0
			for _, robot := range robots {
				total += grid[robot["y"]][robot["x"]].s
			}

			totals = append(totals, total)

			// reset
			grid = [][]Tile{}
			robots = []map[string]int{}
			lineNum = 0

			continue
		}


		// build the grid
		runes := []rune(line)
		gridLine := []Tile{}

		for x, r := range runes {
			if r == '@' {
				robots = append(robots, map[string]int{ "x": x, "y": lineNum })
			}

			t := new(Tile{
				x: x,
				y: lineNum,
				t: runeToType[r],
				s: runToScore[r],
			})
			gridLine = append(gridLine, *t)
		}

		grid = append(grid, gridLine)

		lineNum++
	}

	//
	//
	//

	//fmt.Printf("%dx%d\n", width, height)
	
	//printGrid(grid)
	//printGridScore(grid)

	fmt.Println(totals)

	totalProd := 1
	for _, total := range totals {
		totalProd *= total
	}

	fmt.Printf("Part 1: %d\n", totalProd)

	fmt.Printf("Part 2: %d\n", totalProd)
}

func applyMap(grid [][]Tile) int {
	changes := 0

	width := len(grid[0])
	height := len(grid)

	for y, row := range grid {
		for x, tile := range row {
			if tile.t == 1 || tile.s <= 1 {
				continue
			}

			lowest := -1
			for yy := -1; yy <= 1; yy++ {
				for xx := -1; xx <= 1; xx++ {
					if xx == 0 && yy == 0 {
						continue
					}
					if xx != 0 && yy != 0 {
						continue
					}
					nX := x + xx
					nY := y + yy

					if nX >= width || nX < 0 || nY >= height || nY < 0 {
						continue
					}

					if grid[nY][nX].t == 1 {
						continue
					}

					if (grid[nY][nX].s < lowest && grid[nY][nX].s < tile.s) || lowest == -1 {
						lowest = grid[nY][nX].s
					}
				}
			}

			//printGridScore(grid)
			//fmt.Printf("\n")

			if lowest + 1 < tile.s && lowest != -1 {
				//fmt.Printf("[%d,%d] %d -> %d\n", x, y, tile.s, lowest)
				tile.s = lowest + 1
				changes++
			}

			grid[y][x] = tile
		}
	}

	return changes
}

func printGrid(grid [][]Tile) {
	for _, row := range grid {
		for _, t := range row {
			fmt.Printf("%d", t.t)
		}
		fmt.Printf("\n")
	}
}

func printGridScore(grid [][]Tile) {
	for _, row := range grid {
		for _, t := range row {
			if t.s == 9999 {
				fmt.Printf("XX ")
			} else {
				fmt.Printf("%2d ", t.s)
			}
		}
		fmt.Printf("\n")
	}
}

type Tile struct {
	x int
	y int
	t int
	s int
}
