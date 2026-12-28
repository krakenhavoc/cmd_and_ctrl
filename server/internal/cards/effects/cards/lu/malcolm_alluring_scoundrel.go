package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Malcolm, Alluring Scoundrel — 2/1 Legendary Creature — Siren Pirate
// for {1}{U}:
//
//	"Flash
//	 Flying
//	 Whenever Malcolm, Alluring Scoundrel deals combat damage to a
//	 player, put a chorus counter on it. Draw a card, then discard a
//	 card. If there are four or more chorus counters on Malcolm, you
//	 may cast the discarded card without paying its mana cost."
//
// A two-mana flier that loots every time it connects and, from the
// fourth connection on, pays the loot back: the card you pitch is
// cast for free out of the graveyard. The counters are the clock, so
// the card rewards a table that cannot profitably block a 2/1 flier
// four times.
//
// # The order is the card
//
// Counter, then draw, then discard, then the check. The counter goes
// on FIRST, which is why the fourth hit is the one that pays — the
// "four or more" reads the counter this trigger just placed. The
// draw is above the discard (a loot, not a rummage), so the card
// pitched may be the one just drawn. And the check is read after the
// discard prompt is answered. If Malcolm has left by then, the count is
// the one he left with (CR 608.2h).
//
// # The free cast is made as the trigger resolves
//
// "You may cast the discarded card" names no duration, so the cast is
// made while the trigger resolves, or not at all (CR 608.2g, #9256): one
// resolution_cast prompt over the discarded card in the graveyard, priced
// at {0} and whatever the card's own timing. Declined, the card stays in
// the graveyard and can't be cast later. A discarded land is no spell and
// asks nothing.
//
// Chorus counters are an ordinary named counter — Card.Counters is
// string-keyed and needs no registry entry, the same way "muster" and
// "slumber" do not have one.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3bba3b36-f8d7-4fd6-892a-797226210b6e",
		Name:            "Malcolm, Alluring Scoundrel",
		Completeness:    effects.CompletenessFull,
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		PrintedKeywords: []string{"flash", "flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer(
				"Malcolm, Alluring Scoundrel — chorus counter, draw, then discard",
				malcolmChorusAndLoot),
		},
	})
}

// malcolmChorusCounter is the counter the card prints. Free-form, like
// every other card-specific counter name in the catalog.
const MalcolmChorusCounter = "chorus"

// malcolmChorusThreshold is the printed "four or more".
const malcolmChorusThreshold = 4

// malcolmChorusAndLoot is the whole trigger: counter, draw, discard,
// and the offer hung off the discard's continuation so it reads the
// card that really left the hand (#1027) rather than guessing at it
// from a hand-size subtraction.
func malcolmChorusAndLoot(g *game.Game, item *game.StackItem) error {
	source, controller := item.SourceCardID, item.Controller
	// #1290: the draw/discard/offer sequence must not start until the
	// chorus counter has LANDED — a Doubling Season / Hardened Scales
	// board can pause the placement on a CR 616 ordering prompt, and
	// starting the discard prompt before that resolves would leave
	// two independent prompts open with no guaranteed order, so
	// malcolmOfferFreeCast's "four or more" check could read the
	// pre-placement count.
	then := game.KeyedTail{Ref: malcolmDrawAfterCounter, Player: controller, Source: source}
	if effects.SourceIsNewObject(g, item) {
		return then.Run(g, nil) // no counter on the new object (CR 400.7)
	}
	return g.AddCounterByKeyedForEffect(uuid.Nil, source, MalcolmChorusCounter, 1, then)
}

// malcolmDrawAfterCounter is the draw and discard behind the chorus counter,
// once it has landed (#4253 slice 7). An on-disk key: never renamed, never
// reused.
var malcolmDrawAfterCounter = game.RegisterTail("malcolm/draw-after-counter", func(g *game.Game, o game.TailOutcome) error {
	return g.DrawNThenForEffect(o.Tail.Player, 1, game.DrawThen{
		Ref: malcolmDiscardThen, Player: o.Tail.Player, Source: o.Tail.Source,
	})
})

