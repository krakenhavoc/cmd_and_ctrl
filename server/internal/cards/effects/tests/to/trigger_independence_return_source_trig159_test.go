package teststo

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_return_source_trig159_test.go — trig159's audit.
// Disinformation Campaign's "whenever you surveil, return this
// enchantment to its owner's hand" was a bare closure
// (effects.ReturnThisPermanentToOwnersHand) with no footprint, so every
// surveil beside Mirko, Obsessive Theorist asked "The game can't yet
// compare Disinformation Campaign's trigger with the others" (four
// prompts in 30 games). effects.ReturnThisToHand declares the step
// (FootprintReturnSourceToHand, #8833), as Jackalope Herd's row does.

const disinformationCampaignOracle = "1dd336b0-9b13-4180-b80a-e8ba5d63d04f"

// surveilOnceWithConsider casts Consider and keeps the card on top, so
// each "whenever you surveil" row of me's triggers.
func surveilOnceWithConsider(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	for i := 0; i < 3; i++ {
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Instant"})
	}
	effectstest.CastCatalogSpell(t, g, "Consider", "Instant", effectstest.ConsiderOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SurveilChoiceFor(g, me.ID)
	if c == nil {
		t.Fatalf("no surveil prompt: %+v", g.PendingChoices)
	}
	if err := g.ResolveSurveil(c.ID, me.ID, nil, c.ScryCards); err != nil {
		t.Fatal(err)
	}
}

// The 159101 T9 / 159172 T14 batch: Disinformation Campaign's return
// beside Mirko's and Thoughtbound Phantasm's counters. Nothing the
// return does is read by a counter on another creature, so it doesn't
// ask, and every item still does what it says.
func TestDisinformationCampaignReturnBesideSurveilCountersDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.ToMain(t, g)
	campaign := effectstest.PushCatalogPermanent(g, me.ID, "Disinformation Campaign", "Enchantment", disinformationCampaignOracle, false)
	mirko := effectstest.B21Push(g, me.ID, "Mirko, Obsessive Theorist", "Legendary Creature — Vampire Detective", effectstest.OracleByName("Mirko, Obsessive Theorist"), 1, 3)
	phantasm := effectstest.B21Push(g, me.ID, "Thoughtbound Phantasm", "Creature — Spirit", effectstest.OracleByName("Thoughtbound Phantasm"), 2, 2)
	surveilOnceWithConsider(t, g, me)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if effectstest.OnBattlefieldByID(g, campaign) {
		t.Error("Disinformation Campaign is still on the battlefield")
	}
	if !effectstest.InHand(me, campaign) {
		t.Error("Disinformation Campaign isn't in its owner's hand")
	}
	for name, id := range map[string]uuid.UUID{"Mirko": mirko, "Thoughtbound Phantasm": phantasm} {
		if n := effectstest.CountersOn(g, id, game.CounterPlusOne); n != 1 {
			t.Errorf("%s has %d +1/+1 counters, want 1", name, n)
		}
	}
}

// Every trigger row whose whole effect is "return this permanent to its
// owner's hand" declares it: none is the bare closure, which the check
// can't read.
func TestNoTriggerRowReturnsItsSourceThroughABareClosure(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	bare := reflect.ValueOf(effects.ReturnThisPermanentToOwnersHand).Pointer()
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if r.Effect != nil && reflect.ValueOf(r.Effect).Pointer() == bare {
				t.Errorf("%s row %d (%s) returns its source with the bare closure: use effects.Do(effects.ReturnThisToHand{})", key, i, r.Key)
			}
		}
	}
}

// Timid Drake's return (another creature entered) beside Impact Tremors'
// ping settles by itself now; with Vela the Night-Clad watching a
// creature of yours leave, the return is a move Vela reacts to, and the
// batch still asks.
func TestASelfReturnStillAsksBesideALeaveWatcher(t *testing.T) {
	for _, vela := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.ToMain(t, g)
		drake := effectstest.B21Push(g, me.ID, "Timid Drake", "Creature — Drake", effectstest.OracleByName("Timid Drake"), 3, 3)
		effectstest.PushCatalogPermanent(g, me.ID, "Impact Tremors", "Enchantment", impactTremorsOracle, false)
		if vela {
			effectstest.B21Push(g, me.ID, "Vela the Night-Clad", "Legendary Creature — Human Wizard", effectstest.OracleByName("Vela the Night-Clad"), 4, 4)
		}
		g.WithWriteLock(func() {
			if err := g.CreateTokenForEffect(me.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1}, 1); err != nil {
				t.Fatal(err)
			}
		})
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		switch {
		case vela && ch == nil:
			t.Error("Timid Drake's return beside Vela the Night-Clad didn't ask")
		case !vela && ch != nil:
			t.Errorf("Timid Drake's return beside a ping asked: %q", ch.TriggerOrderWhy)
		case !vela:
			effectstest.SettleWithoutPrompts(t, g)
			if !effectstest.InHand(me, drake) {
				t.Error("Timid Drake isn't in its owner's hand")
			}
		}
	}
}
