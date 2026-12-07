package common

import (
	"bytes"
	"encoding/xml"
	"strings"
	"testing"
)

func kindsFor(counts map[string]int, names ...string) []ChildKind {
	var ks []ChildKind
	for _, n := range names {
		n := n
		ks = append(ks, ChildKind{Name: n, Len: counts[n], Encode: func(e *xml.Encoder, i int) error {
			return e.EncodeElement("", xml.StartElement{Name: xml.Name{Local: n}})
		}})
	}
	return ks
}

func encodeNames(t *testing.T, f func(*xml.Encoder) error) string {
	t.Helper()
	var b bytes.Buffer
	e := xml.NewEncoder(&b)
	if err := f(e); err != nil {
		t.Fatal(err)
	}
	if err := e.Flush(); err != nil {
		t.Fatal(err)
	}
	s := strings.NewReplacer("></A>", "", "></B>", "", "></C>", "", "></D>", "").Replace(b.String())
	return strings.ReplaceAll(s, "<", " ")
}

func TestEncodeChildrenInPlace(t *testing.T) {
	order := ChildOrder{"A", "B", "C", "C"}
	// Two more A and one more C than recorded, and a D never recorded but listed before C.
	counts := map[string]int{"A": 3, "B": 1, "C": 3, "D": 1}
	got := encodeNames(t, func(e *xml.Encoder) error {
		return EncodeChildrenInPlace(e, order, kindsFor(counts, "A", "B", "D", "C"))
	})
	if want := " A A A B D C C C"; got != want {
		t.Errorf("in place: %q, want %q", got, want)
	}
	// EncodeChildren keeps appending, which spreads rely on for stacking order.
	got = encodeNames(t, func(e *xml.Encoder) error {
		return EncodeChildren(e, order, kindsFor(counts, "A", "B", "D", "C"))
	})
	if want := " A B C C A A D C"; got != want {
		t.Errorf("appended: %q, want %q", got, want)
	}
	// Removed children leave their recorded places unused.
	got = encodeNames(t, func(e *xml.Encoder) error {
		return EncodeChildrenInPlace(e, order, kindsFor(map[string]int{"B": 1, "C": 1}, "A", "B", "D", "C"))
	})
	if want := " B C"; got != want {
		t.Errorf("removed: %q, want %q", got, want)
	}
}
