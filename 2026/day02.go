package main

import (
	"bufio"
	"fmt"
	"os"
	//"sort"
	//"strconv"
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
	file, err := os.Open(fmt.Sprintf("2026/input/day02-%s", runType))
	if err != nil {
		fmt.Printf("ERROR (open): %v\n", err)
		return
	}
	defer file.Close()

	var program string

	ptr := 1
	waypoints := []string{ "r", "o", "y", "g", "b", "v" }

	// scan the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		program = scanner.Text()
	}

	//
	//
	//

	// this is for part 2
	counts := map[string]int{ "r": 0, "o": 0, "y": 0, "g": 0, "b": 0, "v": 0 }

	steps := 1
	for _, c := range program {
		cur := string(c)

		// populate map for part 2
		counts[cur]++

		// part 1
		for {
			steps++
			ptr++

			if ptr >= len(waypoints) {
				ptr = 0
			}

			if waypoints[ptr] == cur {
				break
			}
		}
	}

	fmt.Printf("Part 1: %d\n", steps)

	// 
	ptr = 0
	steps = 0
	maxSteps := 6

	for {
		cur := waypoints[ptr]

		// the waypoint furthest distance is always going to be itself, if there are any
		if counts[cur] > 0 {
			steps += maxSteps
			counts[cur]--

			maxSteps = 6 // now that we're here, it's always 6 steps

		} else {
			// we're out of this waypoint, so find the next furthest (should usually be 5 away)
			for {
				if ptr == 0 {
					ptr = 5
				} else {
					ptr--
				}

				maxSteps--

				// run this loop to make sure we adjust maxSteps correctly in the event a waypoint is missing
				if counts[waypoints[ptr]] > 0 || ptr <= 0 {
					break
				}
			}

			if ptr <= 0 {
				break
			}
		}
	}

	fmt.Printf("Part 2: %d\n", steps)
}
