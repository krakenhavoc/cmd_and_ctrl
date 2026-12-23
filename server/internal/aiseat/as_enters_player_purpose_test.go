package aiseat_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// as_enters_player_purpose_test.go — #7471. The five as-enters "choose a
// player" cards whose pool is every player (the controller included)
// declare what the chosen player is in for. Without it the prompt carried
// no control_purpose, Config.PricePlayerChoices left it unpriced, and the
// enumerator's first seat won: the one with the most life, which was the
// bot itself whenever it led, so Sawhorn Nemesis doubled the damage dealt
// to its own controller.

var asEntersPlayerHarms = []struct{ name, typeLine, oracle string }{
	{"Sawhorn Nemesis", "Creature — Nightmare", "2f9107c5-991a-4c20-9b77-2e2fb4b9dc53"},
	{"Stuffy Doll", "Artifact Creature — Construct", "499dceab-1890-49c8-b35d-b059a1dc950f"},
	{"Saskia the Unyielding", "Legendary Creature — Human Soldier", "e54d207c-51b8-458e-86a1-2633ac064c8e"},
	{"True-Name Nemesis", "Creature — Merfolk Rogue", "112322ad-8f66-4cd4-98a1-f425d61a69ce"},
	{"Sewer Nemesis", "Creature — Horror", "c7f1a49a-cc22-432f-bf3e-50ba61982b87"},
}

// castAsEntersPlayerCard casts `name` from the active seat, which leads on
// life, and resolves it up to its as-enters prompt.
func castAsEntersPlayerCard(t *testing.T, name, typeLine, oracle string) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		for i, p := range g.Seats {
			p.Life = 30 - i
		}
		me.Life = 50
	})
	effectstest.CastCatalogSpell(t, g, name, typeLine, oracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me
}

func TestAsEntersPlayerChoicesDeclareAHarm(t *testing.T) {
	for _, tc := range asEntersPlayerHarms {
		t.Run(tc.name, func(t *testing.T) {
			g, me := castAsEntersPlayerCard(t, tc.name, tc.typeLine, tc.oracle)
			c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOptionPick, me.ID)
			if c == nil {
				t.Fatalf("%s asked nothing as it entered", tc.name)
			}
			if c.ControlPurpose != game.ControlForHarm {
				t.Errorf("%s's choice declares %q, want %q", tc.name, c.ControlPurpose, game.ControlForHarm)
			}
			if len(c.PickOptions) == 0 || c.PickOptions[0].Player != me.ID {
				t.Fatalf("the controller leads on life and should be offered first: %+v", c.PickOptions)
			}
		})
	}
}

// TestSawhornNemesisNamesAnOpponentWhenTheBotLeadsOnLife is the issue's
// board: the bot has the most life, so it is listed first. With
// PricePlayerChoices it names an opponent; with the switch off it still
// takes the first seat, itself.
func TestSawhornNemesisNamesAnOpponentWhenTheBotLeadsOnLife(t *testing.T) {
	sawhorn := asEntersPlayerHarms[0]
	for _, tc := range []struct {
		name     string
		price    bool
		wantSelf bool
	}{
		{"priced", true, false},
		{"switch off", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me := castAsEntersPlayerCard(t, sawhorn.name, sawhorn.typeLine, sawhorn.oracle)
			cfg := heuristic.DefaultConfig()
			cfg.PricePlayerChoices = tc.price
			driveChoices(t, g, heuristic.NewWithConfig(cfg), me.ID, 4)
			var chosen game.Card
			g.ReadSnapshot(func() {
				for _, c := range g.Battlefield.Cards {
					if c.Name == sawhorn.name {
						chosen = c
					}
				}
			})
			if chosen.Name == "" {
				t.Fatal("Sawhorn Nemesis is not on the battlefield")
			}
			if self := chosen.ChosenPlayer == me.ID; self != tc.wantSelf {
				t.Errorf("chose itself = %v, want %v (chosen %v)", self, tc.wantSelf, chosen.ChosenPlayer)
			}
		})
	}
}
