package game

import "github.com/google/uuid"

// scoped_draws_doubled.go — "until end of turn, if you would draw a card, draw
// two cards instead" made by a resolving ability (The Value Knight's Syr Acha
// token; S82 seam S10-18, #6479).
//
// Thought Reflection's replacement (cards/effects DrawBecomes) lives on a
// permanent and ends when it leaves. This one is created by an ability that
// has already resolved, from a token that was sacrificed to activate it, so
// it is a ScopedEffect record naming the player whose draws it doubles,
// lasting until end of turn (CR 611.2a, 514.2). It is not spent: every card
// that player would draw this turn is two instead (CR 614.1b). Two records
// are two replacement effects, each applied once to a draw (CR 614.5, 616.1),
// so a draw under two is four, as two Thought Reflections are; the cards a
// doubled draw expands into inherit the effects already applied and are not
// doubled again (draw_replacements.go). The drawing player orders it against
// their other draw replacements (CR 616.1). The mod kind is an on-disk
// identity: never renamed, never reused.

// ModDrawsDoubled is "if <Player> would draw a card, they draw two cards
// instead" for as long as the record lasts. A replacement, read by the
// replacement gather rather than the layer pass.
const ModDrawsDoubled ModKind = "drawsDoubled"

// DrawsDoubledUntilEndOfTurnForEffect registers the replacement on `player`
// until end of turn. `source` is the object whose ability made it and
// `controller` that ability's controller. Reports whether a record was
// written.
//
// Caller must hold g.mu (write).
func (g *Game) DrawsDoubledUntilEndOfTurnForEffect(source, controller, player uuid.UUID, label string) bool {
	if player == uuid.Nil || controller == uuid.Nil {
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(source, ScopeGame, controller,
		[]Mod{{Kind: ModDrawsDoubled, Player: player}}, g.UntilEndOfTurnDuration(), label)
}

// drawsDoubledAppliesLocked is the record's AppliesTo: a draw by the named
// player that has not been replaced down to nothing.
func drawsDoubledAppliesLocked(m Mod, ev *ReplacementEvent) bool {
	return ev.Kind == RepEventDraw && ev.DrawCount > 0 && m.Player != uuid.Nil && ev.DrawPlayer == m.Player
}
