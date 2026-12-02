package game

import "github.com/google/uuid"

// scoped_draws_to_controller.go — "until end of turn, if target player would
// draw a card, instead that player skips that draw and you draw a card"
// (Plagiarize, Torment; S82 OLD gap batch d005, #5612).
//
// Notion Thief's replacement made timed: a ScopedEffect record naming the
// player whose draws are replaced, lasting until end of turn (CR 611.2a). It
// is not spent by a draw: every draw the player would make this turn is
// skipped (CR 614.1b, 614.10) and the record's controller draws instead. The
// replacement rewrites the draw's player, so the controller's draw is an
// ordinary draw attributed to them (a "whenever you draw" trigger sees them,
// and the skipped player's does not), and CR 614.5 stops it applying to its own
// result when the named player is the controller. A record no draw meets is
// swept at cleanup with the rest of the turn's effects. The mod kind is an
// on-disk identity: never renamed, never reused.

// ModDrawsGoToController is "if <Player> would draw a card, instead they skip
// that draw and the record's controller draws a card" for as long as the
// record lasts. A replacement, read by the replacement gather rather than the
// layer pass.
const ModDrawsGoToController ModKind = "drawsGoToController"

// DrawsGoToControllerForEffect registers the replacement on `player` until end
// of turn: each time they would draw a card this turn, they skip that draw and
// `controller` draws a card instead. `source` is the spell that made it.
// Reports whether a record was written.
//
// Caller must hold g.mu (write).
func (g *Game) DrawsGoToControllerForEffect(source, controller, player uuid.UUID, label string) bool {
	if player == uuid.Nil || controller == uuid.Nil {
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(source, ScopeGame, controller,
		[]Mod{{Kind: ModDrawsGoToController, Player: player}}, g.UntilEndOfTurnDuration(), label)
}

// drawsGoToControllerAppliesLocked is the record's AppliesTo: a draw by the
// named player.
func drawsGoToControllerAppliesLocked(m Mod, ev *ReplacementEvent) bool {
	return ev.Kind == RepEventDraw && ev.DrawCount > 0 && m.Player != uuid.Nil && ev.DrawPlayer == m.Player
}
