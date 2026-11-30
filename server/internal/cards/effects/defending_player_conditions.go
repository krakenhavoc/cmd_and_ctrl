package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// defending_player_conditions.go — "Activate only if defending player …"
// on an ability that is not an attacking creature's (Kjeldoran Guard's "only
// if defending player controls no snow lands", #5458).
//
// Commander plays with the attack-multiple-players option, so during the
// combat phase every opponent of the attacking player is a defending player
// (CR 802.2, read by game.IsDefendingPlayerForEffect). CR 802.2a: "Any rule,
// object, or effect that refers to a 'defending player' refers to one
// specific defending player, not to all of the defending players. … If there
// are multiple defending players that could be chosen, the controller of the
// spell or ability chooses one." The activator may pick whichever defending
// player satisfies the condition, so the condition holds when at least ONE
// defending player does. Outside the combat phase there is no defending
// player and the condition fails.

// ADefendingPlayer is "Activate only if defending player <holds>": true during
// the combat phase when some live defending player (CR 802.2) satisfies
// `holds`, the activator choosing that one (CR 802.2a). Read-only, under g.mu,
// like every ActivationCondition.
func ADefendingPlayer(holds func(g *game.Game, defender uuid.UUID) bool) ActivationCondition {
	return func(g *game.Game, _, _ uuid.UUID) bool {
		for _, p := range g.Seats {
			if p == nil || !g.IsDefendingPlayerForEffect(p.ID) {
				continue
			}
			if holds(g, p.ID) {
				return true
			}
		}
		return false
	}
}

// DefendingPlayerControlsNo is "Activate only if defending player controls no
// <match>" (Kjeldoran Guard: no snow lands): some defending player controls
// no permanent that matches (CR 802.2a).
func DefendingPlayerControlsNo(match func(game.Card) bool) ActivationCondition {
	return ADefendingPlayer(func(g *game.Game, defender uuid.UUID) bool {
		return CountControlled(g, defender, match) == 0
	})
}

// MatchSnowLand matches a land with the snow supertype (CR 205.4a), read off
// its effective type line.
func MatchSnowLand(c game.Card) bool { return c.IsLand() && c.HasSupertype("snow") }
