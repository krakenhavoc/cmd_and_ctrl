package game

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

// replacement_option.go — #7555: what a row of a CR 616.1 order prompt
// says. The player is asked to put effects in order, so every row has to
// say which card it is and what it does.

// ReplacementOption is one row of a replacement_order prompt.
type ReplacementOption struct {
	// Label names the effect's card and says what the effect does.
	Label string
	// Card is the object whose effect it is, or uuid.Nil for one with no
	// card (a rule's own replacement).
	Card uuid.UUID
	// Hidden is set when the row names a card in a hidden zone: a card
	// put onto the battlefield from a library or a hand is still there
	// while the prompt is open, and only the player asked may read it.
	Hidden bool
}

// ReplacementOptionForEffect is the row the prompt `c` shows for `id`.
//
// ReplacementOptionMetaForEffect answers from the ID alone, which is not
// enough for two kinds of row: an effect the entering card has on its own
// entry, whose ID names a slot and no card, and a catalog effect with no
// Label. The first is read from the gathered effects the prompt is holding
// for its answer; the second falls back to its RowLabel, the wording its
// card shows for it.
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) ReplacementOptionForEffect(c *PendingChoice, id ReplacementEffectID) ReplacementOption {
	label, card := g.ReplacementOptionMetaForEffect(id)
	var held *activeReplacement
	var ev *ReplacementEvent
	if c != nil && c.replacementResume != nil {
		ev = c.replacementResume.ev
		for i := range c.replacementResume.applicable {
			if c.replacementResume.applicable[i].id == id {
				held = &c.replacementResume.applicable[i]
				break
			}
		}
	}
	text := label
	if text == "" && held != nil {
		text = replacementOptionText(held.effect)
	}
	out := ReplacementOption{Label: text, Card: card}
	name := ""
	switch {
	case isOwnEntryReplacementID(id):
		if ev == nil {
			return out
		}
		out.Card = ev.CardID
		if z, pos := g.locateCardLocked(ev.CardID); z != nil {
			name = z.Cards[pos].Name
			out.Hidden = z.Kind == ZoneLibrary || z.Kind == ZoneHand || z.Cards[pos].FaceDown
		} else if token, ok := g.enteringTokenLocked(ev.CardID); ok {
			name = token.Name
		}
	case id >= scopedReplacementIDBase && id < testReplacementIDBase:
		if seq, _, ok := decodeScopedReplacementID(id); ok {
			if i, ok := g.scopedEffectIndexBySeqLocked(seq); ok {
				name = g.ScopedEffects[i].SourceName
			}
		}
	case held != nil && label == "" && held.source != nil:
		name = held.source.Name
	}
	out.Label = withReplacementSourceName(name, text)
	return out
}

// isOwnEntryReplacementID reports whether id names an effect the moving
// card has on its own move, by slot or by keyword (the self-replacement
// range below the graveyards').
func isOwnEntryReplacementID(id ReplacementEffectID) bool {
	return id >= selfReplacementIDBase && id < graveyardReplacementIDBase
}

// replacementOptionText is what an effect with no Label does, in the words
// it has: its row's wording, else the modification it declares.
func replacementOptionText(e ReplacementEffect) string {
	if e.Label != "" {
		return e.Label
	}
	if kw := entryKeywordLabel(e.entryKeyword); kw != "" {
		return kw
	}
	if e.RowLabel != "" {
		return lowerFirst(strings.TrimSuffix(e.RowLabel, "."))
	}
	switch {
	case e.SelfEntersTapped, e.Modification.op == modificationEntersTapped:
		return "enters tapped"
	case e.Modification.op == modificationExileInstead:
		return "exile it instead"
	}
	return ""
}

// withReplacementSourceName is text with the card's name in front, unless
// it is already in it.
func withReplacementSourceName(name, text string) string {
	switch {
	case name == "" || strings.Contains(text, name):
		return text
	case text == "":
		return name
	}
	return name + ": " + text
}

func lowerFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToLower(r)) + s[n:]
}
