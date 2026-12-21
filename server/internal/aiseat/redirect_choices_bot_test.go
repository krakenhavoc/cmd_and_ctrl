package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// redirectConfigs runs a case with #6764's Config.PriceRedirectChoices on
// and off.
var redirectConfigs = []struct {
	name string
	cfg  func() heuristic.Config
	on   bool
}{
	{"on", heuristic.DefaultConfig, true},
	{"off", func() heuristic.Config { c := heuristic.DefaultConfig(); c.PriceRedirectChoices = false; return c }, false},
}

// #6764: an opponent's Lightning Bolt at the bot, and the bot's Deflecting
// Swat at the Bolt. The retarget prompt names the Bolt (`retarget_item`),
// so the bot turns it on an opponent; every answer scored the same
// before, and "leave the target unchanged" is listed first.
func TestHeuristicSwatsAnOpponentsBoltAway(t *testing.T) {
	for _, tc := range redirectConfigs {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, them := g.Seats[0].ID, g.Seats[1].ID
			bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
				[]game.TargetRef{{Kind: game.TargetPlayer, ID: me}})
			// The Bolt is an opponent's.
			g.WithWriteLock(func() {
				g.StackMeta[bolt].Controller = them
				for i := range g.Stack.Cards {
					if g.Stack.Cards[i].InstanceID == bolt {
						g.Stack.Cards[i].Controller = them
						g.Stack.Cards[i].Owner = them
					}
				}
			})
			effectstest.CastCatalogSpell(t, g, "Deflecting Swat", "Instant", effectstest.DeflectingSwatOracle,
				[]game.TargetRef{{Kind: game.TargetCard, ID: bolt}})
			effectstest.PassPriorityAroundTable(t, g)
			if effectstest.LatestRetarget(g, me) == nil {
				t.Fatal("Deflecting Swat opened no retarget prompt")
			}
			pol := heuristic.NewWithConfig(tc.cfg())
			if took := driveChoices(t, g, pol, me, 2); len(took) != 1 {
				t.Fatalf("took %v, want one answer to the retarget prompt", took)
			}
			var at uuid.UUID
			g.WithWriteLock(func() {
				if it := g.StackMeta[bolt]; it != nil && len(it.Targets) == 1 {
					at = it.Targets[0].ID
				}
			})
			if moved := at != me; moved != tc.on {
				t.Errorf("the Bolt now targets %v (the bot is %v): moved %v, want %v", at, me, moved, tc.on)
			}
		})
	}
}

// #6764: Merrow Reejerey's "tap or untap that permanent" names the
// permanent as its subject, so the bot untaps its own tapped land; it
// answered "Tap it" every time before.
func TestHeuristicUntapsItsOwnLandWithReejerey(t *testing.T) {
	for _, tc := range redirectConfigs {
		t.Run(tc.name, func(t *testing.T) {
			g := newSettledTable(t, 11)
			seat := g.Seats[0]
			land := uuid.New()
			g.WithWriteLock(func() {
				g.Battlefield.Cards = append(g.Battlefield.Cards, game.Card{
					InstanceID: land, Name: "Island", TypeLine: "Basic Land — Island",
					Owner: seat.ID, Controller: seat.ID, Tapped: true,
				})
				item := &game.StackItem{Kind: game.StackItemTriggered, Controller: seat.ID, Owner: seat.ID}
				if err := effects.TapOrUntapPermanent(effects.NewContext(g, item), "Merrow Reejerey", land); err != nil {
					t.Fatalf("TapOrUntapPermanent: %v", err)
				}
			})
			pol := heuristic.NewWithConfig(tc.cfg())
			if took := driveChoices(t, g, pol, seat.ID, 2); len(took) != 1 {
				t.Fatalf("took %v, want one answer to the tap-or-untap prompt", took)
			}
			var tappedNow bool
			g.WithWriteLock(func() {
				for i := range g.Battlefield.Cards {
					if c := &g.Battlefield.Cards[i]; c.InstanceID == land {
						tappedNow = c.Tapped
					}
				}
			})
			if tappedNow == tc.on {
				t.Errorf("the bot's own Island tapped after the prompt: %v, want %v", tappedNow, !tc.on)
			}
		})
	}
}
