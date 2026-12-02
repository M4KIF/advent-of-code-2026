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

func TestOutputIntPerLineEmptyInput(t *testing.T) {
	i := NewInput(testDataPath("int_per_line_empty.txt"))
	out := i.OutputIntList()
	assert.Empty(t, out)
}

func TestOutputIntPerLineInput(t *testing.T) {
	i := NewInput(testDataPath("int_per_line.txt"))
	out := i.OutputIntList()
	assert.Equal(t, 3, len(out))
}

func TestOutputStrOneLineInput(t *testing.T) {
	i := NewInput(testDataPath("str_one_line.txt"))
	out := i.OutputStrList()
	assert.Equal(t, 1, len(out))
	assert.Equal(t, "jajkojajko", out[0])
}

func TestOutputStrTenLineInput(t *testing.T) {
	i := NewInput(testDataPath("str_ten_lines.txt"))
	out := i.OutputStrList()
	assert.Equal(t, 10, len(out))
	assert.Contains(t, out[9], "#!@#")
}

func TestOutputStrEmptyLineInput(t *testing.T) {
	i := NewInput(testDataPath("str_empty.txt"))
	out := i.OutputStrList()
	assert.Empty(t, out)
}
