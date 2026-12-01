package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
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
	file, err := os.Open(fmt.Sprintf("2026/input/day01-%s", runType))
	if err != nil {
		fmt.Printf("ERROR (open): %v\n", err)
		return
	}
	defer file.Close()

	counts := make(map[string]int)

	// scan the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		num := scanner.Text()
		if _, ok := counts[num]; !ok {
			counts[num] = 0
		}
		counts[num]++
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("ERROR (scanner): %v\n", err)
		return
	}

	// extract IDs
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}

	// sort by value
	sort.Slice(keys, func(i, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})

	// top 3
	tops := keys[0:3]
	total := 1
	for _, val := range tops {
		iVal, _ := strconv.Atoi(val)
		total *= iVal
	}
	fmt.Printf("Part 1: %d\n", total)

	// bottom 3
	bottoms := keys[len(keys)-3:]
	total = 1
	for _, val := range bottoms {
		iVal, _ := strconv.Atoi(val)
		total *= iVal
	}
	fmt.Printf("Part 2: %d\n", total)
}
