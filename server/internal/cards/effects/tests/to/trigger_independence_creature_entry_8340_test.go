package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_creature_entry_8340_test.go — #8340: a "whenever a
// creature enters" watcher (Soul Warden, Impact Tremors, Prosperous
// Innkeeper's life row) declares its filter (game.EntryWatch.Creature),
// so a batch that puts only a Treasure, Food or Clue onto the battlefield
// doesn't ask for an order beside it.

const (
	t61LivingEndOracle = "3939fbe0-3be4-41ef-828d-c93f2cb33b4f"
	t61MarchOracle     = "51092634-308e-4779-aa51-182715dbc734"
)

// t61Settle passes priority until the stack is empty, answering any
// target with the first opponent and any order prompt as offered, and
// returns the first order prompt it saw.
func t61Settle(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	var first *game.PendingChoice
	for i := 0; i < 128; i++ {
		answered := false
		for _, c := range g.PendingChoices {
			if c == nil {
				continue
			}
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if first == nil {
					cp := *c
					first = &cp
				}
				if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
					t.Fatalf("order: %v", err)
				}
				answered = true
			case game.PendingChoicePickTarget:
				if err := g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: g.Seats[1].ID}); err != nil {
					t.Fatalf("target: %v", err)
				}
				answered = true
			case game.PendingChoiceTriggerPrompt:
				// A "you may" (Soul's Attendant, #9791): yes.
				if err := g.ResolveTriggerPrompt(c.ID, c.Chooser, true); err != nil {
					t.Fatalf("may: %v", err)
				}
				answered = true
			}
			if answered {
				break
			}
		}
		if answered {
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return first
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil
}

func t61CastCreature(t *testing.T, g *game.Game, name, typeLine, oracle string) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

func t61WardenAndTremors(g *game.Game, me *game.Player) {
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Impact Tremors", "Enchantment", effectstest.ImpactTremorsOracle, false)
}

// The issue's board: Prosperous Innkeeper enters beside Soul Warden and
// Impact Tremors. Its Treasure is seen by nothing in play, so every order
// is the same game: no prompt, 1 life and 1 damage to each opponent.
func TestATreasureBesideCreatureEntryWatchersDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	t61WardenAndTremors(g, me)
	effectstest.ToMain(t, g)
	life, oppLife := me.Life, opp.Life
	t61CastCreature(t, g, "Prosperous Innkeeper", "Creature — Halfling Citizen", effectstest.B13ProsperousInnkeeperOracle)
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("Prosperous Innkeeper's Treasure beside Soul Warden and Impact Tremors asked: %q", ch.TriggerOrderWhy)
	}
	if me.Life != life+1 || opp.Life != oppLife-1 {
		t.Errorf("life %d → %d and %d → %d, want +1 and -1", life, me.Life, oppLife, opp.Life)
	}
	treasures := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.HasSubtypeWord("Treasure") {
			treasures++
		}
	}
	if treasures != 1 {
		t.Errorf("%d Treasures, want 1", treasures)
	}
}

// Living End returns Mulldrifter and Soul Warden together while Pitiless
// Plunderer dies beside a Bear: the Treasure, the draw and the gain
// commute.
func TestLivingEndWithAPlundererTreasureDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
	effectstest.PushVanillaCreature(g, me.ID, "Bear A", 2, 2)
	effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Mulldrifter", TypeLine: "Creature — Elemental", OracleID: effectstest.MulldrifterOracle, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Soul Warden", TypeLine: "Creature — Human Cleric", OracleID: effectstest.B04SoulWardenOracle, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	effectstest.ToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Living End", "Sorcery", t61LivingEndOracle, nil)
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("Living End with Pitiless Plunderer, Mulldrifter and Soul Warden asked: %q", ch.TriggerOrderWhy)
	}
}

// t61AttendantAndTremors is Soul's Attendant, whose "you may" keeps the
// order showing, beside Impact Tremors. Soul Warden's fixed gain is read
// as one more item of the batch and commutes with it (#9791), so it no
// longer shows where a creature enters.
func t61AttendantAndTremors(g *game.Game, me *game.Player) {
	effectstest.PushCatalogPermanent(g, me.ID, "Soul's Attendant", "Creature — Human Cleric", effectstest.OracleByName("Soul's Attendant"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Impact Tremors", "Enchantment", effectstest.ImpactTremorsOracle, false)
}

// The order still shows where it can.
func TestCreatureEntryWatchersStillAskWhenACreatureMayEnter(t *testing.T) {
	t.Run("Hornet Queen's Insects are creatures", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		t61AttendantAndTremors(g, me)
		effectstest.ToMain(t, g)
		t61CastCreature(t, g, "Hornet Queen", "Creature — Insect", effectstest.B15HornetQueenOracle)
		if ch := t61Settle(t, g); ch == nil {
			t.Fatal("Hornet Queen's four Insects beside Soul's Attendant and Impact Tremors did not ask")
		}
	})
	t.Run("March of the Machines can make the Treasure a creature", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		t61AttendantAndTremors(g, me)
		effectstest.PushCatalogPermanent(g, me.ID, "March of the Machines", "Enchantment", t61MarchOracle, false)
		effectstest.ToMain(t, g)
		t61CastCreature(t, g, "Prosperous Innkeeper", "Creature — Halfling Citizen", effectstest.B13ProsperousInnkeeperOracle)
		if ch := t61Settle(t, g); ch == nil {
			t.Fatal("under March of the Machines the Treasure is a creature, and the batch did not ask")
		}
	})
}
