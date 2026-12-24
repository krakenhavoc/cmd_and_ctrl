package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// damage_limit.go is Config.CombatReadsPrevention (#7610): combat damage a
// standing prevention stops kills nothing.
//
// judged-433741be-995-s3: at 33 life the bot blocked Regal Behemoth (5/5
// trample, 1 damage marked) with a 4/4 Beast that had 1 damage marked, and
// scored it as a kill (+4.53). The attacking player controls Temple
// Altisaur ("If a source would deal damage to another Dinosaur you control,
// prevent all but 1 of that damage"), so the Behemoth takes 1 and lives and
// the Beast dies for 3 life.
//
// The server sends what such a prevention lets through as
// CardView.CombatDamageLimit, per source: 1 here, 0 for Cho-Manno. With the
// switch on, each creature's damage to a limited creature counts for no
// more than that wherever combat asks who dies (kills, gangKills,
// lethalFrom, diesFirst, firstStrikeKills), for either side's creature and
// for attacks and blocks alike. What a trampler assigns past a blocker does
// not change: lethal damage is assigned before anything is prevented (CR
// 702.19b).

// limitedDamage is what is left of dmg combat damage from one source to c.
func limitedDamage(c *protocol.CardView, dmg int) int {
	if c == nil || c.CombatDamageLimit == nil {
		return dmg
	}
	return min(dmg, *c.CombatDamageLimit)
}

// sameDamageLimit reports whether two creatures have the same limit.
func sameDamageLimit(a, b *protocol.CardView) bool {
	if a.CombatDamageLimit == nil || b.CombatDamageLimit == nil {
		return a.CombatDamageLimit == b.CombatDamageLimit
	}
	return *a.CombatDamageLimit == *b.CombatDamageLimit
}

// withoutDamageLimits is v with no creature's limit, for the switch off.
// v's own cards are not written.
func withoutDamageLimits(v protocol.GameView) protocol.GameView {
	copied := false
	for i := range v.Battlefield.Cards {
		if v.Battlefield.Cards[i].CombatDamageLimit == nil {
			continue
		}
		if !copied {
			v.Battlefield.Cards = slices.Clone(v.Battlefield.Cards)
			copied = true
		}
		v.Battlefield.Cards[i].CombatDamageLimit = nil
	}
	return v
}
