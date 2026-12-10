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
	file, err := os.Open(fmt.Sprintf("2026/input/day09-%s", runType))
	if err != nil {
		fmt.Printf("ERROR (open): %v\n", err)
		return
	}
	defer file.Close()

	total := 0

	grid := [][]Trace{}

	// scan the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		runes := []rune(line)

		gridLine := []Trace{}

		for _, r := range runes {
			t := new(Trace{ code: r })
			gridLine = append(gridLine, *t)
		}

		grid = append(grid, gridLine)
	}

	//
	//
	//

	width := len(grid[0])
	height := len(grid)

	// fill out the data in the grid
	for y, row := range grid {
		for x, t := range row {
			t.x = x
			t.y = y

			if t.code == '#' {
				continue
			}

			if t.code == '.' {
				// corners
				if x == 0 && y == 0 {
					t.code = 'F'
				} else if x == 0 && y == height - 1 {
					t.code = 'L'
				} else if x == width - 1 && y == 0 {
					t.code = '7'
				} else if x == width - 1 && y == height - 1 {
					t.code = 'J'
				}

				for yd := -1; yd <= 1; yd++ {
					for xd := -1; xd <= 1; xd++ {
						if xd == 0 && yd == 0 {
							xPos := x + xPos
							yPos := y + yPos

							if xPos < 0 {
							}
							if xPos >= width {
							}
							if yPos < 0 {
							}
							if yPos >= height {
							}


						}
					}
				}
			}
			
			if t.code == '|' {
				t.c = []rune{ 'u', 'd' }
			} else if t.code == '-' {
				t.c = []rune{ 'l', 'l' }
			} else if t.code == 'F' {
				t.c = []rune{ 'r', 'd' }
			} else if t.code == '7' {
				t.c = []rune{ 'l', 'd' }
			} else if t.code == 'L' {
				t.c = []rune{ 'u', 'r' }
			} else if t.code == 'J' {
				t.c = []rune{ 'u', 'l' }
			}

			grid[y][x] = t
		}
	}

	//fmt.Println(grid)

	printGrid(grid)

	fmt.Printf("Part 1: %d\n", total)

	fmt.Printf("Part 2: %d\n", total)
}

func printGrid(grid [][]Trace) {
	for _, row := range grid {
		for _, t := range row {
			fmt.Printf("%s", string(t.code))
		}
		fmt.Printf("\n")
	}
}


type Trace struct {
	x int
	y int
	c []rune
	code rune
}
