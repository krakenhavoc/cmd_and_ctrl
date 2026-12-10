package game

import "github.com/google/uuid"

// commander_swap.go — S82 GAP10 seam S10-03 (#6479): a commander swap.
//
// Barce, Friend Finder: "Whenever another legendary creature you control
// dies, you may put it into your command zone. It replaces one of your
// commanders." Read under owner answer Q27 (docs/rulings/un-readings.md):
// the dead creature goes to your command zone and becomes your commander
// even if another player owns it (ownership does not change); the
// replaced commander stops being a commander, and if it is in the command
// zone it goes to its owner's graveyard; commander tax and commander
// damage are counted per commander, so the new one starts at zero.
//
//	903.3  ... This designation is not a characteristic of the object
//	       represented by the card; rather, it is an attribute of the
//	       card itself. The card retains this designation even when it
//	       changes zones.
//	111.8  A token that has left the battlefield can't move to another
//	       zone or come back onto the battlefield.
//
// All of it is data the engine already carries, plus one additive Card
// field: the designation is Card.IsCommander, the player whose commander
// it is is Card.CommanderOf when that player does not own it (read
// through CommanderPlayer by every "your commander" rule: the CR 903.9
// returns, the command-zone cast, the commander checks of cards), the tax
// is Player.CommanderCasts and the damage tally is keyed by the card.
// Nothing new is reachable from Game: the closure census does not move.

// SwapCommanderForEffect is "put it into your command zone. It replaces
// one of your commanders": the card `cardID`, which must still be the
// object in a graveyard or exile that the effect named (epoch `epoch`,
// CR 400.7) and must not be a token (CR 111.8), is put into `player`'s
// command zone and made their commander (MakeCommanderOfForEffect), and
// then the commander `replaced` (zero for none: a player with no
// commander has none to replace) stops being `player`'s commander and,
// if it is in a command zone, is put into its owner's graveyard. Reports
// whether the card was put into the command zone; when it was not, no
// commander is replaced ("it" never arrived to replace one).
//
// Caller must hold g.mu in write mode.
func (g *Game) SwapCommanderForEffect(player, cardID uuid.UUID, epoch int, replaced uuid.UUID) (bool, error) {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated || p.Command == nil {
		return false, nil
	}
	c := g.findCardByIDLocked(cardID)
	z := g.findCardZoneLocked(cardID)
	if c == nil || z == nil || c.ObjectEpoch != epoch || IsTokenPtr(c) {
		return false, nil
	}
	if z.Kind != ZoneGraveyard && z.Kind != ZoneExile {
		return false, nil
	}
	// A move a replacement-ordering question paused (CR 616) has not
	// landed: nothing is replaced until it has, and it is not asked
	// again.
	paused, err := g.routeCardToZoneLocked(zoneRoute{CardID: cardID, Dst: ZoneCommand, DstOwner: player, Actor: player})
	if err != nil {
		return false, err
	}
	if paused || !p.Command.Contains(cardID) {
		return false, nil
	}
	g.markCardKnownInZoneLocked(p.Command, cardID)
	if !g.MakeCommanderOfForEffect(player, cardID) {
		return true, nil
	}
	if replaced == uuid.Nil || replaced == cardID {
		return true, nil
	}
	old := g.findCardByIDLocked(replaced)
	if old == nil || !old.IsCommander || old.CommanderPlayer() != player {
		return true, nil
	}
	old.IsCommander = false
	old.CommanderOf = uuid.Nil
	g.layerVersion.Add(1)
	if oz := g.findCardZoneLocked(replaced); oz != nil && oz.Kind == ZoneCommand {
		if err := g.PutIntoGraveyardForEffect(replaced); err != nil {
			return true, err
		}
	}
	return true, nil
}
