package main

import (
	"bufio"
	"fmt"
	"os"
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
	file, err := os.Open(fmt.Sprintf("2026/input/day05-%s", runType))
	if err != nil {
		fmt.Printf("ERROR (open): %v\n", err)
		return
	}
	defer file.Close()

	buttons := []Instruction{}

	// scan the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		r := strings.Split(line, " ")
		for _, b := range r {
			b = b[1:len(b) - 1]

			var instr Instruction

			if string(b[0]) == "*" {
				val, _ := strconv.Atoi(b[1:])
				instr = new(Multiply{ num: val })
			} else if string(b[0]) == "/" {
				val, _ := strconv.Atoi(b[1:])
				instr = new(Divide{ num: val })
			} else if strings.Contains(b, "->") {
				p := strings.Split(b, "->")
				fval, _ := strconv.Atoi(p[0])
				rval, _ := strconv.Atoi(p[1])
				instr = new(Replace{ find: fval, repl: rval })
			} else if b == "oct" {
				instr = new(Octal{})
			} else if b == "bksp" {
				instr = new(Backspace{})
			} else {
				val, _ := strconv.Atoi(b)
				instr = new(Append{ num: val })
			}

			buttons = append(buttons, instr)
		}
	}

	//
	//
	//

	// the only buttons you can press first to get a new number are:
	// append > 0
	// replace 0 -> X
	firstPress := []int{}

	for i, button := range buttons {
		iType := getInstructionType(button)

		if iType == "Append" && button.(*Append).num != 0 {
			firstPress = append(firstPress, i)
		} else if iType == "Replace" && button.(*Replace).find == 0 {
			firstPress = append(firstPress, i)
		}
	}

	values := map[string]bool{}

	for _, b_num := range firstPress {
		sequence(0, buttons, b_num, 0, values)
	}

	total := 0
	for k, _ := range values {
		s, _ := strconv.Atoi(k)
		total += s
	}

	fmt.Printf("Part 1: %d\n", total)

	// reset for part 2

	values = map[string]bool{}
	total = 0

	for _, b_num := range firstPress {
		sequence2(0, buttons, b_num, 0, values)
	}

	for k, _ := range values {
		s, _ := strconv.Atoi(k)
		total += s
	}

	fmt.Printf("Part 2: %d\n", total)
}

func sequence(value int, buttons []Instruction, press int, presses int, values map[string]bool) {
	if presses >= 3 {
		values[fmt.Sprintf("%d", value)] = true // this is so dumb
		return
	}

	value = buttons[press].Exec(value)
	presses++

	for i := range buttons {
		sequence(value, buttons, i, presses, values)
	}
}

func sequence2(value int, buttons []Instruction, press int, presses int, values map[string]bool) {
	newvalue := buttons[press].Exec(value)
	strnew := fmt.Sprintf("%d", newvalue)

	if len(strnew) > 4 {
		return
	}

	if _, ok := values[strnew]; ok {
		return
	}

	if value == newvalue {
		return
	}

	values[strnew] = true
	
	presses++

	for i := range buttons {
		sequence2(newvalue, buttons, i, presses, values)
	}
}

func getInstructionType(i Instruction) string {
	switch i.(type) {
		case *Append:
			return "Append"
		case *Multiply:
			return "Multiply"
		case *Divide:
			return "Divide"
		case *Replace:
			return "Replace"
		case *Octal:
			return "Octal"
		case *Backspace:
			return "Backspace"
	}

	return "Unknown"
}

type Instruction interface {
	Exec(int) int
}

type Append struct {
	num int
}

func (a *Append) Exec(current int) int {
	s := fmt.Sprintf("%d%d", current, a.num)
	r, _ := strconv.Atoi(s)
	return r
}

type Multiply struct {
	num int
}

func (m *Multiply) Exec(current int) int {
	return current * m.num
}

type Divide struct {
	num int
}

func (d *Divide) Exec(current int) int {
	return current / d.num
}

type Replace struct {
	find int
	repl int
}

func (r *Replace) Exec(current int) int {
	s := fmt.Sprintf("%d", current)
	s = strings.ReplaceAll(s, fmt.Sprintf("%d", r.find), fmt.Sprintf("%d", r.repl))
	c, _ := strconv.Atoi(s)
	return c
}

type Octal struct {
}

func (o *Octal) Exec(current int) int {
	s := fmt.Sprintf("%o", current)
	r, _ := strconv.Atoi(s)
	return r
}

type Backspace struct {
}

func (b *Backspace) Exec(current int) int {
	s := fmt.Sprintf("%d", current)
	if len(s) == 1 {
		return 0
	}
	s = s[:len(s) - 1]
	r, _ := strconv.Atoi(s)
	return r
}
