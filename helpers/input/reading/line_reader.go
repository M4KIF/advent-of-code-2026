package read

import (
	"bufio"
	"log"
	"os"
	"runtime"
	"strconv"
	"time"
)

type Input struct {
	path  string
	lines []string
}

func NewInput(a_path string) *Input {
	i := Input{path: a_path, lines: []string{}}
	if i.read() {
		return &i
	} else {
		return nil
	}
}

func (i *Input) read() bool {
	if i.path == "" {
		return false
	}

	reader, err := os.Open(i.path)
	if err != nil {
		pc, _, _, _ := runtime.Caller(1)
		details := runtime.FuncForPC(pc)
		log.Printf("Error %s occured during opening a file %s : %s",
			err.Error(),
			time.Now().String(),
			details.Name())
		return false
	}

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		err := scanner.Err()
		if err != nil {
			pc, _, _, _ := runtime.Caller(1)
			details := runtime.FuncForPC(pc)
			log.Printf("Error %s occured during reading the file %s : %s",
				err.Error(),
				time.Now().String(),
				details.Name())
		}
		i.lines = append(i.lines, scanner.Text())
	}
	return true
}

func (i *Input) OutputIntList() []int {
	ints := []int{}
	for _, s := range i.lines {
		i, err := strconv.Atoi(s)
		if err != nil {
			pc, _, _, _ := runtime.Caller(1)
			details := runtime.FuncForPC(pc)
			log.Printf("Error %s occured during parsing ints in input %s : %s",
				err.Error(),
				time.Now().String(),
				details.Name())
			return nil
		}
		ints = append(ints, i)
	}
	return ints
}

func (i *Input) OutputStrList() []string {
	return i.lines
}
