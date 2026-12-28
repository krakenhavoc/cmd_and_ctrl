package game

import (
	"slices"

	"github.com/google/uuid"
)

// face_up_copy.go — S82 (#5517): Vesuvan Shapeshifter.
//
//	"As this creature enters or is turned face up, you may choose another
//	 creature on the battlefield. If you do, until this creature is turned
//	 face down, it becomes a copy of that creature, except it has "At the
//	 beginning of your upkeep, you may turn this creature face down."
//	 Morph {1}{U}"
//
// # The duration
//
// "Until this creature is turned face down" is its own DurationKind,
// UntilTurnedFaceDown, pinned to the permanent. TurnFaceDownListedForEffect
// ends every such copy on the permanent it turns face down
// (endTurnedFaceDownCopiesLocked), before the permanent takes its face-down
// form, so the card under it is the Shapeshifter again and its own morph
// cost turns it back up. The pin ends it if the permanent leaves
// (CR 400.7).
//
// # As it enters
//
// The ordinary copy-selector replacement (copy_choice.go) with
// CopySelector.UntilTurnedFaceDown: the copy lands as the permanent enters,
// and settleTimedEntryCopyLocked re-files it under the new duration once
// the permanent has its entry stamp, as it does Cursed Mirror's "until end
// of turn".
//
// # As it is turned face up
//
// CR 614.1e makes "As [this permanent] is turned face up" a replacement
// effect, and CR 708.11 applies it while the permanent is being turned face
// up, not afterward. So for the special action the choice rides the
// payload (SpecialActionParams.CopyID, wire copy_id; uuid.Nil is "choose
// none"), is validated before anything is paid, and the copy is made
// before EventTurnedFaceUp goes out: a "when this is turned face up"
// ability of the creature copied sees it. It is not targeted (no "target"
// in the text), so hexproof and shroud do not stop the choice.
//
// When an EFFECT turns the permanent face up (CR 708.8) there is no
// payload, so its controller is asked with a may-pick over the same
// creatures (faceUpCopyPick) while the resolution that turned it is held
// open, and EventTurnedFaceUp waits on the answer.

// endTurnedFaceDownCopiesLocked ends every UntilTurnedFaceDown effect
// pinned to `id`, and reports whether it ended any. Same fresh-slice rule
// as the other event-ended durations: the backing array is shared with
// every undo snapshot.
//
// Caller must hold g.mu (write).
func (g *Game) endTurnedFaceDownCopiesLocked(id uuid.UUID) bool {
	matches := func(d Duration) bool { return d.Kind == UntilTurnedFaceDown && !d.Ended && d.Pinned == id }
	if !slices.ContainsFunc(g.ScopedEffects, func(e ScopedEffect) bool { return matches(e.Duration) }) {
		return false
	}
	next := make([]ScopedEffect, len(g.ScopedEffects))
	for i, e := range g.ScopedEffects {
		if matches(e.Duration) {
			e.Duration.Ended = true
		}
		next[i] = e
	}
	g.ScopedEffects = next
	g.sweepScopedStaticsLocked(false)
	g.materialiseDurationCopiesLocked()
	return true
}

// faceUpMayCopyLocked is the card's "as this is turned face up, you may
// choose another creature" declaration (FaceDownCast.AsTurnedFaceUpMayCopy),
// read off the catalog row of the card the face-down permanent `c` is, or
// nil.
func faceUpMayCopyLocked(c *Card) *AsTurnedFaceUpCopy {
	alt := FaceDownCastFor(faceUpCatalogKey(*c))
	if alt == nil || alt.FaceDown == nil {
		return nil
	}
	return alt.FaceDown.AsTurnedFaceUpMayCopy
}

// FaceUpCopyOptionsForEffect is the creatures on the battlefield, other
// than `source`, that the face-down permanent `source` could become a copy
// of as it is turned face up, in battlefield order. Nil when the card
// prints no such clause.
//
// Caller must hold g.mu (read or write). Read-only.
func (g *Game) FaceUpCopyOptionsForEffect(source uuid.UUID) []uuid.UUID {
	c := findBattlefieldCard(g, source)
	if c == nil || faceUpMayCopyLocked(c) == nil {
		return nil
	}
	return g.otherCreaturesLocked(source)
}

// otherCreaturesLocked is every creature on the battlefield but `source`.
func (g *Game) otherCreaturesLocked(source uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for i := range g.Battlefield.Cards {
		h := &g.Battlefield.Cards[i]
		if h.InstanceID != source && h.IsCreature() {
			out = append(out, h.InstanceID)
		}
	}
	return out
}

// checkFaceUpCopyLocked validates the creature named for "you may choose
// another creature": none is always allowed (the "may"), one is refused
// for a card that prints no such clause, and must otherwise be one of
// FaceUpCopyOptionsForEffect.
func (g *Game) checkFaceUpCopyLocked(source, copyID uuid.UUID) error {
	if copyID == uuid.Nil {
		return nil
	}
	if !slices.Contains(g.FaceUpCopyOptionsForEffect(source), copyID) {
		return ErrInvalidParam
	}
	return nil
}

