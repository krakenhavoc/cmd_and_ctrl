package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// dealt_damage_by_several_sources_test.go — "whenever ~ is dealt damage" is one
// trigger however many sources deal the damage at once (ADR 0108, amendment
// 2026-10-13). Flumph's ruling: "Flumph's ability only triggers once each time
// it is dealt damage, even if multiple sources are dealing damage to it at
// once."

const (
	severalSourcesBandTogether = "a8631e87-bfc3-463b-bdd1-974ea1d79ae4"
	severalSourcesSonic        = "b07a7b00-9394-48a9-a597-17f391495909"
	severalSourcesDonna        = "0d6e76aa-2966-48b7-be4e-2d3e2cc94fc1"
	severalSourcesFlumph       = "bc328acc-8521-4581-88c3-99a7cb2c1cdb"
	severalSourcesRaggedVeins  = "c111703f-e37a-4eaf-b6e1-708a448e61aa"
)

// severalSourcesWaiting counts the triggered abilities on the stack and the
// ones still waiting for a target.
func severalSourcesWaiting(g *game.Game) int {
	n := 0
	for _, item := range g.StackMeta {
		if item != nil && item.Kind == game.StackItemTriggered {
			n++
		}
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget {
			n++
		}
	}
	return n
}

// severalSourcesBand has the active player's 2/2 and 3/3 deal damage to
// `victim` at the same time with Band Together, and stops with whatever
// triggered still waiting.
func severalSourcesBand(t *testing.T, g *game.Game, victim uuid.UUID) {
	t.Helper()
	me := g.Seats[0].ID
	two := effectstest.ApaPush(g, me, me, game.Card{Name: "Two", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	three := effectstest.ApaPush(g, me, me, game.Card{Name: "Three", TypeLine: "Creature — Bear", Power: 3, Toughness: 3})
	spell := effectstest.CastCatalogSpell(t, g, "Band Together", "Instant", severalSourcesBandTogether, []game.TargetRef{
		{Kind: game.TargetCard, ID: two}, {Kind: game.TargetCard, ID: three}, {Kind: game.TargetCard, ID: victim},
	})
	for i := 0; i < 8 && !g.Seats[0].Graveyard.Contains(spell); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if !g.Seats[0].Graveyard.Contains(spell) {
		t.Fatal("Band Together did not resolve")
	}
}

func TestSonicBlockedByTwoCreaturesMakesOneTreasure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	sonic := effectstest.ApaPush(g, me, me, game.Card{Name: "Sonic the Hedgehog", TypeLine: "Legendary Creature — Hedgehog Warrior", OracleID: severalSourcesSonic, Power: 2, Toughness: 4})
	b1 := effectstest.ApaPush(g, opp, opp, game.Card{Name: "Blocker", TypeLine: "Creature — Bear", Power: 1, Toughness: 3})
	b2 := effectstest.ApaPush(g, opp, opp, game.Card{Name: "Blocker", TypeLine: "Creature — Bear", Power: 1, Toughness: 3})

	severalSourcesDoubleBlock(t, g, sonic, b1, b2)

	treasures := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Treasure" && c.Controller == me {
			treasures++
		}
	}
	if treasures != 1 {
		t.Errorf("Treasures = %d, want 1: Sonic was dealt damage once, by two blockers", treasures)
	}
}

func TestDonnaNobleBlockedByTwoCreaturesDealsTheTotalOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1]
	donna := effectstest.ApaPush(g, me, me, game.Card{Name: "Donna Noble", TypeLine: "Legendary Creature — Human", OracleID: severalSourcesDonna, Power: 2, Toughness: 4})
	b1 := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Blocker", TypeLine: "Creature — Bear", Power: 1, Toughness: 3})
	b2 := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Blocker", TypeLine: "Creature — Bear", Power: 2, Toughness: 3})
	life := opp.Life

	severalSourcesDoubleBlock(t, g, donna, b1, b2)

	if n := severalSourcesWaiting(g); n != 1 {
		t.Fatalf("Donna's triggers = %d, want 1 for one combat damage step", n)
	}
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("opponent's life = %d, want %d: Donna deals the 3 she was dealt", opp.Life, life-3)
	}
}

// severalSourcesDoubleBlock attacks with `attacker`, blocks it with both
// creatures and deals the combat damage.
func severalSourcesDoubleBlock(t *testing.T, g *game.Game, attacker, b1, b2 uuid.UUID) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, g.Seats[1].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{b1: attacker, b2: attacker})
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.B26AnswerDamageAssignments(t, g)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestFlumphDealtDamageByTwoSourcesTriggersOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	owner := g.Seats[1]
	flumph := effectstest.ApaPush(g, owner.ID, owner.ID, game.Card{Name: "Flumph", TypeLine: "Creature — Jellyfish", OracleID: severalSourcesFlumph, Toughness: 4})
	severalSourcesBand(t, g, flumph)
	if n := severalSourcesWaiting(g); n != 1 {
		t.Errorf("Flumph's triggers = %d, want 1 (its ruling)", n)
	}
}

func TestRaggedVeinsReadsTheTotalOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1]
	host := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Host", TypeLine: "Creature — Bear", Power: 1, Toughness: 9})
	effectstest.ApaPush(g, me, me, game.Card{Name: "Ragged Veins", TypeLine: "Enchantment — Aura", OracleID: severalSourcesRaggedVeins, AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: host}})
	life := opp.Life
	severalSourcesBand(t, g, host)
	if n := severalSourcesWaiting(g); n != 1 {
		t.Errorf("Ragged Veins' triggers = %d, want 1", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-5 {
		t.Errorf("opponent's life = %d, want %d", opp.Life, life-5)
	}
}

// The rest of the "is dealt damage" cards, each of which used to trigger once
// per source.
func TestDealtDamageByTwoSourcesIsOneTrigger(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		// attached: the card is an Aura or Equipment on the damaged creature.
		// Otherwise it is the damaged creature itself, or an onlooker.
		attached, self bool
	}{
		{name: "Smaug the Impenetrable", oracle: "ce2fc562-7a71-4846-bfef-0a7c5f6c1ff3", self: true},
		{name: "Sprouting Phytohydra", oracle: "66847507-f8bb-4266-bd6e-a91c0baf0000", self: true},
		{name: "Binding Agony", oracle: "dcd41ed1-4a12-416b-8ba0-51a9c0927ddb", attached: true},
		{name: "Mortal Wound", oracle: "f7b70077-5518-45f9-9833-01a4f8afac71", attached: true},
		{name: "Hot Soup", oracle: "a853e48b-1e15-4492-a5b4-9924b1a4cf9a", attached: true},
		{name: "Cracked Skull", oracle: "4415b65d-5473-4b19-94f7-e5cf4ce64d5e", attached: true},
		{name: "Sporogenic Infection", oracle: "659a259d-f75e-4af3-b568-c63225e647de", attached: true},
		{name: "Sleep Magic", oracle: "33d6f4f0-e1ad-4363-a012-46a1bd9daeb7", attached: true},
		{name: "Termination Facilitator", oracle: "56edd306-8676-49c4-b3c3-5ff840536c3a"},
		{name: "Death Pits of Rath", oracle: "aead53ef-ffcf-4ae2-ab81-40aa9627adc9"},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0].ID, g.Seats[1].ID
			victim := game.Card{Name: "Victim", TypeLine: "Creature — Bear", Power: 1, Toughness: 9, Counters: map[string]int{"bounty": 1}}
			if c.self {
				victim.Name, victim.OracleID = c.name, c.oracle
			}
			id := effectstest.ApaPush(g, opp, opp, victim)
			if !c.self {
				card := game.Card{Name: c.name, TypeLine: "Enchantment", OracleID: c.oracle}
				if c.attached {
					card.TypeLine = "Enchantment — Aura"
					if c.name == "Hot Soup" {
						card.TypeLine = "Artifact — Equipment"
					}
					card.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: id}
				}
				effectstest.ApaPush(g, me, me, card)
			}
			severalSourcesBand(t, g, id)
			if n := severalSourcesWaiting(g); n != 1 {
				t.Errorf("%s triggered %d times, want 1", c.name, n)
			}
		})
	}
}

// Requiem Monolith grants the trigger, so the creature it named reads the same
// total.
func TestRequiemMonolithsCreatureDrawsTheTotalOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1]
	host := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Host", TypeLine: "Creature — Bear", Power: 1, Toughness: 9})
	monolith := effectstest.ApaPush(g, me, me, game.Card{Name: "Requiem Monolith", TypeLine: "Artifact", OracleID: "13a8b19b-23bd-4e45-81ff-23371665e4fc"})
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.Pr7Activate(t, g, me, monolith, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: host}}})
	if len(g.PendingChoices) == 0 {
		t.Fatal("the Monolith did not ask about its own damage")
	}
	c := g.PendingChoices[0]
	if err := g.ResolveConfirm(c.ID, c.Chooser, false); err != nil {
		t.Fatalf("declining the ping: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	hand, life := opp.Hand.Size(), opp.Life
	severalSourcesBand(t, g, host)
	if n := severalSourcesWaiting(g); n != 1 {
		t.Errorf("granted triggers = %d, want 1", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != hand+5 || opp.Life != life-5 {
		t.Errorf("drew %d and lost %d, want 5 and 5", opp.Hand.Size()-hand, life-opp.Life)
	}
}
