package day_2

import (
	"jk/aoc-26/helpers/go/input/paths"
	read "jk/aoc-26/helpers/go/input/reading"
	"log"
	"slices"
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

func solve(list []string) string {
	mappings := map[int]int{
		'r': 6,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	charSlice := []rune(list[0])
	slices.SortFunc(charSlice, func(a rune, b rune) int {
		return mappings[int(b)] - mappings[int(a)]
	})
	//fmt.Printf("%s command\n", string(charSlice))

	path := singlePath
	traversed := 0
	for _, char := range charSlice {

		for i, dest := range path {
			if dest == char {
				if i == 0 {
					traversed += len(singlePath)
					break
				}
				traversed += i
				path = path[i:] + singlePath
			}
		}
	}
	return strconv.Itoa(traversed)
}

func (d Day_2) Second() string {
	input := read.NewInput(paths.Workdir("day_2/input/first.txt"))
	list := input.OutputStrList()

	if len(list) != 1 {
		log.Print("Went wrong on data loading")
	}
	//

	return solve(list)
}
