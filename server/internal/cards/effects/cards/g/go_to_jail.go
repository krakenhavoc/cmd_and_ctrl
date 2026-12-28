package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// GO TO JAIL — Enchantment {W} (Unstable, S82 gap7 batch f022):
//
//	"When this enchantment enters, exile target creature an opponent
//	 controls until this enchantment leaves the battlefield.
//	 At the beginning of the upkeep of the exiled card's owner, that player
//	 rolls two six-sided dice. If they roll doubles, sacrifice this
//	 enchantment."
//
// Oblivion Ring's shape (CR 610.3) for the exile and its return. The
// upkeep ability reads the card this enchantment holds in exile now: it
// triggers at the upkeep of that card's owner, who is the roller (not the
// enchantment's controller); doubles make the enchantment's controller
// sacrifice it, which returns the card. With nothing exiled it never
// triggers.
//
// No simplification.
func init() {
	const exileLabel = "GO TO JAIL — exile target creature an opponent controls"
	const upkeepLabel = "GO TO JAIL — the exiled card's owner rolls two six-sided dice; sacrifice this enchantment on doubles"
	heldOwner := func(g *game.Game, source *game.Card, active uuid.UUID) bool {
		for _, id := range effects.B27ExiledWith(g, source.InstanceID, exileLabel) {
			if c, ok := g.LookupCardForEffect(id); ok && c.Owner == active {
				return true
			}
		}
		return false
	}
	goToJailRolled = effects.CardTail("dice/go-to-jail", func(ctx *effects.Context, o game.TailOutcome) error {
		if len(o.Rolls) < 2 || o.Rolls[0] != o.Rolls[1] {
			return nil
		}
		if _, ok := effects.BattlefieldCardForEffect(ctx.Game, ctx.Source()); !ok {
			return nil
		}
		return effects.SacrificePermanent{Target: ctx.Source()}.Apply(ctx)
	})
	effects.Register(effects.Spec{
		OracleID:     "68e13ae5-c9fe-45e7-86ae-070b903df429",
		Name:         "GO TO JAIL",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches:   []game.EventKind{game.EventETB},
				AppliesTo: effects.Self,
				Targets:   effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
				Key:       exileLabel,
				Purpose:   game.Purpose{ExilesUntilLeaves: true},
				Effect:    effects.ExileChosenTargetUntilThisLeaves("GO TO JAIL — the exiled card returns when GO TO JAIL leaves the battlefield"),
			},
			effects.UntilThisLeavesLegacyReturn("GO TO JAIL — return the exiled card", exileLabel),
			effects.On(game.EventBeginUpkeep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return heldOwner(g, source, ev.Actor)
			}, upkeepLabel, func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil {
					return nil
				}
				ctx := effects.NewContext(g, item)
				return g.RollDiceThenForEffect(game.DiceRoll{
					Player: item.Trigger.Event.Actor, Source: item.SourceCardID, Sides: 6, N: 2, Then: ctx.ItemTail(goToJailRolled),
				})
			}),
		},
	})
}

// goToJailRolled is set in init, where the card's labels are in scope.
var goToJailRolled game.TailRef
