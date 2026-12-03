package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldF043PumpPerLocusYouControl is "Whenever this creature attacks, it gets +1/+0 until end of turn
// for each Locus you control" (Swarm of Locus): the Locus its controller controls (itself
// included) counted as the trigger resolves, through the layered view.
func OldF043PumpPerLocusYouControl(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		n := 0
		locus := g.TextReaderForEffect(item).TextSubtype("Locus")
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Controller == item.Controller && c.HasSubtype(locus) {
				n++
			}
		}
		if n == 0 {
			return nil
		}
		return BoostUntilEOT{Target: item.SourceCardID, Power: n, Label: label}.Apply(NewContext(g, item))
	}
}

// OldF043ControlsWhiteBlueOrBlackPermanent is Taiga Stadium's "unless you control a white, blue, or
// black permanent", read as it enters through the layered colours.
func OldF043ControlsWhiteBlueOrBlackPermanent(g *game.Game, src *game.Card) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.InstanceID == src.InstanceID || c.Controller != src.Controller {
			continue
		}
		if c.HasColorWord("W") || c.HasColorWord("U") || c.HasColorWord("B") {
			return true
		}
	}
	return false
}

// OldF043WastesToken is Waste Land's Wastes token: a land with "{T}: Add {C}."
func OldF043WastesToken() game.Card { return TokenFromCatalog(printedOldF043WastesToken) }

// printedOldF043WastesToken is the token as PRINTED — the ability included, registered in
// TokenTemplates. It is not a basic land: the card's reminder text says only "It's a land with
// '{T}: Add {C}.'".
func printedOldF043WastesToken() TokenTemplate {
	return TokenTemplate{
		Slug: "wastes",
		Card: game.Card{
			Name:     "Wastes",
			TypeLine: "Token Land",
		},
		Mana: []game.ManaAbilityShape{{
			TapCost:  true,
			Produced: "{C}",
			Label:    "{T}: Add {C}",
		}},
		Text: "{T}: Add {C}.",
	}
}

// OldF043DestroyLandItsControllerCreatesWastes is Waste Land's "Destroy target nonbasic land. That
// land's controller creates a Wastes token": the controller is read before the destroy (Beast
// Within's order), and a land that left in response fizzles the whole ability (CR 608.2b).
func OldF043DestroyLandItsControllerCreatesWastes(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	target := item.Targets[0].ID
	controller, ok := ControllerOfTarget(ctx, target)
	if !ok {
		return nil
	}
	if err := (DestroyTarget{Target: target}).Apply(ctx); err != nil {
		return err
	}
	return CreateToken{Controller: controller, Template: OldF043WastesToken(), N: 1}.Apply(ctx)
}

// OldF043EyestalkCounter is the counter kind of Underdark Beholder.
const OldF043EyestalkCounter = "eyestalk"

// OldF043RemoveThatManyEyestalkCountersOrSacrificeBody is Underdark Beholder's "If it would be
// dealt damage, remove that many eyestalk counters from it instead. If you can't, sacrifice it.":
// the follow-up of the damage replacement. It removes as many counters as the damage would have
// dealt; when the Beholder has fewer, it can't remove that many and is sacrificed instead (CR
// 701.21). An on-disk key: never renamed, never reused.
var OldF043RemoveThatManyEyestalkCountersOrSacrificeBody = game.DelayedBody(
	"prevention/remove-that-many-eyestalk-counters-or-sacrifice-this", followUpRemoveEyestalkOrSacrifice)

func followUpRemoveEyestalkOrSacrifice(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
	info, ok := FollowUpThis(g, item)
	if !ok {
		return nil
	}
	n := ThatDamage(item)
	if n <= 0 {
		return nil
	}
	if info.Counters[OldF043EyestalkCounter] >= n {
		return g.AddCounterForEffect(item.SourceCardID, OldF043EyestalkCounter, -n)
	}
	return SacrificePermanent{Target: item.SourceCardID}.Apply(NewContext(g, item))
}

// OldF043RevealUntilMayCastFreeThenShuffle is "Reveal cards from the top of your library until you
// reveal a card that matches `pred`. You may cast it without paying its mana cost. Shuffle your
// library." for `player` (Underdark Beholder). The cast is offered during this resolution
// (CR 608.2g); with no such card, or no offer, the shuffle still happens, and the revealed cards
// never left the library, so they are shuffled in with the rest.
func OldF043RevealUntilMayCastFreeThenShuffle(ctx *Context, player uuid.UUID, name string, pred func(game.Card) bool) error {
	g := ctx.Game
	_, hit := RevealUntil(ctx, player, pred, name+" — reveal until a matching card")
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

// OldF043BeholderAttack is Underdark Beholder's attack trigger: reveal until an instant, sorcery
// or enchantment card whose mana value is less than the number of eyestalk counters on the
// Beholder (read as the trigger resolves, last-known if it left), may cast it free, then shuffle.
func OldF043BeholderAttack(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	counters := 0
	if info, ok := ctx.SourcePermanent(); ok {
		counters = info.Counters[OldF043EyestalkCounter]
	}
	return OldF043RevealUntilMayCastFreeThenShuffle(ctx, item.Controller, "Underdark Beholder", func(c game.Card) bool {
		return (c.IsInstant() || c.IsSorcery() || c.IsEnchantment()) && c.ManaValue() < counters
	})
}
