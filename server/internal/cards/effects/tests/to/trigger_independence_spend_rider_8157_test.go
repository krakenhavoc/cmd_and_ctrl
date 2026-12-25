package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_spend_rider_8157_test.go — #8157: Path of
// Ancestry's "when that mana is spent to cast a creature spell that shares
// a creature type with your commander, scry 1" is a spend rider, not a
// catalog row, so its item had no footprint and every batch it joined
// asked ("The game can't yet compare Path of Ancestry's trigger with the
// others"): 9 prompts in trig51's audit, all mardu-vampires' Vampire casts
// beside Edgar Markov's eminence token.

const (
	edgarMarkovOracle8157 = "41e2790d-49f5-4e98-b8d9-04179f47f13a"

	// drawOnCreatureCast8157 is a probe: "whenever you cast a creature
	// spell, draw a card", a step on the library Path's scry looks at.
	drawOnCreatureCast8157 = "test-8157-draw-on-creature-cast"
)

// pathUnderEdgar8157 is Edgar Markov in the command zone, Path of Ancestry
// tapped for {B}, and a Vampire spell cast with that mana.
func pathUnderEdgar8157(t *testing.T, extra ...string) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		me.Command.PushTop(game.Card{
			InstanceID: uuid.New(), Name: "Edgar Markov", OracleID: edgarMarkovOracle8157,
			TypeLine: "Legendary Creature — Vampire Knight", ManaCost: "{3}{R}{W}{B}",
			Owner: me.ID, Controller: me.ID, IsCommander: true,
		})
	})
	for i := 0; i < 4; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
	}
	for _, o := range extra {
		effectstest.PushCatalogPermanent(g, me.ID, o, "Enchantment", o, false)
	}
	path := effectstest.SeedPermanentWithOracle(g, me.ID, "Path of Ancestry", "Land", effectstest.PathOfAncestryOracle)
	effectstest.ActivateManaFor(t, g, me.ID, path, 0, game.ManaAbilityParams{Colors: []string{"B"}})
	effectstest.CastFromHandForTest(t, g, me, "Vampire Recruit", "Creature — Vampire", "{B}", "", effectstest.Strict)
	return g, me
}

// The scry of the caster's library beside Edgar's 1/1 token: both go on
// the stack, with no prompt, and both resolve.
func TestPathOfAncestryBesideEdgarsTokenDoesNotAsk(t *testing.T) {
	g, me := pathUnderEdgar8157(t)
	labels := map[string]bool{}
	for _, it := range g.StackMeta {
		if it != nil {
			labels[it.Label] = true
		}
	}
	// A batch the check can't read waits for its order before it goes
	// on the stack.
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if !labels["Path of Ancestry — scry 1"] || !labels["Edgar Markov — create a 1/1 Vampire"] {
		t.Fatalf("want Path's and Edgar's triggers on the stack: %v", labels)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountOnBattlefield(g, "Vampire", me.ID); got < 1 {
		t.Errorf("%d Vampire tokens, want Edgar's", got)
	}
}

// A draw beside the scry changes which cards the scry looks at: the
// prompt stays.
func TestPathOfAncestryBesideADrawStillAsks(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: drawOnCreatureCast8157, Name: "Creature Cast Draw Probe",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.YouCastACreatureSpell, "Creature Cast Draw Probe — draw a card",
				effects.Do(effects.DrawCards{N: 1})),
		},
	})
	g, _ := pathUnderEdgar8157(t, drawOnCreatureCast8157)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("no prompt, want one")
	}
}
