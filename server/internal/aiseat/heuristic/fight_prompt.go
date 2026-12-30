package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fight_prompt.go is Config.PriceFightPrompts (#6763): a "you may have
// it fight <creature>" trigger prompt (Grothama, All-Devouring's grant:
// "Whenever this creature attacks, you may have it fight Grothama") is
// answered by what the fight does, priced as a targeted fight is
// (fightValue, target_outcomes.go), not taken as free value.
//
// judged-e2dc5484-884-s0: Valgavoth, the bot's 5/5 commander, attacking
// unblockably in the air, said yes to fighting the 10/8 Grothama. It
// died and Grothama lived.
//
// The prompt names the creature to fight and nothing else on the wire
// does, so the name is read from the prompt text and matched against
// the battlefield. A name that matches no creature, or two creatures
// with that name, leaves the prompt to the default yes.

// fightPromptName reads the creature a fight prompt names.
var fightPromptName = regexp.MustCompile(`(?i)\bfight (.+?)\?\s*$`)

// fightPromptAnswer is ok when ch is the bot's own "you may have it
// fight X" prompt about a creature of its own on the battlefield, with
// one creature named X there. decline is true when the fight is not
// worth having (fightValue at or below zero).
func (p *Policy) fightPromptAnswer(st *state, ch *protocol.PendingChoiceView) (decline bool, ok bool) {
	if !p.cfg.PriceFightPrompts || ch == nil {
		return false, false
	}
	m := fightPromptName.FindStringSubmatch(ch.Reason)
	if m == nil {
		return false, false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me || !isCreature(src) {
		return false, false
	}
	name := strings.TrimSpace(m[1])
	var foe *protocol.CardView
	for _, c := range st.bfCards() {
		if c.InstanceID == src.InstanceID || !isCreature(c) || !strings.EqualFold(c.Name, name) {
			continue
		}
		if foe != nil {
			return false, false
		}
		foe = c
	}
	if foe == nil {
		return false, false
	}
	// #9124 (fight_keeps_kill.go): not an attacker the fight kills out of
	// a swing that kills the player it attacks.
	if p.fightBreaksKill(st, src, foe) {
		return true, true
	}
	v, priced := p.fightValue(st, src, []targetRef{{Kind: "card", ID: foe.InstanceID}})
	if !priced {
		return false, false
	}
	return v <= 0, true
}
