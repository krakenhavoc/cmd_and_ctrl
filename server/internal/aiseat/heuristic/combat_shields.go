package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_shields.go is Config.CombatSeesShields (#8670): a creature whose
// shield takes the kill doesn't die in combat.
//
// kills, gangKills, lethalFrom, diesFirst and firstStrikeKills read
// indestructible, protection and CardView.CombatDamageLimit, but not the
// two shields killShielded (kill_shields.go, #8667) reads, so the bot
// attacked into a 2/2 with a shield counter expecting a trade, and
// blocked a shielded attacker expecting to kill it:
//
//   - A shield counter (CR 122.1c): "If damage would be dealt to this
//     permanent, prevent that damage and remove a shield counter from
//     it." The damage is never dealt, so deathtouch doesn't kill either.
//   - A regeneration shield that is up (CR 701.19a), unless it can't be
//     regenerated: the destruction lethal damage (CR 704.5g) or deathtouch
//     damage (CR 704.5h) causes is replaced, and the creature lives.
//
// With the switch on, such a creature reads as one whose combat damage a
// standing prevention stops entirely: a CombatDamageLimit of 0, the limit
// every combat kill test already reads (damage_limit.go, #7610). A
// regenerated creature does take the damage, but combat only asks who
// dies. What a trampler assigns past it doesn't change, as for any
// prevention (CR 702.19b). The shield is spent by one hit, so a second
// combat's or a double striker's second hit would land; one exchange
// reads it as whole.

// withCombatShields is v with every shielded creature's combat damage
// limit at 0. v's own cards are not written.
func withCombatShields(v protocol.GameView) protocol.GameView {
	copied := false
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if !isCreature(c) || !killShielded(c) || c.CombatDamageLimit != nil && *c.CombatDamageLimit == 0 {
			continue
		}
		if !copied {
			v.Battlefield.Cards = slices.Clone(v.Battlefield.Cards)
			copied = true
		}
		zero := 0
		v.Battlefield.Cards[i].CombatDamageLimit = &zero
	}
	return v
}
