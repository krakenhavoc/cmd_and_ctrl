package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// krarks_thumb_test.go — Krark's Thumb (#6152): "If you would flip a coin,
// instead flip two coins and ignore one." The flips are random, so the
// tests flip many coins and read the rate: a kept won coin out of two is
// won three times in four, out of four fifteen times in sixteen.

const krarksThumbOracle = "a97c8482-775c-4f11-9872-25b4f9bfcb1a"

func TestKrarksThumbIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(krarksThumbOracle)
	if !ok || spec.Name != "Krark's Thumb" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// thumbOn puts a Krark's Thumb onto the battlefield under `owner`.
func thumbOn(g *game.Game, owner uuid.UUID) {
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Krark's Thumb", TypeLine: "Legendary Artifact", OracleID: krarksThumbOracle,
		Owner: owner, Controller: owner,
	})
}

func thumbFlipEvents(g *game.Game, player uuid.UUID) (heads, won, total int) {
	g.ReadSnapshot(func() {
		for _, ev := range g.EventsThisTurn() {
			if ev.Kind != game.EventFlipCoin || ev.Actor != player {
				continue
			}
			total++
			if ev.Label == "heads" {
				heads++
			}
			if ev.Won {
				won++
			}
		}
	})
	return
}

// calledWins makes one called flip of n coins and returns how many were
// won and how many flip events it emitted.
func calledWins(t *testing.T, thumbs, n int) (won, total int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for i := 0; i < thumbs; i++ {
		thumbOn(g, me.ID)
	}
	effectstest.AdvanceToMain(t, g)
	var id uuid.UUID
	g.WithWriteLock(func() { id = g.FlipCoinForEffect(game.CoinFlipSpec{Flipper: me.ID, Coins: n, Question: "call"}) })
	if err := g.ResolveCoinCall(id, me.ID, "tails"); err != nil {
		t.Fatalf("ResolveCoinCall: %v", err)
	}
	_, won, total = thumbFlipEvents(g, me.ID)
	return won, total
}

// One Thumb: each coin is two and a won one is kept, so a flip that is lost
// on one coin and won on the other is a win (3/4 of coins won). The ignored
// coin emits nothing: one event per coin the effect asked for.
func TestKrarksThumbKeepsAWonCoin(t *testing.T) {
	const n = 400
	plain, total := calledWins(t, 0, n)
	if total != n {
		t.Fatalf("%d flip events without a Thumb, want %d", total, n)
	}
	one, total := calledWins(t, 1, n)
	if total != n {
		t.Fatalf("%d flip events under one Thumb, want %d (the ignored coin emits nothing)", total, n)
	}
	if one < 260 || one > 340 {
		t.Errorf("won %d of %d under one Thumb, want about 300 (3 in 4)", one, n)
	}
	if plain < 160 || plain > 240 {
		t.Errorf("won %d of %d with no Thumb, want about 200 (the plain 50/50)", plain, n)
	}
}

// Two Thumbs compound: four coins for each, one kept (15/16 won).
func TestTwoKrarksThumbsFlipFourCoins(t *testing.T) {
	const n = 400
	two, total := calledWins(t, 2, n)
	if total != n {
		t.Fatalf("%d flip events under two Thumbs, want %d", total, n)
	}
	if two < 350 {
		t.Errorf("won %d of %d under two Thumbs, want about 375 (15 in 16)", two, n)
	}
}

// An uncalled flip keeps the face the effect wants for the flipper: heads
// unless it says otherwise (3/4 heads under one Thumb).
func TestKrarksThumbKeepsTheWantedFaceOnAnUncalledFlip(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	thumbOn(g, me.ID)
	effectstest.AdvanceToMain(t, g)
	var faces []bool
	g.WithWriteLock(func() { faces, _ = g.FlipCoinsForEffect(game.RandomDraw{Player: me.ID}, 400) })
	heads := 0
	for _, h := range faces {
		if h {
			heads++
		}
	}
	if heads < 260 || heads > 340 {
		t.Errorf("%d of 400 heads under one Thumb, want about 300", heads)
	}
	prefer := make([]bool, 400) // tails wanted on every coin
	g.WithWriteLock(func() { faces, _ = g.FlipCoinsPreferringForEffect(game.RandomDraw{Player: me.ID}, prefer) })
	tails := 0
	for _, h := range faces {
		if !h {
			tails++
		}
	}
	if tails < 260 || tails > 340 {
		t.Errorf("%d of 400 tails when tails is wanted, want about 300", tails)
	}
	if _, _, total := thumbFlipEvents(g, me.ID); total != 800 {
		t.Errorf("%d flip events, want 800 (one per coin kept)", total)
	}
}

