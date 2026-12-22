package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// lord_anthem.go — #7214: removal at a lord counts what its anthem gives.
//
// A lord's static anthem (Chief of the Foundry's "other artifact
// creatures you control get +1/+1") was a label the policy could not
// read, so the lord was priced as its body plus RowStatic and each
// creature it pumps at its pumped size. Removal went at a Thopter token
// beside the Chief (fbec3218-635, 190202 C T4: Lightning Bolt at a 2/2
// flying Thopter, 4.75, over the Chief, 4.16), though Bolting the Chief
// shrinks every Thopter. In the removal audit 11 picks went at a
// creature beside a "Gives +…" lord.
//
// The view now lists each declared anthem with the creatures it reaches
// (CardView.Anthems, ADR 0242). With Config.PriceLordAnthems, removal at
// an opposing permanent adds, for each creature its anthem reaches other
// than itself, what that creature loses: its value less its value
// without the pump, or all of it when the pump is what keeps it alive
// (toughness, after marked damage, falls to 0). A creature of the bot's
// own that the anthem reaches (a Goblin King pumping every Goblin)
// counts against the removal. Both removal paths add it: cardTargetValue
// and a declared damage pick that kills (damageCardValue), which is how
// Lightning Bolt is priced. The combat damage division's older
// label-read lordBonus stands down for a permanent the view declares
// anthems on, so the two do not count it twice.

// anthemLoss is what removing opposing permanent c takes from the
// creatures its anthems reach, or 0.
func (st *state) anthemLoss(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceLordAnthems || c == nil || c.Controller == st.me || len(c.Anthems) == 0 {
		return 0
	}
	var v float64
	for _, a := range c.Anthems {
		for _, id := range a.Creatures {
			x := st.bf[id]
			if id == c.InstanceID || x == nil || !isCreature(x) {
				continue
			}
			loss := st.w.CreatureValue(x)
			shrunk := *x
			shrunk.Power -= a.Power
			shrunk.Toughness -= a.Toughness
			if shrunk.Toughness-x.DamageMarked > 0 {
				loss -= st.w.CreatureValue(&shrunk)
			}
			if x.Controller == st.me {
				loss = -loss
			}
			v += loss
		}
	}
	return v
}
