package legal

import "github.com/google/uuid"

// float_for.go is the enumerator's half of Options.FloatSpareFor
// (own-pool, #10161): the cast moves of every card but the one named
// carry it as `float_for`, so the engine's auto-tapper may float the
// cast's spare mana for that card (game.CastSpellParams.FloatFor).

// floatForWire is the `float_for` a cast of `spell` carries: the named
// card, or "" when none is named or `spell` is that card.
func (e *enumerator) floatForWire(spell uuid.UUID) string {
	id := e.opts.FloatSpareFor
	if id == uuid.Nil || id == spell {
		return ""
	}
	return id.String()
}
