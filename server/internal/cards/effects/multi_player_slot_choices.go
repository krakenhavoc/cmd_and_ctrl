package effects

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// multi_player_slot_choices.go — the card-side half of the S82 seam
// multi-player-slot-choices (#5458, ADR 0230): each player chooses one object
// for each of several slots (a card type, a colour), from their own board,
// another player's board or their hand, and the choices resolve together.
// One object fills one slot (game.FillsDistinctSlots, the owner's fallback
// while the rulings could not be read).

// TypeSlot is the slot "a <type>": a card with that card type, read off the
// layered view (CR 205.2a).
func TypeSlot(cardType string) game.SlotFits {
	return func(c game.Card) bool { return c.HasCardType(cardType) }
}

// ColorSlot is the slot "a <colour> card" (CR 105.2): a card that is that
// colour, so a multicoloured card fits each of its colours' slots.
func ColorSlot(color string) game.SlotFits {
	return func(c game.Card) bool { return slices.Contains(c.EffectiveColors(), color) }
}

// RegisterSlotLegRule registers an ordered pick's leg rule: the picked cards
// fill different slots. An on-disk key.
func RegisterSlotLegRule(key string, slots []game.SlotFits) game.ChooseCardsThen {
	return game.RegisterOrderedPickLegRule(key, func(picked []game.Card) bool {
		return game.FillsDistinctSlots(picked, slots)
	})
}

// FitsAnySlot reports whether c can fill at least one of the slots.
func FitsAnySlot(c game.Card, slots []game.SlotFits) bool {
	for _, s := range slots {
		if s(c) {
			return true
		}
	}
	return false
}

// SlotLeg is one player's choice over `pool`: the cards that fit a slot are
// the candidates, and exactly as many must be chosen as different slots they
// can fill (CR 101.4: the player makes every choice the effect requires). It
// reports false when nothing can be chosen.
func SlotLeg(chooser, from, source uuid.UUID, question string, pool []game.Card, slots []game.SlotFits, rule game.ChooseCardsThen, dest game.ChooseDestination) (game.ChooseCardsPrompt, bool) {
	var fit []game.Card
	for _, c := range pool {
		if FitsAnySlot(c, slots) {
			fit = append(fit, c)
		}
	}
	n := game.MaxDistinctSlotFill(fit, slots)
	if n == 0 {
		return game.ChooseCardsPrompt{}, false
	}
	ids := make([]uuid.UUID, len(fit))
	for i, c := range fit {
		ids[i] = c.InstanceID
	}
	return game.ChooseCardsPrompt{
		Chooser:     chooser,
		FromPlayer:  from,
		Source:      source,
		Question:    question,
		Cards:       ids,
		Min:         n,
		Max:         n,
		Zone:        game.ZoneBattlefield,
		Destination: dest,
		ThenKey:     rule,
	}, true
}

// LayeredPermanentsControlledBy is every permanent `seat` controls, read through the
// layered view.
func LayeredPermanentsControlledBy(g *game.Game, seat uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if lc, ok := g.LookupCardForEffect(c.InstanceID); ok && lc.Controller == seat {
			out = append(out, lc)
		}
	}
	return out
}

// SacrificablePermanentsOf is every permanent `seat` controls that an effect
// may make it sacrifice.
func SacrificablePermanentsOf(g *game.Game, seat uuid.UUID) []game.Card {
	return cataclysmBoard(g, seat)
}

// LivingSeatsStartingWith lists the players still in the game in turn order,
// starting with `first` ("Starting with you, each player …", CR 101.4).
func LivingSeatsStartingWith(g *game.Game, first uuid.UUID) []uuid.UUID {
	start := -1
	for i, p := range g.Seats {
		if p != nil && p.ID == first {
			start = i
		}
	}
	if start < 0 {
		return ApnapLivingSeats(g)
	}
	var out []uuid.UUID
	for k := 0; k < len(g.Seats); k++ {
		p := g.Seats[g.SeatInTurnOrderForEffect(start, k)]
		if p != nil && !p.Eliminated {
			out = append(out, p.ID)
		}
	}
	return out
}

// PlayerToTheLeftOf is the next player still in the game seated to the
// player's left: the next seat in the table's base turn order (CR 101.4:
// "the next player in turn order (usually the player seated to the active
// player's left)"), whatever direction turns are passing in now.
func PlayerToTheLeftOf(g *game.Game, player uuid.UUID) uuid.UUID {
	n := len(g.Seats)
	for i, p := range g.Seats {
		if p == nil || p.ID != player {
			continue
		}
		for k := 1; k <= n; k++ {
			q := g.Seats[(i+k)%n]
			if q != nil && !q.Eliminated {
				return q.ID
			}
		}
	}
	return player
}
