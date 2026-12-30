package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// own_cast_life.go is Config.ChargeOwnCastLife (#7061): a cast costs the bot
// the life its own board takes for it. Under Teval, Arbiter of Virtue ("you
// lose life equal to its mana value") a spare Signet at 8 life is two life for
// nothing, and rockBeforeHold (hold_keeps_colours.go) leaves it to the cleanup
// (judged-11908ba4-1450-s3).

// ownCastLifeLoss is the life the bot's own permanents take from it when it
// casts m: the spell's mana value for each Teval.
func (p *Policy) ownCastLifeLoss(st *state, m legal.Move) int {
	if !p.cfg.ChargeOwnCastLife || m.Kind != legal.KindCast || st.myEval != nil && st.myEval.CantLoseLife {
		return 0
	}
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for _, r := range b.AbilityRows {
			if r.Kind == "triggered" && strings.Contains(strings.ToLower(r.Label), "lose life equal to that spell's mana value") {
				n++
			}
		}
	}
	if n == 0 {
		return 0
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil {
		return 0
	}
	return n * manaValue(card.ManaCost, cp.XValue)
}

// chargeOwnCastLife takes the life a cast costs off its price. A cast that
// costs the bot its last life is never worth making.
func (p *Policy) chargeOwnCastLife(st *state, m legal.Move, v float64, reason string) (float64, string) {
	n := p.ownCastLifeLoss(st, m)
	if n <= 0 || st.myEval == nil {
		return v, reason
	}
	if n >= st.myEval.Life {
		return suicideValue, "cast declined: its own board takes the bot's last life for it"
	}
	return v - st.w.LifeCostValue(st.myEval.Life, n), reason + " (its own board charges life for it)"
}

// dearOwnCastLife reports whether the life m costs the bot under its own
// board leaves it in the danger zone. A cast made only because its mana or
// its card would go to waste is not worth that.
func (p *Policy) dearOwnCastLife(st *state, m legal.Move) bool {
	// #8273: with what an opponent's Kaervek may take (cast_punisher.go).
	// #9045: and what its targets' triggers take (target_punish.go).
	// #9415: or a creature that is its last life (entry_punisher.go).
	if p.entryPunishLethal(st, m) {
		return true
	}
	n := p.ownCastLifeLoss(st, m) + p.castPunishLoss(st, m) + p.targetPunishLoss(st, m)
	return n > 0 && (st.myEval == nil || st.myEval.Life-n <= st.w.DangerLife)
}
