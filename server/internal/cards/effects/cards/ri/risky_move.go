package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Risky Move — Enchantment {3}{R}{R}{R} (Onslaught, S82, #5610):
//
//	"At the beginning of each player's upkeep, that player gains control of
//	 this enchantment.
//	 When you gain control of this enchantment from another player, choose a
//	 creature you control and an opponent. Flip a coin. If you lose the
//	 flip, that opponent gains control of that creature."
//
// Two registered triggers. The upkeep one hands the enchantment to the
// player its event names, for good (CR 611.2a). The second reads the control-change
// event (CR 613.1b): its new controller is the event's gainer and a player
// other than the one it came from, so the first cast does not trigger it.
// As it resolves the controller picks a creature they control (nothing
// targets), then an opponent, then calls the coin; on a lost flip that
// opponent gains control of that creature, with no end, if it is still the
// object that was chosen.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1a4c03ab-519a-4840-893a-769dfc5cf161",
		Name:         "Risky Move",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtEachUpkeep("Risky Move — that player gains control of this enchantment",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					player := effects.TriggeringActor(item)
					if player == uuid.Nil || !effects.OnBattlefield(g, item.SourceCardID) || g.AbilitySourceIsNewObjectForEffect(item) {
						return nil
					}
					return effects.GainControl{
						Target:     item.SourceCardID,
						Controller: player,
						Duration:   game.IndefiniteDuration(),
						Label:      "Risky Move — that player gains control of this enchantment",
					}.Apply(ctx)
				}),
			effects.On(game.EventControlChanged, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.CardID == source.InstanceID && ev.Actor != uuid.Nil && ev.Actor == source.Controller &&
					ev.Target != uuid.Nil && ev.Target != ev.Actor
			}, "Risky Move — choose a creature you control and an opponent; flip a coin; if you lose the flip, that opponent gains control of that creature",
				func(g *game.Game, item *game.StackItem) error {
					return effects.ChoosePermanents{
						Question:   "Risky Move — choose a creature you control",
						Candidates: effects.OldB729OwnCreatureCandidates,
						Keyed:      riskyMoveCreaturePicked,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// riskyMoveCreaturePicked asks for the opponent once a creature is chosen.
// On-disk keys below: never renamed, never reused.
var riskyMoveCreaturePicked = effects.RegisterPermanentsPick("prompt-run/s82-old-d049-risky-move-creature", effects.PermanentsDef{
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		cards := picked.Cards()
		if len(cards) == 0 {
			return nil
		}
		return effects.ChoosePlayer{
			Only:     ctx.Opponents(),
			Question: "Risky Move — choose an opponent",
			ThenKey:  riskyMoveOpponentChosen,
			Carry:    []uuid.UUID{cards[0]},
		}.Apply(ctx)
	},
})

var riskyMoveOpponentChosen = effects.ChoosePlayerThen("option-pick/s82-old-d049-risky-move-opponent", func(ctx *effects.Context, chosen uuid.UUID, carry []uuid.UUID) error {
	if chosen == uuid.Nil || len(carry) == 0 {
		return nil
	}
	ctx.Game.FlipCoinForEffect(game.CoinFlipSpec{
		Flipper:  ctx.Controller(),
		Source:   ctx.Source(),
		Question: "Risky Move — call the coin flip",
		ThenKey:  riskyMoveFlipped,
		Carry:    []uuid.UUID{carry[len(carry)-1], chosen},
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
})

var riskyMoveFlipped = effects.CoinFlipThen("coin-flip/s82-old-d049-risky-move", func(ctx *effects.Context, r game.CoinFlipped) error {
	if effects.WonFirstFlip(r) {
		return nil
	}
	creature, opponent := effects.CarriedID(r.Carry, 0), effects.CarriedID(r.Carry, 1)
	if creature == uuid.Nil || opponent == uuid.Nil || !effects.OnBattlefield(ctx.Game, creature) {
		return nil
	}
	return effects.GainControl{
		Target:     creature,
		Controller: opponent,
		Duration:   game.IndefiniteDuration(),
		Label:      "Risky Move — that opponent gains control of that creature",
	}.Apply(ctx)
})
