package replay

import "testing"

func TestProbe_StatsCountsResponsesNotOnlyKeys(t *testing.T) {
	r := New()
	first := Request{Method: "GET", Path: "/first"}
	second := Request{Method: "GET", Path: "/second"}
	if err := r.Record(first, Response{Status: 0}); err != nil {
		t.Fatal(err)
	}
	if err := r.Record(second, Response{Status: 200}); err != nil {
		t.Fatal(err)
	}
	stats := r.Stats()
	if stats.Entries != 2 {
		t.Fatalf("Entries = %d, want 2", stats.Entries)
	}
	if stats.MatchKeys != 2 {
		t.Fatalf("MatchKeys = %d, want 2", stats.MatchKeys)
	}
}
