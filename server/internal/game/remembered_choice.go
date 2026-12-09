package game

// remembered_choice.go — S82 GAP11 seam S11-10 (#6479): a modal choice the
// card remembers across its faces and zones. The Battle of Dragon Brothers:
//
//	"When The Battle of Dragon Brothers enters, choose Bolas or Ugin.
//	 • Bolas — Destroy all creatures.
//	 • Ugin — Manifest the top three cards of your library."
//
// and its back face, Fate Reforged, whose chapters read the choice after the
// battle was defeated, exiled and cast transformed (CR 310.11b): "I —
// (Bolas) …", "I — (Ugin) …". The choice is made as the ability is put on
// the stack (CR 700.2b), so it is written then, from the item the harvest
// queues, and a countered ability's choice is still remembered. The memory
// is data on the card (Card.RememberedChoice), named by the mode clause's
// data (ModeSpec.RememberAs); no func reachable from Game.

// rememberChosenModeLocked writes the chosen option's name to the source
// card when the item's mode clause asks for it.
//
// Caller must hold g.mu (write).
func (g *Game) rememberChosenModeLocked(item *StackItem) {
	if item == nil || item.modeSpec == nil || len(item.Modes) != 1 {
		return
	}
	names := item.modeSpec.RememberAs
	i := item.Modes[0]
	if i < 0 || i >= len(names) || names[i] == "" {
		return
	}
	z, pos := g.locateCardLocked(item.SourceCardID)
	if z == nil {
		return
	}
	z.Cards[pos].RememberedChoice = names[i]
}

// RememberedChoiceForEffect is the choice the source card of `item` remembers
// (Card.RememberedChoice), wherever it is, or "".
//
// Caller must hold g.mu.
func (g *Game) RememberedChoiceForEffect(item *StackItem) string {
	if item == nil {
		return ""
	}
	z, pos := g.locateCardLocked(item.SourceCardID)
	if z == nil {
		return ""
	}
	return z.Cards[pos].RememberedChoice
}
