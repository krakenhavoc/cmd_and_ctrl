package heuristic

import (
	"regexp"
	"strings"
)

// untap_lands.go is #7134's Config.PriceLandUntaps: an ability of the
// bot's own whose whole text untaps target lands ("{X}, {T}: Untap X
// target lands.", Magus of the Candelabra; "{T}: Untap target land.",
// Ley Druid) is worth the mana it nets, not its picks as removal.
//
// Such a row declares no purpose, so targetsValue priced each opposing
// land it named as answered: lands7's audit (seed 143003, m3c precon
// table, round 7) had the Magus pay six to untap six lands that were
// already untapped, three Mountains, a Plains and a Glacial Fortress of
// the opponents' among them, at +8.24 over a castable Mana Reflection.
//
// It is untap_self.go's rule (#2500) for target lands. The row's targets
// are chosen before its cost is paid (CR 601.2c before 601.2g–h, through
// CR 602.2b), so at best:
//
//   - a land of the bot's that is tapped now comes back as its mana;
//   - a land of the bot's that is untapped now gains only if it is tapped
//     to pay the row's own cost, so it gives back at most that cost;
//   - an opponent's tapped land is mana for that opponent, and an
//     untapped one is nothing.
//
// That upper bound, less the cost, is the net. A row that nets nothing is
// priced idleEquipMove's way, below passing; one that nets mana keeps the
// flat ActivateBase an activation of the bot's own has, without its land
// picks priced as removal. Each land counts its best repeatable mana
// ability (repeatableMana), so a Gaea's Cradle or a Karoo can still be
// worth untapping for its cost.

// untapLandsEffect matches an ability text whose whole effect untaps
// target lands, with an "Activate only …" restriction after it allowed.
var untapLandsEffect = regexp.MustCompile(`^untap (?:(?:up to )?(?:x|one|two|three|four|five|six) )?target lands?\.?(?: activate only [^.]*\.?)?$`)

// untapLandsLabel reports whether an ability label's effect only untaps
// target lands: the text after its "<card> — " prefix and its cost.
func untapLandsLabel(label string) bool {
	l := strings.ToLower(strings.TrimSpace(label))
	if i := strings.Index(l, "\u2014 "); i >= 0 {
		l = l[i+len("\u2014 "):]
	}
	if i := strings.Index(l, ": "); i >= 0 {
		l = l[i+2:]
	}
	return untapLandsEffect.MatchString(strings.TrimSpace(l))
}

// landUntapValue prices an activation of src whose row only untaps
// target lands. ok is false when the rule has no opinion: the switch is
// off, the row is another kind, or a pick is not a land on the
// battlefield.
func (p *Policy) landUntapValue(st *state, cp activateParams) (float64, string, bool) {
	src := st.bf[cp.SourceCardID]
	if !p.cfg.PriceLandUntaps || src == nil || src.Controller != st.me || len(cp.Targets) == 0 {
		return 0, "", false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !untapLandsLabel(row.Label) {
		return 0, "", false
	}
	cost := manaValue(row.ManaCost, cp.XValue)
	tappedOwn, untappedOwn, gift := 0, 0, 0
	for _, t := range cp.Targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || !isLand(c) {
			return 0, "", false
		}
		n := repeatableMana(c)
		switch {
		case c.Controller != st.me && c.Tapped:
			gift += n
		case c.Controller != st.me:
		case c.Tapped:
			tappedOwn += n
		default:
			untappedOwn += n
		}
	}
	net := tappedOwn + min(untappedOwn, cost) - cost - gift
	if net <= 0 {
		return idleEquipMove, "untap lands for no net mana", true
	}
	return p.cfg.ActivateBase, "untap lands: nets mana", true
}
