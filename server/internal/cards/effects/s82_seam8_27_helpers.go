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

// RevealTopMayPlayFree is "reveal the top card of your library. You may play
// it without paying its mana cost." for `player` (Quicksilver Sea's chaos
// ability), where a card not played stays on top: nothing moves it. A land
// is offered as a land play during the resolution only when the player could
// play a land now (CR 305.2b, 305.3: their turn, a land play left); any other
// card is offered as a free cast from the library during the resolution
// (CR 608.2g), whatever its mana value. Leaf-Crowned Elder's pieces, with the
// reveal unconditional.
func RevealTopMayPlayFree(ctx *Context, player uuid.UUID, name string) error {
	g := ctx.Game
	ids := g.RevealTopOfLibraryForEffect(player, ctx.Source(), 1, name+" — the top card of the library")
	if len(ids) == 0 {
		return nil
	}
	id := ids[0]
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	if c.IsLand() {
		if !g.CanPlayLandDuringResolutionForEffect(player, id) {
			return nil
		}
		return MayChoice{
			Player:   player,
			Question: name + " — play the revealed land without paying its mana cost?",
			YesLabel: "Play it",
			NoLabel:  "Leave it on top",
			Then:     oldC002KinshipPlayLand,
			Carry:    []uuid.UUID{id},
		}.Apply(ctx)
	}
	perm := AnySpell.On(g.FreeCastFromLibraryPermission(player, ctx.Source(), name))
	perm.LapseOnPass = game.LapseStaysInHand
	if len(FreeCastCandidates(g, &perm, []uuid.UUID{id})) == 0 {
		return nil
	}
	g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      player,
		Source:       ctx.Source(),
		Reason:       name,
		Cards:        []uuid.UUID{id},
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Leave it on top",
		Carry:        []uuid.UUID{id},
	})
	return nil
}

// YouCastYourFirstCreatureSpellEachTurn is "whenever you cast your first
// creature spell each turn" (Waystone's Guidance): the cast is a creature
// spell and the caster's tally shows it is their only creature spell this
// turn (Total less Noncreature, counted as the spell became cast).
func YouCastYourFirstCreatureSpellEachTurn(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventCast || ev.Actor != source.Controller {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || !c.IsCreature() {
		return false
	}
	t := g.CastTallyFor(ev.Actor)
	return t.Total-t.Noncreature == 1
}

// ThatPermanentSpellGainsBundle is "that spell gains <ability>" for a cast
// trigger whose ability is a triggered ability a permanent uses (Waystone's
// Guidance's mobilize 1): the catalog bundle `key` (ADR 0093) is granted to
// the spell the EventCast named, pinned to it, and carried to the permanent
// it becomes (CR 400.7a) for as long as that permanent exists. A spell that
// left the stack before this resolves gains nothing (CR 400.7).
func ThatPermanentSpellGainsBundle(key string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		spell := ctx.Trigger().Event.CardID
		if spell == uuid.Nil {
			return nil
		}
		g.GrantAbilitiesToPermanentSpellForEffect(ctx.Source(), spell, []string{key}, game.IndefiniteDuration(), item.Label)
		return nil
	}
}
