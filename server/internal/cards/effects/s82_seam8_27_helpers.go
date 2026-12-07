package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_27_helpers.go — the one-off stack and casting seams of GAP8 seam
// S8-27 (#6479): each card's own small piece, written as data and resolution
// helpers, with no new route from Game to a func.

// RevealUntilSharesManaValueMustCastFreeThenShuffle is The Crimson Avenger's
// "Reveal cards from the top of your library until you reveal a card that
// shares a mana value with it. Cast that card without paying its mana cost.
// Then shuffle your library." for `player`, where `mv` is the mana value of
// the targeted spell read as the trigger resolves. The cast is an instruction
// (CR 608.2g), so the offer is a Must: refused only when there is no legal
// cast (a land, or a card with no legal target). The revealed cards never
// left the library, so the shuffle puts them back in with the rest, whether
// or not the card was cast.
func RevealUntilSharesManaValueMustCastFreeThenShuffle(ctx *Context, player uuid.UUID, mv int, name string) error {
	g := ctx.Game
	_, hit := RevealUntil(ctx, player, func(c game.Card) bool {
		v, ok := g.ManaValueForEffect(c)
		return ok && v == mv
	}, name+" — reveal until a card that shares a mana value with it")
	if hit == uuid.Nil {
		return g.ShuffleLibraryForEffect(player)
	}
	if c, ok := g.LookupCardForEffect(hit); ok && c.IsLand() {
		// A land card can't be cast (CR 305.9's "played", never "cast").
		return g.ShuffleLibraryForEffect(player)
	}
	perm := game.CastPermission{
		Player:     player,
		Zone:       game.ZoneLibrary,
		Duration:   g.UntilEndOfTurnDuration(),
		Cost:       "{0}",
		Timing:     game.TimingFlash,
		CastOnly:   true,
		Source:     ctx.Source(),
		SourceName: name,
		Label:      name + " — cast it without paying its mana cost",
	}
	if g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      player,
		Source:       ctx.Source(),
		Reason:       name,
		Cards:        []uuid.UUID{hit},
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Can't cast it",
		Then:         spellshiftShuffle,
		Must:         true,
	}) {
		return nil
	}
	return g.ShuffleLibraryForEffect(player)
}

// ChooseOneNotChosenDuringYourLastCombat — "choose one that wasn't chosen
// during your last combat —" (By Elspeth's Command, Yotian Courier): the
// bullet this object's ability chose during its controller's previous combat
// phase is withheld (game.ModeMemoryLastCombat). The previous combat is the
// one before the combat in progress: an extra combat this turn is one, and
// with no combat since the object arrived every bullet is open.
func ChooseOneNotChosenDuringYourLastCombat(options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{
		Prompt: "Choose one that wasn't chosen during your last combat", Options: options, Min: 1, Max: 1,
		NotChosen: game.ModeMemoryLastCombat,
	}
}
