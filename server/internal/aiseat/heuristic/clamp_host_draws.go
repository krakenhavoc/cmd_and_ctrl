package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// clamp_host_draws.go is Config.ClampCountsHostDraws (#8007, judged66): a
// clamp's killing equip draws for every clamp on the host.
//
// judged66's window T1-04 (seed 6666103, round 14): the bot at 8 life
// with a hand of five lands controlled two Skullclamps, one on Ukkima,
// Stalking Shadow (a 3/1 under it). Equipping the second clamp kills
// Ukkima as the equip resolves (CR 704.5f), and both clamps' "whenever
// equipped creature dies" triggers draw two: four cards. clampDrawValue
// read only the equipping clamp's own rows, so it priced two cards
// against the whole creature (-0.40) and the bot clamped Nashi, a host it
// did not kill.
//
// With the switch on, the cards the killing equip draws are the
// equipping clamp's plus those of every other clamp the bot controls on
// that host: an Equipment whose rows clampRows reads as a toughness drop
// and a counted draw.

// hostClampDraws is the cards the death triggers of the clamps already on
// host draw the bot, src aside.
func (p *Policy) hostClampDraws(st *state, src, host *protocol.CardView) int {
	if !p.cfg.ClampCountsHostDraws || host == nil {
		return 0
	}
	n := 0
	for i := range st.view.Battlefield.Cards {
		e := &st.view.Battlefield.Cards[i]
		if e.InstanceID == src.InstanceID || e.Controller != st.me {
			continue
		}
		if on := st.attach.hostOf(e); on == nil || on.InstanceID != host.InstanceID {
			continue
		}
		if _, d, ok := clampRows(e); ok {
			n += d
		}
	}
	return n
}
