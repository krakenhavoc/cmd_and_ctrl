package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// lifelink_worded_triggers_test.go: "whenever enchanted creature deals
// damage, you gain that much life" triggers once for all the damage the
// creature deals at the same time, and "that much" is the total
// (CR 510.2, 603.2c) — Umezawa's Jitte's reading of the same words.

// attachForTest puts an Aura on `host`.
func attachForTest(g *game.Game, owner uuid.UUID, name, oracle string, host uuid.UUID) {
	id := effectstest.PushPermanentForTest(g, owner, name, oracle, "Enchantment — Aura")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
			}
		}
	})
}

func TestDealsDamageGainThatMuchIsOneTriggerForATrampler(t *testing.T) {
	const slivers = "Creature — Sliver"
	for _, tc := range []struct {
		name, oracle string
		aura         bool
		plus         int // the Aura's own power bonus
	}{
		{"Spirit Link", "c77ff526-c0a8-45c7-9730-2e306a0d01b8", true, 0},
		{"Vampiric Link", "3f4521b4-1efd-4592-a50d-5ee9918df177", true, 0},
		{"Spirit Loop", "6edf5767-10d3-40b0-bfce-daa8633888f6", true, 0},
		{"Armadillo Cloak", "15397a59-70a8-441f-abf7-230405a1602b", true, 2},
		{"Essence Sliver", "1f35f5e3-ddd1-4293-96f8-1181bbda77eb", false, 0},
		{"Exalted Angel", "2f6e9ab8-6951-4c5f-bcde-0e96e0fe87f2", false, 0},
		{"Mourning Thrull", "0406a534-c69c-40bb-801f-228a662ac1a2", false, 0},
		{"Warrior Angel", "97140551-341a-40a1-93fe-0fcaa0c3be33", false, 0},
		{"Horned Cheetah", "a552edbe-bd5d-4281-8d9f-d03f4b10815d", false, 0},
		{"El-Hajjâj", "f92c9a5d-853f-4157-89ba-8d8c8033c533", false, 0},
		{"Paladin of Prahv", "cd30de8a-87ad-4870-a89f-5745d57ada0a", false, 0},
		{"Zebra Unicorn", "2f91818f-a6fe-4472-b52b-ab574f790905", false, 0},
		{"Kjeldoran Gargoyle", "b82d1104-8a54-4745-ba8b-eeddcb657338", false, 0},
		{"Sunhome Enforcer", "a4c6f546-ad58-41ba-aadd-724958cd4611", false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			mate := lifelinkPridemate(g, me.ID)
			atk := game.Card{Name: "Attacker", TypeLine: slivers, Power: 6, Toughness: 3, Keywords: []string{"trample"}}
			if !tc.aura {
				atk.Name, atk.OracleID = tc.name, tc.oracle
			}
			id := effectstest.ApaPush(g, me.ID, me.ID, atk)
			if tc.aura {
				attachForTest(g, me.ID, tc.name, tc.oracle, id)
			}
			// The blocker kills the attacker in the same step: the
			// ability still sees all the damage it dealt.
			blk := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Blocker", TypeLine: "Creature — Wall", Power: 3, Toughness: 4, Keywords: []string{"reach"}})
			mine, theirs := me.Life, opp.Life

			effectstest.Pr7aBlockedCombat(t, g, opp.ID, id, blk)
			effectstest.AdvanceTo(t, g, game.StepCombatDamage)
			effectstest.PassPriorityAroundTable(t, g)
			// Spirit Loop falls off the dead attacker in the next
			// state-based pass, and its "return to its owner's hand"
			// waits with the damage trigger (CR 704.3): one batch,
			// asked because that return declares no footprint.
			if effectstest.TriggerOrderPrompt(g) != nil {
				effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
				effectstest.PassPriorityAroundTable(t, g)
			}
			if got := theirs - opp.Life; got != 2+tc.plus {
				t.Fatalf("trample dealt %d to the player, want %d", got, 2+tc.plus)
			}
			if got := me.Life - mine; got != 6+tc.plus {
				t.Errorf("gained %d life, want %d", got, 6+tc.plus)
			}
			lifelinkCounters(t, g, mate, 1, tc.name)
		})
	}
}

// Two enchanted or linked sources are two triggers, and damage dealt at
// different times is not added together.
func TestDealsDamageGainThatMuchIsPerSource(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mate := lifelinkPridemate(g, me.ID)
	effectstest.PushPermanentForTest(g, me.ID, "Essence Sliver", "1f35f5e3-ddd1-4293-96f8-1181bbda77eb", "Enchantment")
	a := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "A", TypeLine: "Creature — Sliver", Power: 2, Toughness: 2})
	b := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "B", TypeLine: "Creature — Sliver", Power: 3, Toughness: 3, Keywords: []string{"double strike"}})
	mine := me.Life
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Life - mine; got != 8 {
		t.Errorf("gained %d life, want 8", got)
	}
	lifelinkCounters(t, g, mate, 3, "one hit from A, two from B")
}

// Soul Link's second ability is about the damage dealt TO the creature:
// two blockers' damage is one trigger for the total too.
func TestSoulLinkGainsOnceForDealingAndOnceForBeingDealtDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mate := lifelinkPridemate(g, me.ID)
	id := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Attacker", TypeLine: "Creature — Ox", Power: 0, Toughness: 9})
	attachForTest(g, me.ID, "Soul Link", "bb81aa50-49db-4743-85fc-6b4d9ed29bc6", id)
	b1 := effectstest.Pr7bCreature(g, opp.ID, "Blocker", 2, "", nil)
	b2 := effectstest.Pr7bCreature(g, opp.ID, "Blocker", 3, "", nil)
	mine := me.Life
	effectstest.Pr7aBlockedCombat(t, g, opp.ID, id, b1)
	if err := g.DeclareBlocker(b2, id); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Life - mine; got != 5 {
		t.Errorf("gained %d life, want 5", got)
	}
	lifelinkCounters(t, g, mate, 1, "dealt damage by two blockers")
}
