package game

import (
	"strconv"

	"github.com/google/uuid"
)

// exile_countdown.go — a suspend-like countdown an effect gives a card in
// exile (#5458). Uvilda, Dean of Perfection is the card:
//
//	"{T}: You may exile an instant or sorcery card from your hand and put
//	 three refine counters on it. It gains 'At the beginning of your
//	 upkeep, if this card is exiled, remove a refine counter from it' and
//	 'When the last refine counter is removed from this card, if it's
//	 exiled, you may cast it. It costs {4} less to cast this way.'"
//
// The two granted abilities are suspend's two exile-zone triggers
// (CR 702.62a, suspend.go) with their own counter and their own cast, so
// they are built the way #4455 built a GRANTED suspend: a plain-data
// marker on the exiled card (Card.ExileCountdown), from which triggersOf
// derives the two triggers, and which MoveCard clears on the next zone
// change (CR 400.7). No closure is reachable from Game, and the marker is
// carried by the snapshot, so a waiting countdown is a restore point.
//
//	113.10 Effects can add or remove abilities of objects. An effect that
//	       adds an ability will state that the object "gains" or "has"
//	       that ability, or similar.
//	603.4  A triggered ability may read "When/Whenever/At [trigger
//	       event], if [condition], [effect]." … If the ability triggers,
//	       it checks the stated condition again as it resolves.
//	601.2f … Some effects may increase or reduce the cost to pay …
//
// "If this card is exiled" is the harvest itself (the zone walk offers the
// triggers only to a card in exile) and is read again as each resolves.
// "You" is the card's owner while it is in exile, which the zone harvest
// hands the triggers as the source's controller (trigger_zones.go).
//
// Alaundo the Seer (#5490) is the second card, and uses the same marker with
// three more bits: his grant is only the last-counter ability (NoUpkeep: the
// counters come off by his own ability and by anything else, never by an
// upkeep trigger the card does not print), the cast is without paying its
// mana cost (Free), and "if you cast a creature spell this way, it gains
// haste until end of turn" (HasteUntilEndOfTurn, the permission's own
// Gains riders, cast_gains.go).
//
// The two differ from suspend's in what they ask: the upkeep trigger
// needs no counter to trigger ("if this card is exiled", not "if it is
// suspended"), and the cast is not free: it is a cast "you may" make
// during the resolution (CR 608.2g), paying the card's cost reduced by
// CostLess generic mana (CastPermission.CostLess), with no haste.

// ExileCountdown is Card.ExileCountdown: the counter a granted countdown
// removes and the reduction of its cast. The zero value is no countdown.
type ExileCountdown struct {
	// Counter is the counter kind removed each upkeep, and whose last
	// removal offers the cast ("refine").
	Counter string
	// CostLess is the cast's "It costs {N} less to cast this way".
	CostLess int
	// NoUpkeep leaves out the upkeep ability: the grant is the
	// last-counter ability alone (Alaundo the Seer).
	NoUpkeep bool
	// Free is "you may cast it without paying its mana cost" in place of
	// CostLess.
	Free bool
	// HasteUntilEndOfTurn is "If you cast a creature spell this way, it
	// gains haste until end of turn."
	HasteUntilEndOfTurn bool
}

// Active reports whether the card has a countdown.
func (e ExileCountdown) Active() bool { return e.Counter != "" }

// ExileCountdownSnapshot is Card.ExileCountdown on disk.
type ExileCountdownSnapshot struct {
	Counter  string `json:"counter"`
	CostLess int    `json:"costLess,omitempty"`
	// NoUpkeep, Free and HasteUntilEndOfTurn are additive within the
	// snapshot version: absent on every older point, which reads as false.
	NoUpkeep            bool `json:"noUpkeep,omitempty"`
	Free                bool `json:"free,omitempty"`
	HasteUntilEndOfTurn bool `json:"hasteUntilEndOfTurn,omitempty"`
}

