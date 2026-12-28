package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// departed_ability_source_test.go — #9753, CR 113.7a, 608.2h, 702.15c, 702.2e:
// the source of an ability deals its damage as it last existed, wherever its
// card has gone since.

const (
	departedPyromancer = "29b3cb3e-aeb1-43eb-8095-9f7881aa34bd"
	departedFiend      = "77a5305a-2611-4a64-adb4-da131dcea233"
	departedMurder     = "938b4e2c-88d9-4637-bc00-e228920c9a78"
)

// pingerKilledInResponse has seat 0's commander Prodigal Pyromancer, with the
// given keywords, ping target and die to Murder in response. It stops with the
// ability on the stack and the Pyromancer's owner asked about the command zone.
func pingerKilledInResponse(t *testing.T, g *game.Game, target game.TargetRef, colors []string, keywords ...string) (pinger uuid.UUID) {
	t.Helper()
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	pinger = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Prodigal Pyromancer", TypeLine: "Creature — Human Wizard", OracleID: departedPyromancer,
		ManaCost: "{2}{R}", Colors: colors, Power: 1, Toughness: 1, Keywords: keywords, Owner: me.ID, Controller: me.ID, IsCommander: true,
	})
	if err := g.ActivateCatalogAbility(me.ID, pinger, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{target}}); err != nil {
		t.Fatal(err)
	}
	effectstest.CastCatalogSpell(t, g, "Murder", "Instant", departedMurder, []game.TargetRef{{Kind: game.TargetCard, ID: pinger}})
	for i := 0; i < 12 && effectstest.CommanderReturnPromptFor(g, me.ID) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.StackMeta) != 1 {
		t.Fatalf("setup: %d items on the stack, want the ping alone", len(g.StackMeta))
	}
	return pinger
}

// departures are where the Pyromancer's card goes after it dies.
var departures = map[string]func(t *testing.T, g *game.Game, pinger uuid.UUID) *game.Game{
	"left in the graveyard": func(t *testing.T, g *game.Game, _ uuid.UUID) *game.Game {
		effectstest.AnswerCommanderReturn(t, g, g.Seats[0].ID, false)
		return g
	},
	"put into the command zone": func(t *testing.T, g *game.Game, _ uuid.UUID) *game.Game {
		effectstest.AnswerCommanderReturn(t, g, g.Seats[0].ID, true)
		return g
	},
	"put into the command zone, then a restore": func(t *testing.T, g *game.Game, _ uuid.UUID) *game.Game {
		effectstest.AnswerCommanderReturn(t, g, g.Seats[0].ID, true)
		return effectstest.RestoreThroughJSON(t, g)
	},
	"exiled from the graveyard": func(t *testing.T, g *game.Game, pinger uuid.UUID) *game.Game {
		me := g.Seats[0]
		effectstest.AnswerCommanderReturn(t, g, me.ID, false)
		if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneExile}, pinger); err != nil {
			t.Fatal(err)
		}
		effectstest.AnswerCommanderReturn(t, g, me.ID, false) // CR 903.9a asks again
		return g
	},
	"returned as a new object with no keywords": func(t *testing.T, g *game.Game, pinger uuid.UUID) *game.Game {
		me := g.Seats[0]
		effectstest.AnswerCommanderReturn(t, g, me.ID, false)
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == pinger {
				me.Graveyard.Cards[i].Keywords = nil
			}
		}
		if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, pinger); err != nil {
			t.Fatal(err)
		}
		return g
	},
}

func TestAnAbilitysDepartedSourceKeepsLifelinkAndDeathtouch(t *testing.T) {
	for where, leave := range departures {
		t.Run(where, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			wall := effectstest.PushVanillaCreature(g, g.Seats[1].ID, "Wall", 0, 9)
			life := g.Seats[0].Life
			pinger := pingerKilledInResponse(t, g, game.TargetRef{Kind: game.TargetCard, ID: wall}, []string{"R"}, "lifelink", "deathtouch")
			g = leave(t, g, pinger)
			effectstest.PassPriorityAroundTable(t, g)
			if _, alive := effectstest.BattlefieldCard(g, wall); alive {
				t.Error("the 0/9 survived damage from a source with deathtouch")
			}
			if got := g.Seats[0].Life - life; got != 1 {
				t.Errorf("gained %d, want 1: the source had lifelink", got)
			}
		})
	}
}

// ADR 0056 Decision 12: its colour comes from the same record. The permanent
// was blue and its card is red, so Torbran, which adds 2 to a red source's
// damage, leaves it alone.
func TestAnAbilitysDepartedSourceKeepsItsColour(t *testing.T) {
	for where, leave := range departures {
		t.Run(where, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.PushCatalogPermanent(g, me.ID, "Torbran, Thane of Red Fell", "Legendary Creature — Dwarf Noble", effectstest.B08TorbranOracle, false)
			pinger := pingerKilledInResponse(t, g, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}, []string{"U"})
			for i := range me.Graveyard.Cards {
				if me.Graveyard.Cards[i].InstanceID == pinger {
					me.Graveyard.Cards[i].Colors = []string{"R"}
				}
			}
			life := opp.Life
			g = leave(t, g, pinger)
			effectstest.PassPriorityAroundTable(t, g)
			if got := life - g.Seats[1].Life; got != 1 {
				t.Errorf("lost %d life, want 1: the source was blue", got)
			}
		})
	}
}

// A triggered ability finds its source the same way: a commander Footlight
// Fiend with lifelink goes to the command zone before its dies trigger
// resolves.
func TestADiesTriggersSourceInTheCommandZoneKeepsLifelink(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	fiend := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Footlight Fiend", TypeLine: "Creature — Devil", OracleID: departedFiend,
		Power: 1, Toughness: 1, Keywords: []string{"lifelink"}, Owner: me.ID, Controller: me.ID, IsCommander: true,
	})
	effectstest.CastCatalogSpell(t, g, "Murder", "Instant", departedMurder, []game.TargetRef{{Kind: game.TargetCard, ID: fiend}})
	for i := 0; i < 8 && effectstest.CommanderReturnPromptFor(g, me.ID) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.AnswerCommanderReturn(t, g, me.ID, true)
	effectstest.B04WaitForPick(t, g, me.ID)
	if err := g.ResolvePickTarget(effectstest.LatestPickTarget(g, me.ID).ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
		t.Fatal(err)
	}
	life := me.Life
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Life - life; got != 1 {
		t.Errorf("gained %d, want 1: the Fiend had lifelink", got)
	}
}
