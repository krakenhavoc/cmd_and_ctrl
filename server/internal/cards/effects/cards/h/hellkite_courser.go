package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hellkite Courser — Creature — Dragon {4}{R}{R}, 6/5 (Tarkir:
// Dragonstorm Commander):
//
//	"Flying
//	 When this creature enters, you may put a commander you own from the
//	 command zone onto the battlefield. It gains haste. Return it to the
//	 command zone at the beginning of the next end step."
//
// "You may" is a choose_cards prompt with a floor of zero over the
// commanders you own in your command zone (nothing is asked with none).
// The commander is PUT onto the battlefield, which is not casting it: no
// commander tax (the printed ruling), through the same door commander
// ninjutsu uses. Haste is a layer-6 grant pinned to that permanent with no
// stated duration. The return is a delayed trigger at the next end step,
// which moves it to the command zone only if it is still on the battlefield
// (game.ReturnToCommandZoneForEffect); one that went elsewhere stays there.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c5abd58f-3e00-447b-a978-64cb88ad501b",
		Name:            "Hellkite Courser",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Hellkite Courser — you may put a commander you own from the command zone onto the battlefield; it gains haste; return it to the command zone at the beginning of the next end step",
				hellkiteCourserAsk),
		},
	})
}

// hellkiteCourserAsk offers the commanders the controller owns in their
// command zone.
func hellkiteCourserAsk(g *game.Game, item *game.StackItem) error {
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Command == nil {
		return nil
	}
	var candidates []uuid.UUID
	for _, c := range p.Command.Cards {
		if c.CommanderForEffect() && c.CommanderPlayer() == item.Controller && !c.IsToken() {
			candidates = append(candidates, c.InstanceID)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:     item.Controller,
		FromPlayer:  item.Controller,
		Source:      item.SourceCardID,
		Question:    "Hellkite Courser — you may put a commander you own from the command zone onto the battlefield",
		Destination: game.ChooseOntoBattlefield, // #8329
		Cards:       candidates,
		Min:         0,
		Max:         1,
		LiveZone:    game.ZoneCommand,
		ThenKey:     hellkiteCourserPicked,
		Asked:       game.NewAskedItem(item),
	})
	return nil
}

// hellkiteCourserPicked puts the chosen commander onto the battlefield. An
// on-disk key.
var hellkiteCourserPicked = effects.AskedPickRule("choose-cards/hellkite-courser-commander", nil,
	func(ctx *effects.Context, r game.CardsChosen) error {
		if len(r.Picked) == 0 {
			return nil
		}
		return ctx.Game.PutOntoBattlefieldTogetherKeyedForEffect([]game.BatchEntry{{CardID: r.Picked[0], From: game.ZoneCommand}},
			game.ZoneEntryOptions{Controller: ctx.Controller()}, ctx.ItemTail(hellkiteCourserEntered))
	})

// hellkiteCourserEntered gives the commander haste and schedules its return
// once it has entered. An on-disk key.
var hellkiteCourserEntered = effects.EnteredTail("hellkite-courser/entered", func(ctx *effects.Context, entered uuid.UUID, _ game.TailOutcome) error {
	if !effects.OnBattlefield(ctx.Game, entered) {
		return nil
	}
	if err := (effects.ScopedEffectFor{
		Target:   entered,
		Mods:     []game.Mod{game.AddKeywordsMod("haste")},
		Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), entered),
		Label:    "Hellkite Courser — it gains haste",
	}).Apply(ctx); err != nil {
		return err
	}
	return effects.ScheduleDelayedTrigger{
		Label: "Hellkite Courser — return the commander to the command zone",
		Cards: []uuid.UUID{entered},
		Body:  effects.CmdrB19ReturnListedToCommandZoneBody,
	}.Apply(ctx)
})
