package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// landfall_quest.go is Config.LandfallQuestCounters (#8005): a landfall
// row that puts a quest counter on its own source, and pays a +1/+1
// counter on a target creature once the source has enough of them
// (Earthbender Ascension, four). The row reads as a landfall payoff, so
// LandfallPayoffFirst casts the card before the turn's land drops, and
// each land is priced by the counter it builds toward.

// landfallQuestValue is what one land pays through row l of source c:
// the whole +1/+1 counter when the source's quest counters, with this
// land's, reach the threshold; otherwise the share of it one counter is.
// Zero with the switch off or for a row that declares no quest counters.
func (st *state) landfallQuestValue(cfg Config, c *protocol.CardView, l *protocol.LandfallPayoffView) float64 {
	if !cfg.LandfallQuestCounters || l == nil || l.QuestCounters <= 0 || l.QuestThreshold <= 0 {
		return 0
	}
	counter := st.w.Power + st.w.Toughness
	have := 0
	if c != nil {
		have = c.Counters["quest"]
	}
	if have+l.QuestCounters >= l.QuestThreshold {
		return counter
	}
	return counter * float64(l.QuestCounters) / float64(l.QuestThreshold)
}
