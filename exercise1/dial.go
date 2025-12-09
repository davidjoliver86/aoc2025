package main

import (
	"strconv"
)

type Dial struct {
	value       int
	size        int
	zeroesTotal int
	zeroesEnd   int
}

func NewDial(start int, size int) *Dial {
	dial := Dial{
		value:       start,
		size:        size,
		zeroesTotal: 0,
		zeroesEnd:   0,
	}
	return &dial
}

func (d *Dial) Value() int {
	return d.value
}

func (d *Dial) ZeroesEnd() int {
	return d.zeroesEnd
}

func (d *Dial) ZeroesTotal() int {
	return d.zeroesTotal
}

func (d *Dial) Move(amount int) {
	before := d.value
	after := d.value + amount

	zeroes := (after / d.size) - (before / d.size)
	if zeroes < 0 {
		zeroes *= -1
	}
	if (before > 0 && after < 0) || (after > 0 && before < 0) {
		zeroes += 1
	}
	d.value = after % d.size
	if d.value < 0 {
		d.value = d.size + d.value
	}
	d.zeroesTotal += zeroes
	if d.value == 0 {
		d.zeroesEnd += 1
		if zeroes == 0 {
			d.zeroesTotal += 1
		}
	}
}

func (d *Dial) ReadInstruction(instruction string) {
	direction := instruction[0]
	amount, err := strconv.Atoi(instruction[1:])
	if err != nil {
		panic("bad")
	}
	if direction == 'L' {
		d.Move(-1 * amount)
	}
	if direction == 'R' {
		d.Move(amount)
	}
}
