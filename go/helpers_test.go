package main

import "testing"

func TestNormalizeForSearchDecomposedAccents(t *testing.T) {
	for _, tc := range []struct{ query, want string }{
		{"rompre el jou (d'algu\u0301)", "rompre el jou d'algu"},
		{"brac\u0327", "braç"},
	} {
		if got := normalizeForSearch(tc.query); got != tc.want {
			t.Errorf("normalizeForSearch(%+q) = %+q, want %+q", tc.query, got, tc.want)
		}
	}
}
