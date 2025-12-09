package main

import (
	"testing"

	"github.com/davidjoliver86/aoc2025/utils"
)

func TestDial(t *testing.T) {
	d := NewDial(0, 10)
	if d.Value() != 0 {
		t.Errorf("d.Value() = %d, expected %d", d.Value(), 0)
	}
}

func TestDialInitialValue(t *testing.T) {
	d := NewDial(5, 10)
	if d.Value() != 5 {
		t.Errorf("d.Value() = %d, expected %d", d.Value(), 0)
	}
}

func TestDialIncrement(t *testing.T) {
	d := NewDial(0, 10)
	d.ReadInstruction("R5")
	want := 5
	if !(want == d.Value()) {
		t.Errorf("d.Value() = %d, expected %d", d.Value(), want)
	}
}

func TestDialDecremene(t *testing.T) {
	d := NewDial(0, 10)
	d.ReadInstruction("L2")
	want := 8
	if !(want == d.Value()) {
		t.Errorf("d.Value() = %d, expected %d", d.Value(), want)
	}
}

func TestDialBigIncrement(t *testing.T) {
	d := NewDial(0, 10)
	d.ReadInstruction("R58")
	want := 8
	if !(want == d.Value()) {
		t.Errorf("d.Value() = %d, expected %d", d.Value(), want)
	}
}

func TestDialBigDecremene(t *testing.T) {
	d := NewDial(0, 10)
	d.ReadInstruction("L73")
	want := 7
	if !(want == d.Value()) {
		t.Errorf("d.Value() = %d, expected %d", d.Value(), want)
	}
}

func TestStar1(t *testing.T) {
	d := NewDial(50, 100)
	scanner := utils.Lines("resources/test.txt")
	for scanner.Scan() {
		txt := scanner.Text()
		d.ReadInstruction(txt)
	}
	want := 3
	got := d.ZeroesEnd()
	if !(want == got) {
		t.Errorf("d.ZeroesEnd() = %d, expected %d", d.ZeroesEnd(), want)
	}
}

func TestStar2(t *testing.T) {
	d := NewDial(50, 100)
	scanner := utils.Lines("resources/test.txt")
	for scanner.Scan() {
		txt := scanner.Text()
		d.ReadInstruction(txt)
	}
	want := 6
	got := d.ZeroesTotal()
	if !(want == got) {
		t.Errorf("d.ZeroesTotal() = %d, expected %d", d.ZeroesTotal(), want)
	}
}
