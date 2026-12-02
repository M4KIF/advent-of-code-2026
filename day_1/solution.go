package day_1

import (
	"fmt"
	"jk/aoc-26/helpers/input/paths"
	read "jk/aoc-26/helpers/input/reading"
	"slices"
)

type Day_1 struct {
}

func NewDay_1() Day_1 {
	return Day_1{}
}

type Pair struct {
	first  int
	second int
}

func (p Pair) Compare(o Pair) int {
	return 0
}

func common() []*Pair {
	i := read.NewInput(paths.Workdir("day_1/input/first.txt"))
	list := i.OutputIntList()

	a := []*Pair{}
	m := map[int]*Pair{}

	for _, value := range list {
		v, ok := m[value]
		if !ok {
			p := &Pair{first: value, second: 1}
			m[value] = p
			a = append(a, p)
		} else {
			v.second = v.second + 1
		}
	}

	return a
}

func (d Day_1) First() string {

	entries := common()

	slices.SortFunc(entries, func(a *Pair, b *Pair) int {
		return b.second - a.second
	})

	//fmt.Printf("%d %d %d", a[0].first, a[1].first, a[2].first)
	return fmt.Sprintf("End result is %d", entries[0].first*entries[1].first*entries[2].first)
}

func (d Day_1) Second() string {
	entries := common()

	slices.SortFunc(entries, func(a *Pair, b *Pair) int {
		return a.second - b.second
	})

	//fmt.Printf("%d %d %d", entries[0].first, entries[1].first, entries[2].first)
	return fmt.Sprintf("End result is %d", entries[0].first*entries[1].first*entries[2].first)
}
