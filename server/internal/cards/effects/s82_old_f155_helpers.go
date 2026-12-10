package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f155_helpers.go — the host and augment predicates batch f155
// (Unstable, #6479) shares.

// f155HasAugmentCard reports whether the catalog row of the card with oracle
// ID `oracle` is an augment card's.
func f155HasAugmentCard(oracle string) bool {
	spec, ok := Lookup(oracle)
	return ok && (spec.AugmentTrigger != nil || spec.AugmentActivated != nil)
}

// F155HostOrHasAugment is "it's a host or has augment": a card with the Host
// supertype, an augment card, or a combined creature (a host combined with an
// augment card has that card's augment ability, game/augment.go).
func F155HostOrHasAugment(c game.Card) bool {
	if c.HasSupertype(game.HostSupertype) || f155HasAugmentCard(c.OracleID) {
		return true
	}
	for _, part := range c.MergedFrom {
		if f155HasAugmentCard(part.OracleID) {
			return true
		}
	}
	return false
}

// F155ThisBlocked is "whenever this creature blocks,": the creature is
// declared as a blocker, once however many attackers it blocks (CR 509.3a).
func F155ThisBlocked(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return ev.Kind == game.EventBlock && ev.CardID == source.InstanceID && ev.Amount <= 1
}

// F155ArtifactEnteredUnderYourControl is the condition "an artifact entered
// the battlefield under your control this turn" as an intervening "if"
// (CR 603.4).
type F155ArtifactEnteredUnderYourControl struct{}

func (F155ArtifactEnteredUnderYourControl) Holds(ctx *Context) bool {
	return ctx.Game.EnteredWithCardTypeThisTurn(ctx.Controller(), "artifact") > 0
}

// Condition declares no footprint: it reads the turn's entry tally.
func (F155ArtifactEnteredUnderYourControl) Condition() (game.FootprintStep, bool) {
	return game.FootprintStep{}, false
}

// F155AtEachEndStepIfAnArtifactEntered is "At the beginning of each end step,
// if an artifact entered the battlefield under your control this turn," as an
// augment condition (Robo-): checked as it triggers and as it resolves.
func F155AtEachEndStepIfAnArtifactEntered() AugmentTrigger {
	return func(h game.TriggeredAbility, _ string) game.TriggeredAbility {
		h.Watches = []game.EventKind{game.EventBeginEndStep}
		h.AppliesTo = func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return B15EndStepBegan(ev)
		}
		return InterveningIf(F155ArtifactEnteredUnderYourControl{}, h)
	}
}

// F155ThenCombineFoundAugment is the tail of Teacher's Pet's search: the found
// card (in the searcher's hand by now) is combined with the targeted host. A
// host that is no longer a legal target means the ability did nothing at all
// (CR 608.2b), so the search never ran.
var F155ThenCombineFoundAugment = CardTail("then/f155-combine-found-augment", func(ctx *Context, o game.TailOutcome) error {
	host, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	for _, id := range o.IDs {
		ctx.Game.CombineAugmentForEffect(ctx.Controller(), id, host)
	}
	return nil
})
