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

	fmt.Println(lights)

	fmt.Printf("start %d, target %d\n", lights[corners[0]].id, lights[corners[2]].id)

	width := walk(lights, corners[0], corners[2], []int{}, 999999999)

	fmt.Printf("width %d\n", width)

	middle := 0

	fmt.Printf("Part 1: %d\n", middle)

	fmt.Printf("Part 2: %d\n", middle)
}

func walk(lights map[int]Light, current int, target int, path []int, shortest int) int {
	if current == target {
		fmt.Printf("reached target in %d (shortest %d)\n", len(path), shortest)
		fmt.Println(path)
		if len(path) < shortest {
			return len(path)
		}

		return shortest
	}

	//fmt.Println(path)

	if len(path) >= shortest {
		return shortest
	}

	path = append(path, current)

	for _, c := range lights[current].connections {
		if slices.Contains(path, c) {
			continue
		}

		shortest = walk(lights, c, target, path, shortest)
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