func exileCountdownToSnapshot(e ExileCountdown) *ExileCountdownSnapshot {
	if !e.Active() {
		return nil
	}
	return &ExileCountdownSnapshot{Counter: e.Counter, CostLess: e.CostLess,
		NoUpkeep: e.NoUpkeep, Free: e.Free, HasteUntilEndOfTurn: e.HasteUntilEndOfTurn}
}

func exileCountdownFromSnapshot(s *ExileCountdownSnapshot) ExileCountdown {
	if s == nil || s.Counter == "" {
		return ExileCountdown{}
	}
	return ExileCountdown{Counter: s.Counter, CostLess: max(s.CostLess, 0),
		NoUpkeep: s.NoUpkeep, Free: s.Free, HasteUntilEndOfTurn: s.HasteUntilEndOfTurn}
}

// GrantExileCountdownForEffect gives the exiled card `cardID` the two
// countdown abilities over `counter`, its cast costing `costLess` less.
// A card no longer in exile is left alone (CR 608.2b); an empty counter
// gives nothing. Reports whether the grant landed.
//
// Caller must hold g.mu (write).
func (g *Game) GrantExileCountdownForEffect(cardID uuid.UUID, counter string, costLess int) bool {
	return g.GrantExileCountdownWithForEffect(cardID, ExileCountdown{Counter: counter, CostLess: costLess})
}

// GrantExileCountdownWithForEffect is GrantExileCountdownForEffect for a
// countdown with the optional parts set (Alaundo the Seer's last-counter
// ability alone, cast free, with haste until end of turn).
//
// Caller must hold g.mu (write).
func (g *Game) GrantExileCountdownWithForEffect(cardID uuid.UUID, e ExileCountdown) bool {
	if e.Counter == "" {
		return false
	}
	c := exiledCardByIDLocked(g, cardID)
	if c == nil {
		return false
	}
	e.CostLess = max(e.CostLess, 0)
	c.ExileCountdown = e
	return true
}

// ExileCountdownUpkeepLabel is the first granted ability's text.
func ExileCountdownUpkeepLabel(counter string) string {
	return "At the beginning of your upkeep, if this card is exiled, remove " + articleFor(counter) + " " + counter + " counter from it."
}

// ExileCountdownCastLabel is the second granted ability's text.
func ExileCountdownCastLabel(e ExileCountdown) string {
	if e.Free {
		s := "When the last " + e.Counter + " counter is removed from this card, if it's exiled, you may cast it without paying its mana cost."
		if e.HasteUntilEndOfTurn {
			s += " If you cast a creature spell this way, it gains haste until end of turn."
		}
		return s
	}
	s := "When the last " + e.Counter + " counter is removed from this card, if it's exiled, you may cast it."
	if e.CostLess > 0 {
		s += " It costs {" + strconv.Itoa(e.CostLess) + "} less to cast this way."
	}
	return s
}

// articleFor is "a" or "an" before a counter's name.
func articleFor(word string) string {
	if word != "" {
		switch word[0] {
		case 'a', 'e', 'i', 'o', 'u':
			return "an"
		}
	}
	return "a"
}

// exileCountdownTriggers are the two triggers a countdown derives
// (triggersOf, designations.go).
func exileCountdownTriggers(e ExileCountdown) []TriggeredAbility {
	counter := e.Counter
	upkeep := ExileCountdownUpkeepLabel(counter)
	cast := ExileCountdownCastLabel(e)
	upkeepRow := []TriggeredAbility{{
		Zones:   []ZoneKind{ZoneExile},
		Watches: []EventKind{EventBeginUpkeep},
		Key:     upkeep,
		AppliesTo: func(ev Event, source *Card, _ Characteristic, _ *Game) bool {
			return ev.Actor == source.Controller && source.ExileCountdown.Counter == counter
		},
		Build: func(_ Event, source *Card, _ Characteristic, _ *Game) *StackItem {
			return NewKeyedTriggeredItem(source, upkeep, exileCountdownTickBody, EffectParams{})
		},
	}}
	if e.NoUpkeep {
		upkeepRow = nil
	}
	return append(upkeepRow, TriggeredAbility{
		Zones:   []ZoneKind{ZoneExile},
		Watches: []EventKind{EventCounterPlaced},
		// #8477: it sees only the counters removed from this card.
		CounterWatch: CounterWatch{OnSelf: true},
		Key:          cast,
		AppliesTo: func(ev Event, source *Card, _ Characteristic, _ *Game) bool {
			// A post-change count of zero is "the last one was removed"
			// (suspend.go's SuspendLastCounterTrigger says why).
			return ev.Target == source.InstanceID && ev.Label == counter && ev.Amount == 0
		},
		Build: func(_ Event, source *Card, _ Characteristic, _ *Game) *StackItem {
			return NewKeyedTriggeredItem(source, cast, exileCountdownCastBody, EffectParams{})
		},
	})
}

