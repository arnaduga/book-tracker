package main

import "testing"

func TestCheckDevLogin(t *testing.T) {
	cases := []struct {
		dev  bool
		url  string
		fail bool
	}{
		{true, "https://books.example.org", true},
		{true, "HTTPS://books.example.org", true},
		{true, "http://localhost:8080", false},
		{true, "", false},
		{false, "https://books.example.org", false},
	}
	for _, c := range cases {
		if err := checkDevLogin(c.dev, c.url); (err != nil) != c.fail {
			t.Errorf("checkDevLogin(%v, %q) = %v, want failure=%v", c.dev, c.url, err, c.fail)
		}
	}
}
