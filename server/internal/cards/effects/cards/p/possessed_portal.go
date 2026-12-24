package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Possessed Portal — Artifact {8} (Fifth Dawn, #5604):
//
//	"If a player would draw a card, that player skips that draw instead.
//	 At the beginning of each end step, each player sacrifices a permanent of
//	 their choice unless they discard a card."
//
// The draw is a pure cancel of every player's draw (Island Sanctuary's
// replacement over any player). At each end step every player in turn order
// pays the discard or sacrifices a permanent of their own choice; a player
// with no card to discard sacrifices.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "33345c43-3e77-4d9c-a9b5-5d723e1e5c69",
		Name:         "Possessed Portal",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDrawCard},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventDraw && ev.DrawCount > 0 && src != nil
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.Cancel()
				return nil
			},
			Controller: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) uuid.UUID {
				return ev.DrawPlayer
			},
			PureCancel: true,
			Label:      "Possessed Portal: skip that draw",
		}},
		Triggered: []game.TriggeredAbility{
			effects.TriggerEdict(effects.On(game.EventBeginEndStep, effects.AnyPlayer,
				"Possessed Portal — each player sacrifices a permanent of their choice unless they discard a card", possessedPortalEndStep)),
		},
	})
}

func possessedPortalEndStep(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	pay := effects.DiscardPayment(1)
	for _, seat := range effects.ApnapLivingSeats(g) {
		if err := (effects.UpkeepPayUnless{
			Chooser:  seat,
			Cost:     pay.Words,
			Action:   pay.Action,
			Question: "Possessed Portal — discard a card, or sacrifice a permanent?",
			Else:     possessedPortalSacrifice,
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

var possessedPortalSacrifice = effects.PayUnlessBranches("pay-unless/possessed-portal-sacrifice-a-permanent", nil,
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		candidates := effects.PermanentsControlledByMatching(ctx.Game, r.Chooser, func(_ *game.Game, _ uuid.UUID, _ game.Card) bool { return true })
		if len(candidates) == 0 {
			return nil
		}
		return effects.SacrificeChoice{
			Player:     r.Chooser,
			Candidates: candidates,
			Question:   "Possessed Portal — sacrifice a permanent",
		}.Apply(ctx)
	})
