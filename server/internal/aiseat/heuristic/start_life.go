package heuristic

// start_life.go is Config.ScaleLifeToStart (#7192, owner decision of
// 2026-12-22). The heuristic's life bars were absolute numbers tuned for
// a 40-life Commander table: BlockChumpLife 8 is a fifth of the starting
// life there, but two fifths of a 20-life duel, so most of a Standard
// game was played "desperate" and attackers were thrown away to save two
// or three points. Under the switch each bar is the same share of the
// table's starting life (TableSettingsView.StartingLife) that it is of
// StartingLife (40): BlockChumpLife 8/40, Weights.DangerLife 10/40 (and
// with it MarginalLife, LifeCostValue and the crack-back's life curve),
// BlockCardTradeLife 20/40, and the two floors defined as DangerLife
// (phyrexianLifeFloor, doomedOutletLifeAfter). A 40-life table, or a
// view with no settings, keeps every bar as configured.
//
// Left absolute on purpose, because they measure reach rather than a
// share of the game: FinishLife and ConcedeLife (3, a burn spell's
// damage), LifeFloor (1) and doomedOutletMaxLife (2). ReserveLife (25)
// scales under its own switch, Config.ScaleReserveLife, measured on its
// own: it changes attacks rather than blocks.

// scaleLifeToStart sets st.startLife and scales st.w.DangerLife; it runs
// before the seat evaluations, which read the danger curve.
func (p *Policy) scaleLifeToStart(st *state) {
	if !p.cfg.ScaleLifeToStart || st.view == nil || st.view.Settings == nil {
		return
	}
	start := st.view.Settings.StartingLife
	if start <= 0 || start == StartingLife {
		return
	}
	st.startLife = start
	st.w.DangerLife = st.lifeBar(st.w.DangerLife)
}

// lifeBar is a life threshold n set for a StartingLife table, as the
// same share of this table's starting life, rounded half up. It is n
// with the switch off.
func (st *state) lifeBar(n int) int {
	if st == nil || st.startLife <= 0 {
		return n
	}
	return (2*n*st.startLife + StartingLife) / (2 * StartingLife)
}

// reserveLife is Config.ReserveLife, scaled under ScaleReserveLife.
func (p *Policy) reserveLife(st *state) int {
	if !p.cfg.ScaleReserveLife {
		return p.cfg.ReserveLife
	}
	return st.lifeBar(p.cfg.ReserveLife)
}
