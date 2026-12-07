package game

import "github.com/google/uuid"

// draw_from_bottom.go — "You draw cards from the bottom of your library
// rather than the top" (River Song's Meet in Reverse, #6089).
//
// Not a replacement: the draw still happens, as a draw (CR 121.1 says a
// player draws "the top card of their library" by default, and this static
// changes which card that is for its controller). So every draw
// replacement still sees it, EventDrawCard still fires, and the only change
// is the one card actuallyDrawCardLocked takes out of the library: the
// bottom one, the first element of Library.Cards (Zone.Bottom).
//
// Judged when each individual draw is performed, through
// catalogAbilityKeyOf, so a permanent that lost its abilities, or one no
// longer under the drawer's control, changes nothing.

// CatalogDrawsFromBottom reports whether a battlefield permanent with this
// catalog key makes its controller draw from the bottom of their library.
// Populated from effects.Spec.DrawsFromBottom. A nil hook finds none.
var CatalogDrawsFromBottom func(key string) bool

// drawsFromBottomLocked reports whether player draws from the bottom of
// their library right now.
//
// Caller must hold g.mu.
func (g *Game) drawsFromBottomLocked(player uuid.UUID) bool {
	if g.Battlefield == nil || CatalogDrawsFromBottom == nil || player == uuid.Nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != player {
			continue
		}
		if key := catalogAbilityKeyOf(c); key != "" && CatalogDrawsFromBottom(key) {
			return true
		}
	}
	return false
}

// popDrawnCardLocked takes the card p's next draw takes out of their
// library: the top one, or the bottom one under DrawsFromBottom. A
// positive fromTop is the position chosen under DrawsFromAnywhere (1 is
// the top card), clamped to the library.
//
// Caller must hold g.mu.
func (g *Game) popDrawnCardLocked(p *Player, fromTop int) (Card, error) {
	if size := p.Library.Size(); fromTop > 0 && size > 0 {
		idx := size - min(fromTop, size)
		return p.Library.Remove(p.Library.Cards[idx].InstanceID)
	}
	if !g.drawsFromBottomLocked(p.ID) && !g.takeBottomDrawLocked(p.ID) {
		return p.Library.PopTop()
	}
	bottom, err := p.Library.Bottom()
	if err != nil {
		return Card{}, err
	}
	return p.Library.Remove(bottom.InstanceID)
}

// ModDrawNextFromBottom is "draw a card from the bottom of your library"
// as ONE draw (Finally! Left-Handed Magic Cards' chaos ability, S82 gap8
// g003): a scoped rule record whose controller is the drawer, taken by the
// first draw that player performs after it is registered, which then takes
// the bottom card of their library instead of the top one. It is data on the
// registry, so a draw that pauses for a replacement answer (a dredge offer,
// CR 616) still takes the bottom card when it resumes, and an undo or a
// restore keeps it. Not a layer operation: popDrawnCardLocked reads it.
const ModDrawNextFromBottom ModKind = "drawNextFromBottom"

// DrawNextFromBottomMod is the record's mod.
func DrawNextFromBottomMod() Mod { return Mod{Kind: ModDrawNextFromBottom} }

// takeBottomDrawLocked consumes one ModDrawNextFromBottom record of `player`'s
// and reports whether there was one: this draw is from the bottom.
//
// Caller must hold g.mu.
func (g *Game) takeBottomDrawLocked(player uuid.UUID) bool {
	taken := false
	g.dropScopedEffectsLocked(func(_ int, e ScopedEffect) bool {
		if taken || e.Controller != player {
			return false
		}
		for _, m := range e.Mods {
			if m.Kind == ModDrawNextFromBottom {
				taken = true
				return true
			}
		}
		return false
	})
	return taken
}

// DrawFromBottomForEffect is "draw a card from the bottom of your library"
// for `player`: one draw, replacements and triggers as for any draw (CR
// 121.1), the card taken from the bottom of the library. A draw that did not
// happen (a replacement skipped it) leaves nothing behind: the record is
// dropped once no question is waiting on the table, and it lapses at the end
// of the turn in any case.
//
// Caller must hold g.mu (write).
func (g *Game) DrawFromBottomForEffect(source, player uuid.UUID) error {
	if !g.RegisterScopedRuleEffectForEffect(source, ScopeGame, player, []Mod{DrawNextFromBottomMod()}, g.UntilEndOfTurnDuration(), "draw a card from the bottom of your library") {
		return nil
	}
	err := g.DrawNForEffect(player, 1)
	if len(g.PendingChoices) == 0 {
		g.takeBottomDrawLocked(player)
	}
	return err
}
