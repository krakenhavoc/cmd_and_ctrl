package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Charismatic Conqueror — Creature — Vampire Soldier {1}{W}, 2/2:
//
//	"Vigilance
//	 Whenever an artifact or creature an opponent controls enters
//	 untapped, they may tap that permanent. If they don't, you create
//	 a 1/1 white Vampire creature token with lifelink."
//
// A tax on every opposing board development, and the decision is the
// opponent's — #568's yes/no half, asked of whoever controls the
// permanent that entered rather than of a target. Until MayChoice
// gained Player addressing (#796) there was no prompt that could ask
// it: pay_unless speaks about mana, and a trigger's CR 603.5 "you may"
// belongs to the trigger's controller, who is the wrong player here
// and would have been handed their opponent's decision.
//
// Two things the card needs that the engine does not do for it:
//
//   - "enters UNTAPPED" is read when the trigger FIRES, not at
//     resolution. A permanent that entered tapped never triggers,
//     however it is untapped afterwards.
//   - "they may tap that permanent" is a choice they have only while it
//     can be tapped as the trigger RESOLVES. Only an untapped permanent
//     can be tapped (CR 701.26a), so one that was tapped in response, or
//     has left the battlefield, can't be: they didn't tap it, nobody is
//     asked, and the Vampire is made (the card's ruling, #8891).
//
// The permanent is read back from item.Trigger.Event.CardID at
// resolution, never captured in a closure: a pointer into a zone
// slice would not survive the clone an undo restores from, and a
// closed-over ID would not survive a restore at all (ADR 0041 P9).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3dcc35f3-74dc-46a8-8aa9-3411189f0547",
		Name:            "Charismatic Conqueror",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Triggered: []game.TriggeredAbility{
			{
				Watches:   []game.EventKind{game.EventETB},
				AppliesTo: charismaticConquerorWatch,
				// #10018: an opponent's permanent entering untapped, so the
				// trigger-order check sets it aside for tapped tokens.
				EntryWatch: game.EntryWatch{Untapped: true, Opponent: true},
				Key:        charismaticConquerorLabel,
				Effect:     charismaticConquerorEffect,
			},
		},
	})
}

// charismaticConquerorLabel is the stack-overlay copy.
const charismaticConquerorLabel = "Charismatic Conqueror — they may tap it, or you get a Vampire"

// charismaticConquerorWatch is the trigger condition: an artifact or
// creature an OPPONENT controls entered UNTAPPED.
func charismaticConquerorWatch(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventETB || ev.CardID == uuid.Nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || !g.IsOpponent(source.Controller, c.Controller) || c.Tapped {
		return false
	}
	return c.IsArtifact() || c.IsCreature()
}

// charismaticConquerorEffect reads the entering permanent off
// item.Trigger.Event rather than a closure, so a restored item asks
// again about the same object (ADR 0041 P9).
func charismaticConquerorEffect(g *game.Game, item *game.StackItem) error {
	entered := item.Trigger.Event.CardID
	if entered == uuid.Nil {
		return nil
	}
	return charismaticConquerorAsk(g, item, entered)
}

// charismaticConquerorAsk is the trigger's body: ask the permanent's
// controller.
//
// Caller holds g.mu.
func charismaticConquerorAsk(g *game.Game, item *game.StackItem, entered uuid.UUID) error {
	ctx := effects.NewContext(g, item)
	if !charismaticConquerorCanTap(g, item, entered) {
		return charismaticConquerorToken(ctx)
	}
	c, ok := g.LookupCardForEffect(entered)
	if !ok || c.Controller == item.Controller {
		// It changed hands to the Conqueror's own controller. There is
		// no opponent to ask, so nothing happens.
		return nil
	}
	name := c.PublicName()
	if name == "" {
		name = "that permanent"
	}
	return effects.MayChoice{
		Player:        c.Controller,
		Question:      "Charismatic Conqueror — tap " + name + "?",
		YesLabel:      "Tap it",
		NoLabel:       "They get a Vampire",
		Then:          charismaticConquerorAnswer,
		Carry:         []uuid.UUID{entered},
		Taps:          entered,
		DeclineTokens: 1,
	}.Apply(ctx)
}

// charismaticConquerorCanTap reports whether the permanent that entered
// can be tapped now: it is still that object on the battlefield (one that
// left and came back is a new one, CR 400.7), it is untapped, and nothing
// says it can't become tapped.
//
// Caller holds g.mu.
func charismaticConquerorCanTap(g *game.Game, item *game.StackItem, entered uuid.UUID) bool {
	if !effects.OnBattlefield(g, entered) || g.CantBecomeTappedByIDLocked(entered) {
		return false
	}
	if o := item.Trigger.Object; o != nil && o.ID == entered && g.ObjectEpochForEffect(entered) != o.Epoch {
		return false
	}
	c, ok := g.LookupCardForEffect(entered)
	return ok && !c.Tapped
}

// charismaticConquerorTap is the "they tap it" branch. The question is
// asked only while the permanent can be tapped, and nothing moves it before
// the answer.
func charismaticConquerorTap(entered uuid.UUID) func(ctx *effects.Context) error {
	return func(ctx *effects.Context) error {
		return effects.TapTarget{Target: entered}.Apply(ctx)
	}
}

// charismaticConquerorToken is the "if they don't" branch.
//
// Caller holds g.mu.
func charismaticConquerorToken(ctx *effects.Context) error {
	return effects.CreateToken{
		Controller: ctx.Controller(),
		Template:   effects.TokenCard("1/1 white Vampire with lifelink"),
		N:          1,
	}.Apply(ctx)
}

// charismaticConquerorAnswer is the permanent's controller's answer: tap it
// (the carried ID), or the Conqueror's controller gets a Vampire. Keyed
// (#4291).
var charismaticConquerorAnswer = effects.MayYesNo("confirm/charismatic-conqueror-tap",
	func(ctx *effects.Context, r game.ConfirmAnswer) error {
		return charismaticConquerorTap(effects.CarryAt(r, 0))(ctx)
	},
	func(ctx *effects.Context, _ game.ConfirmAnswer) error { return charismaticConquerorToken(ctx) })