// An opponent's Thumb changes nothing about my flips.
func TestKrarksThumbOnlyAffectsItsController(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	thumbOn(g, opp.ID)
	effectstest.AdvanceToMain(t, g)
	var id uuid.UUID
	g.WithWriteLock(func() { id = g.FlipCoinForEffect(game.CoinFlipSpec{Flipper: me.ID, Coins: 400, Question: "call"}) })
	if err := g.ResolveCoinCall(id, me.ID, "heads"); err != nil {
		t.Fatalf("ResolveCoinCall: %v", err)
	}
	if _, won, _ := thumbFlipEvents(g, me.ID); won < 160 || won > 240 {
		t.Errorf("won %d of 400 with only an opponent's Thumb, want about 200", won)
	}
}

// rakdosFlips casts Rakdos, the Showstopper for the active seat over 40
// creatures of theirs and 40 of the next seat's, with `thumbs` Krark's
// Thumbs under the caster, and counts the caster's creatures that survived
// and the opponent's that died.
//
// The flip stream is keyed by the game's key (seeded by NewCatalogGame),
// the flipper's seat and the source. A card pushed into a hand has no
// source ordinal, so the source is its instance ID: CastCatalogSpell's
// uuid.New() gave every run a different stream, and a rate bound failed
// about 1 run in 100 (#7018). A fixed ID draws the same coins on every run.
func rakdosFlips(t *testing.T, thumbs int) (survived, died int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for i := 0; i < thumbs; i++ {
		thumbOn(g, me.ID)
	}
	var mine, theirs []uuid.UUID
	for i := 0; i < 40; i++ {
		mine = append(mine, effectstest.B12Permanent(g, me.ID, "Bear", "Creature — Bear"))
		theirs = append(theirs, effectstest.B12Permanent(g, opp.ID, "Elk", "Creature — Elk"))
	}
	rakdos := uuid.MustParse("6b2f0c1e-5a0d-4e7b-9c3a-0d1e2f3a4b5c")
	me.Hand.PushTop(game.Card{
		InstanceID: rakdos, Name: "Rakdos, the Showstopper", TypeLine: "Legendary Creature — Demon",
		OracleID: "03a4b997-4738-41a9-933f-e1f765e3a75a", Owner: me.ID, Controller: me.ID,
	})
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, rakdos, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range mine {
		if effectstest.BattlefieldHas(g, id) {
			survived++
		}
	}
	for _, id := range theirs {
		if !effectstest.BattlefieldHas(g, id) {
			died++
		}
	}
	return survived, died
}

// Rakdos, the Showstopper under Krark's Thumb: the flipper keeps heads for
// their own creatures and tails for everyone else's, so far more of theirs
// survive and far more of the opponent's die than the plain 50/50. The
// same pinned stream without the Thumb is the baseline, so a Thumb that
// stopped applying fails here rather than passing on a lucky draw.
func TestKrarksThumbUnderRakdosKeepsTheFlippersPreference(t *testing.T) {
	survived, died := rakdosFlips(t, 1)
	if survived < 23 || died < 23 {
		t.Errorf("%d of 40 of mine survived and %d of 40 of theirs died, want about 30 each (3 in 4)", survived, died)
	}
	plainSurvived, plainDied := rakdosFlips(t, 0)
	if plainSurvived > 26 || plainDied > 26 {
		t.Errorf("without the Thumb %d of 40 of mine survived and %d of 40 of theirs died, want about 20 each (the plain 50/50)", plainSurvived, plainDied)
	}
	if survived <= plainSurvived || died <= plainDied {
		t.Errorf("the Thumb kept %d of mine and killed %d of theirs, no better than %d and %d without it", survived, died, plainSurvived, plainDied)
	}
}
