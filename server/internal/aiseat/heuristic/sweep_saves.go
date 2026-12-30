package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sweep_saves.go is #7123's Config.SweepSeesFreeSaves: a sweep the bot
// casts does not count an opponent's permanents that opponent can save
// for free.
//
// #3615's lead audit (closeout1, seed 125105, round 9) had a
// mardu-vampires seat on 134 life cast Blasphemous Act against the last
// opponent, a mono-white-weenie seat on 38 with Selfless Spirit untapped.
// The Spirit's "Sacrifice this creature: Creatures you control gain
// indestructible until end of turn" costs no mana and no tap, so weenie
// kept its 23 power and the bot's own 7 creatures died; weenie won four
// rounds later. sweepShare spared only a permanent that already had
// indestructible. The bot reads the same row when it blocks
// (block_saves.go, killSaveCap) and when it saves its own board
// (answers.go, answerSaveOthers).
//
// With the switch, a destroy or damage sweep (the ones indestructible
// and a regeneration shield answer) takes nothing of an opponent's
// permanent when that opponent controls a free save row (freeSaveRow: a
// declared `survive` whose Saves class covers it, for no mana) on
// another permanent, or on the permanent itself when the row does not
// sacrifice it; half of it for a row that saves only part of the class.
// An exile, sacrifice, bounce or −N/−N sweep is not answered by it. Off
// (BaselineConfig and the arena's `heuristic-sweepsfreesaves`) the
// sweep is priced as before.

// freeSaveShare is the share of c a destroy or damage sweep still takes
// once c's controller, an opponent, uses its free saves: 0 for a full
// save, 0.5 for a partial one, 1 when it has none.
func (st *state) freeSaveShare(cfg Config, c *protocol.CardView, s *protocol.SweepView) float64 {
	if !cfg.SweepSeesFreeSaves || c.Controller == st.me || (s.How != "destroy" && s.How != "damage") {
		return 1
	}
	share := 1.0
	for _, d := range st.bfCards() {
		if d.Controller != c.Controller || d.Unimplemented {
			continue
		}
		for i := range d.ActivatedAbilities {
			r := &d.ActivatedAbilities[i]
			if !freeSaveRow(d, r) || !sweepClassHolds(c, r.Purpose.Saves.Matches) {
				continue
			}
			if r.SacrificeSelf && d.InstanceID == c.InstanceID {
				continue
			}
			if !r.Purpose.Saves.Partial {
				return 0
			}
			share = min(share, 0.5)
		}
	}
	return share
}
