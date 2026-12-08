package day7

import "testing"

func TestLocate(t *testing.T) {
	const example = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

	for _, input := range []string{example, example + "\nG is at 1,1"} {
		if got := locate(input, "SHOVEL").String(); got != "10185,13797" {
			t.Errorf("example: got %s, want 10185,13797", got)
		}
	}

	const midpoints = `A is at -1,0
B is at 0,1
M is between A and B
SHOVEL is between M and A`

	if got := locate(midpoints, "SHOVEL").String(); got != "-3/4,1/4" {
		t.Errorf("nested midpoints: got %s, want -3/4,1/4", got)
	}
}

func TestLocateXFromMidpoints(t *testing.T) {
	const instructions = `A is at 6,8
B is at 10,12
C is at 8,10
A is between X and Y
B is between X and Z
C is between Y and Z
OTHER is between X and UNKNOWN`

	if got := locate(instructions, "X").String(); got != "8,10" {
		t.Errorf("X: got %s, want 8,10", got)
	}
}
