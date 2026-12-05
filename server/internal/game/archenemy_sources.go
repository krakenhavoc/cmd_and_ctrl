package game

import "github.com/google/uuid"

// archenemy_sources.go makes a face-up scheme's abilities reach the rule
// gates that walk only the battlefield and the face-up planes (CR 314.4,
// 904.8, ADR 0231 §4), and holds the small pieces the GAP7 f214 scheme
// cards need. A face-up scheme rides Player.Emblems, so the layer pass and
// the harvester already see it; the untap-step restrictions are a separate
// walk (untap.go), which reads faceUpSchemesLocked.

// faceUpSchemesLocked is every face-up scheme of every seat, in seat order
// and the order set in motion. The pointers are into p.Emblems.Cards and
// are valid for one walk under the lock the caller holds.
//
// Caller must hold g.mu.
func (g *Game) faceUpSchemesLocked() []*Card {
	var out []*Card
	for _, p := range g.Seats {
		if p == nil || p.Emblems == nil {
			continue
		}
		for i := range p.Emblems.Cards {
			if IsScheme(p.Emblems.Cards[i]) {
				out = append(out, &p.Emblems.Cards[i])
			}
		}
	}
	return out
}

// SetSchemeChosenPlayerForEffect records `chosen` as the face-up scheme
// `scheme`'s chosen player ("When you set this scheme in motion, choose an
// opponent", Imprison This Insolent Wretch), for its static and triggered
// abilities to read off Card.ChosenPlayer. A scheme that is face down by
// now is a new object and keeps nothing. Reports whether it was recorded.
//
// Caller must hold g.mu (write).
func (g *Game) SetSchemeChosenPlayerForEffect(scheme, chosen uuid.UUID) bool {
	c, _ := g.faceUpSchemeLocked(scheme)
	if c == nil {
		return false
	}
	c.ChosenPlayer = chosen
	g.layerVersion.Add(1)
	return true
}

// GrantCantAttackPlayerUntilTurnOfForEffect makes `attacker` unable to
// attack `protected` or the permanents they control until `untilTurnOf`'s
// next turn begins: "until your next turn, only you and the chosen player
// can attack with creatures" (Choose Your Champion), where "your" is the
// scheme's controller, not the protected player. The floor is the
// attacker's current seat-turn count, as for
// GrantCantAttackPlayerUntilYourNextTurnForEffect.
//
// Caller must hold g.mu (write).
func (g *Game) GrantCantAttackPlayerUntilTurnOfForEffect(attacker, protected, untilTurnOf uuid.UUID, label string, source uuid.UUID) {
	g.grantCantAttackLocked(attacker, protected, CantAttackScope{}, g.turnsBegunForLocked(attacker),
		g.UntilYourNextTurnDuration(untilTurnOf), label, source)
}
