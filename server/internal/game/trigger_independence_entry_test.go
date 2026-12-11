package game

import (
	"testing"

	"github.com/google/uuid"
)

// trigger_independence_entry_test.go — the entry facts a landfall row's
// declared filter is answered from (ADR 0018's amendment of 2026-12-11,
// #3556).

func TestBatchEntriesAnswerALandfallFilter(t *testing.T) {
	me, opp := uuid.New(), uuid.New()
	nonland := func(p uuid.UUID) footprintEntry { return footprintEntry{controller: p, nonland: true} }
	maybeLand := func(p uuid.UUID) footprintEntry { return footprintEntry{controller: p} }
	for _, c := range []struct {
		name        string
		b           batchEntries
		underOnly   bool
		typesChange bool
		want        bool
	}{
		{"nothing enters", batchEntries{}, true, false, false},
		{"my nonland token", batchEntries{entries: []footprintEntry{nonland(me)}}, true, false, false},
		{"an opponent's nonland token, any controller", batchEntries{entries: []footprintEntry{nonland(opp)}}, false, false, false},
		{"a token that may be a land, under me", batchEntries{entries: []footprintEntry{maybeLand(me)}}, true, false, true},
		{"a token that may be a land, under an opponent, you control", batchEntries{entries: []footprintEntry{maybeLand(opp)}}, true, false, false},
		{"a token that may be a land, under an opponent, any controller", batchEntries{entries: []footprintEntry{maybeLand(opp)}}, false, false, true},
		{"my nonland token beside a type-changing static", batchEntries{entries: []footprintEntry{nonland(me)}}, true, true, true},
		{"an entry no footprint describes", batchEntries{unknown: true}, true, false, true},
	} {
		if got := c.b.mayLetALandEnter(me, c.underOnly, c.typesChange); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestATokenFootprintKnowsANonlandTemplate(t *testing.T) {
	for _, c := range []struct {
		typeLine string
		want     bool
	}{
		{"Token Artifact — Treasure", true},
		{"Token Creature — Saproling", true},
		{"Token Land — Forest", false},
		{"Token Artifact Land", false},
		{"", false},
	} {
		if got := FootprintTokenStep(FootprintCreateToken, 1, Card{TypeLine: c.typeLine}).TokenNonland; got != c.want {
			t.Errorf("%q: nonland %v, want %v", c.typeLine, got, c.want)
		}
	}
}
