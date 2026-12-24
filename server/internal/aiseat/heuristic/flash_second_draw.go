package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// flash_second_draw.go is Config.FlashForSecondDraws (#7974): a flash
// creature that pays out when an opponent draws their second card in a
// turn is cast before the opponents' draw steps, when each of those draw
// steps will draw two.
//
// flash_hold.go keeps a flash creature for the end step before the bot's
// turn. In judged-4790f403-1731-s2 the card was Faerie Mastermind and the
// bot was in its own end step with nothing else to pay for, under Howling
// Mine and Rites of Flourishing: every opponent was about to draw three
// cards, and the hold gave up a card on each of their turns.
//
// The draws are read, not guessed. A player draws one card in their draw
// step and what the battlefield's draw_step_draws rows add. A
// tapped source is not counted, since Howling Mine's does nothing then.
// The hold is dropped with an empty stack in the bot's own end step, which
// still keeps the mana open through the bot's turn, and in an opponent's
// upkeep, before that player's draw. In every other window the creature is
// held as before.

// firesOnSecondDraws reports whether holding cast m, a flash creature,
// gives up its opponent_second_draw row's next firing.
func (p *Policy) firesOnSecondDraws(st *state, m legal.Move) bool {
	if !p.cfg.FlashForSecondDraws || len(st.view.StackItems) > 0 ||
		!(st.myTurn && st.step == "end" || !st.myTurn && st.step == "upkeep") {
		return false
	}
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil || card.Unimplemented || !isCreature(card) {
		return false
	}
	var once float64
	for i := range card.AbilityRows {
		if r := &card.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "opponent_second_draw" {
			once += st.firingValue(p.cfg, r.Purpose)
		}
	}
	return once > 0 && st.drawStepDraws() >= 1
}

// drawStepDraws is how many additional cards the battlefield has each
// player draw in their own draw step.
func (st *state) drawStepDraws() int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Tapped || c.Unimplemented {
			continue
		}
		for j := range c.AbilityRows {
			if r := &c.AbilityRows[j]; r.Kind == "triggered" && r.Purpose != nil {
				n += r.Purpose.DrawStepDraws
			}
		}
	}
	return n
}
