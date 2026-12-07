package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"strconv"
	"slices"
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
	file, err := os.Open(fmt.Sprintf("2026/input/day06-%s", runType))
	if err != nil {
		fmt.Printf("ERROR (open): %v\n", err)
		return
	}
	defer file.Close()

	lights := map[int]Light{}

	// scan the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		info := strings.Split(line, "-")

		lightId, _ := strconv.Atoi(info[0])

		light := new(Light{ id: lightId })

		connections := strings.Split(info[1], ",")

		for _, c := range connections {
			s, _ := strconv.Atoi(c)
			light.addConnection(s)
		}

		lights[lightId] = *light
	}

	//
	//
	//

	// flesh out the rest of the connections
	for id, light := range lights {
		for _, c := range light.connections {
			if _, ok := lights[c]; !ok {
				l := new(Light{ id: c })
				lights[c] = *l
			}

			l := lights[c]
			l.addConnection(id)
			lights[c] = l
		}
	}

	corners := []int{}	

	for _, light := range lights {
		// find corners (two connections)
		if len(light.connections) == 2 {
			corners = append(corners, light.id)
		}

		// ignore edges
		if len(light.connections) != 4 {
			continue
		}
	}

	// to find out the width of this thing:
	// * recursive walk from one of the corners until you find another corner
	// * the shortest path has to be a side

	width := walk(lights, corners[0], []int{}, 0, 999999999)

	fmt.Printf("width %d\n", width)

	middle := 0

	fmt.Printf("Part 1: %d\n", middle)

	fmt.Printf("Part 2: %d\n", middle)
}

func walk(lights map[int]Light, current int, path []int, length int, shortest int) int {
	if length > shortest {
		return shortest
	}

	path = append(path, current)
	for _, c := range lights[current].connections {
		if slices.Contains(path, c) {
			continue
		}

		fmt.Printf("%d -> %d (%d)\n", current, c, length)

		// found the corner
		if len(lights[c].connections) == 2 {
			fmt.Printf("found! [%d] | %d\n", c, length + 1)
			return length + 1
		}

		l := walk(lights, c, path, length + 1, shortest)
		if l < shortest {
			fmt.Printf("new l: %d\n", l)
			shortest = l
		}
	}

	return shortest
}

type Light struct {
	id int
	connections []int
}

func (l *Light) addConnection(light int) {
	// skip if we already added this connection
	if slices.Contains(l.connections, light) {
		return
	}

	// this is an error
	if len(l.connections) >= 4 {
		fmt.Printf("TOO MANY CONNECTIONS LIGHT %d\n", l.id)
	}

	l.connections = append(l.connections, light)
}

