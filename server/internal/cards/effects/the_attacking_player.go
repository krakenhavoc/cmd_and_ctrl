package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_attacking_player.go — "the attacking player" under shared team turns
// (CR 805.10c, ADR 0248): one specific attacking player, normally the one
// who controls the attacking creature the ability is about. When more than
// one could be meant, the ability's controller chooses. At a table without
// shared team turns it is the active player and nothing is asked.

// AttackingPlayersOf is the attacking players "the attacking player" may
// mean for an ability about these attackers: those who control one of them,
// or controlled it as it attacked. With none it is every attacking player.
func AttackingPlayersOf(g *game.Game, attackers ...uuid.UUID) []uuid.UUID {
	actives := g.ActivePlayersLocked()
	if len(actives) <= 1 {
		return actives
	}
	var out []uuid.UUID
	for _, p := range actives {
		for _, id := range attackers {
			if attackerIsPlayers(g, id, p) {
				out = append(out, p)
				break
			}
		}
	}
	if len(out) == 0 {
		return actives
	}
	return out
}

// attackerIsPlayers reads who controlled the attacker off this combat's
// attack record, which outlives the creature. A creature put onto the
// battlefield attacking has no record, so it is read as it is or last was.
func attackerIsPlayers(g *game.Game, attacker, player uuid.UUID) bool {
	for i := len(g.TurnTally.Attacks) - 1; i >= 0; i-- {
		if a := g.TurnTally.Attacks[i]; a.Attacker == attacker && a.PhaseID == g.Turn.PhaseID {
			return g.AttackIsPlayersForEffect(a, player)
		}
	}
	if OnBattlefield(g, attacker) {
		c, ok := g.LookupCardForEffect(attacker)
		return ok && c.Controller == player
	}
	info, ok := g.LastKnownPermanentForEffect(attacker)
	return ok && info.Controller == player
}

// AttackingPlayerOf is the one attacking player a rule about this attacker
// means: its controller, or the active seat's player when its controller is
// not an attacking player.
func AttackingPlayerOf(g *game.Game, attacker *game.Card) uuid.UUID {
	if attacker != nil && g.IsActiveTeamPlayerLocked(attacker.Controller) {
		return attacker.Controller
	}
	return ActivePlayerIDOf(g)
}
