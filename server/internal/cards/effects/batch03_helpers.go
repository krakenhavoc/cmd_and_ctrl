package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// batch03_helpers.go — the shared bodies behind the card-coverage
// roadmap's batch 03 (#296, `edhrec_rank` 361–471).
//
// Its own file rather than helpers.go, per the convention #231 set:
// concurrent card batches collide on shared helper files. Every name
// here is b03-prefixed for the same reason — batches 02 and 04 are
// being written at the same time on sibling branches.

// b03TriMana is the "{T}: Add {A}, {B}, or {C}" every tri-land
// prints — a three-option pipe, the same shape the Temple cycle's
// two-option pipe and Birds of Paradise's five-option one take.
func B03TriMana(a, b, c string) ManaAbility {
	return ManaAbility{
		Cost:     ManaAbilityCost{Tap: true},
		Produced: "{" + a + "|" + b + "|" + c + "}",
		Label:    "Add {" + a + "}, {" + b + "}, or {" + c + "}",
	}
}

// b03ManaValueIs passes when the card's mana value is exactly n —
// Mental Misstep's "target spell with mana value 1". Same read as
// ManaValueLE (game.(*Game).ManaValueForEffect): on the stack {X}
// counts as the value chosen for it (CR 202.3e), so a {X}{U} spell
// cast with X=1 is mana value 2 and not a legal target, and a {X}
// spell cast with X=1 is mana value 1 and is. A card whose cost the
// engine can't read never passes.
func B03ManaValueIs(n int) CardPredicate {
	return func(g *game.Game, _ uuid.UUID, c game.Card) bool {
		mv, ok := g.ManaValueForEffect(c)
		return ok && mv == n
	}
}

// b03Nonbasic passes for a land without the basic supertype —
// Demolition Field's "target nonbasic land".
func B03Nonbasic() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return !IsBasicLand(c)
	}
}

// b03IsLandCard / b03IsArtifactCard are SearchLibrary predicates
// (which take a bare game.Card rather than a CardPredicate).
func B03IsLandCard(c game.Card) bool     { return c.IsLand() }
func B03IsArtifactCard(c game.Card) bool { return c.IsArtifact() }

// b03ArtifactsControlled counts the artifacts `player` controls —
// Dispatch's metalcraft check, evaluated at resolution. IsArtifact
// reads post-layer types since #354, so an animated artifact and a
// Mycosynth Lattice board both count.
func B03ArtifactsControlled(g *game.Game, player uuid.UUID) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == player && c.IsArtifact() {
			n++
		}
	}
	return n
}

// b03LandsControlled counts the lands `player` controls (post-layer
// types, like every Is* read since #354).
func B03LandsControlled(g *game.Game, player uuid.UUID) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == player && c.IsLand() {
			n++
		}
	}
	return n
}

// b03OpponentControlsMoreLands is Land Tax's intervening-if: "if an
// opponent controls more lands than you". Eliminated seats are not
// opponents.
func B03OpponentControlsMoreLands(g *game.Game, controller uuid.UUID) bool {
	mine := B03LandsControlled(g, controller)
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || !PlayerIsAnOpponent(g, controller, p.ID) {
			continue
		}
		if B03LandsControlled(g, p.ID) > mine {
			return true
		}
	}
	return false
}

// magecraftEvents are the events magecraft watches: "whenever you cast
// OR COPY an instant or sorcery spell" (CR 207.2c). A copy is created,
// not cast, so it has its own event (EventSpellCopied).
var MagecraftEvents = []game.EventKind{game.EventCast, game.EventSpellCopied}

// Magecraft is the ability word's trigger (CR 207.2c): "Whenever you
// cast or copy an instant or sorcery spell, <effect>" (#2090).
//
// It fires once per spell cast and once per spell copy, never twice for
// one object (CR 707.10 and 707.12):
//
//   - A copy put on the stack (Twincast, storm, casualty, Doublecast,
//     a Chain's "copy this spell") is created, not cast. Every such copy
//     is made by game.createSpellCopyLocked, which emits
//     EventSpellCopied and no EventCast.
//   - A copy CAST from another zone (Mizzix's Mastery, Spellweaver
//     Volute, a prepared card) is cast: it emits EventCast as it goes on
//     the stack and nothing as the card copy is made, so it triggers
//     once, as a cast, and a card copy nobody casts triggers nothing.
//
// "You" is the copy's controller, the player who copied it (CR 707.10b):
// an opponent's Reverberate on your spell is their copy and triggers
// their magecraft, not yours. Wrap it in Targeting for a magecraft with
// a target (Extus, Oriq Overlord).
func Magecraft(label string, effect Effect) game.TriggeredAbility {
	return OnAny(MagecraftEvents, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return InstantOrSorceryCastOrCopiedByYou(ev, source, g)
	}, label, effect)
}

// instantOrSorceryCastOrCopiedByYou is magecraft's trigger condition:
// the controller cast or copied an instant or sorcery spell.
func InstantOrSorceryCastOrCopiedByYou(ev game.Event, source *game.Card, g *game.Game) bool {
	if (ev.Kind != game.EventCast && ev.Kind != game.EventSpellCopied) || ev.Actor != source.Controller {
		return false
	}
	spell, ok := g.LookupCardForEffect(ev.CardID)
	return ok && (spell.IsInstant() || spell.IsSorcery())
}

// instantOrSorceryCastByYou is Guttersnipe's condition: the controller
// CAST an instant or sorcery. A copy does not satisfy it (CR 707.10);
// "cast or copy" is Magecraft above.
func InstantOrSorceryCastByYou(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind != game.EventCast || ev.Actor != source.Controller {
		return false
	}
	spell, ok := g.LookupCardForEffect(ev.CardID)
	return ok && (spell.IsInstant() || spell.IsSorcery())
}
