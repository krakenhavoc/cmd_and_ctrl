package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c009_helpers.go — "you gain protection from the color of your
// choice until end of turn" (Seht's Tiger, Commander 2017): the player-level
// half of Knight of Dawn's creature grant (ChooseProtectionColorFor).

// playerProtectionFromChosenColor is the tail once the colour is known: the
// controller gains protection from it until end of turn (CR 702.16j). An
// on-disk key.
var playerProtectionFromChosenColor = CardTail("then/player-protection-from-chosen-color-until-eot", func(ctx *Context, o game.TailOutcome) error {
	token := game.ProtectionFromColor(o.Tail.Word)
	if token == "" || len(o.Tail.Words) == 0 {
		return nil
	}
	return GainPlayerKeyword{
		Player:   o.Tail.Player,
		Keyword:  token,
		Label:    o.Tail.Words[0] + " — you gain " + token,
		Duration: DurationUntilEndOfTurn(ctx),
	}.Apply(ctx)
})

// ChoosePlayerProtectionColor asks the controller for the colour they gain
// protection from until end of turn.
func ChoosePlayerProtectionColor(ctx *Context, name string) {
	then := ctx.ItemTail(playerProtectionFromChosenColor)
	then.Words = []string{name}
	ChooseColorTail(game.ColorForProtection, ctx.Game, ctx.Controller(), ctx.Source(),
		name+" — choose a color to gain protection from", then)
}

// TargetPlayerClauseDiscards is "target player discards N cards" as a step
// body: the first target clause's player picks N cards from their own hand
// (CR 701.9a); a player who is gone, or holds fewer, discards what they can.
func TargetPlayerClauseDiscards(n int) func(ctx *Context) error {
	return func(ctx *Context) error {
		t, ok := ctx.ClauseTarget(0)
		if !ok || t.Kind != game.TargetPlayer {
			return nil
		}
		ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{Player: t.ID, Source: ctx.Item.SourceCardID, N: n})
		return nil
	}
}
