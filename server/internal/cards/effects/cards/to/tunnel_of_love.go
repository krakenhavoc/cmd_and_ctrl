package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tunnel of Love — Artifact — Attraction (Unfinity):
//
//	"Visit — Choose an opponent. They choose a creature they control,
//	 then you choose a creature you control. You may exile the chosen
//	 creatures. If you do, return them to the battlefield under their
//	 owners' control at the beginning of the next end step. Otherwise,
//	 the chosen creatures fight each other."
//
// A chain of keyed answers, each a restore point and each waiting on the
// one before (CR 608.2c): the opponent, that opponent's creature, your
// creature, then the yes or no. The creatures chosen ride the prompts as
// data. A player with no creature chooses none, so the clause works with
// the creatures there are: one creature is exiled and returned, or, with
// fewer than two, nothing fights (CR 701.14b). "Exile" is one event, and
// the delayed return (the shared flicker return, CR 603.7) names the cards
// that reached exile and puts each back under its owner's control (a token
// never returns, CR 111.8).
//
// No simplification.
func init() {
	tunnelOfLoveExileOrFight = effects.MayYesNo("confirm/s82-old-f018-tunnel-of-love-exile",
		func(ctx *effects.Context, r game.ConfirmAnswer) error {
			ids := tunnelOfLoveChosen(r.Carry)
			if len(ids) == 0 {
				return nil
			}
			return ctx.Game.ExileCardsKeyedForEffect(ids, ctx.ItemTail(tunnelOfLoveExiled))
		},
		func(ctx *effects.Context, r game.ConfirmAnswer) error {
			ids := tunnelOfLoveChosen(r.Carry)
			if len(ids) < 2 {
				return nil
			}
			a, okA := ctx.Game.PermanentRefForEffect(ids[0])
			b, okB := ctx.Game.PermanentRefForEffect(ids[1])
			if !okA || !okB {
				return nil
			}
			return ctx.Game.FightForEffect(a, b)
		})
	effects.Register(effects.Spec{
		OracleID:     "e6dd25bd-8017-4691-86ba-466c68d9fd8a",
		Name:         "Tunnel of Love",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Visit("Tunnel of Love", effects.Do(effects.ChoosePlayer{
				Among:    effects.Opponents,
				Question: "Tunnel of Love — choose an opponent",
				ThenKey:  tunnelOfLoveOpponent,
			})),
		},
	})
}

// tunnelOfLoveExileOrFight is "you may exile the chosen creatures" (yes
// exiles and schedules the return, no makes them fight). Registered in init:
// its tail names the key that names it. An on-disk key.
var tunnelOfLoveExileOrFight game.ConfirmThen

// tunnelOfLoveChosen is the creatures chosen, the opponent's first, with
// the empty slots dropped.
func tunnelOfLoveChosen(carry []uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range carry {
		if id != uuid.Nil {
			out = append(out, id)
		}
	}
	return out
}

// tunnelOfLoveCreatures is the creatures `player` controls.
func tunnelOfLoveCreatures(g *game.Game, player uuid.UUID) []uuid.UUID {
	return effects.PermanentsControlledByMatching(g, player, effects.Creature())
}

// tunnelOfLoveOpponent is the opponent chosen: they choose a creature they
// control, if they control one.
var tunnelOfLoveOpponent = effects.ChoosePlayerThen("option-pick/s82-old-f018-tunnel-of-love-opponent", func(ctx *effects.Context, chosen uuid.UUID, _ []uuid.UUID) error {
	var theirs []uuid.UUID
	if chosen != uuid.Nil {
		theirs = tunnelOfLoveCreatures(ctx.Game, chosen)
	}
	if len(theirs) == 0 {
		return tunnelOfLoveAskMine(ctx, uuid.Nil)
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  chosen,
		Source:   ctx.Source(),
		Question: "Tunnel of Love — choose a creature you control",
		Cards:    theirs,
		Min:      1,
		Max:      1,
		ThenKey:  tunnelOfLoveTheirPick,
		LiveZone: game.ZoneBattlefield,
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
})

// tunnelOfLoveTheirPick is the opponent's creature chosen; now yours.
var tunnelOfLoveTheirPick = game.RegisterChooseCardsThen("choose-cards/s82-old-f018-tunnel-of-love-theirs", func(g *game.Game, r game.CardsChosen) error {
	if r.Asked == nil {
		return nil
	}
	var theirs uuid.UUID
	if len(r.Picked) > 0 {
		theirs = r.Picked[0]
	}
	return tunnelOfLoveAskMine(effects.NewContext(g, r.Asked), theirs)
})

// tunnelOfLoveAskMine asks the controller for their creature.
func tunnelOfLoveAskMine(ctx *effects.Context, theirs uuid.UUID) error {
	mine := tunnelOfLoveCreatures(ctx.Game, ctx.Controller())
	if len(mine) == 0 {
		return tunnelOfLoveAskExile(ctx, theirs, uuid.Nil)
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  ctx.Controller(),
		Source:   ctx.Source(),
		Question: "Tunnel of Love — choose a creature you control",
		Cards:    mine,
		Min:      1,
		Max:      1,
		ThenKey:  tunnelOfLoveMyPick,
		LiveZone: game.ZoneBattlefield,
		Carry:    []uuid.UUID{theirs},
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
}

// tunnelOfLoveMyPick is your creature chosen; now the exile question.
var tunnelOfLoveMyPick = game.RegisterChooseCardsThen("choose-cards/s82-old-f018-tunnel-of-love-mine", func(g *game.Game, r game.CardsChosen) error {
	if r.Asked == nil {
		return nil
	}
	var theirs, mine uuid.UUID
	if len(r.Carry) > 0 {
		theirs = r.Carry[0]
	}
	if len(r.Picked) > 0 {
		mine = r.Picked[0]
	}
	return tunnelOfLoveAskExile(effects.NewContext(g, r.Asked), theirs, mine)
})

// tunnelOfLoveAskExile is "you may exile the chosen creatures".
func tunnelOfLoveAskExile(ctx *effects.Context, theirs, mine uuid.UUID) error {
	if theirs == uuid.Nil && mine == uuid.Nil {
		return nil
	}
	return effects.MayChoice{
		Question: "Tunnel of Love — exile the chosen creatures? (If not, they fight each other.)",
		YesLabel: "Exile them",
		NoLabel:  "They fight",
		Then:     tunnelOfLoveExileOrFight,
		Carry:    []uuid.UUID{theirs, mine},
	}.Apply(ctx)
}

// tunnelOfLoveExiled is the exile settled: the delayed return of the
// creatures that reached exile, under their owners' control. An on-disk key.
var tunnelOfLoveExiled = effects.CardTail("tail/s82-old-f018-tunnel-of-love-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return effects.ScheduleDelayedTrigger{
		Label: "Tunnel of Love — return the exiled creatures to the battlefield under their owners' control",
		Cards: append([]uuid.UUID(nil), o.IDs...),
		Body:  effects.ReturnExiledToOwnersBody,
	}.Apply(ctx)
})
