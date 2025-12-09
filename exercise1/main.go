package main

import (
	"fmt"

	"github.com/davidjoliver86/aoc2025/utils"
)

func main() {
	d := NewDial(50, 100)

	sc := utils.Lines("resources/input.txt")
	for sc.Scan() {
		d.ReadInstruction(sc.Text())
	}
	fmt.Println(d.ZeroesEnd())
	fmt.Println(d.ZeroesTotal())
}
