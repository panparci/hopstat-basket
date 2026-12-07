package httpapi

import "testing"

func TestSearchTokens(t *testing.T) {
	got := searchTokens("  Elang,  vs  Garuda  ")
	if len(got) != 3 || got[0] != "elang" || got[1] != "vs" || got[2] != "garuda" {
		t.Fatalf("got %#v", got)
	}
	if len(searchTokens("a")) != 0 {
		t.Fatal("single rune dropped")
	}
	if len(searchTokens("")) != 0 {
		t.Fatal("empty")
	}
	if p := likePattern(`a%b_c\d`); p != `%a\%b\_c\\d%` {
		t.Fatalf("escape %q", p)
	}
}
