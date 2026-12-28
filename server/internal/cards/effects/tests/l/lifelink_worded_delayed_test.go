package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// lifelink_worded_delayed_test.go: "whenever that creature deals damage this
// turn, you gain that much life" as a delayed trigger is the same one trigger
// for all the damage dealt at one time (CR 510.2, 603.2c) as the printed
// ability in lifelink_worded_triggers_test.go.

const (
	thatMuchSpiritualize = "15c4a13e-33ae-4d08-bb1a-535d8b82ca07"
	thatMuchPaladin      = "cd30de8a-87ad-4870-a89f-5745d57ada0a"
	thatMuchVigorous     = "b8ce3f84-2053-4d16-ab3d-e552bd8d0e8c"
	thatMuchArcbond      = "01790829-cc03-430f-a899-2f274b7dbf62"
)

func TestDelayedGainThatMuchIsOneTriggerForATrampler(t *testing.T) {
	for _, name := range []string{"Spiritualize", "Paladin of Prahv", "Vigorous Charge"} {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			mate := lifelinkPridemate(g, me.ID)
			id := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Attacker", TypeLine: "Creature — Ox", Power: 6, Toughness: 3, Keywords: []string{"trample", "double strike"}})
			blk := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Blocker", TypeLine: "Creature — Wall", Power: 0, Toughness: 4})
			switch name {
			case "Spiritualize":
				effectstest.CastCatalogSpell(t, g, name, "Instant", thatMuchSpiritualize, effectstest.CardRefs(id))
			case "Vigorous Charge":
				effectstest.AdvanceToMain(t, g)
				card := effectstest.HandCardFull(me, name, "Instant", "", thatMuchVigorous, []string{"G"})
				if err := g.CastSpell(me.ID, card, game.CastSpellParams{Targets: effectstest.CardRefs(id), OptionalCosts: []int{0}}); err != nil {
					t.Fatal(err)
				}
			case "Paladin of Prahv":
				card := effectstest.HandCardFull(me, name, "Creature — Human Knight", "{4}{W}{W}", thatMuchPaladin, []string{"W"})
				effectstest.AdvanceToNextSeatsTurn(t, g)
				effectstest.AdvanceToUpkeepOf(t, g, 0)
				effectstest.FillPoolColored(me, "W", 1)
				effectstest.FillPool(me, 1)
				if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(id)}); err != nil {
					t.Fatal(err)
				}
			}
			effectstest.PassPriorityAroundTable(t, g)
			mine, theirs := me.Life, opp.Life
			effectstest.Pr7aBlockedCombat(t, g, opp.ID, id, blk)
			effectstest.AdvanceTo(t, g, game.StepEndCombat)
			effectstest.PassPriorityAroundTable(t, g)
			// First strike: 4 to the Wall and 2 through. Regular: 6 through.
			if got := theirs - opp.Life; got != 8 {
				t.Fatalf("dealt %d to the player, want 8", got)
			}
			if got := me.Life - mine; got != 12 {
				t.Errorf("gained %d life, want 12", got)
			}
			lifelinkCounters(t, g, mate, 2, "one trigger for each combat damage step")
		})
	}
}

// Arcbond's "whenever that creature is dealt damage this turn, it deals that
// much damage" is one trigger for two blockers' damage, with the total.
func TestArcbondReflectsTwoBlockersDamageOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Attacker", TypeLine: "Creature — Ox", Power: 0, Toughness: 9})
	b1 := effectstest.Pr7bCreature(g, opp.ID, "Blocker", 2, "", nil)
	b2 := effectstest.Pr7bCreature(g, opp.ID, "Blocker", 3, "", nil)
	effectstest.CastCatalogSpell(t, g, "Arcbond", "Instant", thatMuchArcbond, effectstest.CardRefs(id))
	effectstest.PassPriorityAroundTable(t, g)
	life := opp.Life
	effectstest.Pr7aBlockedCombat(t, g, opp.ID, id, b1)
	if err := g.DeclareBlocker(b2, id); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	hits := 0
	seen := len(g.Events)
	effectstest.PassPriorityAroundTable(t, g)
	for _, ev := range g.Events[seen:] {
		if ev.Kind == game.EventDealDamage && ev.Source == id && ev.Target == opp.ID {
			hits++
			if ev.Amount != 5 {
				t.Errorf("a hit of %d, want 5", ev.Amount)
			}
		}
	}
	if hits != 1 || life-opp.Life != 5 {
		t.Errorf("%d hits for %d, want one for 5", hits, life-opp.Life)
	}
}

// The same after a restore: the trigger waiting for damage, and the trigger on
// the stack, both survive a restore point with the total intact.
func TestDelayedGainThatMuchSurvivesARestore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.ApaPush(g, g.Seats[0].ID, g.Seats[0].ID, game.Card{Name: "Attacker", TypeLine: "Creature — Ox", Power: 6, Toughness: 3, Keywords: []string{"trample"}})
	blk := effectstest.ApaPush(g, g.Seats[1].ID, g.Seats[1].ID, game.Card{Name: "Blocker", TypeLine: "Creature — Wall", Power: 0, Toughness: 4})
	effectstest.CastCatalogSpell(t, g, "Spiritualize", "Instant", thatMuchSpiritualize, effectstest.CardRefs(id))
	effectstest.PassPriorityAroundTable(t, g)
	g = effectstest.RestoreRoundTrip(t, g, true)
	life := g.Seats[0].Life
	effectstest.Pr7aBlockedCombat(t, g, g.Seats[1].ID, id, blk)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	if n := len(g.Stack.Cards) + len(g.StackMeta); n == 0 {
		t.Fatal("no trigger on the stack")
	}
	g = effectstest.RestoreRoundTrip(t, g, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := g.Seats[0].Life - life; got != 6 {
		t.Errorf("gained %d life, want 6", got)
	}
}
