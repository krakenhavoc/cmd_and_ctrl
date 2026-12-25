package game

import "github.com/google/uuid"

// player_damage_shields.go: the live shields that prevent ALL damage
// (or all combat damage) that would be dealt to a player this turn,
// from any source (#7728).
//
// DamageShieldLabels is the banner's text: "Selfless Squire" says a
// shield is up, not whom it protects or from what, so a seat reading
// the view could not tell that the damage pointed at it this turn is
// already prevented, and its bot chumped Titania with the Squire whose
// own shield stopped all 20. PlayerDamageShields is the same records,
// read for what they decide: the protected player (uuid.Nil for every
// player, Fog's "all combat damage that would be dealt this turn") and
// whether only combat damage is prevented.
//
// Only a whole shield is reported: ModPreventFromSource with no source,
// no property, no filter, no charge and no recipient set past a player
// (Riot Control, Selfless Squire's "to you"; Holy Day's "all combat
// damage"), and ModPreventCombatDamage (Fog, Druid's Deliverance). A
// shield against one source, a charged one, or one that protects only
// permanents decides less than "this player takes no damage" and is
// left out. Whether damage can be prevented at all is a separate list
// (DamageCantBePreventedThisTurnLabels); this one does not read it.

// PlayerDamageShield is one whole shield on a player.
type PlayerDamageShield struct {
	// Player is the protected player; uuid.Nil is every player.
	Player uuid.UUID
	// CombatOnly is "all combat damage".
	CombatOnly bool
}

// PlayerDamageShields lists the live whole shields on players, oldest
// first. Caller holds g.mu (read), as ViewOfGame does.
func (g *Game) PlayerDamageShields() []PlayerDamageShield {
	var out []PlayerDamageShield
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if e.Scope != ScopeGame {
			continue
		}
		for j := range e.Mods {
			m := &e.Mods[j]
			switch {
			case m.Kind == ModPreventCombatDamage:
				out = append(out, PlayerDamageShield{Player: m.Player, CombatOnly: true})
			case m.Kind == ModPreventFromSource && wholePlayerShield(m):
				out = append(out, PlayerDamageShield{Player: m.Player, CombatOnly: m.CombatOnly})
			}
		}
	}
	return out
}

// wholePlayerShield reports whether a ModPreventFromSource mod prevents
// every (combat) damage to its player, or to every player, from any
// source this turn.
func wholePlayerShield(m *Mod) bool {
	if len(m.Objects) > 0 || len(m.Queries) > 0 || len(m.Match) > 0 || len(m.SourceFilter) > 0 ||
		len(m.RecipientFilter) > 0 || m.Amount != 0 || m.EachRandomUpTo != 0 || m.AndDealtBy ||
		m.NoncombatOnly || m.Sources != DamageSourcesAny || m.Recipients != DamageRecipientsAny {
		return false
	}
	// "To you and permanents you control" (Types beside a player) still
	// protects the player; Types alone protects only permanents.
	return m.Player != uuid.Nil || len(m.Types) == 0
}
