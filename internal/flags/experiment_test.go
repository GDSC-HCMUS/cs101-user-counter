package flags

import (
	"reflect"
	"testing"
)

// ---------------------------------------------------------------------------
// UNIT TESTS for the small pure helpers behind targeting and event tracking.
// These are the kind of tiny, boring-but-important functions that break in
// surprising ways (blank entries, extra spaces) -- perfect unit-test material.
// ---------------------------------------------------------------------------

func TestParseList_TrimsAndDropsBlanks(t *testing.T) {
	got := parseList("  steve , amy ,, ,bob ")
	want := []string{"steve", "amy", "bob"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseList = %#v, want %#v", got, want)
	}
	// Empty input must yield an empty (non-nil) slice, never a [""] entry.
	if len(parseList("")) != 0 {
		t.Errorf("parseList(\"\") should be empty, got %#v", parseList(""))
	}
}

func TestJoinList_RoundTrips(t *testing.T) {
	if got := joinList([]string{"steve", " amy ", "", "bob"}); got != "steve,amy,bob" {
		t.Errorf("joinList = %q, want \"steve,amy,bob\"", got)
	}
}

func TestRate_HandlesZeroExposed(t *testing.T) {
	if r := rate(0, 0); r != 0 {
		t.Errorf("rate(0,0) = %v, want 0 (no divide-by-zero)", r)
	}
	if r := rate(3, 4); r != 0.75 {
		t.Errorf("rate(3,4) = %v, want 0.75", r)
	}
}
