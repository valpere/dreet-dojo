package main

import (
	"context"
	"strings"
	"testing"

	"dreet-dojo/internal/deck"
	"dreet-dojo/internal/runner"
)

// REQ-AC-2: the starter deck holds 15 cards, each with a failing stub and a
// solution that passes under -race.
func TestStarterDeck(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the toolchain for every card")
	}
	cards, err := deck.NewLoader().LoadAll("../../decks")
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 15 {
		t.Errorf("cards = %d, want 15", len(cards))
	}
	for i, c := range cards {
		if c.SortOrder != i+1 || len(c.Hints) < 2 {
			t.Errorf("%s: order %d (want %d), %d hints", c.ID, c.SortOrder, i+1, len(c.Hints))
		}
	}
	runners, err := runner.NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	var report strings.Builder
	if code := validate(context.Background(), "../../decks", runners, &report); code != exitOK {
		t.Errorf("validate exit %d:\n%s", code, report.String())
	}
}
