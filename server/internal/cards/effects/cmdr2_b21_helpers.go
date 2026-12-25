package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cmdr2B21HasSubtype reports whether the card has the subtype, read through
// the layered view.
func Cmdr2B21HasSubtype(c game.Card, sub string) bool {
	for _, s := range c.Effective().Subtypes {
		if strings.EqualFold(s, sub) {
			return true
		}
	}
	return false
}

// cmdr2B21HandAtMostOneDiscount is "costs {2} less to activate if you have one
// or fewer cards in hand": 2 when the activating player's hand holds at most
// one card, else 0.
func Cmdr2B21HandAtMostOneDiscount(q game.CostQuery) int {
	if q.Game == nil {
		return 0
	}
	p := q.Game.PlayerByIDForEffect(q.Controller)
	if p == nil || (p.Hand != nil && len(p.Hand.Cards) > 1) {
		return 0
	}
	return 2
}

// cmdr2B21EquippedCreature is "equipped creature" as an ability resolves: the
// creature on the battlefield the Equipment `source` is attached to now. False
// when the Equipment is gone, unattached, or its host is no longer a creature
// on the battlefield.
func Cmdr2B21EquippedCreature(g *game.Game, source uuid.UUID) (game.Card, bool) {
	if !OnBattlefield(g, source) {
		return game.Card{}, false
	}
	eq, ok := g.LookupCardForEffect(source)
	if !ok || eq.AttachedTo.Kind != game.TargetCard {
		return game.Card{}, false
	}
	if !OnBattlefield(g, eq.AttachedTo.ID) {
		return game.Card{}, false
	}
	host, ok := g.LookupCardForEffect(eq.AttachedTo.ID)
	if !ok || !host.IsCreature() {
		return game.Card{}, false
	}
	return host, true
}

// cmdr2B21BasePTCount counts the creatures `controller` controls whose base
// power and toughness satisfy `match` (CR 208.4b: the values after layer 7b).
// It walks the battlefield directly, so it is safe inside a layer recompute.
func Cmdr2B21BasePTCount(g *game.Game, controller uuid.UUID, match func(power, toughness int) bool) int {
	n := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != controller || !c.IsCreature() {
			continue
		}
		if match(c.BasePower(), c.BaseToughness()) {
			n++
		}
	}
	return n
}

// cmdr2B21HamstersYouControl counts the Hamsters `controller` controls. It
// walks the battlefield directly, so it is safe inside a layer recompute.
func Cmdr2B21HamstersYouControl(g *game.Game, controller uuid.UUID) int {
	n := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == controller && Cmdr2B21HasSubtype(*c, "Hamster") {
			n++
		}
	}
	return n
}

// cmdr2B21IsTwoByTwo is "base power and toughness 2/2".
func Cmdr2B21IsTwoByTwo(power, toughness int) bool { return power == 2 && toughness == 2 }

// cmdr2B21AnotherCreatureYouControlEntered is the shared condition of "Whenever
// another creature you control enters": the entering permanent, when it is a
// creature other than `source` under its controller's control.
func Cmdr2B21AnotherCreatureYouControlEntered(ev game.Event, source *game.Card, g *game.Game) (game.Card, bool) {
	if ev.Kind != game.EventETB || ev.CardID == source.InstanceID {
		return game.Card{}, false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || !c.IsCreature() || c.Controller != source.Controller {
		return game.Card{}, false
	}
	return c, true
}

// cmdr2B21EnteredWithoutBeingCast is "it wasn't cast" for a permanent that just
// entered: the most recent zone move of the card onto the battlefield did not
// come from the stack. Every card that moves onto the battlefield emits an
// EventZoneMove before its EventETB. A created token has no such move, because
// an effect puts it onto the battlefield from nowhere (CR 111.1) and it was
// never a spell, so finding none reads as "wasn't cast" (#8131).
func Cmdr2B21EnteredWithoutBeingCast(g *game.Game, cardID uuid.UUID) bool {
	for i := len(g.Events) - 1; i >= 0; i-- {
		ev := g.Events[i]
		if ev.Kind == game.EventZoneMove && ev.CardID == cardID && ev.NewZone == game.ZoneBattlefield {
			return ev.OldZone != game.ZoneStack
		}
	}
	return true
}
