package main

import (
	"jk/aoc-26/day_1"
	"jk/aoc-26/day_2"
	"log"
)

type Day interface {
	First() string
	Second() string
}

func main() {
	days := []Day{
		day_1.NewDay_1(),
		day_2.NewDay_2(),
	}

	for i, day := range days {
		log.Printf("<----------------- Day %d ---------------->\n", i+1)
		log.Printf("running first level: %s\n", day.First())
		log.Printf("running second level: %s\n", day.Second())
	}
}
