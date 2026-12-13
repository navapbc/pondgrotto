package testsupport

import (
	"os"
	"path"
	"uuid"
)

func MakeTempDirs(dirs []string) map[string]string {
	res := make(map[string]string, 0)
	for _, dir := range dirs {
		path := path.Join(
			os.Getenv("HOME"),
			".pondgrotto",
			"tmp",
			dir+"-"+uuid.NewV4().String())
		os.MkdirAll(path, 0755)
		res[dir] = path
	}
	return res
}

func CleanupTempDirs(dirs map[string]string) {
	for _, path := range dirs {
		os.RemoveAll(path)
	}
}
