package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// commander_variants.go — the catalog half of S82 GAP7 seam S7-22 (#6479):
// the commander-rule variants. The game half is
// game/commander_variants.go; the deck half, deck/commander_variants.go.
//
// "Your commander" is a card that carries the designation (CR 903.3); these
// helpers read and change it through the game's data-only API, so no card
// file needs its own walk.

// OwnedCommanders is every card `owner` owns that is their commander, in
// any zone (CR 903.3). Caller must hold the game lock (an effect does).
func OwnedCommanders(g *game.Game, owner uuid.UUID) []uuid.UUID {
	return g.OwnedCommandersForEffect(owner)
}

// OtherCommanders is `owner`'s commanders other than `self`: a legendary
// partner's "its partner", Ormacar's "your Precious".
func OtherCommanders(g *game.Game, owner, self uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range g.OwnedCommandersForEffect(owner) {
		if id != self {
			out = append(out, id)
		}
	}
	return out
}

// IsYourCommander reports whether the card `id` is `owner`'s commander.
func IsYourCommander(g *game.Game, owner, id uuid.UUID) bool {
	for _, c := range g.OwnedCommandersForEffect(owner) {
		if c == id {
			return true
		}
	}
	return false
}

// YourCommanderDealtCombatDamageToAPlayer is "whenever your commander deals
// combat damage to a player": a commander the source's controller owns,
// whoever controls it as it connects.
func YourCommanderDealtCombatDamageToAPlayer(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 || g.PlayerByIDForEffect(ev.Target) == nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Source)
	return ok && c.CommanderForEffect() && c.CommanderPlayer() == source.Controller
}

// CommandersYouControl is "commanders you control": permanents on the
// battlefield that are a commander (CR 903.3d), whoever owns them,
// controlled by `controller`.
func CommandersYouControl(g *game.Game, controller uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == controller && c.CommanderForEffect() && !c.IsToken() {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// BecomeOnlyCommander is You're in Command's "That creature becomes your
// commander. Any other commanders you have are no longer your commander.
// (That creature starts with a commander tax of {0}.)": `id` gets the
// designation for `owner` with a fresh tax count, and every other commander
// `owner` has loses it. A token cannot be a commander (CR 903.3 designates
// a card), so a token target is not made one; the other commanders still
// stop being commanders, as the effect does as much as it can (CR 608.2b).
func BecomeOnlyCommander(g *game.Game, owner, id uuid.UUID) {
	g.MakeCommanderForEffect(owner, id)
	for _, other := range g.OwnedCommandersForEffect(owner) {
		if other != id {
			g.StopBeingCommanderForEffect(owner, other)
		}
	}
}

// AlsoYourCommander is Join the Group's "It's also your commander": `id`
// gets the designation for `owner`, with a fresh tax count; every other
// commander stays one.
func AlsoYourCommander(g *game.Game, owner, id uuid.UUID) bool {
	return g.MakeCommanderForEffect(owner, id)
}

// PartnerOnBattlefield is a commander's "its partner" (legendary partner,
// S7-22): the other commander of `self`'s owner, on the battlefield under
// `controller`'s control. Nothing when `self` is not a commander (a card in
// the ninety-nine has no partner) or the partner is elsewhere.
func PartnerOnBattlefield(g *game.Game, self game.Card, controller uuid.UUID) (game.Card, bool) {
	if !IsYourCommander(g, self.Owner, self.InstanceID) {
		return game.Card{}, false
	}
	for _, id := range OtherCommanders(g, self.Owner, self.InstanceID) {
		c, ok := g.LookupCardForEffect(id)
		if ok && c.Controller == controller && g.FindCardZoneForEffect(id) == g.Battlefield {
			return c, true
		}
	}
	return game.Card{}, false
}

// AttackOrBlockWithBothThisAndItsPartner is Teamwork's "Whenever you attack
// or block with both <this> and its partner": the attack declaration of the
// source's controller, or a block declaration of theirs, in which the
// source and its partner (PartnerOnBattlefield) are both attacking, or both
// blocking. Wrap it in OncePerBatch: one declaration is one trigger.
func AttackOrBlockWithBothThisAndItsPartner(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Actor != source.Controller || (ev.Kind != game.EventAttack && ev.Kind != game.EventBlock) {
		return false
	}
	self, ok := g.LookupCardForEffect(source.InstanceID)
	if !ok || g.FindCardZoneForEffect(source.InstanceID) != g.Battlefield {
		return false
	}
	partner, ok := PartnerOnBattlefield(g, self, source.Controller)
	if !ok {
		return false
	}
	if ev.Kind == game.EventAttack {
		return self.AttackingTarget != uuid.Nil && partner.AttackingTarget != uuid.Nil
	}
	return self.BlockingTarget != uuid.Nil && partner.BlockingTarget != uuid.Nil
}

// OtherCommanderInPlay is the layer-pass read of a commander's partner (a
// legendary partner's, or Ormacar's "your Precious"): when `source` is its
// owner's commander and under its owner's control, the other commander of
// that owner on the battlefield under the same control. It walks the
// battlefield directly, as a static's Apply may not ask the game to refresh
// characteristics. Nil when there is none.
func OtherCommanderInPlay(g *game.Game, source *game.Card) *game.Card {
	if g == nil || g.Battlefield == nil || source == nil || !source.CommanderForEffect() || source.Controller != source.Owner {
		return nil
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID != source.InstanceID && c.CommanderForEffect() && !c.IsToken() &&
			c.Owner == source.Owner && c.Controller == source.Controller {
			return c
		}
	}
	return nil
}

// WizardsYouControl is "each Wizard you control": permanents with the
// Wizard subtype under the effect's controller's control, the word read
// through the effect's text (CR 612.2).
func WizardsYouControl(ctx *Context) int {
	return len(SubtypePermanentsYouControl(ctx.Game, ctx.Controller(), ctx.TextSubtype("Wizard")))
}

// GrantedAltCostFreeAnySpellOnceYourTurn is "Once during each of your
// turns, you may cast a spell without paying its mana cost" (Chandra, Pride
// of Avishkar's emblem). An on-disk key: never renamed, never reused.
const GrantedAltCostFreeAnySpellOnceYourTurn = "granted-free-any-spell-once-your-turn"

// CastASpellFreeOnceEachOfYourTurns is that emblem's offer: a granted
// alternative cost (ADR 0118 §3) that is free, so X is 0 (CR 107.3b), for
// any spell from any zone it may be cast from (CR 118.9a), spent once per
// emblem each turn and only during its owner's own turn. Additional costs
// are still paid (CR 118.9d).
func CastASpellFreeOnceEachOfYourTurns() game.GrantedAlternativeCost {
	return game.GrantedAlternativeCost{
		Offer: game.AlternativeCost{
			Key:   GrantedAltCostFreeAnySpellOnceYourTurn,
			Label: "Cast it without paying its mana cost",
		},
		OnceEachTurn: true,
		YourTurnOnly: true,
	}
}

// SubtypePermanentsYouControl is every permanent with `subtype` under
// `controller`'s control right now ("each Elemental you control", "each
// Chandra planeswalker you control" with a type check by the caller).
func SubtypePermanentsYouControl(g *game.Game, controller uuid.UUID, subtype string) []game.Card {
	var out []game.Card
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == controller && c.HasSubtype(subtype) {
			out = append(out, c)
		}
	}
	return out
}
