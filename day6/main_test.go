package day6

import (
	"image"
	"testing"
)

const example = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

func TestMiddleLight(t *testing.T) {
	for _, input := range []string{example, example + "\n8-7,6,3"} {
		if got := middleLight(readConnections(input)); got != 6 {
			t.Errorf("middle light = %d, want 6", got)
		}
	}
}

func TestLocateLight(t *testing.T) {
	anchors := [3]image.Point{image.Pt(11, 20), image.Pt(10, 22), image.Pt(12, 20)}
	if got, want := locateLight(readConnections(example), anchors, 7), image.Pt(12, 22); got != want {
		t.Errorf("light 7 is at %v, want %v", got, want)
	}
}
