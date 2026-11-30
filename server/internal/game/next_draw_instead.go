package game

import (
	"sync"

	"github.com/google/uuid"
)

// next_draw_instead.go — a one-shot draw replacement a resolving ability sets
// up on a player, with a body the card registers (S82 OLD b891, #5641):
// Aladdin's Lamp's "the next time you would draw a card this turn, instead look
// at the top X cards of your library, …" and Ring of Ma'rûf's "… instead put a
// card you own from outside the game into your hand".
//
// # The shape
//
// It is the next-draw-exile-top seam (next_draw_exile_top.go) with the body
// named by the record instead of fixed: a ScopedEffect record, ModNextDrawInstead,
// naming the player whose draw it replaces and, in Mod.Then, the key of a body
// registered with RegisterNextDrawBody, and in Mod.Amount a number the body reads
// (Lamp's X). It lasts until end of turn (CR 611.2a). Applying it cancels that one
// draw (CR 614.6: nothing is drawn, no "whenever you draw" trigger sees it) and,
// once the window has settled, runs the one engine DrawInstead body below, which
// finds the record, SPENDS it ("the next time"), and calls the card's body. The
// record stays on the game until then, so a table waiting on the window is a
// restore point that still knows the body and the amount. A record no draw meets
// is swept at cleanup with the rest of the turn's effects.
//
// The replaced draw's player is the one the body acts for, whoever controls the
// ability that made the record.

// ModNextDrawInstead is "the next time <Player> would draw a card this turn,
// instead <the body named by Then, with Amount>". One-use. An on-disk identity.
const ModNextDrawInstead ModKind = "nextDrawInstead"

// NextDrawBodyFunc is the body of a registered next-draw replacement. It runs once
// the replaced draw's window has settled, with the player, the record's source and
// amount, and the draw's `done`, which it must run exactly once when finished (a
// prompt takes it through done.Park).
type NextDrawBodyFunc func(g *Game, drawer, source uuid.UUID, amount int, done DrawDone) error

var (
	nextDrawBodyMu sync.RWMutex
	nextDrawBodies = map[string]NextDrawBodyFunc{}

	// nextDrawInsteadRun is the one engine DrawInstead body.
	nextDrawInsteadRun DrawInsteadRef
)

func init() {
	nextDrawInsteadRun = RegisterDrawInstead("engine/next-draw-instead", nextDrawInsteadBody)
}

// RegisterNextDrawBody registers a body under key and returns the key, to put in
// the record. The key is an on-disk identity: never renamed, never reused. The
// body captures nothing that lives in the game.
func RegisterNextDrawBody(key string, body NextDrawBodyFunc) string {
	if key == "" || body == nil {
		panic("game.RegisterNextDrawBody: a key and a body are required")
	}
	nextDrawBodyMu.Lock()
	nextDrawBodies[key] = body
	nextDrawBodyMu.Unlock()
	return key
}

// KnownNextDrawBody reports whether key names a registered body.
func KnownNextDrawBody(key string) bool {
	nextDrawBodyMu.RLock()
	defer nextDrawBodyMu.RUnlock()
	return nextDrawBodies[key] != nil
}

// NextDrawInsteadForEffect registers the replacement on `player` until end of
// turn: the next time they would draw a card this turn, instead the body `bodyKey`
// runs with `amount`. `source` is the card whose ability made it and `controller`
// that ability's controller. Reports whether a record was written.
//
// Caller must hold g.mu (write).
func (g *Game) NextDrawInsteadForEffect(source, controller, player uuid.UUID, bodyKey string, amount int, label string) bool {
	if player == uuid.Nil || controller == uuid.Nil || !KnownNextDrawBody(bodyKey) {
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(source, ScopeGame, controller,
		[]Mod{{Kind: ModNextDrawInstead, Player: player, Then: bodyKey, Amount: amount}}, g.UntilEndOfTurnDuration(), label)
}

// nextDrawInsteadAppliesLocked is the record's AppliesTo: a draw by the named player.
func nextDrawInsteadAppliesLocked(m Mod, ev *ReplacementEvent) bool {
	return ev.Kind == RepEventDraw && ev.DrawCount > 0 && m.Player != uuid.Nil && ev.DrawPlayer == m.Player
}

// applyNextDrawInsteadLocked runs as the record's replacement applies, after the
// draw was cancelled and the body recorded: it names the record's source as the
// body's source. The record is spent when the body runs.
//
// Caller must hold g.mu (write).
func (g *Game) applyNextDrawInsteadLocked(e ScopedEffect, ev *ReplacementEvent) {
	ev.drawInstead.source = e.Source.ID
}

// nextDrawInsteadBody finds the record the draw met (the drawer's, made by the
// source), spends it and runs its registered body.
//
// Caller must hold g.mu (write).
func nextDrawInsteadBody(g *Game, drawer, source uuid.UUID, done DrawDone) error {
	var found *ScopedEffect
	var m Mod
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		for _, x := range e.Mods {
			if x.Kind == ModNextDrawInstead && x.Player == drawer && e.Source.ID == source {
				found, m = e, x
				break
			}
		}
		if found != nil {
			break
		}
	}
	if found == nil {
		return done.Run(g)
	}
	seq := found.Seq
	g.dropScopedEffectsLocked(func(_ int, x ScopedEffect) bool { return x.Seq == seq })
	nextDrawBodyMu.RLock()
	body := nextDrawBodies[m.Then]
	nextDrawBodyMu.RUnlock()
	if body == nil {
		return done.Run(g)
	}
	return body(g, drawer, source, m.Amount, done)
}
