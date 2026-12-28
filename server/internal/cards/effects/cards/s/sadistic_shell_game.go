package cardss

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sadistic Shell Game — Sorcery {4}{B} (Duskmourn Commander):
//
//	"Starting with the next opponent in turn order, each player chooses a
//	 creature you don't control. Destroy the chosen creatures."
//
// Every player still in the game chooses, in turn order from the next
// opponent after the caster; at a free-for-all table the caster is last. Each pick is
// independent, so two players may choose the same creature (nothing says
// the creature "hasn't been chosen"); a creature chosen twice is
// destroyed once. A player with no creature to choose does not choose.
// Nothing is destroyed until the last player has chosen.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "88c3fc46-f2f5-440c-80a6-fed5b42cd340",
		Name:         "Sadistic Shell Game",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			order := append(effects.OtherPlayersInTurnOrder(ctx.Game, ctx.Controller()), ctx.Controller())
			// #8747: at a team table the next seat may be a teammate; the
			// choosing starts at the next opponent (CR 102.3) and goes on in
			// turn order. At a free-for-all table that is the next seat.
			for i, p := range order {
				if ctx.Game.IsOpponent(ctx.Controller(), p) {
					order = append(order[i:], order[:i]...)
					break
				}
			}
			return sadisticShellGameAsk(ctx, order, nil)
		},
	})
}

func sadisticShellGameAsk(ctx *effects.Context, players, chosen []uuid.UUID) error {
	if len(players) == 0 {
		// Simultaneously, one event, so a creature chosen twice dies once.
		return ctx.Game.DestroyPermanentsKeyedForEffect(chosen, game.KeyedTail{})
	}
	chooser, rest := players[0], players[1:]
	candidates := sadisticShellGameCandidates(ctx)
	if len(candidates) == 0 {
		return sadisticShellGameAsk(ctx, rest, chosen)
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  chooser,
		Source:   ctx.Source(),
		Question: "Sadistic Shell Game — choose a creature the caster doesn't control (it will be destroyed)",
		Cards:    candidates,
		Min:      1,
		Max:      1,
		ThenKey:  sadisticShellGamePick,
		LiveZone: game.ZoneBattlefield,
		Carry:    effects.PackIDLists(rest, chosen),
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
}

// sadisticShellGameCandidates are the creatures its caster doesn't control.
func sadisticShellGameCandidates(ctx *effects.Context) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.IsCreature() && c.Controller != ctx.Controller() {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// sadisticShellGamePick is one player's choice answered, keyed (#4253):
// the next player is asked, or the chosen creatures are destroyed.
var sadisticShellGamePick game.ChooseCardsThen

func init() {
	sadisticShellGamePick = effects.AskedPick("choose-cards/sadistic-shell-game-pick", func(ctx *effects.Context, r game.CardsChosen) error {
		rest, chosen := effects.UnpackIDPair(r.Carry)
		chosen = append([]uuid.UUID(nil), chosen...)
		for _, id := range r.Picked {
			if !slices.Contains(chosen, id) {
				chosen = append(chosen, id)
			}
		}
		return sadisticShellGameAsk(ctx, rest, chosen)
	})
}
