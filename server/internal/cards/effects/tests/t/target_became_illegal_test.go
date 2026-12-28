package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const illegalTargetBear = "Creature — Bear"

func cardTarget(id uuid.UUID, mode, slot int) game.TargetRef {
	return game.TargetRef{Kind: game.TargetCard, ID: id, Mode: mode, Slot: slot}
}

// Necron Deathmark: the destroy runs after the mill, as a later step. The
// creature gained hexproof in response, so only the mill happens.
func TestNecronDeathmarkSparesACreatureThatGainedHexproof(t *testing.T) {
	g, me, opp := effectstest.FlipMain(t)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", illegalTargetBear, 2, 2)
	effectstest.CastFromHandForTest(t, g, me, "Necron Deathmark", "Artifact Creature — Necron", "{0}", "45866598-4ee4-46b6-ade2-ffcdbe98e58f", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	for _, ref := range []game.TargetRef{{Kind: game.TargetCard, ID: victim}, {Kind: game.TargetPlayer, ID: opp.ID}} {
		ch := effectstest.PickTargetPrompt(t, g)
		if err := g.ResolvePickTarget(ch.ID, ch.Chooser, ref); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.HexproofInReply(t, g, opp, victim)
	milled := opp.Graveyard.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(victim) {
		t.Error("the creature with hexproof was destroyed")
	}
	if got := opp.Graveyard.Size() - milled; got != 3 {
		t.Errorf("the player milled %d cards, want 3", got)
	}
}

// One of two targets gains hexproof in response. It is untouched and the
// other is still affected.
func TestInscriptionOfInsightLeavesACreatureThatGainedHexproof(t *testing.T) {
	g, me, opp := effectstest.FlipMain(t)
	a := effectstest.B12Creature(g, opp.ID, "A", illegalTargetBear, 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "B", illegalTargetBear, 2, 2)
	effectstest.CastFromHandForTest(t, g, me, "Inscription of Insight", "Sorcery", "{0}", "1551fe97-437e-4e89-a0d2-c398cb2155e4",
		game.CastSpellParams{Modes: []int{0}, Targets: []game.TargetRef{cardTarget(a, 0, 0), cardTarget(b, 0, 0)}})
	effectstest.HexproofInReply(t, g, opp, a)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(a) {
		t.Error("the creature with hexproof was returned to hand")
	}
	if g.Battlefield.Contains(b) {
		t.Error("the other creature was not returned to hand")
	}
}

func TestUntimelyMalfunctionLeavesACreatureThatGainedHexproof(t *testing.T) {
	g, me, opp := effectstest.FlipMain(t)
	a := effectstest.B12Creature(g, opp.ID, "A", illegalTargetBear, 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "B", illegalTargetBear, 2, 2)
	effectstest.CastFromHandForTest(t, g, me, "Untimely Malfunction", "Instant", "{0}", "2c49d24a-98a4-43c2-bb59-1ef13d4214c2",
		game.CastSpellParams{Modes: []int{2}, Targets: []game.TargetRef{cardTarget(a, 0, 0), cardTarget(b, 0, 0)}})
	effectstest.HexproofInReply(t, g, opp, a)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.RestrictionsOf(t, g, a)&game.CantBlock != 0 {
		t.Error("the creature with hexproof can't block")
	}
	if effectstest.RestrictionsOf(t, g, b)&game.CantBlock == 0 {
		t.Error("the other creature can still block")
	}
}

func TestDarkSalvationLeavesACreatureThatGainedHexproof(t *testing.T) {
	g, me, opp := effectstest.FlipMain(t)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", illegalTargetBear, 4, 4)
	effectstest.CastFromHandForTest(t, g, me, "Dark Salvation", "Sorcery", "{0}", "f5c2b700-da52-4436-b234-e32ba7759e17",
		game.CastSpellParams{XValue: 2, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}, cardTarget(victim, 0, 1)}})
	effectstest.HexproofInReply(t, g, opp, victim)
	effectstest.PassPriorityAroundTable(t, g)
	zombies := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Zombie" && c.Controller == me.ID {
			zombies++
		}
	}
	if zombies != 2 {
		t.Errorf("made %d Zombies, want 2", zombies)
	}
	// 4/4 with Ranger's Guile's +1/+1.
	if p, tough := effectstest.EffectivePTOf(t, g, victim); p != 5 || tough != 5 {
		t.Errorf("the creature with hexproof is %d/%d, want 5/5", p, tough)
	}
}

func TestDragonsparkReactorLeavesACreatureThatGainedHexproof(t *testing.T) {
	g, me, opp := effectstest.FlipMain(t)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", illegalTargetBear, 2, 9)
	reactor := effectstest.B12Push(g, me.ID, "Dragonspark Reactor", "Artifact", "a8acb0b0-7265-42f6-8143-62d0c02d5a28", 0, 0)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == reactor {
				g.Battlefield.Cards[i].Counters = map[string]int{game.CounterCharge: 3}
			}
		}
	})
	effectstest.FillPool(me, 4)
	if err := g.ActivateCatalogAbility(me.ID, reactor, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}, cardTarget(victim, 0, 1)}}); err != nil {
		t.Fatal(err)
	}
	life := opp.Life
	effectstest.HexproofInReply(t, g, opp, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("the player lost %d life, want 3", life-opp.Life)
	}
	if c := effectstest.TwCard(g, victim); c == nil || c.DamageMarked != 0 {
		t.Errorf("the creature with hexproof was dealt damage: %+v", c)
	}
}

// The creature to be damaged gains hexproof in response: no damage is dealt,
// and the +1/+1 counter is still put on your creature.
func TestCounterIsStillPutWhenTheCreatureToDamageIsIllegal(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle string
		modes                  []int
	}{
		{"Archdruid's Charm", "Instant", "3c1ef404-e2c6-486d-a5a2-d5779c71d498", []int{1}},
		{"Colossal Collision", "Sorcery", "c2f7f39b-0569-4c32-bdbf-7fb0a0efd5cf", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, opp := effectstest.FlipMain(t)
			mine := effectstest.B12Creature(g, me.ID, "Mine", illegalTargetBear, 2, 2)
			theirs := effectstest.B12Creature(g, opp.ID, "Theirs", illegalTargetBear, 2, 9)
			effectstest.CastFromHandForTest(t, g, me, tc.name, tc.typeLine, "{0}", tc.oracle,
				game.CastSpellParams{Modes: tc.modes, Targets: []game.TargetRef{cardTarget(mine, 0, 0), cardTarget(theirs, 0, 1)}})
			effectstest.HexproofInReply(t, g, opp, theirs)
			effectstest.PassPriorityAroundTable(t, g)
			if c := effectstest.TwCard(g, mine); c == nil || c.Counters[game.CounterPlusOne] != 1 {
				t.Errorf("your creature has no +1/+1 counter: %+v", c)
			}
			if c := effectstest.TwCard(g, theirs); c == nil || c.DamageMarked != 0 {
				t.Errorf("the creature with hexproof was dealt damage: %+v", c)
			}
		})
	}
}
