package teststo

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_trig88_8581_test.go — #8581 (the data117 audit),
// the two rows trig85 left: Mycosynthwave's "the next spell you cast this
// turn has affinity for artifacts" (11710704 r4–8) and Meren of Clan Nel
// Toth's end-step return (11710604 r5–10, beside the monarch's draw) were
// closures with no footprint, so every batch holding one asked "The game
// can't yet compare X's trigger with the others". They now declare
// game.FootprintNextSpellPromise and game.FootprintReturnTargetByExperience.
// What still asks beside them is in
// game/footprint_return_by_experience_test.go.

const (
	mycosynthwave8581 = "422f0c13-6bd5-40d1-af03-00af5c01780e"
	brazenDwarf8581   = "256ab1e2-0c6a-41c1-ba01-021f3c90cfa2"
)

func TestMycosynthwaveAndMerenDeclareTheirFootprints(t *testing.T) {
	for _, c := range []struct {
		oracle, label string
		want          game.FootprintKind
	}{
		{mycosynthwave8581, "Mycosynthwave — the next spell", game.FootprintNextSpellPromise},
		{meren8033, "Meren of Clan Nel Toth — return", game.FootprintReturnTargetByExperience},
	} {
		found := false
		for _, r := range game.CatalogTriggers(c.oracle) {
			if len(r.Footprint) == 1 && r.Footprint[0].Kind == c.want {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no row declares %s alone", c.label, c.want)
		}
	}
}

// Chaos ensues under Mycosynthwave with Brazen Dwarf out: the roll
// triggers both. The promise is read only at the next cast, and the
// Dwarf's damage touches no promise, so there is no prompt.
func TestMycosynthwaveChaosBesideBrazenDwarfDoesNotAsk(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, effectstest.PlaneFixture{Oracle: mycosynthwave8581, Name: "Mycosynthwave", TypeLine: "Plane — Secret Lair"})
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Brazen Dwarf", "Creature — Dwarf Shaman", brazenDwarf8581, false)
	opps := map[*game.Player]int{}
	for _, p := range g.Seats {
		if p != me {
			opps[p] = p.Life
		}
	}
	// One instruction's only die: its BatchSeq is its own Seq, which
	// "whenever you roll one or more dice" reads.
	seq := g.LastEventSeq() + 1
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: me.ID, Sides: 6, PlanarFace: game.PlanarFaceChaos, BatchSeq: seq})
	})
	g.RunStateChecksForTest()
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	for p, l := range opps {
		if p.Life != l-1 {
			t.Errorf("an opponent went %d → %d, want the Dwarf's 1 damage", l, p.Life)
		}
	}
	promised := false
	for _, s := range me.Statics {
		if s.NextSpell.Active && s.NextSpell.AffinityFor == "Artifact" {
			promised = true
		}
	}
	if !promised {
		t.Error("no affinity-for-artifacts promise for the next spell")
	}
}

// merenEndStep8581 puts Meren and a creature card of mana value mv in my
// graveyard, makes me the monarch, walks to my end step and settles,
// picking that card for Meren. It reports every trigger-order prompt.
func merenEndStep8581(t *testing.T, mv string, experience int, extra func(g *game.Game, me *game.Player)) (*game.Game, *game.Player, uuid.UUID, []string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	merenBoard(t, g, me)
	card := game.Card{InstanceID: uuid.New(), Name: "Graveyard Bear", TypeLine: "Creature — Bear", ManaCost: mv, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
	me.Graveyard.PushTop(card)
	if experience > 0 {
		if me.Counters == nil {
			me.Counters = map[string]int{}
		}
		me.Counters[game.CounterExperience] = experience
	}
	if extra != nil {
		extra(g, me)
	}
	g.Monarch = me.ID
	effectstest.AdvanceToEndStepOf(t, g, 0)
	var asked []string
	for i := 0; i < 64; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			asked = append(asked, ch.TriggerOrderWhy)
			if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, ch.TriggerOrderIDs); err != nil {
				t.Fatalf("ResolveTriggerOrder: %v", err)
			}
			continue
		}
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: card.InstanceID}); err != nil {
				t.Fatalf("ResolvePickTarget: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) && len(g.PendingChoices) == 0 && len(g.PendingTriggers) == 0 {
			break
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	return g, me, card.InstanceID, asked
}

// Beside the monarch's draw, with no experience counters: no prompt, the
// card goes to hand and I draw one.
func TestMerenEndStepBesideTheMonarchsDrawDoesNotAsk(t *testing.T) {
	_, me, card, asked := merenEndStep8581(t, "{2}{G}", 0, nil)
	if len(asked) > 0 {
		t.Fatalf("asked for an order: %q", asked)
	}
	if !me.Hand.Contains(card) {
		t.Error("the mana value 3 card with no experience counters is not in hand")
	}
}

// With three experience counters the card comes back to the battlefield,
// still with no prompt.
func TestMerenEndStepReturnToTheBattlefieldBesideTheMonarchsDrawDoesNotAsk(t *testing.T) {
	g, _, card, asked := merenEndStep8581(t, "{2}{G}", 3, nil)
	if len(asked) > 0 {
		t.Fatalf("asked for an order: %q", asked)
	}
	if !g.Battlefield.Contains(card) && len(effectstest.BattlefieldIDsNamed(g, "Graveyard Bear")) == 0 {
		t.Error("the mana value 3 card with 3 experience counters did not return to the battlefield")
	}
}
