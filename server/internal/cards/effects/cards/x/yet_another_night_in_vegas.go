package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// yetAnotherNightLabel is the trigger's stack label, and with it the key its
// "hasn't been chosen" memory is kept under.
const yetAnotherNightLabel = "Yet Another Night in Vegas — beginning of your upkeep"

// Yet Another Night in Vegas — Enchantment {2}{B}{B} (Unknown Event, S82
// gap7 f081, #6479):
//
//	"At the beginning of your upkeep, choose one that hasn't been chosen —
//	 • See the sights — Surveil 3.
//	 • Cause trouble — Target creature gets +1/+0 and gains menace until end
//	   of turn.
//	 • Get lost — Each player exiles a creature they control until this
//	   enchantment leaves the battlefield.
//	 • I'm fine! Let's go again! — All modes reset and can be chosen again.
//	   You lose 5 life.
//	 • Go to bed — Sacrifice this enchantment."
//
// ChooseOneNotChosen (ADR 0097): each bullet once for this object, recorded
// as it is chosen. "I'm fine!" forgets the memory (Game.ResetModesChosenForEffect),
// itself included, as it resolves, then you lose 5 life. "Get lost" asks each
// player, in turn order starting with the active player, for a creature they
// control, then exiles them all, each until this enchantment leaves the
// battlefield; an enchantment that has already left exiles nothing (CR 610.3).
// "Go to bed" sacrifices this object only (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "062568d1-e948-4ad7-8132-a2594827c443",
		Name:         "Yet Another Night in Vegas",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{yetAnotherNightTrigger()},
	})
}

func yetAnotherNightTrigger() game.TriggeredAbility {
	t := effects.AtYourUpkeep(yetAnotherNightLabel, func(_ *game.Game, _ *game.StackItem) error { return nil })
	t.Modes = effects.ChooseOneNotChosen(
		effects.ModeDoing("Surveil 3.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.Surveil{Player: item.Controller, N: 3}.Apply(ctx)
			}),
		effects.ModeDoing("Target creature gets +1/+0 and gains menace until end of turn.",
			effects.TargetCreature("target creature"),
			func(item *game.StackItem, ctx *effects.Context, occ int) error {
				t, ok := effects.ModeTarget(ctx, occ)
				if !ok {
					return nil
				}
				if err := (effects.BoostUntilEOT{Target: t.ID, Power: 1, Label: "Yet Another Night in Vegas — +1/+0"}).Apply(ctx); err != nil {
					return err
				}
				return effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"menace"}, Label: "Yet Another Night in Vegas — menace"}.Apply(ctx)
			}),
		effects.ModeDoing("Each player exiles a creature they control until this enchantment leaves the battlefield.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return yetAnotherNightGetLost(ctx)
			}),
		effects.ModeDoing("All modes reset and can be chosen again. You lose 5 life.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				if self, ok := ctx.SourceRef(); ok {
					ctx.Game.ResetModesChosenForEffect(game.ModeAbility{Source: self.ID, Epoch: self.Epoch, Label: yetAnotherNightLabel})
				}
				return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), item.Controller, -5)
			}),
		effects.ModeDoing("Sacrifice this enchantment.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				if !effects.OnBattlefield(ctx.Game, item.SourceCardID) || effects.SourceIsNewObject(ctx.Game, item) {
					return nil
				}
				return effects.SacrificePermanent{Target: item.SourceCardID}.Apply(ctx)
			}),
	)
	return t
}

// yetAnotherNightGetLost asks every player for one creature they control and
// exiles the picks, each until the enchantment leaves the battlefield.
func yetAnotherNightGetLost(ctx *effects.Context) error {
	g := ctx.Game
	if !effects.OnBattlefield(g, ctx.Source()) || effects.SourceIsNewObject(g, ctx.Item) {
		return nil
	}
	players := effects.ApnapOrder(g, effects.TablePlayers(ctx))
	var legs []game.ChooseCardsPrompt
	var asked []uuid.UUID
	for _, id := range players {
		cards := effects.PermanentsControlledByMatching(g, id, effects.Creature())
		if len(cards) == 0 {
			continue
		}
		asked = append(asked, id)
		legs = append(legs, game.ChooseCardsPrompt{
			Chooser:    id,
			FromPlayer: id,
			Source:     ctx.Source(),
			Question:   "Yet Another Night in Vegas — exile a creature you control until it leaves the battlefield",
			Cards:      cards,
			Min:        1,
			Max:        1,
		})
	}
	if len(legs) == 0 {
		return nil
	}
	_, err := g.ChooseCardsRunThenKeyedForEffect(legs, yetAnotherNightExile, ctx.Source(), ctx.RunData(asked))
	return err
}

// yetAnotherNightExile exiles every creature the players chose, each until
// the enchantment leaves. An on-disk key.
var yetAnotherNightExile = effects.RunThen("prompt-run/yet-another-night-in-vegas-exile", func(ctx *effects.Context, r game.RunDone) error {
	picks := r.Picks()
	for _, player := range r.Carry {
		for _, id := range picks.By(player) {
			if err := (effects.ExileUntil{Target: id, ThisLeaves: true, Label: "Yet Another Night in Vegas — the exiled creature returns when it leaves the battlefield"}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
	}
	return nil
})
