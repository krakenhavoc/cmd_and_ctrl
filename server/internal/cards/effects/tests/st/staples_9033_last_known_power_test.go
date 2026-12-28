package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Its power" of an ability whose source has gone is the power it last had on
// the battlefield (CR 608.2h), counters and all, and not the printed power of
// the card in the graveyard or of the new object it came back as (CR 400.7).
// #9033: Esper Sentinel, and the cards that read it the same way.

// leaveInResponse is the two ways a trigger's source stops being "this".
var leaveInResponse = map[string]func(t *testing.T, g *game.Game, owner, id uuid.UUID){
	"dies":                      effectstest.KillCreature,
	"came back as a new object": func(t *testing.T, g *game.Game, _, id uuid.UUID) { effectstest.FlickerInResponse(t, g, id) },
}

func staple9033Creature(t *testing.T, g *game.Game, owner uuid.UUID, name, typeLine string, power, toughness, counters int) uuid.UUID {
	t.Helper()
	id := effectstest.PushDiesCreatureForTest(g, owner, name, effectstest.OracleByName(name), typeLine, power, toughness)
	if counters > 0 {
		if err := g.AddCounter(id, game.CounterPlusOne, counters); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func TestEsperSentinelThatLeftAsksForItsLastKnownPower(t *testing.T) {
	for how, leave := range leaveInResponse {
		t.Run(how, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			caster, owner := g.Seats[0], g.Seats[1]
			sentinel := staple9033Creature(t, g, owner.ID, "Esper Sentinel", "Artifact Creature — Human Soldier", 1, 1, 0)
			effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
				[]game.TargetRef{{Kind: game.TargetPlayer, ID: owner.ID}})
			// Pumped after the trigger, so its power at that time (1) is
			// not the answer either.
			if err := g.AddCounter(sentinel, game.CounterPlusOne, 3); err != nil {
				t.Fatal(err)
			}
			leave(t, g, owner.ID, sentinel)
			effectstest.PassPriorityAroundTable(t, g)
			if prompt := effectstest.AnswerPayUnless(t, g, caster.ID, false); prompt.PayCost != "{4}" {
				t.Errorf("PayCost = %q, want {4}, its power as it left", prompt.PayCost)
			}
		})
	}
}

// Still there, it is its power now.
func TestEsperSentinelOnTheBattlefieldAsksForItsPowerNow(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	caster, owner := g.Seats[0], g.Seats[1]
	sentinel := staple9033Creature(t, g, owner.ID, "Esper Sentinel", "Artifact Creature — Human Soldier", 1, 1, 3)
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: owner.ID}})
	if err := g.AddCounter(sentinel, game.CounterPlusOne, -2); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if prompt := effectstest.AnswerPayUnless(t, g, caster.ID, false); prompt.PayCost != "{2}" {
		t.Errorf("PayCost = %q, want {2}", prompt.PayCost)
	}
}

func TestHalanaThatLeftGivesHerLastKnownPower(t *testing.T) {
	for how, leave := range leaveInResponse {
		t.Run(how, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			halana := staple9033Creature(t, g, me.ID, "Halana, Covering Fire", "Legendary Creature — Human Archer", 3, 2, 2)
			bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
			effectstest.AdvanceTo(t, g, game.StepBeginCombat)
			effectstest.AnswerPickTarget(t, g, bear)
			leave(t, g, me.ID, halana)
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.PlusOneCounters(g, bear); got != 5 {
				t.Errorf("%d counters on the Bear, want 5", got)
			}
		})
	}
}

func TestNeerdivThatLeftMillsItsLastKnownPower(t *testing.T) {
	for how, leave := range leaveInResponse {
		t.Run(how, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			neerdiv := staple9033Creature(t, g, me.ID, "Neerdiv, Devious Diver", "Legendary Creature — Merfolk Rogue", 2, 2, 2)
			lib := opp.Library.Size()
			if err := g.TapCard(neerdiv, true); err != nil {
				t.Fatal(err)
			}
			if pt := effectstest.LatestPickTarget(g, me.ID); pt != nil {
				if err := g.ResolvePickTarget(pt.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
					t.Fatal(err)
				}
			}
			leave(t, g, me.ID, neerdiv)
			effectstest.PassPriorityAroundTable(t, g)
			if got := lib - opp.Library.Size(); got != 4 {
				t.Errorf("milled %d, want 4", got)
			}
		})
	}
}

func TestIndoraptorThatLeftDealsItsLastKnownPower(t *testing.T) {
	for how, leave := range leaveInResponse {
		t.Run(how, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			raptor := staple9033Creature(t, g, me.ID, "Indoraptor, the Perfect Hybrid", "Legendary Creature — Dinosaur Mutant", 3, 1, 4)
			life := func() (n int) {
				for _, p := range g.Seats[1:] {
					n += p.Life
				}
				return n
			}
			before := life()
			bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.B16TargetCard(raptor))
			for i := 0; i < 8 && g.Stack.Contains(bolt); i++ {
				if err := g.PassPriority(); err != nil {
					t.Fatal(err)
				}
			}
			leave(t, g, me.ID, raptor)
			effectstest.PassPriorityAroundTable(t, g)
			if got := before - life(); got != 7 {
				t.Errorf("dealt %d, want 7", got)
			}
		})
	}
}

func TestHardyOutlanderReadsTheDeadCommandersLastPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Hardy Outlander", "Legendary Enchantment — Background", effectstest.OracleByName("Hardy Outlander"), false)
	commander := effectstest.B21Commander(g, me.ID, "My Commander", "Legendary Creature — Human", 3, 3)
	if err := g.AddCounter(commander, game.CounterPlusOne, 2); err != nil {
		t.Fatal(err)
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(commander, g.Seats[1].ID); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.HobAnswerTargets(t, g, me.ID, commander, bear)
	effectstest.KillCreature(t, g, me.ID, commander)
	effectstest.AnswerCommanderReturn(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 7 || tough != 7 {
		t.Errorf("the Bear is %d/%d, want 7/7", p, tough)
	}
}

func TestSageEyeAvengersThatLeftComparesItsLastKnownPower(t *testing.T) {
	for how, leave := range leaveInResponse {
		t.Run(how, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			avengers := staple9033Creature(t, g, me.ID, "Sage-Eye Avengers", "Creature — Djinn Monk", 4, 5, 2)
			target := effectstest.B12Creature(g, opp.ID, "Target", "Creature — Giant", 5, 5)
			effectstest.DeclareAttack(t, g, opp.ID, avengers)
			effectstest.MscM2PickTargets(t, g, target)
			leave(t, g, me.ID, avengers)
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
			effectstest.PassPriorityAroundTable(t, g)
			if g.Battlefield.Contains(target) {
				t.Error("a creature with power 5 was not returned by an Avengers that had 6")
			}
		})
	}
}