// exileCountdownTickBody and exileCountdownCastBody are the two bodies'
// on-disk keys, registered in init for the reason suspendTickBody is.
var exileCountdownTickBody, exileCountdownCastBody BodyRef

func init() {
	exileCountdownTickBody = SimpleDelayedBody("exile-countdown/tick", exileCountdownTick)
	exileCountdownCastBody = SimpleDelayedBody("exile-countdown/cast", exileCountdownCast)
}

// exileCountdownTick is the upkeep trigger's resolution: if the card is
// still exiled with its countdown (CR 603.4), remove one counter. With
// none left there is nothing to remove.
func exileCountdownTick(g *Game, item *StackItem) error {
	c := exiledCardByIDLocked(g, item.SourceCardID)
	if c == nil || !c.ExileCountdown.Active() || c.Counters[c.ExileCountdown.Counter] <= 0 {
		return nil
	}
	return g.AddCounterForEffect(c.InstanceID, c.ExileCountdown.Counter, -1)
}

// ExileCountdownCastReason is the resolution_cast prompt's header.
const ExileCountdownCastReason = "Cast it, costing less"

// exileCountdownCast is the last-counter trigger's resolution: if the card
// is still exiled (CR 603.4), its owner may cast it during this resolution
// (CR 608.2g), at its cost reduced by CostLess (CR 601.2f). The cast is
// ADR 0066's per-object permission, the window this turn, offered through
// the resolution_cast prompt; declining leaves the card in exile.
func exileCountdownCast(g *Game, item *StackItem) error {
	c := exiledCardByIDLocked(g, item.SourceCardID)
	if c == nil || !c.ExileCountdown.Active() || !g.playerInGameLocked(item.Controller) {
		return nil
	}
	perm := CastPermission{
		Player:   item.Controller,
		Zone:     ZoneExile,
		CostLess: c.ExileCountdown.CostLess,
		// CR 608.2g: the cast happens during the resolution, whatever the
		// card's own timing says, as suspend's does.
		Timing:   TimingFlash,
		CastOnly: true,
		Duration: g.UntilEndOfTurnDuration(),
		Label:    ExileCountdownCastLabel(c.ExileCountdown),
	}
	offer := resolutionCastOffer{
		Chooser:      item.Controller,
		Source:       c.InstanceID,
		Reason:       ExileCountdownCastReason,
		Candidates:   []uuid.UUID{c.InstanceID},
		Keyword:      MayCastKeywordPaidCast,
		AcceptLabel:  "Cast it",
		DeclineLabel: "Leave it in exile",
	}
	if c.ExileCountdown.Free {
		// "Without paying its mana cost" (CR 118.9, {0} as suspend's is,
		// which also locks X at 0, CR 107.3b).
		perm.Cost = "{0}"
		perm.CostLess = 0
		offer.Reason = "Cast it free"
		offer.Keyword = MayCastKeywordFreeCast
		offer.AcceptLabel = "Cast it free"
	}
	if c.ExileCountdown.HasteUntilEndOfTurn {
		// "If you cast a creature spell this way, it gains haste until end
		// of turn": cast_gains.go gives it to a creature spell only.
		perm.GainsKeywords = []string{"haste"}
		perm.GainsUntilEndOfTurn = true
	}
	g.GrantCastPermissionToCardsForEffect(perm, []Card{*c})
	g.queueResolutionCastOfferLocked(offer)
	return nil
}
