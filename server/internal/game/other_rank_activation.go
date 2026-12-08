package game

import "github.com/google/uuid"

// other_rank_activation.go — S82 GAP10 seam S10-04 (#6479): activating an
// ability of an object another player owns, as though you controlled it. The
// one printed case built here is First Officer (Rank)'s "Second in Command":
//
//	"{2}: You may activate another player's rank ability this turn (even if
//	 they already have). Activate only once."
//
// Owner answer Q23 (docs/rulings/un-readings.md, "First Officer (Rank)"):
// "activate another player's rank ability" means once this turn, as though
// you controlled it, paying its cost.
//
// The permission is a count on the activator's turn tally
// (PlayerTurnTally.OtherRankActivations): plain data the snapshot carries,
// gone when the turn ends (the tally is rebuilt as each turn begins). While
// it is above zero, the three readers of "who may activate this row"
// (MayActivateForEffect: the activation, internal/legal's enumerator and the
// view) open an activated row of another player's rank in their command zone
// to that player, and the activation spends one.
//
// Everything after the "may this player activate" question already reads the
// ACTIVATOR (any_player_activation.go): costs are the activator's to pay, the
// stack item is theirs (CR 602.2a), and so the rank ability's "you" is the
// activator (CR 109.5).
//
// "(even if they already have)": the rank's "Activate only once" does not
// stop the activation the permission allows (OnlyOnceSpentFor). The
// activation is still an activation of that rank's ability: CR 602.5b, "If an
// activated ability has a restriction on its use ..., the restriction
// continues to apply to that object even if its controller changes", so the
// rank's owner cannot activate it afterwards if they had not yet.

// GrantOtherRankActivationForEffect lets `player` activate another player's
// rank ability once this turn ("You may activate another player's rank
// ability this turn").
//
// Caller must hold g.mu in write mode.
func (g *Game) GrantOtherRankActivationForEffect(player uuid.UUID) {
	g.bumpPlayerTally(player, func(p *PlayerTurnTally) { p.OtherRankActivations++ })
}

// OtherRankActivationsForEffect is how many times `player` may still
// activate another player's rank ability this turn.
//
// Caller must hold g.mu.
func (g *Game) OtherRankActivationsForEffect(player uuid.UUID) int {
	return g.TurnTally.Players[player].OtherRankActivations
}

// otherRankActivationLocked reports whether `player` activating a row of
// `source` in `zone` is an activation of another player's rank ability that
// the player's permission allows.
//
// Caller must hold g.mu.
func (g *Game) otherRankActivationLocked(player uuid.UUID, source Card, zone ZoneKind) bool {
	return zone == ZoneCommand && IsRank(source) && player != uuid.Nil && source.Owner != player &&
		g.OtherRankActivationsForEffect(player) > 0
}

// spendOtherRankActivationLocked uses one permission.
//
// Caller must hold g.mu in write mode.
func (g *Game) spendOtherRankActivationLocked(player uuid.UUID) {
	g.bumpPlayerTally(player, func(p *PlayerTurnTally) {
		if p.OtherRankActivations > 0 {
			p.OtherRankActivations--
		}
	})
}

// OnlyOnceSpentFor is OnlyOnceSpent asked by the player who would activate
// the row: an activation of another player's rank ability that a permission
// allows is not stopped by the rank's "Activate only once" ("even if they
// already have"). The activation, the enumerator and the view all ask it.
//
// Caller must hold g.mu.
func (g *Game) OnlyOnceSpentFor(player uuid.UUID, source Card, zone ZoneKind, ab ActivatedAbilityShape) bool {
	if g.otherRankActivationLocked(player, source, zone) {
		return false
	}
	return g.OnlyOnceSpent(source.InstanceID, ab)
}

// OtherRanksForEffect is every rank in another seat's command zone whose
// activated abilities `player` may activate through a permission, for the
// enumerator and the view. Nil when the player holds none, which is every
// player at nearly every table.
//
// Caller must hold g.mu.
func (g *Game) OtherRanksForEffect(player uuid.UUID) []Card {
	if g.OtherRankActivationsForEffect(player) <= 0 {
		return nil
	}
	var out []Card
	for _, p := range g.Seats {
		if p == nil || p.ID == player || p.Eliminated {
			continue
		}
		if r := rankOf(p); r != nil {
			out = append(out, *r)
		}
	}
	return out
}
