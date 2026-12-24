package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answer_own_stack.go is #7587's Config.AnswerWaitsForOwnCopy: a targeted
// activation waits while the bot's own permanent spell on the stack is
// about to bring the same ability at another cost.
//
// With its own Wickerbough Elder on the stack ("{G}, Remove a -1/-1
// counter from this creature: Destroy target artifact or enchantment"),
// the bot paid Steelbane Hydra's "{2}{G}, Remove a +1/+1 counter from this
// creature: Destroy target artifact or enchantment" for Garruk's Uprising
// (judged-79629853-1774-s2, seed 7720107, round 10): three mana and a
// counter for what one mana does a moment later.
//
// With only the bot's items on the stack there is nothing to answer, and
// priority comes back once they resolve (CR 117.3b) with the first
// activation still on offer beside the new one. So the rule doesn't read
// the costs: the next window prices both as the server offers them, and
// the bot takes the first if the spell was countered or its ability can't
// be used yet. "The same ability" is the same text after the cost, as the
// server labels both rows.

// answerWaitsForOwnCopy reports whether activation m waits for the bot's
// own permanent spell on the stack.
func (p *Policy) answerWaitsForOwnCopy(st *state, m legal.Move) bool {
	if !p.cfg.AnswerWaitsForOwnCopy || m.Kind != legal.KindActivate || len(st.view.StackItems) == 0 {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if len(ap.Targets) == 0 || src == nil {
		return false
	}
	row := activatedRow(src, ap.AbilityIndex)
	if row == nil {
		return false
	}
	effect := effectAfterCost(row.Label)
	if effect == "" {
		return false
	}
	for i := range st.view.StackItems {
		if st.view.StackItems[i].Controller != st.me {
			return false
		}
	}
	for i := range st.view.Stack.Cards {
		c := &st.view.Stack.Cards[i]
		if c.Controller != st.me || !isPermanentSpell(c) {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind == "activated" && effectAfterCost(r.Label) == effect {
				return true
			}
		}
	}
	return false
}

// effectAfterCost is an activated row's label after its cost ("{G}:
// Destroy target artifact." is "Destroy target artifact."), or "" for a
// label with no cost.
func effectAfterCost(label string) string {
	_, effect, ok := strings.Cut(label, ": ")
	if !ok {
		return ""
	}
	return effect
}
