package game

import "github.com/google/uuid"

// planeswalk_named.go — S82 GAP10 seam S10-05 (#6479): "Planeswalk to <a named
// plane>" said by a card, in a Planechase game or not (Seek Bolas's Counsel,
// Commander Masters 2 playtest):
//
//	"• Planeswalk to Pools of Becoming. (Once there, you can roll the planar
//	   die only if you're playing Planechase.)"
//
// Owner answer Q23 (docs/rulings/un-readings.md, "Seek Bolas's Counsel"):
// outside Planechase the mode puts Pools of Becoming face up in the command
// zone as the current plane, with no planar deck and no planar die, as the
// reminder text allows. In a Planechase game it planeswalks normally.
//
// The named plane is a catalog card (CatalogCardPool), minted fresh as the
// card from outside the game it is (CR 400.11). The planeswalk itself is the
// one Planechase already has: every face-up planar card is planeswalked away
// from (to the bottom of the planar deck, in the order they were turned up,
// as PlaneswalkToRevealedForEffect does), then the named plane is turned face
// up (CR 901.11b), with its EventPlaneswalkTo and the end of every "until a
// player planeswalks" duration.
//
// Outside Planechase there is no planar state, so the first such planeswalk
// makes one: PlanechaseState with NoPlanarDie set and an empty communal
// planar deck. Everything that reads a face-up plane then works as it does at
// a Planechase table (the plane's statics and triggers, its activations for
// the planar controller, CR 901.6's planar controller following the active
// player), and the planar die is not offered, not rolled by an effect, and
// not shown (PlanarDieOfferLocked, RollPlanarDieForEffect, the view's
// no_planar_die). A planar deck that is empty is never drawn from: a later
// "planeswalk" with no plane to turn up moves nothing.

// PlaneswalkToCatalogPlaneForEffect makes `player` planeswalk to the catalog
// plane `oracleID`. Reports whether the plane was turned face up: false when
// the catalog has no such card, it is not a plane, the player is not in the
// game, or a "would planeswalk, instead" replacement took the planeswalk.
//
// Caller must hold g.mu (write).
func (g *Game) PlaneswalkToCatalogPlaneForEffect(player uuid.UUID, oracleID string) bool {
	if CatalogCardPool == nil || !g.playerInGameLocked(player) {
		return false
	}
	tmpl, ok := CatalogCardPool.CatalogCardTemplate(oracleID)
	if !ok || !IsPlaneTypeLine(tmpl.TypeLine) {
		return false
	}
	if g.Planechase == nil {
		g.Planechase = &PlanechaseState{Mode: PlanarDeckCommunal, NoPlanarDie: true}
		g.PlanarDeck = newZone(ZoneCommand, uuid.Nil)
		g.PlanarFaceUp = newZone(ZoneCommand, uuid.Nil)
		controller := player
		if seat := g.Turn.ActiveSeat; seat >= 0 && seat < len(g.Seats) && g.Seats[seat] != nil {
			controller = g.Seats[seat].ID
		}
		g.setPlanarControllerLocked(controller)
	}
	if g.replacePlaneswalkLocked(player) {
		return false
	}
	up := g.planarFaceUpLocked()
	for len(up.Cards) > 0 {
		g.planeswalkAwayFromLocked(player, up.Cards[0].InstanceID)
	}
	c := tmpl
	c.InstanceID = uuid.New()
	g.noteCreatedSourceLocked(c.InstanceID)
	c.Owner = g.Planechase.Controller
	c.Controller = g.Planechase.Controller
	c.IsSideboard, c.IsCommander, c.IsCompanion = false, false, false
	c.NotFromStartingDeck = true
	c.Counters = nil
	c.Tapped = false
	c.FaceDown = false
	c.ClearKnown()
	g.turnPlanarCardFaceUpLocked(player, c)
	g.layerVersion.Add(1)
	return true
}

// PlanarDieAbsentForEffect reports whether the table's planar state has no
// planar die: a plane an effect put face up outside a Planechase game.
//
// Caller must hold g.mu.
func (g *Game) PlanarDieAbsentForEffect() bool {
	return g.Planechase != nil && g.Planechase.NoPlanarDie
}
