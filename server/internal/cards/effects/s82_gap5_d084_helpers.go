package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap5_d084_helpers.go — shapes of gap batch d084 (#5595, S82).

// SacrificeEnchantedOnLeave is "When this Aura leaves the battlefield,
// enchanted permanent's controller sacrifices it" (Reality Acid): the permanent
// is the one the Aura was attached to as it last existed (CR 608.2h). An Aura
// that left because its host did, or whose host is no longer the same object,
// sacrifices nothing. Parallax Dementia's destruction, as a sacrifice.
func SacrificeEnchantedOnLeave(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	info, ok := ctx.SourcePermanent()
	if !ok || info.AttachedTo.Kind != game.TargetCard || info.AttachedTo.ID == uuid.Nil {
		return nil
	}
	host := info.AttachedTo.ID
	if info.AttachedObject != nil && g.ObjectEpochForEffect(host) != info.AttachedObject.Epoch {
		return nil
	}
	if !OnBattlefield(g, host) {
		return nil
	}
	return SacrificePermanent{Target: host}.Apply(ctx)
}

// DrainTargetPlayerOne is "target player loses 1 life and you gain 1 life"
// (Roiling Horror): the target the ability announced, if it is still legal,
// loses 1 life, and the ability's controller gains 1 life.
func DrainTargetPlayerOne(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if victim := TargetedPlayerOf(ctx); victim != uuid.Nil {
		if err := (GainLife{Player: victim, Amount: -1}).Apply(ctx); err != nil {
			return err
		}
	}
	return GainLife{Amount: 1}.Apply(ctx)
}

// spellshiftShuffle is "then the player shuffles", run once the free cast is
// answered: the revealed cards never left the library, so they are shuffled in
// with the rest. An on-disk key.
var spellshiftShuffle = game.RegisterChooseCardsThen("resolution-cast/spellshift-shuffle",
	func(g *game.Game, r game.CardsChosen) error { return g.ShuffleLibraryForEffect(r.Chooser) })

// ThenChooserShuffles is spellshiftShuffle for another card whose free
// cast is followed by "then shuffle" (Ring Out, S10-16): the chooser
// shuffles their library once the cast is answered.
var ThenChooserShuffles = spellshiftShuffle

// RevealUntilInstantOrSorceryMayCastFreeThenShuffle is Spellshift's second
// sentence for `player` (the countered spell's controller): reveal cards from
// the top of their library until an instant or sorcery card, they may cast it
// without paying its mana cost during this resolution (CR 608.2g), then they
// shuffle. With no such card, or no offer, the shuffle still happens.
func RevealUntilInstantOrSorceryMayCastFreeThenShuffle(ctx *Context, player uuid.UUID, name string) error {
	g := ctx.Game
	_, hit := RevealUntil(ctx, player, func(c game.Card) bool { return c.IsInstant() || c.IsSorcery() },
		name+" — reveal until an instant or sorcery card")
	if hit == uuid.Nil {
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
		DeclineLabel: "Don't cast it",
		Then:         spellshiftShuffle,
	}) {
		return nil
	}
	return g.ShuffleLibraryForEffect(player)
}
