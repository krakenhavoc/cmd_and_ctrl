package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Personal Decoy — Planeswalker — Duck {5}{W}{U}, loyalty * (Mystery
// Booster 2 playtest, GAP7 batch f200, #6479):
//
//	"Personal Decoy enters with a number of loyalty counters on it equal
//	 to your life total. If it would leave the battlefield, exile it
//	 instead of putting it anywhere else. You can't be attacked.
//	 +1: You gain 1 life.
//	 −4: Draw a card."
//
// The planner listed it under seam S7-02 (its type line starts "Plane");
// it is an ordinary planeswalker and needs no planar piece.
//
// The loyalty is a replacement on its own entry (CR 614.1c): as many
// loyalty counters as its controller's life total, read as it enters. The
// exile clause is a static replacement of its own leaving the battlefield
// for any zone but exile (CR 614.5 stops it replacing its own result), so
// it stops with its abilities. "You can't be attacked" is Blazing Archon's
// "creatures can't attack you" (CR 506.1: only a creature attacks); its
// controller's planeswalkers and battles may still be attacked.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f2134b18-6f6e-44a6-8830-11326279e324",
		Name:         "Personal Decoy",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.CreaturesMatchingCantAttackYou("You can't be attacked.")},
		Replacements: []game.ReplacementEffect{
			effects.B19EntersWithCountersCounted(game.CounterLoyalty, func(g *game.Game, src *game.Card) int {
				if p := g.PlayerByIDForEffect(src.Controller); p != nil && p.Life > 0 {
					return p.Life
				}
				return 0
			}, "Personal Decoy enters with loyalty counters equal to your life total"),
			{
				Watches: []game.EventKind{game.EventZoneMove},
				AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
					return ev.Kind == game.RepEventMove && src != nil && ev.CardID == src.InstanceID &&
						ev.OldZone == game.ZoneBattlefield && ev.NewZone != game.ZoneExile
				},
				Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
					ev.NewZone = game.ZoneExile
					ev.NewZoneOwner = uuid.Nil
					return nil
				},
				Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
					return src.Controller
				},
				Label: "Personal Decoy: if it would leave the battlefield, it is exiled instead",
			},
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:  "+1: You gain 1 life.",
				Cost:   effects.LoyaltyCost(1),
				Effect: effects.Do(effects.GainLife{Amount: 1}),
			},
			{
				Label:  "−4: Draw a card.",
				Cost:   effects.LoyaltyCost(-4),
				Effect: effects.Do(effects.DrawCards{N: 1}),
			},
		},
	})
}
