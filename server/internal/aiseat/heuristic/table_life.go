package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// table_life.go — #7192: the life bars follow the table's starting life.
//
// BlockChumpLife (8), ReserveLife (25), Weights.DangerLife (10) and the
// curve under it were tuned on 40-life Commander tables, where 8 is a
// fifth of the starting life. In a 20-life Standard or Limited game 8 is
// two fifths, so the bot played most of a duel as if about to die: 62 of
// 194 true chumps in 120 games would have left it on 5 or more life.
//
// With Config.ScaleLifeToTable a table that starts below 40 scales each
// bar by its starting life over 40, and LifeDanger by the inverse square,
// so a seat at a given fraction of its starting life is as deep in danger
// as it would be at 40. A table at 40 or more, or a view with no
// settings, is priced as tuned. FinishLife stays absolute: it bets on the
// damage one spell deals, which does not depend on the table.

// tableLife is the starting life the bars are scaled by: the table's when
// it is under StartingLife, else StartingLife.
func (c Config) tableLife(v *protocol.GameView) int {
	if !c.ScaleLifeToTable || v == nil || v.Settings == nil {
		return StartingLife
	}
	if n := v.Settings.StartingLife; n > 0 && n < StartingLife {
		return n
	}
	return StartingLife
}

// atTableLife scales a life bar to a table that starts on life. A bar
// above zero stays at least 1.
func atTableLife(bar, life int) int {
	if life >= StartingLife || bar <= 0 {
		return bar
	}
	return max(1, (bar*life+StartingLife/2)/StartingLife)
}

// atTableLife is the weights with the low-life curve scaled to a table
// that starts on life.
func (w Weights) atTableLife(life int) Weights {
	if life <= 0 || life >= StartingLife {
		return w
	}
	f := float64(StartingLife) / float64(life)
	w.DangerLife = atTableLife(w.DangerLife, life)
	w.LifeDanger *= f * f
	return w
}
