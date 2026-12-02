package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Caught in a Parallel Universe — Phenomenon (Doctor Who, GAP7 seam S7-01,
// #6479):
//
//	"When you encounter Caught in a Parallel Universe, each player chooses
//	 a creature controlled by the player to their left. Each player
//	 creates a token that's a copy of the creature they chose, except it
//	 has menace. (Then planeswalk away from this phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5). Each player, in APNAP order
// (CR 101.4), chooses one creature controlled by the player to their left
// (game.NearestOpponentForEffect, AttackDirectionLeft, the walk "the
// player to your left" reads everywhere); the choice is not targeting,
// and a player whose left-hand neighbour controls no creature chooses
// nothing. Once everyone has chosen, each player creates a token copy of
// their pick, except it has menace (CR 707.9b, Mirror Universe
// Intrusion's exception), in the same order. The choices ride the prompts
// as data, so a table waiting on any seat is a restore point.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c265447b-a8ce-4d77-b620-865f7d4e0722",
		Name:         "Caught in a Parallel Universe",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Caught in a Parallel Universe — each player copies a creature of the player to their left, with menace",
				func(g *game.Game, item *game.StackItem) error {
					return caughtInAParallelUniverseAskNext(effects.NewContext(g, item), effects.ApnapPlayers(g), nil, nil)
				}),
		},
	})
}

// caughtInAParallelUniverseCreatures is the creatures controlled by the
// player to `player`'s left.
func caughtInAParallelUniverseCreatures(g *game.Game, player uuid.UUID) []uuid.UUID {
	left := g.NearestOpponentForEffect(player, game.AttackDirectionLeft)
	if left == uuid.Nil {
		return nil
	}
	var out []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == left && c.IsCreature() {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// caughtInAParallelUniverseAskNext asks the next player in APNAP order
// with a creature to choose; once nobody is left each chooser creates
// their copy. `choosers` and `chosen` are parallel lists.
func caughtInAParallelUniverseAskNext(ctx *effects.Context, order, choosers, chosen []uuid.UUID) error {
	g, item := ctx.Game, ctx.Item
	for i, player := range order {
		candidates := caughtInAParallelUniverseCreatures(g, player)
		if len(candidates) == 0 {
			continue
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  player,
			Source:   item.SourceCardID,
			Question: "Caught in a Parallel Universe — choose a creature controlled by the player to your left. You create a token that's a copy of it, except it has menace.",
			Cards:    candidates,
			Min:      1,
			Max:      1,
			ThenKey:  caughtInAParallelUniversePick,
			LiveZone: game.ZoneBattlefield,
			Carry:    effects.PackIDLists(order[i+1:], append(append([]uuid.UUID(nil), choosers...), player), chosen),
			Asked:    game.NewAskedItem(item),
		})
		return nil
	}
	for i, id := range chosen {
		if i >= len(choosers) {
			break
		}
		if err := (effects.CreateTokenCopy{Controller: choosers[i], Copy: id, N: 1, Except: effects.TrekB25ExceptItHasMenace}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// caughtInAParallelUniversePick is one player's choice answered.
// Registered in init because it asks the next player, which names the key
// again.
var caughtInAParallelUniversePick game.ChooseCardsThen

func init() {
	caughtInAParallelUniversePick = effects.AskedPick("choose-cards/caught-in-a-parallel-universe-pick", func(ctx *effects.Context, r game.CardsChosen) error {
		lists := effects.UnpackIDLists(r.Carry)
		for len(lists) < 3 {
			lists = append(lists, nil)
		}
		rest, choosers, chosen := lists[0], lists[1], lists[2]
		if len(r.Picked) == 0 {
			// Not answered (the chooser left): no copy for them.
			choosers = choosers[:len(choosers)-1]
		} else {
			chosen = append(append([]uuid.UUID(nil), chosen...), r.Picked[0])
		}
		return caughtInAParallelUniverseAskNext(ctx, rest, choosers, chosen)
	})
}
