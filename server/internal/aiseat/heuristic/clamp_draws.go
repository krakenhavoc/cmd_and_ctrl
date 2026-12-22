package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_draws.go is Config.PriceClampDraws (#3615 judged19): an equip
// that kills its new host is priced by the cards the Equipment's death
// trigger draws, less the creature it costs.
//
// Skullclamp's rows declare no purpose: "Attached creature gets +1/-1."
// and "Draw two cards". So its equip had the flat activation price, or
// idleEquipMove when it moved off a creature it was already on, and the
// bot skipped the draws a strong player takes every turn: an Elvish
// Mystic it had already tapped for mana, a 1/1 Angel token about to be
// sacrificed anyway (judged-d4e01848-832-s1, judged-fe3289e2-1638-s2,
// judged-792813ba-1903-s0). When it did equip, it chose a 4/2 that the
// clamp only made bigger over a 1/1 that would draw two
// (judged-d4e01848-821-s1).
//
// The rule reads the wire: the Equipment's static row that lowers the
// equipped creature's toughness ("Attached creature gets +1/-1.", or
// "Equipped creature gets ..."), and a triggered row that draws a
// counted number of cards ("Draw two cards"). If the target's toughness,
// less its marked damage, is at most that drop, CR 704.5f puts it into
// the graveyard as soon as the equip resolves, and the trigger draws.
// The price is those cards (drawsValue, with the hand-size room and the
// opponents' draw punishers) less sacrificeLoss of the creature, which
// already counts a card spent, a commander's recast and the creature's
// own death trigger. A commander is never clamped: it is left to the
// ordinary price.
//
// Off, as the arena's `heuristic-noclampdraws`, the equip keeps its
// previous price.

var (
	clampDropRe = regexp.MustCompile(`(?i)^(?:attached|equipped) creature gets [+-]\d+/-(\d+)\.?$`)
	clampDrawRe = regexp.MustCompile(`(?i)^draw (a|one|two|three|four|\d+) cards?\.?$`)
)

var clampWords = map[string]int{"a": 1, "one": 1, "two": 2, "three": 3, "four": 4}

// clampRows reads src's toughness drop on the equipped creature and the
// cards its triggered row draws; ok is false unless it has both.
func clampRows(src *protocol.CardView) (drop, draws int, ok bool) {
	for _, r := range src.AbilityRows {
		l := strings.TrimSpace(r.Label)
		switch r.Kind {
		case "static":
			if m := clampDropRe.FindStringSubmatch(l); m != nil {
				drop, _ = strconv.Atoi(m[1])
			}
		case "triggered":
			if m := clampDrawRe.FindStringSubmatch(l); m != nil {
				if n, isWord := clampWords[strings.ToLower(m[1])]; isWord {
					draws = n
				} else {
					draws, _ = strconv.Atoi(m[1])
				}
			}
		}
	}
	return drop, draws, drop > 0 && draws > 0
}

// clampDrawValue prices an equip of src onto one of the bot's creatures
// that the Equipment kills. ok is false when the rule does not apply.
func (p *Policy) clampDrawValue(st *state, src *protocol.CardView, cp activateParams) (float64, bool) {
	if !p.cfg.PriceClampDraws || src == nil || src.Controller != st.me {
		return 0, false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !row.Equip {
		return 0, false
	}
	drop, draws, ok := clampRows(src)
	if !ok {
		return 0, false
	}
	var target *protocol.CardView
	for _, t := range cp.Targets {
		if t.Kind != "player" {
			target = st.bf[t.ID]
			break
		}
	}
	if target == nil || target.Controller != st.me || !isCreature(target) || target.IsCommander {
		return 0, false
	}
	if host := st.attach.hostOf(src); host != nil && host.InstanceID == target.InstanceID {
		// Already on it: the drop is in its toughness, and it lives.
		return 0, false
	}
	if target.Toughness-target.DamageMarked > drop {
		return 0, false
	}
	return p.drawsValue(st, float64(draws), nil) - st.sacrificeLoss(p.cfg, target), true
}
