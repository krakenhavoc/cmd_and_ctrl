package game

import "github.com/google/uuid"

// land_play_cost.go — "You have to pay {2}{G} to play this land as your
// land drop" (Glade of the Pump Spells, S82 GAP6, #5465).
//
// Playing a land is a special action with no cost (CR 305.1, CR 116.2a);
// this card adds one, its own printed mana cost, to its own play. It is paid
// the way a spell's cost is, through the same two steps CastSpell runs for a
// spell (applyAutoTapLocked, then applyCastCostLocked): the auto-tap plan
// when the caller asked for one, then the strict gate, which refuses an
// unpayable play with *InsufficientManaError and leaves the card in hand,
// or the permissive mode's paper payment. Only playing the land costs
// anything: a land put onto the battlefield by an effect is not played.

// CatalogLandPlayPaysManaCost is the catalog hook for
// Spec.LandPlayPaysManaCost, wired beside CatalogCastsOnlyFromGraveyard.
// Nil is false.
var CatalogLandPlayPaysManaCost func(key string) bool

// landPlayPaysManaCost reports whether playing `card` costs its mana cost.
func landPlayPaysManaCost(card Card) bool {
	return CatalogLandPlayPaysManaCost != nil && CatalogLandPlayPaysManaCost(CatalogKey(card))
}

// payLandPlayManaCostLocked pays the land's mana cost for its play.
//
// Caller must hold g.mu.
func (g *Game) payLandPlayManaCostLocked(p *Player, card Card, params CastSpellParams, cardID uuid.UUID) error {
	if params.AutoTap {
		if err := g.applyAutoTapLocked(p, card, params); err != nil {
			return err
		}
	}
	_, _, err := g.applyCastCostLocked(p, card, params, cardID, nil)
	return err
}
