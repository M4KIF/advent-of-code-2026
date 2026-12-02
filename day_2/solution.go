package day_2

import (
	"fmt"
	"jk/aoc-26/helpers/input/paths"
	read "jk/aoc-26/helpers/input/reading"
	"log"
	"strconv"
)

type Day_2 struct {
}

func NewDay_2() Day_2 {
	return Day_2{}
}

const singlePath = `roygbv`

func (d Day_2) First() string {
	input := read.NewInput(paths.Workdir("day_2/input/first.txt"))
	list := input.OutputStrList()

	if len(list) != 1 {
		log.Print("Went wrong on data loading")
	}
	//
	commandSheet := list[0]

	path := singlePath
	traversed := 0
	for _, char := range commandSheet {
		fmt.Printf("%s command\n", string(char))

		for i, dest := range path {
			if dest == char && i != 0 {
				traversed += i
				path = path[i:] + singlePath
				break
			}
		}
	}
	return strconv.Itoa(traversed)
}

func (d Day_2) Second() string {
	return ""
}
