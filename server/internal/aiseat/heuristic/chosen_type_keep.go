package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// chosen_type_keep.go is Config.ChosenTypeKeepsMost (#7756, judged54):
// Kindred Dominance's "Choose a creature type. Destroy all creatures that
// aren't of the chosen type." asks its caster for the type as it
// resolves (a choose_creature_type prompt). No reader priced that prompt:
// every answer was "unrecognised choice" at 0, and the first offered won.
// legal offers the bot's own creature types, most common first, so the
// bot kept the type it had the most creatures of, whatever they were
// worth and whatever opposing creatures the same type spared. Seed
// 7854601's round 7 kept two Ornithopters and destroyed Yuriko, the
// bot's commander, where Ninja kept Yuriko and spared nothing else.
//
// The sweep says it spares the chosen type (game.Sweep.SparesChosenType,
// declared beside Partial on Kindred Dominance, Kindred Judgment, Crippling
// Fear and Raise the Palisade). With the switch on, a type is priced by what
// naming it keeps: each of the bot's own creatures of that type at what
// losing it would cost (sacrificeLoss), and each opponent's at minus its
// board value, both weighted by the share of it the sweep would otherwise
// take (sweepShare without the Partial discount, so a 5/5 under Crippling
// Fear's -3/-3 keeps nothing by being named). A changeling is of every type
// and so adds the same to every answer. Off (the baseline and the arena's
// `heuristic-without:ChosenTypeKeepsMost`), the first type offered is taken,
// as before.

// choiceCreatureType is the creature-type kind on the wire
// (game.PendingChoiceCreatureType).
const choiceCreatureType = "choose_creature_type"

// chosenTypeKeepValue prices naming creature type t for the bot's own
// sweep that spares the chosen type. ok is false with the switch off, for
// another chooser, or when the prompt's source is not such a sweep on the
// stack.
func (p *Policy) chosenTypeKeepValue(st *state, ch *protocol.PendingChoiceView, t string) (float64, string, bool) {
	if !p.cfg.ChosenTypeKeepsMost || ch == nil || ch.Kind != choiceCreatureType || ch.Chooser != st.me || t == "" {
		return 0, "", false
	}
	src := st.stack[ch.Source]
	if src == nil || src.Purpose == nil || src.Purpose.Sweep == nil || !src.Purpose.Sweep.SparesChosenType {
		return 0, "", false
	}
	sw := *src.Purpose.Sweep
	sw.Partial = false
	want := strings.ToLower(t)
	var v float64
	ours, theirs := 0, 0
	for _, c := range st.bfCards() {
		if !isCreature(c) || !hasSubtypeWord(c, want) {
			continue
		}
		share := st.sweepShare(c, &sw, 0)
		if share == 0 {
			continue
		}
		if c.Controller == st.me {
			v += share * st.sacrificeLoss(p.cfg, c)
			ours++
		} else {
			v -= share * st.permanentValue(c)
			theirs++
		}
	}
	return v, fmt.Sprintf("creature type %s keeps %d of ours and %d of theirs", t, ours, theirs), true
}
