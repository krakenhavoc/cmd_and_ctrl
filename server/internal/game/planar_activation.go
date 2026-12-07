package game

import "github.com/google/uuid"

// planar_activation.go is S9-02 (S82 GAP9, #6479): the activated
// abilities of a face-up plane. The rules, quoted from the September 25,
// 2026 edition AGENTS.md §6 pins:
//
//	311.4. A plane card may have any number of static, triggered,
//	       and/or activated abilities. As long as a plane card is face
//	       up in the command zone, its static abilities affect the game,
//	       its triggered abilities may trigger, and its activated
//	       abilities may be activated.
//	901.6. [...] The controller of a face-up plane or phenomenon card
//	       is the player designated as the planar controller. [...]
//
// Slices 2–6 walked a plane's statics, triggers and cost modifiers
// (planechase_sources.go); this is the activation verb's half. The
// face-up card is found the way an emblem is (#5868): the planar zones
// are outside the card index, so ActivateCatalogAbility looks here after
// the index and the emblems. The ability is declared with
// `Zones: {ZoneCommand}`, so it functions from nowhere else, and only the
// planar controller may activate it (MayActivate). The legal-move
// enumerator walks the face-up card for that seat, and the view stamps
// its rows on the plane's CardView for that seat alone. Pure reads of
// existing records: no new route from Game to a func.

// planarActivationSourceLocked is the face-up planar card `id` and the
// zone it is in (the command zone, CR 901.4), or (nil, "") when no
// face-up planar card has that ID. The pointer is into
// g.PlanarFaceUp.Cards, valid under the lock the caller holds.
//
// Caller must hold g.mu (read or write).
func (g *Game) planarActivationSourceLocked(id uuid.UUID) (*Card, ZoneKind) {
	if g.Planechase == nil {
		return nil, ""
	}
	c, ok := g.faceUpPlanarCardLocked(id)
	if !ok {
		return nil, ""
	}
	return c, ZoneCommand
}

// IsFaceUpPlanarActivationSource reports whether `source`, activated
// from `zone`, is a plane in the command zone: a card whose controller,
// not its owner, may activate its abilities (CR 901.6). A plane is never
// anywhere else (CR 311.2), so its type line and the zone are the
// whole test.
func IsFaceUpPlanarActivationSource(source Card, zone ZoneKind) bool {
	return zone == ZoneCommand && IsPlaneTypeLine(source.TypeLine)
}

// FaceUpPlanarActivationSourcesForEffect is a copy of every face-up
// planar card `player` controls as planar controller, for the legal-move
// enumerator and the view: the cards whose activated abilities `player`
// may be offered (CR 901.7). Nil at a table without Planechase.
//
// Caller must hold g.mu.
func (g *Game) FaceUpPlanarActivationSourcesForEffect(player uuid.UUID) []Card {
	if g.Planechase == nil || g.PlanarFaceUp == nil || player == uuid.Nil {
		return nil
	}
	var out []Card
	for _, c := range g.PlanarFaceUp.Cards {
		if c.Controller == player {
			out = append(out, c)
		}
	}
	return out
}
