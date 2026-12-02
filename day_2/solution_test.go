package day_2

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Second_Example_rybryb(t *testing.T) {
	result := solve([]string{"rybryb"})
	assert.Equal(t, result, strconv.Itoa(32))
}

func Test_Second_Example_vrvbvg(t *testing.T) {
	result := solve([]string{"vrvbvg"})
	assert.Equal(t, result, strconv.Itoa(33))
}

func Test_Second_Example_groovyyoyo(t *testing.T) {
	result := solve([]string{"groovyyoyo"})
	assert.Equal(t, result, strconv.Itoa(55))
}

func Test_Second_Example_roygbvroygbvroygbv(t *testing.T) {
	result := solve([]string{"roygbvroygbvroygbv"})
	assert.Equal(t, result, strconv.Itoa(103))
}
