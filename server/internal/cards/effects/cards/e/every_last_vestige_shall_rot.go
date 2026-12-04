package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Every Last Vestige Shall Rot — Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f219, seam S7-19, #6479):
//
//	"When you set this scheme in motion, you may pay {X}. If you do, put each
//	 nonland permanent target player controls with mana value X or less on the
//	 bottom of its owner's library."
//
// The target player is chosen as the ability goes on the stack (CR 603.3d); X is
// chosen, and the cost paid, as it resolves (CR 107.3), and the player is
// re-checked first (CR 608.2b). The permanents with mana value X or less are
// fixed as the payment is made and go to the bottom of their owners' libraries
// together, each owner choosing the order of their own cards (CR 401.4).
//
// No simplification.
func init() {
	const name = "Every Last Vestige Shall Rot"
	trigger := effects.WhenYouSetThisSchemeInMotion(name+" — you may pay {X}; if you do, put each nonland permanent target player controls with mana value X or less on the bottom of its owner's library",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			target := effects.TargetedPlayerOf(ctx)
			if target == uuid.Nil {
				return nil
			}
			return effects.MayPayX{
				Cost:  "{X}",
				Label: name,
				Buys:  "put each nonland permanent target player controls with mana value X or less on the bottom of its owner's library",
				Goal:  func(*effects.Context, int) int { return 0 },
				Unit:  game.PayAmountOther,
				Then:  everyLastVestigePaid,
				Carry: []uuid.UUID{target},
			}.Apply(ctx)
		})
	trigger.Targets = effects.TargetPlayer("target player")
	effects.Register(effects.Spec{
		OracleID:     "4f7600d8-53f8-463b-82a8-bda483f0b41b",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Triggered:    []game.TriggeredAbility{trigger},
	})
}

// everyLastVestigePaid is the paid branch: the target player's (the first
// carried ID) nonland permanents with mana value X or less go to the bottom of
// their owners' libraries. An on-disk key: never renamed, never reused.
var everyLastVestigePaid = effects.PayUnlessBranches("pay-unless/every-last-vestige-shall-rot-bottom",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) == 0 || ctx.Game.PlayerByIDForEffect(r.Carry[0]) == nil {
			return nil
		}
		target := r.Carry[0]
		byOwner := map[uuid.UUID][]uuid.UUID{}
		for _, c := range ctx.Game.BattlefieldCardsForEffect() {
			if c.Controller == target && !c.IsLand() && c.ManaValue() <= r.Number {
				byOwner[c.Owner] = append(byOwner[c.Owner], c.InstanceID)
			}
		}
		// Each owner arranges their own cards (CR 401.4).
		for _, owner := range effects.ApnapPlayers(ctx.Game) {
			ids := byOwner[owner]
			if len(ids) == 0 {
				continue
			}
			if err := (effects.PutInLibraryInAnyOrder{
				Chooser:   owner,
				Cards:     ids,
				From:      game.ZoneBattlefield,
				Placement: game.LibraryPlaceBottom,
				Label:     "put each nonland permanent on the bottom of its owner's library",
			}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	}, nil)
