package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_clamp_deaths.go is Config.BlockReadsClampDeaths (#7140): a
// blocker wearing a Skullclamp draws when the block kills it.
//
// blocks1's window t04w12: at 6, facing exactly 6 from Professional
// Face-Breaker, Scrawling Crawler and Gleeful Arsonist, the bot
// double-blocked Face-Breaker with Siren Stormtamer and a clamped Yuriko
// and went to 2. The attacking player's Fate Unraveler deals 1 for each
// card the bot draws, so the clamp's two cards were the last 2 life. The
// block price saw neither the cards nor the life.
//
// With the switch on, each creature a block adds to the bot's losses pays
// for the bot's Equipment on it whose death trigger draws a counted
// number of cards (clampRows): the cards are worth drawsValueUnpunished,
// and each opposing per-draw punisher (drawPunish) takes its life out of
// what the combat leaves. A punisher the same block kills has left the
// battlefield before the draws. Life the draws take that the bot does not
// have costs shieldLethalSave.

// clampDeathValue is what the clamps on the creatures in dying pay the
// bot, less the life the draws cost it at the life the combat leaves.
// killed is the attacker the block kills, nil for none.
func (p *Policy) clampDeathValue(st *state, dying []*protocol.CardView, killed *protocol.CardView, left int) float64 {
	if !p.cfg.BlockReadsClampDeaths {
		return 0
	}
	n := 0
	for _, d := range dying {
		if d.Controller != st.me {
			continue
		}
		for _, e := range st.bfCards() {
			if e.Controller != st.me || e.Unimplemented || !isEquipment(e) {
				continue
			}
			if h := st.attach.hostOf(e); h == nil || h.InstanceID != d.InstanceID {
				continue
			}
			if _, draws, ok := clampRows(e); ok {
				n += draws
			}
		}
	}
	if n == 0 {
		return 0
	}
	if p.cfg.BlockOwnDeathTokens {
		n *= 1 + st.deathExtraOf(st.me)
	}
	skip := ""
	if killed != nil {
		skip = killed.InstanceID
	}
	v := p.drawsValueUnpunished(st, float64(n), nil)
	loss := n * st.drawPunishWithout(p.cfg, skip)
	switch {
	case loss <= 0 || left <= 0:
		// Nothing to pay, or the combat has already killed the bot.
	case loss >= left && (st.myEval == nil || !st.myEval.CantLoseLife):
		v -= shieldLethalSave
	default:
		v -= st.w.LifeCostValue(left, loss)
	}
	return v
}
