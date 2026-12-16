package main

import "testing"

func TestCount(t *testing.T) {
	titles := []string{
		normalize("Jokowi Bertemu Jokowi"),
		normalize("Presiden: \"Jokowi\"!"),
		normalize("Jokowinomics"),
	}
	term := normalize("jokowi")
	if got := countIterative(titles, term); got != 3 {
		t.Errorf("iteratif = %d, want 3", got)
	}
	if got := countRecursive(titles, term, len(titles)); got != 3 {
		t.Errorf("rekursif = %d, want 3", got)
	}
}
