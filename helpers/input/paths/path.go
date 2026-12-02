package paths

import (
	"os"
	"path"
)

func Workdir(filename string) string {
	wd, _ := os.Getwd()
	return path.Join(wd, filename)
}
