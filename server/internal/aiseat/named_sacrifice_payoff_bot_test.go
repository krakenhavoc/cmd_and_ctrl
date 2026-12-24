package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// named_sacrifice_payoff_bot_test.go is #7668's
// Config.PriceNamedSacrificePayoffs on the real cards: the real enters
// trigger, enumerator and heuristic, played to the end of the reflexive
// trigger.

type sacrificeEntrant struct{ name, typeLine, oracle string }

var bolgEntrant = sacrificeEntrant{"Bolg of the North", "Legendary Creature — Goblin Soldier", "88522a0f-5377-4522-97f4-4148bef954af"}

func noNamedSacrificePayoffs() aiseat.Policy {
	c := heuristic.DefaultConfig()
	c.PriceNamedSacrificePayoffs = false
	return heuristic.NewWithConfig(c)
}

// answerTheEntrant enters the card on a board `set` lays out, and has pol
// answer every prompt until the stack is empty.
func answerTheEntrant(t *testing.T, card sacrificeEntrant, pol aiseat.Policy, set func(g *game.Game, me, opp uuid.UUID)) *game.Game {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	set(g, me.ID, opp.ID)
	effectstest.EnterCard(t, g, me.ID, game.Card{Name: card.name, TypeLine: card.typeLine, OracleID: card.oracle, Power: 4, Toughness: 4})
	for _, c := range g.BattlefieldCardsForEffect() {
		effectstest.KnownToTable(g, c.InstanceID)
	}
	effectstest.PassPriorityAroundTable(t, g) // the enters trigger resolves
	asked := false
	for range 20 {
		if len(g.PendingChoices) == 0 {
			break
		}
		for len(g.PendingChoices) > 0 {
			asked = true
			t.Logf("answered %q", answerWith(t, g, pol, g.PendingChoices[0].Chooser))
		}
		effectstest.PassPriorityAroundTable(t, g) // the reflexive trigger resolves
	}
	if !asked {
		t.Fatal("no prompt was asked")
	}
	return g
}

func onBoard(g *game.Game, name string) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name == name {
			return true
		}
	}
	return false
}

func TestBolgOfTheNorthOnTheRealBoard(t *testing.T) {
	for _, tc := range []struct {
		name              string
		set               func(g *game.Game, me, opp uuid.UUID)
		gives, kills, old bool
	}{
		{"a token for a creature it kills", func(g *game.Game, me, opp uuid.UUID) {
			effectstest.B32Token(g, me, "Fodder", 3, 1)
			effectstest.B12Creature(g, opp, "Bear", "Creature — Bear", 2, 5)
			effectstest.B12Creature(g, opp, "Victim", "Creature — Elf", 5, 3)
		}, true, true, false},
		{"the creature given up is worth more", func(g *game.Game, me, opp uuid.UUID) {
			effectstest.B12Creature(g, me, "Fodder", "Creature — Dragon", 7, 7)
			effectstest.B12Creature(g, opp, "Victim", "Creature — Elf", 1, 1)
		}, false, false, false},
		{"the token can't kill anything", func(g *game.Game, me, opp uuid.UUID) {
			effectstest.B32Token(g, me, "Fodder", 1, 1)
			effectstest.B12Creature(g, opp, "Victim", "Creature — Elf", 5, 5)
		}, false, false, false},
		{"no opposing creature", func(g *game.Game, me, opp uuid.UUID) {
			effectstest.B32Token(g, me, "Fodder", 3, 1)
			effectstest.B12Creature(g, me, "Mine", "Creature — Elf", 2, 2)
		}, false, false, false},
		{"the only victim has hexproof", func(g *game.Game, me, opp uuid.UUID) {
			effectstest.B32Token(g, me, "Fodder", 3, 1)
			id := effectstest.B12Creature(g, opp, "Victim", "Creature — Human Rogue", 5, 3)
			g.WithWriteLock(func() {
				for i := range g.Battlefield.Cards {
					if g.Battlefield.Cards[i].InstanceID == id {
						g.Battlefield.Cards[i].Keywords = []string{"hexproof"}
					}
				}
			})
			g.BumpLayerVersionForTest()
		}, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := answerTheEntrant(t, bolgEntrant, heuristic.New(), tc.set)
			if gave := !onBoard(g, "Fodder"); gave != tc.gives {
				t.Errorf("gave the fodder up: %v, want %v", gave, tc.gives)
			}
			if tc.kills && onBoard(g, "Victim") {
				t.Error("the damage did not kill the better victim")
			}
			if g := answerTheEntrant(t, bolgEntrant, noNamedSacrificePayoffs(), tc.set); !onBoard(g, "Fodder") {
				t.Error("with the switch off the bot sacrificed; the test no longer shows the difference")
			}
		})
	}
}