// copyAsTurnedFaceUpLocked makes the just-turned-up permanent a copy of
// `chosen` until it is turned face down, for a card that prints the
// clause. With no creature chosen and `fromEffect`, it asks the
// controller instead, and reports true: EventTurnedFaceUp is then emitted
// by the answer (faceUpCopyPick), carrying `actor` and `source`. False in
// every other case, and the caller emits the event.
//
// Caller must hold g.mu (write).
func (g *Game) copyAsTurnedFaceUpLocked(cardID, chosen, actor, source uuid.UUID, x int, fromEffect bool) bool {
	c := findBattlefieldCard(g, cardID)
	if c == nil {
		return false
	}
	alt := FaceDownCastFor(faceUpCatalogKey(*c))
	if alt == nil || alt.FaceDown == nil || alt.FaceDown.AsTurnedFaceUpMayCopy == nil {
		return false
	}
	grant := alt.FaceDown.AsTurnedFaceUpMayCopy.Grant
	if chosen != uuid.Nil {
		g.becomeCopyAsTurnedFaceUpLocked(cardID, chosen, grant)
		return false
	}
	// A special action that named none chose none. An effect's turn-up
	// with an {X} cannot happen (an effect pays no cost), so x is always
	// zero on the asking path.
	if !fromEffect || x != 0 {
		return false
	}
	options := g.otherCreaturesLocked(cardID)
	if len(options) == 0 {
		return false
	}
	id := g.QueueChooseCardsForEffect(ChooseCardsPrompt{
		Chooser:  c.Controller,
		Source:   cardID,
		Question: EffectiveOf(c).Name + " — choose another creature for it to become a copy of as it is turned face up?",
		Cards:    options,
		Min:      0,
		Max:      1,
		LiveZone: ZoneBattlefield,
		ThenKey:  faceUpCopyPick,
		Carry:    []uuid.UUID{actor, source},
	})
	return id != uuid.Nil
}

// becomeCopyAsTurnedFaceUpLocked registers the copy: `cardID` becomes a copy
// of `chosen`, with the bundle `grant` added to the copied values
// (CR 707.9a), until it is turned face down. A creature that is no longer
// on the battlefield is not copied.
//
// Caller must hold g.mu (write).
func (g *Game) becomeCopyAsTurnedFaceUpLocked(cardID, chosen uuid.UUID, grant string) {
	h := findBattlefieldCard(g, chosen)
	if h == nil || chosen == cardID || !h.IsCreature() {
		return
	}
	v, ok := g.CopiableValuesForEffect(chosen)
	if !ok {
		return
	}
	if grant != "" {
		v.GrantAbility(grant)
	}
	self := findBattlefieldCard(g, cardID)
	if self == nil {
		return
	}
	label := EffectiveOf(self).Name + " — a copy until it is turned face down"
	if g.BecomeCopyForEffect(cardID, chosen, []uuid.UUID{cardID}, v, Duration{Kind: UntilTurnedFaceDown}, label) {
		// CR 708.11, and Aquamorph Entity's ruling: a Shapeshifter turned
		// face up as a copy of one makes the Entity's own choice.
		g.asTurnedFaceUpChoiceLocked(cardID)
	}
}

// faceUpCopyPick makes the permanent a copy of the creature picked, if any,
// then emits the EventTurnedFaceUp the turn-up was holding (Carry is the
// effect's actor and source). An on-disk key: never renamed, never reused.
//
// Registered from init: the copy can ask the copied card's own "as this is
// turned face up" choice, which reaches code that names this key.
var faceUpCopyPick ChooseCardsThen

func init() {
	faceUpCopyPick = RegisterChooseCardsThen("choose-cards/engine-copy-as-turned-face-up", faceUpCopyPicked)
}

func faceUpCopyPicked(g *Game, r CardsChosen) error {
	c := findBattlefieldCard(g, r.Source)
	if c == nil || c.FaceDownIsPermanent() {
		return nil
	}
	if len(r.Picked) > 0 {
		if alt := FaceDownCastFor(faceUpCatalogKey(*c)); alt != nil && alt.FaceDown != nil && alt.FaceDown.AsTurnedFaceUpMayCopy != nil {
			g.becomeCopyAsTurnedFaceUpLocked(r.Source, r.Picked[0], alt.FaceDown.AsTurnedFaceUpMayCopy.Grant)
		}
	}
	var actor, source uuid.UUID
	if len(r.Carry) == 2 {
		actor, source = r.Carry[0], r.Carry[1]
	}
	g.EmitEvent(Event{
		Kind:   EventTurnedFaceUp,
		Actor:  actor,
		Source: source,
		CardID: r.Source,
	})
	return nil
}
