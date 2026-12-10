package main

import (
	"bufio"
	"fmt"
	"os"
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

		sequences := getSequences(barcode)

		fmt.Printf("%s - %v\n", barcode, sequences)

		runes := []rune(barcode)

		fmt.Printf("%s - ", barcode)

		seen := map[rune]bool{}

		t := 0
		for _, r := range runes {
			if r == '?' {
				continue
			}

			seq, _ := sequences[r]

			for _, s := range seq {
				if _, ok := seen[s]; ok {
					continue
				}

				seen[s] = true

				s2, _ := sequences[s]
				fmt.Printf("%v ", s2)
			}
		}

		fmt.Printf("\n")

		total += t
	}

	//
	//
	//

	fmt.Printf("Part 1: %d\n", total)

	fmt.Printf("Part 2: %d\n", total)
}

func getSequences(sequence string) map[rune][]rune {
	// rgbrgbrgbr
	// r -> g
	// g -> b
	// b -> r

	sequences := map[rune][]rune{}

	runes := []rune(sequence)

	for i, r := range runes {
		if r == '?' {
			//continue
		}
		if _, ok := sequences[r]; !ok {
			sequences[r] = []rune{}
		}
		if len(runes) > i + 1 {
			sequences[r] = append(sequences[r], runes[i + 1])
			seq := sequences[r]
			slices.Sort(seq)
			seq = slices.Compact(seq)
			// seq = slices.DeleteFunc(seq, func(rr rune) bool {
			// 	return rr == '?'
			// })
			sequences[r] = seq
		}
	}

	return sequences
}

