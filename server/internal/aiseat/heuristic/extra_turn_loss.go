package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// extra_turn_loss.go is Config.DeclineExtraTurnLoss (#9676): a spell that
// gives the bot an extra turn and makes it lose the game at that turn's
// end step costs the game, unless the extra turn can win it.
//
// Chance for Glory, Final Fortune, Last Chance and Warrior's Oath leave
// their extra turn undeclared on purpose (Purpose.ExtraTurns: "the turn is
// the price"), but nothing declared the price either. So Chance for
// Glory's indestructible was a shield like any other. In bot274's audit
// (seeds 274000–274015) it was cast 7 times, and the caster lost each
// time. In seed 274011, turn 11, heuristic3 was at 47 life and cast it
// precombat as "saves my permanents from the stack (+11.97)". At its extra
// turn's end step it lost.
//
// The rows now declare Purpose.LosesAtExtraTurnEnd. With the switch, such
// a cast is refused like a suicide, unless the bot's creatures could kill
// every open opponent in the extra turn. That bound is generous: the
// creatures' total power, all of them untapped and able to attack then,
// is at least the open opponents' total life. Off (BaselineConfig and the
// arena's `heuristic-without:DeclineExtraTurnLoss`), the cast is priced as
// before.

// extraTurnLossCast reports whether m's cast makes the bot lose the game
// at the end of the extra turn it gives, with that turn unable to win.
func (p *Policy) extraTurnLossCast(st *state, m legal.Move) bool {
	if !p.cfg.DeclineExtraTurnLoss || m.Kind != legal.KindCast || st.view == nil {
		return false
	}
	card := st.castCard(decode[castParams](m.Params))
	if card == nil || card.Unimplemented || card.Purpose == nil || !card.Purpose.LosesAtExtraTurnEnd {
		return false
	}
	return !p.extraTurnCanWin(st)
}

// extraTurnCanWin is the generous bound: the power of every creature the
// bot controls covers the life of every open opponent.
func (p *Policy) extraTurnCanWin(st *state) bool {
	life := 0
	for _, o := range st.opps {
		if o == nil || o.Eliminated {
			continue
		}
		if o.CantLoseLife || o.NoDamage {
			return false
		}
		life += o.Life
	}
	if life <= 0 {
		return false
	}
	power := 0
	for _, c := range st.creaturesOf(st.me) {
		if pw := combatPower(c); pw > 0 {
			power += pw
		}
	}
	return power >= life
}

// chargeExtraTurnLoss refuses a cast extraTurnLossCast reports.
func (p *Policy) chargeExtraTurnLoss(st *state, m legal.Move, v float64, reason string) (float64, string) {
	if !p.extraTurnLossCast(st, m) {
		return v, reason
	}
	return suicideValue, "cast declined: it loses the game at the end of the extra turn it gives, and that turn can't win"
}
