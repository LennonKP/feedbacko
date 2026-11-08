package main

import "testing"

func TestDemoDatabaseGuard(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"postgres://demo@127.0.0.1:55432/feedbacko_demo?sslmode=disable", true},
		{"postgres://demo@localhost/feedbacko_demo", true},
		{"", false},
		{"postgres://demo@remote.example/feedbacko_demo", false},
		{"postgres://demo@localhost/production", false},
		{"postgres://demo@localhost/feedbacko_demo?host=remote.example", false},
		{"postgres://demo@localhost/feedbacko_demo?dbname=production", false},
	}
	for _, c := range cases {
		if got := demoDatabaseAllowed(c.url); got != c.want {
			t.Errorf("demo target guard returned %v; want %v", got, c.want)
		}
	}
}
