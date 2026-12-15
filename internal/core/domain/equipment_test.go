package domain

import (
	"slices"
	"testing"
)

func TestParseSoftware(t *testing.T) {
	got := ParseSoftware(" Docker, GCC\nPython 3,, Docker ,GCC\r\n")
	want := []string{"Docker", "GCC", "Python 3"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := ParseSoftware(""); got == nil || len(got) != 0 {
		t.Errorf("empty input must give empty non-nil slice, got %#v", got)
	}
}

func TestDescribeConfigChange(t *testing.T) {
	cases := []struct {
		name         string
		oldOS, newOS string
		oldSW, newSW []string
		want         string
	}{
		{"no change", "Windows 11", "Windows 11", []string{"A", "B"}, []string{"B", "A"}, ""},
		{"os only", "Windows 10", "Windows 11", nil, nil, "ОС: Windows 10 -> Windows 11"},
		{"os from empty", "", "MS-DOS", nil, nil, "ОС: — -> MS-DOS"},
		{"add and remove", "", "", []string{"A", "B"}, []string{"B", "C"}, "Установлено: C; Удалено: A"},
		{"everything", "X", "Y", []string{"A"}, []string{"B"}, "ОС: X -> Y; Установлено: B; Удалено: A"},
	}
	for _, c := range cases {
		if got := DescribeConfigChange(c.oldOS, c.oldSW, c.newOS, c.newSW); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
