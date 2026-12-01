package game

import "github.com/google/uuid"

// dealt_damage_this_game.go — "each opponent and planeswalker it has dealt
// damage to this game" (S82, The Fallen).
//
// The turn tally (TurnTally.DamagedPlayers / DamagedObjects) forgets at the
// turn boundary. This record does not: it lives on the dealing card as
// Card.DealtDamageThisGame, stamped with the ObjectEpoch of the object that
// dealt the damage, so it belongs to that object alone (CR 400.7: "An
// object that moves from one zone to another becomes a new object with no
// memory of, or relation to, its previous existence"). A player is named by
// ID; a permanent by the object it was as it was dealt the damage, so a
// planeswalker that left and came back is a new object this source has not
// damaged.
//
// The amount does not matter, only that damage was dealt (CR 120.3); a
// prevented instance deals none and is not recorded.

// recordDealtDamageThisGameLocked notes, on the source of the damage event
// `ev`, that it has dealt damage to the event's player or permanent. Run
// from the tally listener beside the per-turn records. A source the engine
// cannot find, or a permanent recipient that is not on the battlefield, is
// not recorded, which errs weaker. Caller must hold g.mu.
func (g *Game) recordDealtDamageThisGameLocked(ev Event) {
	if ev.Amount <= 0 || ev.Source == uuid.Nil || ev.Target == uuid.Nil {
		return
	}
	src := g.findCardByIDLocked(ev.Source)
	if src == nil {
		return
	}
	victim := ObjectRef{ID: ev.Target}
	if g.playerByIDLocked(ev.Target) == nil {
		c := findBattlefieldCard(g, ev.Target)
		if c == nil {
			return
		}
		victim.Epoch = c.ObjectEpoch
	}
	if src.DealtDamageThisGameEpoch != src.ObjectEpoch {
		src.DealtDamageThisGame = nil
		src.DealtDamageThisGameEpoch = src.ObjectEpoch
	}
	for _, r := range src.DealtDamageThisGame {
		if r == victim {
			return
		}
	}
	src.DealtDamageThisGame = append(src.DealtDamageThisGame, victim)
}

// DealtDamageThisGameForEffect is what the object `source` has dealt damage
// to this game, as The Fallen reads it: the players it has damaged, and the
// planeswalkers it has damaged that are still on the battlefield as the
// same object (CR 400.7) and are planeswalkers now. The source object does
// not have to exist any more (CR 608.2h); a ref naming another object of
// the same card reads nothing. Players come back in the order they were
// first damaged, and a player who has left the game is left out.
//
// Caller must hold either lock.
func (g *Game) DealtDamageThisGameForEffect(source ObjectRef) (players, planeswalkers []uuid.UUID) {
	if source.ID == uuid.Nil {
		return nil, nil
	}
	src := g.findCardByIDLocked(source.ID)
	if src == nil || src.DealtDamageThisGameEpoch != source.Epoch {
		return nil, nil
	}
	for _, r := range src.DealtDamageThisGame {
		if p := g.playerByIDLocked(r.ID); p != nil {
			if !p.Eliminated {
				players = append(players, r.ID)
			}
			continue
		}
		if c := findBattlefieldCard(g, r.ID); c != nil && c.ObjectEpoch == r.Epoch && c.IsPlaneswalker() {
			planeswalkers = append(planeswalkers, r.ID)
		}
	}
	return players, planeswalkers
}
