package ui

import (
	"image/color"
	"strings"
	"testing"
)

func TestParseKDEAccent(t *testing.T) {
	cases := []struct {
		in   string
		want color.NRGBA
		ok   bool
	}{
		{"[Colors:Selection]\nBackgroundNormal=1,2,3\n[General]\nAccentColor=233,61,88\n", color.NRGBA{233, 61, 88, 255}, true},
		{"[Colors:Selection]\nBackgroundNormal=61,174,233\n", color.NRGBA{61, 174, 233, 255}, true},
		{"[General]\nAccentColor=#3daee9\n", color.NRGBA{0x3d, 0xae, 0xe9, 255}, true},
		{"[Other]\nAccentColor=1,2,3\n", color.NRGBA{}, false},
		{"[General]\nAccentColor=bogus\n", color.NRGBA{}, false},
	}
	for _, c := range cases {
		got, ok := ParseKDEAccent(strings.NewReader(c.in))
		if ok != c.ok || got != c.want {
			t.Errorf("%q: got %v %v", c.in, got, ok)
		}
	}
}
