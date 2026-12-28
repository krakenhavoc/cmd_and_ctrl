package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_salvation_colossus_9903_test.go — #9903 (bot291,
// seed 91203 t8): Salvation Colossus's "other creatures you control get
// +2/+2 and gain indestructible until end of turn" was a closure, so beside
// Aetherstorm Roc's "pay {E}{E}: a +1/+1 counter on it, tap a creature" the
// batch asked "The game can't yet compare Salvation Colossus' trigger". It
// now declares a team pump and a grant of indestructible. Indestructible is
// read by destruction and lethal damage (CR 702.12b), so the grant is
// described only beside items that destroy nothing and deal no damage:
// beside Hellrider's damage it still asks, and beside Satya's attacking
// token copy (#8473) the order decides whether the copy is pumped.

const t9903Colossus = "8b5c6754-36bd-44ac-b0c0-5a3cd2d9f2c3"

func (b *e8489Board) colossus() uuid.UUID {
	return b.push("Salvation Colossus", "Artifact Creature — Construct", t9903Colossus, 9, 9, "flying", "vigilance", "trample")
}

func TestSalvationColossusDeclaresItsSteps(t *testing.T) {
	rows := game.CatalogTriggers(t9903Colossus)
	if len(rows) != 1 {
		t.Fatalf("%d rows, want 1", len(rows))
	}
	var kinds []game.FootprintKind
	for _, s := range rows[0].Footprint {
		kinds = append(kinds, s.Kind)
	}
	if len(kinds) != 2 || kinds[0] != game.FootprintPumpEachCreature || kinds[1] != game.FootprintKeywordsOnYourCreatures {
		t.Fatalf("footprint kinds %v, want a team pump and a keyword grant", kinds)
	}
}

// Seed 91203 t8: the Colossus and the Roc attack, and the Roc pays {E}{E}
// to put a counter on itself and tap the opponent's Bear.
func TestSalvationColossusBesideAetherstormRocDoesNotAsk(t *testing.T) {
	b := e8489New(t, 2)
	col, roc := b.colossus(), b.roc()
	if c := b.attack(t, []uuid.UUID{b.bear}, col, roc); c != nil {
		t.Fatalf("Salvation Colossus beside Aetherstorm Roc asked: %q", c.TriggerOrderWhy)
	}
	b.settle(t)
	r := effectstest.LayeredCard(t, b.g, roc)
	if got := r.Counters[game.CounterPlusOne]; got != 1 {
		t.Errorf("%d +1/+1 counters on the Roc, want 1", got)
	}
	if p := effectstest.EffectivePowerWithCounters(t, b.g, roc); p != 6 {
		t.Errorf("the Roc's power is %d, want 6 (3, a counter, +2)", p)
	}
	if !game.HasKeyword(&r, "indestructible") {
		t.Error("the Roc did not gain indestructible")
	}
	c := effectstest.LayeredCard(t, b.g, col)
	if p := effectstest.EffectivePowerWithCounters(t, b.g, col); p != 9 || game.HasKeyword(&c, "indestructible") {
		t.Errorf("the Colossus pumped itself: power %d, indestructible=%v", p, game.HasKeyword(&c, "indestructible"))
	}
	if !effectstest.LayeredCard(t, b.g, b.bear).Tapped {
		t.Error("the Bear was not tapped")
	}
}

// Hellrider's damage is read by nothing indestructible changes here, but a
// grant of indestructible is described only beside items that deal no
// damage, so the batch still asks.
func TestSalvationColossusBesideDamageStillAsks(t *testing.T) {
	b := e8489New(t, 0)
	col := b.colossus()
	hr := b.push("Hellrider", "Creature — Devil", i7754Hellrider, 3, 3, "haste")
	if c := b.attack(t, nil, col, hr); c == nil {
		t.Fatal("Salvation Colossus beside Hellrider's damage did not ask")
	}
}

// #8473: Satya's token copy enters attacking. Resolved after the Colossus
// it is not pumped; before, it is. The batch must ask.
func TestSalvationColossusBesideSatyasCopyStillAsks(t *testing.T) {
	b := e8489New(t, 0)
	col := b.colossus()
	satya := b.satya()
	roc := b.roc()
	if c := b.attack(t, []uuid.UUID{roc}, col, satya); c == nil {
		t.Fatal("Salvation Colossus beside Satya's attacking token copy did not ask")
	}
}
