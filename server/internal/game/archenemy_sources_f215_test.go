package game

import (
	"encoding/json"
	"testing"
)

// archenemy_sources_f215_test.go — the engine reads GAP7 batch f215's
// schemes need: a face-up scheme's "you have hexproof" (CR 314.4), "if you
// drew a card last turn", and "your commander" wherever it is.

// A face-up scheme grants its owner a player keyword its catalog row
// declares; face down it grants nothing.
func TestAFaceUpSchemeGrantsItsPlayerKeyword(t *testing.T) {
	resolved := 0
	cards := testSchemes(12)
	g, arch := archenemyGame(t, cards, &resolved)
	top := arch.SchemeDeckCards()[len(arch.SchemeDeckCards())-1]
	withCatalogPlayerKeywords(t, func(key string) []string {
		if key == top.OracleID {
			return []string{KeywordHexproof}
		}
		return nil
	})
	has := func() bool {
		var ok bool
		g.WithWriteLock(func() { ok = g.PlayerHasKeywordLocked(arch, KeywordHexproof) })
		return ok
	}
	if has() {
		t.Fatal("a scheme in the scheme deck granted hexproof")
	}
	g.WithWriteLock(func() { g.SetSchemeInMotionForEffect(arch.ID) })
	if !has() {
		t.Fatal("the face-up scheme did not give its owner hexproof")
	}
	other := g.Seats[1-arch.Seat]
	var otherHas bool
	g.WithWriteLock(func() { otherHas = g.PlayerHasKeywordLocked(other, KeywordHexproof) })
	if otherHas {
		t.Error("another player got the scheme's keyword")
	}
}

// Player.DrewLastTurn is written for every seat as a turn ends, from that
// turn's draws, and rides the snapshot.
func TestDrewLastTurnIsRecordedForEverySeat(t *testing.T) {
	resolved := 0
	g, arch := archenemyGame(t, testSchemes(12), &resolved)
	other := g.Seats[1-arch.Seat]
	g.WithWriteLock(func() {
		if err := g.drawCardLocked(other.ID); err != nil {
			t.Fatalf("draw: %v", err)
		}
		g.DrawnThisTurn[arch.ID] = nil
		g.recordDrewLastTurnLocked()
	})
	if !g.DrewACardLastTurnForEffect(other.ID) || g.DrewACardLastTurnForEffect(arch.ID) {
		t.Fatalf("drew last turn: other %v (want true), archenemy %v (want false)",
			g.DrewACardLastTurnForEffect(other.ID), g.DrewACardLastTurnForEffect(arch.ID))
	}
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.Restore()
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if !r.DrewACardLastTurnForEffect(other.ID) || !g.Clone().DrewACardLastTurnForEffect(other.ID) {
		t.Error("DrewLastTurn did not survive a snapshot or a clone")
	}
	// The next turn with no draw clears it.
	g.WithWriteLock(func() {
		g.DrawnThisTurn = nil
		g.recordDrewLastTurnLocked()
	})
	if g.DrewACardLastTurnForEffect(other.ID) {
		t.Error("a turn with no draw left DrewLastTurn set")
	}
}

// "Your commander" is found in every zone; a token is never one.
func TestYourCommandersForEffectFindsItAnywhere(t *testing.T) {
	resolved := 0
	g, arch := archenemyGame(t, testSchemes(12), &resolved)
	var got []Card
	g.WithWriteLock(func() { got = g.YourCommandersForEffect(arch.ID) })
	n := 0
	for _, c := range arch.Command.Cards {
		if c.IsCommander {
			n++
		}
	}
	if len(got) != n || n == 0 {
		t.Fatalf("%d commanders found, want the %d in the command zone", len(got), n)
	}
}
