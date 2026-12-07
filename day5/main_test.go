package day5

import "testing"

func TestSumReachable(t *testing.T) {
	const buttons = "[9] [*9] [/2] [1->9] [oct] [bksp]"
	if got := sumReachable(buttons, 3, 0); got != "4268" {
		t.Errorf("part 1: got %s, want 4268", got)
	}
	if got := sumReachable(buttons, 0, 4); got != "35332647" {
		t.Errorf("part 2: got %s, want 35332647", got)
	}
}
