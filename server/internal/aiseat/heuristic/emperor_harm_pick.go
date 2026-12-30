package heuristic

// emperor_harm_pick.go is #10273 (data181, Emperor seed 18120702,
// rounds 6 and 7): a harmful player pick between the bot and its
// teammate spares the team's emperor.
//
// targetsValue prices a player pick of the bot or its teammate at the
// same −SelfTargetPenalty (#8521), which is right at Two-Headed Giant,
// whose team shares a life total. At an Emperor table the team loses
// when its emperor does (CR 809.5b), and a general's own life is not the
// team's game. A general holding The Lord of Pain ("choose another
// target player"), with the caster the only opponent in its range,
// had to choose its emperor or itself; the tie went to the first
// listed, and the emperor took 4 twice.
//
// With EmperorAware, the emperor's pick of the two costs a tiebreak more:
// a general picks itself, an emperor its general. It is far below any
// price that differs on purpose, so an opponent is still picked whenever
// one is legal, and nothing changes off an Emperor table.

// emperorHarmStep is the tiebreak on a pick of the bot's own team's
// emperor.
const emperorHarmStep = 0.01

// emperorHarmTiebreak is the tiebreak for a harmful pick of targets: the
// step off for each pick of the bot's own team's emperor.
func (p *Policy) emperorHarmTiebreak(st *state, targets []targetRef) float64 {
	if !p.cfg.EmperorAware || st.view == nil {
		return 0
	}
	var v float64
	for _, t := range targets {
		if t.Kind != "player" || (t.ID != st.me && !st.mate(t.ID)) {
			continue
		}
		if i := seatIndex(st.view, t.ID); i >= 0 && st.view.Seats[i].Emperor {
			v -= emperorHarmStep
		}
	}
	return v
}
