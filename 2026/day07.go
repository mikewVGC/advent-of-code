package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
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
	file, err := os.Open(fmt.Sprintf("2026/input/day07-%s", runType))
	if err != nil {
		fmt.Printf("ERROR (open): %v\n", err)
		return
	}
	defer file.Close()


	// regexps
	var atRe = regexp.MustCompile(`^([A-Z]+) is at ([0-9]+),([0-9]+)$`)
	var isRe = regexp.MustCompile(`^([A-Z]+) is ([+-][0-9]+),([+-][0-9]+) from ([A-Z]+)$`)
	var btRe = regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)

	instructions := map[string]*Instruction{}

	// scan the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		subject := ""
		xPos := -1
		yPos := -1

		between := []string{}

		var distance *Distance

		if match := atRe.FindStringSubmatch(line); len(match) > 0 {
			subject = match[1]
			xPos, _ = strconv.Atoi(match[2])
			yPos, _ = strconv.Atoi(match[3])
		} else if match := isRe.FindStringSubmatch(line); len(match) > 0 {
			subject = match[1]
			xD, _ := strconv.Atoi(match[2])
			yD, _ := strconv.Atoi(match[3])
			from := match[4]
			distance = &Distance{ x: xD, y: yD, from: from }
		} else if match := btRe.FindStringSubmatch(line); len(match) > 0 {
			subject = match[1]
			between = append(between, match[2], match[3])
		} else {
			fmt.Printf("ERROR: line doesn't match: %s\n", line)
		}

		if _, ok := instructions[subject]; !ok {
			instructions[subject] = new(Instruction{ name: subject, x: xPos, y: yPos })
		}

		if distance != nil {
			instructions[subject].AddDistance(*distance)
		}

		if len(between) > 0 {
			instructions[subject].betweens = append(instructions[subject].betweens, between)
		}
	}

	find("SHOVEL", instructions)

	coords := []int{ instructions["SHOVEL"].x, instructions["SHOVEL"].y }

	fmt.Printf("Part 1: %d\n", coords)

	if runType == "actual" {

		// relevant
		// PHP is between X and FQKVDM
		// FQKVDM is between QHTF and C
		// QHTF is +151,-213 from TQMJ
		// BFQJQK is between RRV and TQMJ
		// etc

		findReverse("X", instructions)

		//coords[0] = instructions["X"].x
		//coords[1] = instructions["X"].y

		fmt.Printf("Part 2: %d\n", coords)
	}
}

func find(name string, instructions map[string]*Instruction) {
	item, ok := instructions[name]

	if !ok {
		instructions[name] = new(Instruction{ name: name, x: -1, y: -1 })	
		item, _ = instructions[name]
	}

	//fmt.Printf("Looking for %s\n", name)

	if item.Known() {
		fmt.Printf("Already known!\n")
		return
	}

	if len(item.distances) > 0 {
		for _, dist := range item.distances {
			from, _ := instructions[dist.from]
			if !from.Known() {
				find(from.name, instructions)
			}

			//fmt.Printf("[%s] FOUND FROM %s\n", name, from.name)
			item.x = from.x + dist.x
			item.y = from.y + dist.y
			instructions[name] = item
			return
		}
	}

	if len(item.betweens) > 0 {
		for _, between := range item.betweens {
			bt1, ok1 := instructions[between[0]]
			bt2, ok2 := instructions[between[1]]

			if !ok1 {
				instructions[between[0]] = new(Instruction{ name: name, x: -1, y: -1 })
				bt1, _ = instructions[between[0]]
			}
			if !ok2 {
				instructions[between[1]] = new(Instruction{ name: name, x: -1, y: -1 })
				bt2, _ = instructions[between[1]]
			}

			if !bt1.Known() {
				find(bt1.name, instructions)
				bt1, _ = instructions[between[0]]
			}
			if !bt2.Known() {
				find(bt2.name, instructions)
				bt2, _ = instructions[between[1]]
			}

			if bt1.Known() && bt2.Known() {
				//fmt.Printf("[%s] FOUND BETWEEN %s & %s\n", name, bt1.name, bt2.name)
				item.x = (bt1.x + bt2.x) / 2
				item.y = (bt1.y + bt2.y) / 2
				instructions[name] = item
				return
			}
		}
	}

	return
}

// not sure if I'm on the right track here but it feels sort of right?
func findReverse(name string, instructions map[string]*Instruction) {
	_, ok := instructions[name]

	if !ok {
		// create the instruction if it's missing
		instructions[name] = new(Instruction{ name: name, x: -1, y: -1 })	
	}

	refs := []string{}

	// find any instructions that reference this one
	for _, instr := range instructions {
		if len(instr.distances) > 0 {
			for _, dist := range instr.distances {
				if dist.from == name {
					refs = append(refs, instr.name)
				}
			}
		}
		if len(instr.betweens) > 0 {
			for _, bt := range instr.betweens {
				if bt[0] == name || bt[1] == name {
					refs = append(refs, instr.name)
				}
			}
		}
	}

	if len(refs) == 0 {
		fmt.Println(instructions[name])
	}

	// nothing refs this... that might mean something?
	/*
	if len(refs) == 0 && ok {
		for _, bt := range instructions[name].betweens {
			if _, ok1 := instructions[bt[0]]; !ok1 {
				findReverse(bt[0], instructions)
			}
			if _, ok2 := instructions[bt[1]]; !ok2 {
				findReverse(bt[1], instructions)
			}
		}
	}
	*/

	for _, ref := range refs {
		//findReverse(ref, instructions)
		if r, o := instructions[ref]; o {
			fmt.Printf("existing ref %s -- %v\n", r.name, r)

			for _, bb := range r.betweens {
				for _, b := range bb {
					if b == "X" {
						continue
					}
					findReverse(b, instructions)
				}
			}

		} else {
			fmt.Printf("ref doesn't exist %s\n", r.name)
		}
	}
}

type Instruction struct {
	name string
	x int
	y int
	distances []Distance
	betweens [][]string
}

func (i *Instruction) AddDistance(dist Distance) {
	i.distances = append(i.distances, dist)
}

func (i *Instruction) Known() bool {
	return i.x >= 0 && i.y >= 0
}

type Distance struct {
	x int
	y int
	from string
}