// malcolmOfferFreeCast is the last sentence. It is reached even when
// nothing was discarded (an empty hand discards as many as it can,
// which is none) and does nothing then — there is no "the discarded
// card" to name.
//
// Captures nothing but IDs, so an undo replays it against the restored
// game.
func malcolmOfferFreeCast(g *game.Game, controller, source uuid.UUID, discarded []uuid.UUID) error {
	if len(discarded) == 0 {
		return nil
	}
	// A Malcolm that has left by now still has the count he left with
	// (CR 608.2h).
	if malcolmChorusCounters(g, source) < malcolmChorusThreshold {
		return nil
	}
	malcolmOffer(g, controller, source, discarded[0])
	return nil
}

// malcolmChorusCounters is Malcolm's count: his own while he is on the
// battlefield, and the one he left with once he is not.
func malcolmChorusCounters(g *game.Game, source uuid.UUID) int {
	if c, ok := effects.BattlefieldCardForEffect(g, source); ok {
		return c.Counters[MalcolmChorusCounter]
	}
	info, _ := g.LastKnownPermanentForEffect(source)
	return info.Counters[MalcolmChorusCounter]
}

// malcolmOffer asks for the cast over the discarded card, during the
// resolution (CR 608.2g). It reports false when no resolution is open.
func malcolmOffer(g *game.Game, controller, source, card uuid.UUID) bool {
	perm := malcolmPermission(controller, source)
	c, ok := g.LookupCardForEffect(card)
	if !ok || !perm.OffersASpell(c) {
		return true
	}
	return g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      controller,
		Source:       source,
		Reason:       malcolmName,
		Cards:        []uuid.UUID{card},
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: effects.DeclineLeaveInGraveyard,
	})
}

const malcolmName = "Malcolm, Alluring Scoundrel"

// malcolmPermission is the free cast of the discarded card.
func malcolmPermission(controller, source uuid.UUID) game.CastPermission {
	return game.CastPermission{
		Player: controller,
		// Named explicitly rather than filled in from wherever the card
		// landed: a card a replacement sent somewhere else is not "the
		// discarded card" in the graveyard, and the grant should be
		// refused rather than follow it.
		Zone: game.ZoneGraveyard,
		// "{0}", not empty: an empty Cost means "pay the printed cost",
		// which is the opposite of what this clause grants.
		Cost:        "{0}",
		CastOnly:    true,
		Timing:      game.TimingFlash,
		LapseOnPass: game.LapseStaysInHand,
		Source:      source,
		SourceName:  malcolmName,
		Label:       malcolmName + " — cast it without paying its mana cost",
	}
}

// MalcolmFreeCast is the answer to the yes/no the card asked before #9256
// (#4361). Nothing asks it now: it is kept for a game saved with one open.
// A yes makes today's offer. An on-disk key: never renamed, never reused.
var MalcolmFreeCast = game.RegisterMayCastThen("may-cast/malcolm-free-cast", func(g *game.Game, r game.MayCastAnswer) error {
	if r.Accepted && !malcolmOffer(g, r.Chooser, r.Source, r.Card) {
		g.GrantCastPermissionOverCardForEffect(r.Card, malcolmPermission(r.Chooser, r.Source))
	}
	return nil
})

// malcolmDiscardThen is the continuation of the trigger's draw: the
// discard, and the free-cast offer hung off it, open only once the
// draw has resolved (#2391).
var malcolmDiscardThen = game.RegisterDrawThen("malcolm-discard", func(g *game.Game, d game.DrawThen) error {
	return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player:   d.Player,
		Source:   d.Source,
		N:        1,
		Question: "Malcolm, Alluring Scoundrel — discard a card",
	}, malcolmFreeCastOffer, nil)
})

// malcolmFreeCastOffer is the free-cast offer hung off the discard,
// keyed (#4264): a table waiting on the discard is a restore point.
var malcolmFreeCastOffer = game.RegisterDiscardThen("choose-cards/malcolm-free-cast-offer", func(g *game.Game, r game.DiscardsDone) error {
	return malcolmOfferFreeCast(g, r.Player, r.Source, r.Discarded.Cards())
})
