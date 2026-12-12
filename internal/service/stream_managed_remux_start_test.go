package service

import "testing"

func TestNormalizeRemuxStart(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "zero", in: "0", want: ""},
		{name: "too_small", in: "0.4", want: ""},
		{name: "negative", in: "-12", want: ""},
		{name: "not_a_number", in: "abc", want: ""},
		{name: "nan", in: "NaN", want: ""},
		{name: "inf", in: "Inf", want: ""},
		{name: "seconds", in: "600", want: "600.000"},
		{name: "fraction", in: "90.5", want: "90.500"},
		{name: "trimmed", in: " 3600 ", want: "3600.000"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := normalizeRemuxStart(c.in); got != c.want {
				t.Fatalf("normalizeRemuxStart(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
