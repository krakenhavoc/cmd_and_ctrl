package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// morph.go — #1194 / ADR 0082: morph (CR 702.37), megamorph
// (CR 702.37) and disguise (CR 702.168).
//
// Each of the three is printed as TWO permissions on one line, and a
// card file should spell out only the half that varies:
//
//	"Morph {1}{U}"  =  you may cast this face down as a 2/2 for {3}
//	                +  you may turn it face up for {1}{U}
//
// The {3} is the KEYWORD's (identical on every card that prints any of
// the three) and lives here; the face-up cost is the card's and is the
// only argument. The same division effects.Foretell already draws
// between foretell's fixed {2} and the card's own foretell cost.
//
// Nothing else belongs in the card file either. The face-down object,
// its 2/2 body, its missing text, the controller-only look, the
// turn-face-up special action, megamorph's counter and CR 708.9's
// reveal on the way out are the keyword's, and the engine carries all
// seven.

// MorphCastCost is what casting a card face down costs — {3} on every
// card that prints morph (CR 702.37b), megamorph (CR 702.37b) or
// disguise (CR 702.168a). The card's own printed cost is what it
// costs to turn the permanent back FACE UP, which is the argument
// each constructor takes.
const MorphCastCost = "{3}"

// Morph is "Morph <cost>" — CR 702.37a. `cost` is the printed MORPH
// COST, what the controller pays to turn the permanent face up, not
// what the face-down cast costs.
//
// Give it to the card the way its oracle text reads:
//
//	AlternativeCosts: []game.AlternativeCost{Morph("{1}{U}")},
//
// A creature with morph and nothing else is otherwise a plain Spec:
// the face-down body is a rules projection, not a second card file.
func Morph(cost string) game.AlternativeCost {
	return faceDownCast("morph", "Morph", game.FaceDownMorphed, cost, false)
}

// Megamorph is "Megamorph <cost>" — CR 702.37b. Morph, plus a +1/+1
// counter when the permanent is turned face up (CR 702.37b).
func Megamorph(cost string) game.AlternativeCost {
	return faceDownCast("megamorph", "Megamorph", game.FaceDownMorphed, cost, true)
}

// Disguise is "Disguise <cost>" — CR 702.168a. Morph, but the
// face-down permanent has ward {2} (CR 702.168b), which rides the
// KIND rather than this declaration: FaceDownKind.HasWard is the
// predicate and the engine hangs the ability off it, so a card file
// never writes the ward down.
func Disguise(cost string) game.AlternativeCost {
	return faceDownCast("disguise", "Disguise", game.FaceDownDisguised, cost, false)
}

// faceDownCast is the shared body of the three. One function because
// the three keywords differ in exactly three values — the wire key,
// the printed word, and which of (face-down kind, counter) they carry
// — and a copy each would be three places for the {3} to drift.
func faceDownCast(key, printed string, kind game.FaceDownKind, faceUpCost string, counter bool) game.AlternativeCost {
	return game.AlternativeCost{
		Key: key,
		// The label is the picker row, so it says what the player is
		// about to DO as well as which keyword they are using: the
		// cost in it is the {3} being paid now, never the face-up
		// cost printed on the card.
		Label:    printed + " — cast face down " + MorphCastCost,
		ManaCost: MorphCastCost,
		FaceDown: &game.FaceDownCast{
			Kind:          kind,
			FaceUpCost:    faceUpCost,
			FaceUpCounter: counter,
		},
	}
}

// Spellmorph is "Spellmorph <cost> (You may cast this card face down as a
// 2/2 creature for {3}. Cast it any time for its spellmorph cost.)"
// (Spellmorph Raise Dead, a Mystery Booster 2 playtest card; S11-09). Two
// offers: morph's face-down cast for {3}, with no way face up (the card is
// an instant or sorcery, CR 701.40g), and the cast of the face-down
// permanent's card from the battlefield for `cost`
// (game/cast_from_battlefield.go). Declare them with the battlefield among
// the card's cast zones:
//
//	CastableZones:    []game.ZoneKind{game.ZoneBattlefield},
//	AlternativeCosts: Spellmorph("{B}"),
func Spellmorph(cost string) []game.AlternativeCost {
	down := faceDownCast("morph", "Spellmorph", game.FaceDownMorphed, "", false)
	down.FaceDown.NoTurnFaceUp = true
	return []game.AlternativeCost{down, {
		Key:      "spellmorph",
		Label:    "Spellmorph — cast it " + cost,
		ManaCost: cost,
		FromZone: game.ZoneBattlefield,
	}}
}

// MorphReveal is "Morph—Reveal a <colour> card in your hand" (#6249,
// CR 702.37a/e): morph whose morph cost is not mana but revealing one
// card of colour `color` ("W", "U", "B", "R" or "G") from the
// controller's hand. Temur Charger's is MorphReveal("G").
func MorphReveal(color string) game.AlternativeCost {
	ac := faceDownCast("morph", "Morph", game.FaceDownMorphed, "", false)
	ac.FaceDown.FaceUpReveal = color
	return ac
}

// AsTurnedFaceUp adds the card's printed "As this creature is turned
// face up, put N +1/+1 counters on it" to its morph, megamorph or
// disguise declaration (CR 614.1e, #5237):
//
//	AlternativeCosts: []game.AlternativeCost{
//		AsTurnedFaceUp(Disguise("{5}{U}"), game.AsTurnedFaceUpCounters{N: 4}),
//	},
//
// A computed count goes in Count instead of N. The engine applies it as
// the permanent turns face up, by any route, before any "when this is
// turned face up" trigger sees it (CR 708.11). `ac` is copied, never
// modified.
func AsTurnedFaceUp(ac game.AlternativeCost, up game.AsTurnedFaceUpCounters) game.AlternativeCost {
	if ac.FaceDown == nil {
		panic("effects.AsTurnedFaceUp: " + ac.Key + " is not a face-down cast")
	}
	fd := *ac.FaceDown
	fd.AsTurnedFaceUp = &up
	ac.FaceDown = &fd
	return ac
}

// WhenThisIsTurnedFaceUp — "When this permanent is turned face up,
// ..." (CR 708.8). Willbender, Kadena's Silencer, the whole
// morph-trigger family.
//
// An ordinary triggered ability watching an ordinary event kind, on
// the battlefield, with the default zone list — and that is the point
// of EventTurnedFaceUp existing. The ability is on the permanent,
// which has no text at all while it is face down (CR 708.2a), so the
// trigger is only harvestable in the instant AFTER the state is
// cleared. turnFaceUpLocked clears first and emits second for exactly
// that reason (ADR 0082 decision 7).
func WhenThisIsTurnedFaceUp(label string, effect Effect) game.TriggeredAbility {
	t := On(game.EventTurnedFaceUp, Self, label, effect)
	t.TurnedUp = true
	return t
}

// WhenThisEntersOrIsTurnedFaceUp is "When this creature enters or is
// turned face up, ...": one ability, two conditions (Ponyback Brigade).
func WhenThisEntersOrIsTurnedFaceUp(label string, effect Effect) game.TriggeredAbility {
	t := OnAny([]game.EventKind{game.EventETB, game.EventTurnedFaceUp}, Self, label, effect)
	t.TurnedUp = true
	return t
}
