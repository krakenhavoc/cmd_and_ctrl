package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// class_level.go — #7080: a Class's level-up is worth what the level
// adds.
//
// A "{cost}: Level N" row (CR 716.2a) declares no purpose of its own:
// the activation only sets the level, and what the level turns on are
// the Class's abilities gated at N, which are not rows of the permanent
// until the level is reached. So the row kept the flat ActivateBase
// (0.50) whatever it bought. In the precon sweep Gourmand's Talent's
// level 2 (a 3/3 Raccoon on the first life gain of each turn) was taken
// in 2 of 137 windows, each time as the last mana sink of a turn.
//
// The view now stamps the level's declared trigger purposes on the row
// (level_adds, game.ClassLevelPurposesPtr). With Config.PriceClassLevels
// a level-up of the bot's own Class is priced as the cast of an engine
// with those rows is (engine_yield.go): what one firing does times the
// firings expected over engineTurns of the bot's turns, a once-per-turn
// row's firings capped at one a turn, and each firing's creature token
// worth its declared body (declaredTokenBodies). It never drops below the flat
// ActivateBase, so a level whose rows the bot cannot yet feed (no life
// gain in sight) keeps the price it had. A row with no level_adds keeps
// the flat price as before.

// classLevelValue prices a level-up row of the bot's own Class by its
// level_adds; false when the Config or the row does not price one.
func (p *Policy) classLevelValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.PriceClassLevels || src == nil || row == nil || len(row.LevelAdds) == 0 || src.Controller != st.me || st.seat == nil {
		return 0, false
	}
	// The Class itself is already on the battlefield, so the yield reads
	// a copy without its rows: they are counted there once.
	self := *src
	self.AbilityRows = nil
	v := 0.0
	for i := range row.LevelAdds {
		pp := &row.LevelAdds[i]
		if pp.Fires == "" {
			continue
		}
		y := st.firingRowYield(p.cfg, &self, pp)
		// Each firing's creature tokens are worth their declared body,
		// as a saddled attack's are (declaredTokenBodies), beyond the
		// flat token weight the yield counts.
		if once := st.firingValue(p.cfg, pp); once > 0 && y > 0 {
			y += y / once * st.declaredTokenBodies(p.cfg, pp)
		}
		v += y
	}
	return max(v, p.cfg.ActivateBase), true
}
