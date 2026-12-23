package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_player_pick.go is Config.UndeclaredModePicks (#7421, #3615
// judged39). Survivor's Med Kit's row is declared `value` and its three
// bullets declare nothing. Its RadAway ("Target player loses all rad
// counters. Sacrifice this artifact.") picks a player, and targetsValue
// prices any player pick as damage at that player, so with no rad
// counter anywhere the bot sacrificed the Med Kit at the table's leader
// over drawing a card with Stimpak.
//
// A row whose purpose says it answers nothing but value is not a burn
// row. So for a bullet of such a row that declares nothing, a pick of
// another player is priced at nothing, and a bullet whose words
// sacrifice its own source ("Sacrifice this artifact.") pays for the
// source as a row that sacrifices it does. A pick of the bot itself
// keeps targetsValue's penalty, and a declared bullet or a row entry
// keeps its own price.

// undeclaredModeBullet is the bullet a modal pick answers when it
// declares nothing on a row declared `value`, else nil.
func undeclaredModeBullet(row *protocol.ActivatedAbilityView, modes []int, t targetRef) *protocol.ModeOptionView {
	if row == nil || row.Modes == nil || !row.Purpose.AnswersNothing() {
		return nil
	}
	if t.Mode < 0 || t.Mode >= len(modes) {
		return nil
	}
	i := modes[t.Mode]
	if i < 0 || i >= len(row.Modes.Options) {
		return nil
	}
	b := &row.Modes.Options[i]
	if b.Purpose != nil {
		return nil
	}
	return b
}

// dropUndeclaredModePlayerPicks takes out of targets each pick of
// another player made by an undeclared bullet of a `value` row.
func (p *Policy) dropUndeclaredModePlayerPicks(st *state, row *protocol.ActivatedAbilityView, modes []int, targets []targetRef) []targetRef {
	if !p.cfg.UndeclaredModePicks {
		return targets
	}
	var out []targetRef
	for i, t := range targets {
		if t.Kind == "player" && t.ID != st.me && undeclaredModeBullet(row, modes, t) != nil {
			if out == nil {
				out = append(make([]targetRef, 0, len(targets)), targets[:i]...)
			}
			continue
		}
		if out != nil {
			out = append(out, t)
		}
	}
	if out == nil {
		return targets
	}
	return out
}

// modeSacrificesSource reports whether a chosen undeclared bullet of a
// `value` row sacrifices the row's own source in its words.
func (p *Policy) modeSacrificesSource(row *protocol.ActivatedAbilityView, modes []int) bool {
	if !p.cfg.UndeclaredModePicks || row == nil || row.Modes == nil || row.SacrificeSelf || !row.Purpose.AnswersNothing() {
		return false
	}
	for _, i := range modes {
		if i < 0 || i >= len(row.Modes.Options) {
			continue
		}
		b := &row.Modes.Options[i]
		if b.Purpose == nil && sacrificesThisLabel(b.Label) {
			return true
		}
	}
	return false
}

// sacrificesThisLabel reports a bullet's "Sacrifice this artifact."
// (creature, enchantment, land, permanent) as one of its sentences.
func sacrificesThisLabel(label string) bool {
	l := strings.ToLower(label)
	for _, kind := range []string{"artifact", "creature", "enchantment", "land", "permanent"} {
		if strings.Contains(l, "sacrifice this "+kind+".") {
			return true
		}
	}
	return false
}
