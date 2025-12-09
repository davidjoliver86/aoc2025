package utils

import (
	"bufio"
	"os"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func Lines(path string) *bufio.Scanner {
	fp, err := os.Open(path)
	check(err)

	scanner := bufio.NewScanner(fp)
	return scanner
}
