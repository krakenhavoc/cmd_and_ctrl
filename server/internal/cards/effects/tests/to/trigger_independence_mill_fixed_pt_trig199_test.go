package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_mill_fixed_pt_trig199_test.go — trig199 (seed
// 199000, turn 10): Emry, Lurker of the Loch's "mill four cards" beside
// Trostani, Selesnya's Voice's "gain life equal to its toughness" asked
// "What one of these triggers does can change Skullclamp's bonus, which
// another trigger counts." Skullclamp's +1/-1 is fixed on its host
// (StaticAbility.FixedPT, #8540): only a permanent moving, or an
// attachment changing, can change it. A mill moves cards from a library
// to a graveyard, and a surveil or an impulse exile moves them from a
// library too, so none of them can.

const (
	emryOracle = "da3e7d3d-2ca0-40c3-9602-fca37c92f507"
)

// trostaniClampBoard is Trostani and a Bear wearing Skullclamp under me.
func trostaniClampBoard(t *testing.T, g *game.Game, me *game.Player) (bear uuid.UUID) {
	t.Helper()
	effectstest.PushCatalogPermanent(g, me.ID, "Trostani, Selesnya's Voice", "Legendary Creature — Dryad", effectstest.TrostaniOracle, false)
	bear = effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, bear)
		c.Power, c.Toughness = 2, 2
	})
	clamp := effectstest.PushCatalogPermanent(g, me.ID, "Skullclamp", "Artifact — Equipment", skullclampOracle, false)
	effectstest.AttachForTest(t, g, clamp, bear)
	return bear
}

// enterCreature puts a catalogued creature with its printed size onto the
// battlefield under p through the entry pipeline, so its own "when this
// enters" and Trostani's watch both trigger.
func enterCreature(t *testing.T, g *game.Game, p *game.Player, name, typeLine, oracle string, power, toughness int) uuid.UUID {
	t.Helper()
	c := game.NewCard(name, p.ID)
	c.TypeLine, c.OracleID, c.Power, c.Toughness = typeLine, oracle, power, toughness
	p.Hand.PushTop(c)
	var id uuid.UUID
	g.WithWriteLock(func() {
		var err error
		if id, err = g.PutFromHandOntoBattlefieldForEffect(c.InstanceID, game.HandEntryOptions{Controller: p.ID}); err != nil {
			t.Fatal(err)
		}
	})
	return id
}

func TestEmrysMillBesideTrostaniUnderSkullclampDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	trostaniClampBoard(t, g, me)
	enterCreature(t, g, me, "Emry, Lurker of the Loch", "Legendary Creature — Merfolk Wizard", emryOracle, 1, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("Emry's mill beside Trostani asked for an order: %q", ch.TriggerOrderWhy)
	}
}

// trig199 (seed 199004, turn 9, and five more prompts): City of Brass
// asked beside Aetherstorm Roc's "tap a creature" and two energy
// triggers, "City of Brass watches permanents becoming tapped." Its row
// sees only City of Brass becoming tapped (TapSelfDamage). Here Junk
// Winder taps an opposing Bear: no step taps City of Brass, and no step
// spends mana that tapping it could pay.
func TestCityOfBrassBesideTapsOfOtherPermanentsDoesNotAsk(t *testing.T) {
	g, _, theirs, first := t8578TokensBeside(t, "1/1 colorless Soldier artifact", 2, 2, func(i int) int { return i },
		[2]string{"City of Brass", "Land"})
	if first != nil {
		t.Fatalf("City of Brass beside two Junk Winder taps asked: %q", first.TriggerOrderWhy)
	}
	for _, id := range theirs {
		if !t8578Tapped(g, id) {
			t.Error("a Junk Winder target is untapped")
		}
	}
}
