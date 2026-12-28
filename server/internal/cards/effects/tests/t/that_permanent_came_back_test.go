package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// that_permanent_came_back_test.go: "gain control of that creature" names the
// object the trigger was about. A creature that died and came back while the
// trigger waited is a new object (CR 400.7), so the trigger leaves it alone.

// diesAndReturnsInResponse has the active player pass, then `owner` cast
// Undying Evil and Murder on their own creature, and resolves the stack down
// to what was there before: the creature is back under its owner's control.
func diesAndReturnsInResponse(t *testing.T, g *game.Game, owner *game.Player, id uuid.UUID) {
	t.Helper()
	diesAndReturnsTo(t, g, owner, owner, id)
}

// diesAndReturnsTo is diesAndReturnsInResponse with the spells cast by `caster`.
func diesAndReturnsTo(t *testing.T, g *game.Game, caster, owner *game.Player, id uuid.UUID) {
	t.Helper()
	before := effectstest.ObjectOf(t, g, id)
	pass := func() {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	for i := 0; i < 4 && g.Seats[g.Turn.PriorityHolder].ID != caster.ID; i++ {
		pass()
	}
	for _, s := range []struct{ name, oracle string }{
		{"Undying Evil", "3ceaeb1b-8b25-453d-ac09-e466cfdd9c77"},
		{"Murder", "938b4e2c-88d9-4637-bc00-e228920c9a78"},
	} {
		for i := 0; i < 4 && g.Seats[g.Turn.PriorityHolder].ID != caster.ID; i++ {
			pass()
		}
		spell := effectstest.CastFromHandForTest(t, g, caster, s.name, "Instant", "", s.oracle,
			game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: id}}})
		for i := 0; i < 8 && g.Stack.Contains(spell); i++ {
			pass()
		}
	}
	for i := 0; i < 8; i++ {
		if c, ok := effectstest.BattlefieldCardByID(g, id); ok && c.ObjectEpoch != before.Epoch {
			if c.Controller != owner.ID {
				t.Fatal("setup: the creature did not come back under its owner's control")
			}
			return
		}
		pass()
	}
	t.Fatal("setup: the creature did not come back")
}

func TestWillbreakerDoesNotTakeACreatureThatDiedAndCameBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.B12Push(g, me.ID, "Willbreaker", "Creature — Human Wizard", "7c365041-806f-42d6-a2ff-40e20dd8e9f0", 2, 3)
	foe := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 9)
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", "4457ed35-7c10-48c8-9776-456485fdf070", []game.TargetRef{{Kind: game.TargetCard, ID: foe}})
	diesAndReturnsInResponse(t, g, opp, foe)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ControllerOf(t, g, foe); got != opp.ID {
		t.Error("Willbreaker took a creature the spell never targeted")
	}
}

func TestCharismaDoesNotTakeACreatureThatDiedAndCameBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Ogre", TypeLine: "Creature — Test", Power: 3, Toughness: 3})
	victim := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 5})
	effectstest.CastCatalogSpell(t, g, "Charisma", "Enchantment — Aura", "d2abfcd1-c00c-43fa-a9ca-a9577b3c8a60", []game.TargetRef{{Kind: game.TargetCard, ID: host}})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DealDamageTo(t, g, host, victim, 1)
	diesAndReturnsInResponse(t, g, opp, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ControllerOf(t, g, victim); got != opp.ID {
		t.Error("Charisma took a creature its host never damaged")
	}
}

func TestDackFaydenEmblemDoesNotTakeAPermanentThatDiedAndCameBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	foe := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 9)
	dack := effectstest.PushWalkerForTest(g, me.ID, "Dack Fayden", "9d4b1e44-3c66-4b1b-8a1d-308aa4f841f8", 6)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, dack, 2, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("-6: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", "4457ed35-7c10-48c8-9776-456485fdf070", []game.TargetRef{{Kind: game.TargetCard, ID: foe}})
	diesAndReturnsInResponse(t, g, opp, foe)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ControllerOf(t, g, foe); got != opp.ID {
		t.Error("the emblem took a permanent the spell never targeted")
	}
}

// "Those permanents" are the ones the spell targeted as it was cast. Giving the
// spell a new target afterwards changes nothing about the emblem's trigger.
func TestDackFaydenEmblemTakesWhatTheSpellTargetedAsItWasCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	first := effectstest.B12Creature(g, opp.ID, "First Bear", "Creature — Bear", 2, 9)
	second := effectstest.B12Creature(g, opp.ID, "Second Bear", "Creature — Bear", 2, 9)
	dack := effectstest.PushWalkerForTest(g, me.ID, "Dack Fayden", "9d4b1e44-3c66-4b1b-8a1d-308aa4f841f8", 6)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, dack, 2, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("-6: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardRefs(first))
	effectstest.CastCatalogSpell(t, g, "Deflecting Swat", "Instant", effectstest.DeflectingSwatOracle, effectstest.CardRefs(bolt))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerRetargetWith(t, g, me.ID, effectstest.CardRefs(second))
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ControllerOf(t, g, first); got != me.ID {
		t.Error("the emblem did not take the permanent the spell targeted as it was cast")
	}
	if got := effectstest.ControllerOf(t, g, second); got != opp.ID {
		t.Error("the emblem took a permanent the spell was only redirected to")
	}
}
