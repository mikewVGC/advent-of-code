package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
	"strconv"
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
	file, err := os.Open(fmt.Sprintf("2026/input/day08-%s", runType))
	if err != nil {
		fmt.Printf("ERROR (open): %v\n", err)
		return
	}
	defer file.Close()

	pwseed := ""
	pwstart := 0
	pwlength := 0

	// scan the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		split := strings.Split(line, " ")
		num, _ := strconv.Atoi(split[len(split) - 1])

		if strings.HasPrefix(line, "Seed: ") {
			pwseed = split[len(split) - 1]
		}
		if strings.HasPrefix(line, "Password start: ") {
			pwstart = num
		}
		if strings.HasPrefix(line, "Password length: ") {
			pwlength = num
		}
	}

	password := makePassword(pwseed, pwstart, pwlength)

	fmt.Printf("Part 1: %s\n", password)

	// lol this won't work ofc
	//password = makePassword(pwseed, pwstart + 100000000000000, pwlength)


	// 


	fmt.Printf("Part 2: %s\n", password)
}

func makePassword(pwseed string, pwstart int, pwlength int) string {

	// 1 abcde[0:1] = a
	// 2 abcdea[1:2] = bc -> cb
	// 3 abcdeabc[2:5] = cde -> edc
	// 4 abcdeabccde[3:7]

	hash := pwseed
	pass := 0
	pend := 1
	for {
		if len(hash) >= pwstart + pwlength {
			break
		}

		hash = fmt.Sprintf("%s%s", hash, revStr(hash[pass:pend]))
		//fmt.Println(hash)
		//fmt.Printf("%d:%d -> %s\n", pass, pend, hash[pass:pend])

		pass++
		pend = pass + pass + 1
	}

	return hash[pwstart - 1:pwstart - 1 + pwlength]
}

func revStr(s string) string {
	r := []rune(s)
	slices.Reverse(r)
	return string(r)
}

// correct:
// abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc

// abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc

