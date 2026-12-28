package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d052_helpers.go — shared bodies for the Onslaught cards of GAP5
// batch d052 (#5610).

// PreventNextDamageToFirstTarget is "Prevent the next <n> damage that would be
// dealt to <target> this turn" for the first target still legal as the
// spell or ability resolves (Sunfire Balm, both its spell and its cycling
// trigger): a shield on the player or permanent, absorbing damage from any
// source (ADR 0108).
func PreventNextDamageToFirstTarget(ctx *Context, n int, label string) error {
	for _, t := range ctx.LegalTargets() {
		return PreventNextDamage{Target: t.ID, Amount: n, Label: label}.Apply(ctx)
	}
	return nil
}

// PlayerWithMostPermanentsOfType is the player who controls more permanents of
// a creature type than each other player (uuid.Nil when two or more tie for
// the most, or nobody controls any): Thoughtbound Primoc's "a player controls
// more Wizards than each other player". Read through the layered subtypes, so
// a changeling counts; players who have left the game are not counted.
func PlayerWithMostPermanentsOfType(g *game.Game, viewer uuid.UUID, subtype string) uuid.UUID {
	counts := map[uuid.UUID]int{}
	for _, c := range g.BattlefieldCardsForEffect() {
		if !g.SeesForEffect(viewer, &c) {
			continue
		}
		if c.HasSubtype(subtype) {
			counts[c.Controller]++
		}
	}
	best, bestN, tied := uuid.Nil, 0, false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		switch n := counts[p.ID]; {
		case n > bestN:
			best, bestN, tied = p.ID, n, false
		case n == bestN:
			tied = true
		}
	}
	if tied || bestN == 0 {
		return uuid.Nil
	}
	return best
}

// ThisIsDealtDamageByACreature is the condition of "Whenever a creature
// deals damage to this creature": a damage event naming this creature as the
// recipient whose source is a creature on the battlefield as it deals it
// (not a spell, CR 120.3).
func ThisIsDealtDamageByACreature(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if !B35SelfWasDealtDamage(ev, source) || ev.Source == uuid.Nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Source)
	return ok && c.IsCreature() && OnBattlefield(g, ev.Source)
}

// ThisIsDealtDamageByASpell is the condition of "Whenever a spell deals
// damage to this creature": a damage event naming this creature whose source
// is a spell on the stack as it deals it.
func ThisIsDealtDamageByASpell(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return B35SelfWasDealtDamage(ev, source) && S82MidB17SourceIsSpell(g, ev.Source)
}

// DamageBackToTheCreatureThatDealtIt is "this creature deals that much damage
// to that creature": the damaged creature (the item's source, last-known
// information if it has gone) deals the event's amount to the creature that
// dealt it, if that creature is still on the battlefield.
func DamageBackToTheCreatureThatDealtIt(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ev := item.Trigger.Event
	ctx := NewContext(g, item)
	creature, here := ctx.EventSourceHere()
	if ev.Amount <= 0 || !here {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, Target: creature, Amount: ev.Amount}.Apply(ctx)
}

// DamageBackToTheSpellsController is "this creature deals that much damage to
// that spell's controller": the controller of the spell as it dealt the damage
// (stamped on the item as the trigger goes on the stack, while the spell is
// still there) takes the event's amount from the damaged creature.
func DamageBackToTheSpellsController(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || item.Params.Player == uuid.Nil || item.Trigger.Event.Amount <= 0 {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, Target: item.Params.Player, Amount: item.Trigger.Event.Amount}.Apply(NewContext(g, item))
}

// StampTheDamagingSpellsController is the Build of the trigger above: it
// records who controlled the spell that dealt the damage.
func StampTheDamagingSpellsController(label string) func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		if spell, ok := g.LookupCardForEffect(ev.Source); ok {
			item.Params.Player = spell.Controller
		}
		return item
	}
}

// LoseLifeEqualToDamageDealtToThis is "Whenever this creature is dealt damage,
// you lose that much life": the trigger waits for the damage to finish so the
// total dealt together is "that much" (CR 120.3, CR 510.2); its controller loses
// that much life (not damage).
func LoseLifeEqualToDamageDealtToThis(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || item.Trigger.Event.Amount <= 0 {
		return nil
	}
	return g.ChangePlayerLifeForEffect(item.SourceCardID, item.Controller, -item.Trigger.Event.Amount)
}