// Each other new field, on a real card that declares it: taken with a
// token or a Treasure to give, and not taken for a better creature when
// there is nothing to hit.
func TestNamedSacrificePayoffsOnTheRealBoard(t *testing.T) {
	for _, tc := range []struct {
		card     sacrificeEntrant
		treasure bool
	}{
		{sacrificeEntrant{"Cavalier of Night", "Creature — Elemental Knight", "27c2b8ce-17b9-4f6c-8444-3bdc636dd413"}, false},
		{sacrificeEntrant{"Undercity Eliminator", "Creature — Gorgon Assassin", "93cb9c7e-d6d3-4b1e-8bcf-2a4a1d95a549"}, false},
		{sacrificeEntrant{"Cornered Crook", "Creature — Lizard Warrior", "4477eeab-a51a-4dc2-9c97-83f2551d8b54"}, true},
		{sacrificeEntrant{"General Traag, Heart of Stone", "Legendary Artifact Creature — Elemental Soldier", "ade54bb7-3df8-4578-add8-1f85afee57ab"}, true},
	} {
		t.Run(tc.card.name, func(t *testing.T) {
			fodder := func(g *game.Game, me uuid.UUID) {
				if tc.treasure {
					effectstest.PushToken(g, me, game.Card{Name: "Fodder", TypeLine: "Token Artifact — Treasure"})
				} else {
					effectstest.B32Token(g, me, "Fodder", 1, 1)
				}
			}
			board := func(g *game.Game, me, opp uuid.UUID) {
				fodder(g, me)
				effectstest.B12Creature(g, opp, "Victim", "Creature — Elf", 6, 3)
			}
			g := answerTheEntrant(t, tc.card, heuristic.New(), board)
			if onBoard(g, "Fodder") || onBoard(g, "Victim") {
				t.Errorf("fodder kept %v, victim alive %v; want the token traded for the creature", onBoard(g, "Fodder"), onBoard(g, "Victim"))
			}
			if g := answerTheEntrant(t, tc.card, noNamedSacrificePayoffs(), board); !onBoard(g, "Fodder") {
				t.Error("with the switch off the bot sacrificed; the test no longer shows the difference")
			}
			if g := answerTheEntrant(t, tc.card, heuristic.New(), func(g *game.Game, me, opp uuid.UUID) {
				fodder(g, me)
				effectstest.PushCatalogPermanent(g, opp, "Land", "Land", "", false)
			}); !onBoard(g, "Fodder") && tc.card.name != "Cornered Crook" { // its 3 damage may go at a player
				t.Error("gave up a token with no creature to hit")
			}
		})
	}
}

// Harvester Troll's counters are worth a token, and not a land the bot
// still needs or a bigger creature.
func TestHarvesterTrollOnTheRealBoard(t *testing.T) {
	troll := sacrificeEntrant{"Harvester Troll", "Creature — Troll", "28c44f88-1d47-4894-86ce-4089bd761360"}
	lands := func(g *game.Game, me uuid.UUID) {
		for range 4 {
			effectstest.PushCatalogPermanent(g, me, "Forest", "Basic Land — Forest", "", false)
		}
	}
	count := func(g *game.Game, name string) (n int) {
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Name == name {
				n++
			}
		}
		return n
	}
	g := answerTheEntrant(t, troll, heuristic.New(), func(g *game.Game, me, _ uuid.UUID) {
		lands(g, me)
		effectstest.B32Token(g, me, "Fodder", 1, 1)
	})
	if onBoard(g, "Fodder") || count(g, "Forest") != 4 || !onBoard(g, troll.name) {
		t.Error("want the token given up for two counters")
	}
	g = answerTheEntrant(t, troll, heuristic.New(), func(g *game.Game, me, _ uuid.UUID) {
		lands(g, me)
		effectstest.B12Creature(g, me, "Fodder", "Creature — Ogre", 4, 4)
	})
	if !onBoard(g, "Fodder") || count(g, "Forest") != 4 || !onBoard(g, troll.name) {
		t.Errorf("creature kept %v, Forests %d; want nothing given up", onBoard(g, "Fodder"), count(g, "Forest"))
	}
}
