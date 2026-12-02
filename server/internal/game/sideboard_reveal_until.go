package game

import "github.com/google/uuid"

// RevealOutsideAtRandomUntilForEffect is "That player reveals cards from
// their sideboard at random until they reveal a nonland card" (Wormhole
// Warp, a Mystery Booster 2 playtest card; S82 #5465). `player` reveals
// cards from their outside-the-game pool (ADR 0191, ADR 0198) in a random
// order until one matches `hit`, and the matching card's ID is answered;
// uuid.Nil when none does or the pool is closed (a player outside the game,
// or one whose decisions someone else makes: ADR 0167 §5).
//
//   - A seated sideboard (Player.HasSideboard) is the pool, as for every
//     wish. Its cards are revealed one by one, each to the whole table
//     (RevealOutsideForEffect), in an order drawn from the game's pick
//     stream, and they stay outside the game.
//   - Without one, the pool is the card database (ADR 0198): the first
//     card revealed at random from it that matches is a random card of the
//     catalog's nonland pool (ChooseRandomCatalogNonlandNameForEffect),
//     minted into the player's container as ADR 0198 mints a pick, and
//     revealed. The lands a real collection would turn over first are not
//     shown. `hit` must accept every nonland card for this to be the same
//     draw, which is the one clause that asks.
//
// Caller must hold g.mu (write).
func (g *Game) RevealOutsideAtRandomUntilForEffect(player, source uuid.UUID, reason string, hit func(Card) bool) uuid.UUID {
	p := g.playerByIDLocked(player)
	if p == nil || !g.outsidePoolOpenLocked(player) {
		return uuid.Nil
	}
	if p.HasSideboard {
		var ids []uuid.UUID
		for _, c := range p.SideboardCards() {
			if !c.CardCopy {
				ids = append(ids, c.InstanceID)
			}
		}
		for _, id := range g.ChooseAtRandomForEffect(RandomDraw{Player: player, Source: source}, ids, len(ids)) {
			g.RevealOutsideForEffect(RevealSpec{Player: player, Source: source, Cards: []uuid.UUID{id}, Reason: reason})
			for _, c := range p.SideboardCards() {
				if c.InstanceID == id && hit(c) {
					return id
				}
			}
		}
		return uuid.Nil
	}
	if OutsideCollection == nil {
		return uuid.Nil
	}
	name := g.ChooseRandomCatalogNonlandNameForEffect()
	if name == "" {
		return uuid.Nil
	}
	template, ok := OutsideCollection.Named(name)
	if !ok || !hit(template) {
		return uuid.Nil
	}
	id := g.mintFromCollectionLocked(player, template)
	g.RevealOutsideForEffect(RevealSpec{Player: player, Source: source, Cards: []uuid.UUID{id}, Reason: reason})
	return id
}
