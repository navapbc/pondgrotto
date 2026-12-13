package util

import "strings"

func Replace(s string, d map[string]string) string {
	pairs := make([]string, 0)
	for k, v := range d {
		pairs = append(pairs, "{{"+k+"}}")
		pairs = append(pairs, v)
	}
	r := strings.NewReplacer(pairs...)
	return r.Replace(s)
}
