package read

import (
	"log"
	"os"
	"path"
	"reflect"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

func testDataPath(filename string) string {
	wd, _ := os.Getwd()
	p := path.Join(wd, "test-data", filename)
	log.Printf("Path used %s : %s", p, runtime.FuncForPC(reflect.ValueOf(p).Pointer()).Name())
	return p
}

func TestIntPerLineEmptyInput(t *testing.T) {
	i := NewInput(testDataPath("int_per_line_empty.txt"))
	out := i.OutputIntList()
	assert.Empty(t, out)
}

func TestIntPerLineInput(t *testing.T) {
	i := NewInput(testDataPath("int_per_line.txt"))
	out := i.OutputIntList()
	assert.Equal(t, 3, len(out))
}
