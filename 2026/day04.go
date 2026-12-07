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
	file, err := os.Open(fmt.Sprintf("2026/input/day04-%s", runType))
	if err != nil {
		fmt.Printf("ERROR (open): %v\n", err)
		return
	}
	defer file.Close()

	total := 0

	// scan the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		barcode := scanner.Text()

		pattern := smallestPattern(barcode)

		total += len(pattern)
	}

	//
	//
	//

	fmt.Printf("Part 1: %d\n", total)
}


// find the smallest pattern for the barcode
func smallestPattern(sequence string) string {
	
}
