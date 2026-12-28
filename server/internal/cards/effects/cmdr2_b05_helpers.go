package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cmdr2_b05_helpers.go — shared bodies for the Merfolk batch (#5368).

// cmdr2B05MerfolkFilter is "Merfolk creatures", every Merfolk or only
// the source controller's, and with or without the source itself.
func Cmdr2B05MerfolkFilter(others, yours bool) TribeFilter {
	return TribeFilter{Tribes: []string{"Merfolk"}, Others: others, YoursOnly: yours}
}

// cmdr2B05ControlsOtherMerfolk reports whether the source's controller
// controls at least n Merfolk creatures other than the source. It reads
// the layered view on every recompute (CR 611.3a), changelings included.
func cmdr2B05ControlsOtherMerfolk(g *game.Game, source *game.Card, n int) bool {
	f := Cmdr2B05MerfolkFilter(true, true)
	count := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if !g.SeesForEffect(source.Controller, &c) {
			continue
		}
		c := c
		if f.Matches(&c, g, source) {
			count++
		}
	}
	return count >= n
}

// cmdr2B05SelfKeywordWhileOtherMerfolk is "<this> has <keyword> as long
// as you control at least n other Merfolk".
func Cmdr2B05SelfKeywordWhileOtherMerfolk(n int, keyword string) game.StaticAbility {
	ab := KeywordGrant(func(target *game.Card, g *game.Game, source *game.Card) bool {
		return SelfCreature(target, g, source) && cmdr2B05ControlsOtherMerfolk(g, source, n)
	}, keyword)
	ab.Label = "Has " + keyword + " as long as you control at least " + NumberWord(n) + " other Merfolk."
	return ab
}

// cmdr2B05TargetsYourMerfolk passes when one of the announced targets is
// a Merfolk creature on the battlefield that the modifier source's
// controller controls (TargetedPermanentYouControl) — Kopala's "that target
// a Merfolk you control". A Merfolk spell on the stack and a Merfolk card
// in a graveyard are not one. A target-reading predicate: the
// modifier that uses it sets ReadsTargets.
func Cmdr2B05TargetsYourMerfolk() CostPredicate {
	f := Cmdr2B05MerfolkFilter(false, false)
	return func(q game.CostQuery) bool {
		for _, t := range q.Targets {
			c, ok := TargetedPermanentYouControl(q, t)
			if ok && f.Matches(&c, q.Game, &q.Source) {
				return true
			}
		}
		return false
	}
}

// cmdr2B05SpellOfAnyType passes on a spell of any of the named creature
// types — "Merfolk spells and Wizard spells". Read off the spell as it
// sits on the stack, where HasSubtype answers true for every creature
// type on a changeling (CR 702.73a); the names are words of the source's
// text (CR 612.2).
func Cmdr2B05SpellOfAnyType(subtypes ...string) CostPredicate {
	return func(q game.CostQuery) bool {
		for _, s := range subtypes {
			if q.Card.HasSubtype(q.Source.TextSubtype(s)) {
				return true
			}
		}
		return false
	}
}

// cmdr2B05TapMerfolk is the "tap N untapped Merfolk you control" cost
// component (CR 602.2, game/tap_others_cost.go). `another` is the printed
// word "another": the source may not pay itself. Merfolk is an effective
// subtype, so a changeling pays.
func Cmdr2B05TapMerfolk(n int, another bool, label string) game.AbilityCost {
	return game.AbilityCost{TapOthers: &game.TapOthersCost{
		Count:         n,
		ExcludeSource: another,
		Filter:        TargetCreature(label, HasSubtype("Merfolk")),
		Label:         label,
	}}
}

// cmdr2B05CountersOnEachMerfolk puts n +1/+1 counters on each Merfolk
// creature the item's controller controls, one placement per creature.
func Cmdr2B05CountersOnEachMerfolk(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		f := Cmdr2B05MerfolkFilter(false, true)
		src := game.Card{Controller: item.Controller}
		var ids []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			c := c
			if f.Matches(&c, g, &src) {
				ids = append(ids, c.InstanceID)
			}
		}
		for _, id := range ids {
			if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneBattlefield {
				continue
			}
			if err := (AddCounter{Target: id, Kind: game.CounterPlusOne, N: n}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
		return nil
	}
}

// cmdr2B05EachPlayerLosesAThirdOfTheirLife is "each player loses a third
// of their life, rounded up" (Dire Fleet Ravager): the controller and
// every opponent, each amount read before any loss is applied. A player
// at or below 0 life loses nothing more.
func Cmdr2B05EachPlayerLosesAThirdOfTheirLife(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	players := append([]uuid.UUID{item.Controller}, ctx.Opponents()...)
	amounts := make([]int, len(players))
	for i, id := range players {
		if p := g.PlayerByIDForEffect(id); p != nil && !p.Eliminated && p.Life > 0 {
			amounts[i] = (p.Life + 2) / 3
		}
	}
	for i, id := range players {
		if amounts[i] <= 0 {
			continue
		}
		if err := g.ChangePlayerLifeForEffect(item.SourceCardID, id, -amounts[i]); err != nil {
			return err
		}
	}
	return nil
}

// cmdr2B05ControlsAnotherNontokenPirate is "you control another nontoken
// Pirate" (Fathom Fleet Captain): a Pirate creature other than `self`
// that is not a token, read through the layers.
func Cmdr2B05ControlsAnotherNontokenPirate(g *game.Game, controller, self uuid.UUID) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == controller && c.InstanceID != self && !c.IsToken() && IsPirate(c) {
			return true
		}
	}
	return false
}

// cmdr2B05PirateDealtDamageToAPlayer is "one or more Pirates you control
// deal damage to a player": damage of any kind from a Pirate creature the
// source's controller controls, to any player.
func Cmdr2B05PirateDealtDamageToAPlayer(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if !DamageToPlayerBy(ev, source.Controller, g) {
		return false
	}
	dealer, ok := g.LookupCardForEffect(ev.Source)
	return ok && IsPirate(game.ThroughTextOf(source, dealer))
}
