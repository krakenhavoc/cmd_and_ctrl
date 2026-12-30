package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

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
	if !p.cfg.PriceClassLevels || src == nil || row == nil || len(row.LevelAdds)+len(row.LevelAnthems) == 0 || src.Controller != st.me || st.seat == nil {
		return 0, false
	}
	// #7708: a level that only adds life-gain payoffs, under a lock
	// that stops the bot gaining life (life_gain_lock.go).
	if st.lockedLifeLevel(p.cfg, row) {
		return p.cfg.ActivateBase * lockedLevelShare, true
	}
	// The Class itself is already on the battlefield, so the yield reads
	// a copy without its rows: they are counted there once.
	self := *src
	self.AbilityRows = nil
	// The fourth slice's rows (class_level_board.go). A level with no
	// other row keeps the flat price unless they add more.
	v := p.classLevelBoardValue(st, &self, row)
	if v <= p.cfg.ActivateBase && !classLevelRowsBefore(row) {
		return 0, false
	}
	for i := range row.LevelAdds {
		pp := &row.LevelAdds[i]
		if pp.Fires == "" || classLevelBoardRow(pp) {
			continue
		}
		if p.cfg.PriceClassLevelCasts && pp.Fires == "you_cast" {
			v += st.classLevelCastsValue(p.cfg, &self, pp)
			continue
		}
		if p.cfg.PriceClassLevelEffects {
			if pp.Fires == "becomes_level" {
				v += st.levelFiringValue(p.cfg, pp)
				continue
			}
			if pp.TeamCounters > 0 {
				v += st.levelFirings(p.cfg, &self, pp) * st.teamCountersFiring(pp)
			}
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

// #7080, the second slice (Config.PriceClassLevelEffects): what a level
// adds beyond the repeating rows above.
//
//   - A "When this Class becomes level N" trigger fires once, as the
//     level-up resolves (Fires becomes_level: Wizard Class's two draws,
//     Warlock Class's card, Artificer Class's and Cool but Rude's
//     searches). It is worth what that one firing does, a search
//     counted as a card to hand.
//   - A repeating row's +1/+1 counters on each of the bot's creatures
//     (TeamCounters, Gourmand's Talent's level 3) are worth what
//     teamCountersPutValue prices them at, once per expected firing.
//     firingValue does not read them, so the yield above leaves them
//     out.
//
// With the switch off such a row keeps the price it had: a one-shot was
// skipped (firingRowYield knows no becomes_level) and team counters
// were not counted.

// levelFiringValue is what the one firing of a becomes_level row does.
func (st *state) levelFiringValue(cfg Config, pp *protocol.PurposeView) float64 {
	v := st.firingValue(cfg, pp) + st.declaredTokenBodies(cfg, pp)
	v += st.w.Hand * float64(pp.Tutors)
	return v + st.teamCountersFiring(pp)
}

// teamCountersFiring is what one firing's +1/+1 counters on each of the
// bot's creatures are worth: one per creature that can have counters,
// times its counter doublers (teamCountersPutValue's weights).
func (st *state) teamCountersFiring(pp *protocol.PurposeView) float64 {
	if pp.TeamCounters <= 0 {
		return 0
	}
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller == st.me && isCreature(b) && !b.CantHaveCounters {
			n++
		}
	}
	return float64(n*pp.TeamCounters*st.counterMultiplier()) * (st.w.Power + st.w.Toughness)
}

// levelFirings is how many times a repeating level row fires over the
// window firingRowYield counts, for the frequencies a level row
// declares team counters on; zero for the rest.
func (st *state) levelFirings(cfg Config, c *protocol.CardView, pp *protocol.PurposeView) float64 {
	var events float64
	switch pp.Fires {
	case "your_upkeep", "your_combat":
		events = engineTurns
	case "life_gain":
		if st.lifeGainLocked(cfg) {
			// #7708: it can't fire while the bot can't gain life.
			return 0
		}
		events, _ = st.expectedLifeGain(c)
		de, _ := st.deathLifeGain(cfg, c)
		events += de
		fe, _ := st.foodLifeGain(cfg)
		events += fe
	}
	if pp.OncePerTurn && events > engineTurns {
		events = engineTurns
	}
	return events
}

// classLevelOneShot reports whether m levels up a Class of the bot's own
// through a row whose level_adds say what it buys
// (Config.ClassLevelsNotSinks). A level is gained once (CR 716.2a: the
// row can be activated only while the Class is at the level below), so
// it is not a repeatable mana sink: SinkManaLast held Wizard Class's
// level 2, priced at its two draws, behind a 0.50 Station activation
// and a 1.90 Ghirapur Orrery in the same window. A row with no
// level_adds keeps the flat price and waits as before.
func (p *Policy) classLevelOneShot(st *state, m legal.Move) bool {
	if !p.cfg.ClassLevelsNotSinks || m.Kind != legal.KindActivate {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil || src.Controller != st.me {
		return false
	}
	row := activatedRow(src, ap.AbilityIndex)
	if row == nil {
		return false
	}
	if classLevelRowsBefore(row) {
		return true
	}
	self := *src
	self.AbilityRows = nil
	return p.classLevelBoardValue(st, &self, row) > p.cfg.ActivateBase
}

// classLevelRowsBefore reports whether a level-up row carries a purpose
// the slices before PriceClassLevelBoard read.
func classLevelRowsBefore(row *protocol.ActivatedAbilityView) bool {
	for i := range row.LevelAdds {
		if !classLevelBoardRow(&row.LevelAdds[i]) {
			return true
		}
	}
	return false
}
