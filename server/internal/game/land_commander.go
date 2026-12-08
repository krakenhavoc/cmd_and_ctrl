package game

import "github.com/google/uuid"

// land_commander.go — a land commander played from the command zone
// (S82 GAP9, owner answer Q24 (a), #6479).
//
// "The Magical City, New can be your Commander. (Commander tax still
// applies.)" The ability is a deck-construction rule (CR 903.3a: "Some
// cards have an ability that states the card can be your commander"), but
// a land cannot be cast (CR 305.1: "Since the land doesn't go on the stack,
// it is never a spell"), so CR 903.8's "A player may cast a commander they
// own from the command zone" gives it no way out. The owner's reading:
//
//   - A land commander whose printed text lets it be your commander
//     (Spec.LandCommander) may be PLAYED from the command zone as the
//     turn's land play: CR 116.2a's special action, with its window and
//     the land-drop count, and every "can't play lands" effect, unchanged.
//   - The commander tax is paid in generic mana as an additional cost of
//     that play: {2} for each previous time its owner has cast or played it
//     from the command zone (CR 903.8's count, Player.CommanderCasts), and
//     the play adds one to that count.
//   - It returns to the command zone as any commander does (CR 903.9a,
//     903.9b): nothing here, since the card is a commander.
//
// Any other land in the command zone has no such play: the refusal is in
// LandPlayGateLocked, the one gate the engine, the view and the bot
// enumerator ask.

// CatalogLandCommander is the catalog hook for Spec.LandCommander, wired
// beside CatalogLandPlayPaysManaCost. Nil is false.
var CatalogLandCommander func(key string) bool

// landCommanderPlayable reports whether `card`, as it sits in the command
// zone, may be played from there: a land, a commander, and a card whose
// printed text lets it be your commander.
func landCommanderPlayable(card Card) bool {
	return card.IsCommander && card.IsLand() &&
		CatalogLandCommander != nil && CatalogLandCommander(CatalogKey(card))
}

// LandCommanderTaxForEffect is the generic mana `player` pays as commander
// tax to play `card` from the command zone: {2} for each previous cast or
// play of it from there (CR 903.8). Zero for any card that is not a land
// commander. The bot enumerator and the view price the play with it.
//
// Caller must hold g.mu.
func (g *Game) LandCommanderTaxForEffect(player uuid.UUID, card Card) int {
	if !landCommanderPlayable(card) {
		return 0
	}
	generic, _ := commanderTaxLocked(g.playerByIDLocked(player), card, "command")
	return generic
}

// LandCommanderSpendContext is the spend context the commander tax of a
// land play is paid with: no spell, no ability, so mana restricted to
// either cannot pay it.
func LandCommanderSpendContext() ManaSpendContext { return ManaSpendContext{} }

// payLandCommanderTaxLocked pays the commander tax for playing the land
// commander `card` from the command zone and counts the play toward the
// next one's tax. Called by CastSpell's land branch after every refusal,
// before the land moves. A refused payment (strict mode, too little mana)
// leaves the card in the command zone and the count unchanged.
//
// Caller must hold g.mu (write).
func (g *Game) payLandCommanderTaxLocked(p *Player, card Card, params CastSpellParams) error {
	// A confirmed "Cast anyway" (ADR 0118 §2) is paid on paper: the
	// engine taps and spends nothing, as for a spell.
	if tax := g.LandCommanderTaxForEffect(p.ID, card); tax > 0 && !params.ForceCast {
		if _, err := g.payAbilityManaCostLocked(p, card.InstanceID, card.Name, ParsedCost{Generic: tax}, ActivateAbilityParams{
			Strict:  params.Strict,
			AutoTap: params.AutoTap,
		}, LandCommanderSpendContext(), nil); err != nil {
			return err
		}
	}
	g.noteCommanderTaxPaidLocked(p.ID, card.InstanceID)
	return nil
}
