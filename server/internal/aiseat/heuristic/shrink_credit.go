package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// shrink_credit.go is #7615's Config.ShrinkPicksCreditDeaths (#3615): a
// creature of the bot's own that a pick's -1/-1 counters kill is credited
// with what its death pays.
//
// #6699's shrinkLoss charges a killed creature's whole worth and nothing
// on the other side, where a sacrifice of the same creature subtracts its
// own "when this dies" row (sacrifice_dies.go) and the death payoffs the
// bot keeps (sacrifice_pick.go). So Plague Belcher left Morbid Opportunist
// a -1/1 rather than kill Bloodghast, which would have drawn a card off
// the Opportunist and pinged the table with Syr Konrad
// (judged-8fbd636d-1211-s3), and killed Viscera Seer over Undead Butler,
// whose death returns a creature card (judged-d9191e48-369-s0).
//
// With the switch on the kill costs what #6699 charged less the same two
// credits. A creature with its own dies row costs its body alone first,
// as in sacrificeLoss: its other rows are spent or lost either way. A
// creature that survives is priced as before.

// shrinkKillLoss is v, what losing the bot's creature c costs, less what
// its death pays. A teammate's creature (#8620, team_losses.go) is charged
// in full: its death pays its controller, not the bot.
func (p *Policy) shrinkKillLoss(st *state, c *protocol.CardView, v float64) float64 {
	if !p.cfg.ShrinkPicksCreditDeaths || c.Controller != st.me {
		return v
	}
	if credit := st.ownDiesCredit(p.cfg, c); credit > 0 {
		v = min(v, st.w.CombatValue(c)) - credit
	}
	return v - p.sacrificePickPayoffs(st, []string{c.InstanceID})
}
