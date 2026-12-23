package heuristic

import (
	"regexp"
	"strings"
)

// untap_permanents.go is Config.IdleUntapPicks (#3615 judged39): an
// ability of the bot's own whose whole text untaps one target permanent
// ("{T}: Untap another target permanent.", Kiora's Follower; "{3}, {T}:
// Untap target creature."; "{1}, {T}: Untap target artifact.") does
// nothing when what it names is already untapped.
//
// Such a row declares no purpose, so its pick of the bot's own permanent
// kept the flat ActivateBase plus OwnPermanentTarget. judged39 saw
// Kiora's Follower untap an untapped Chasm Skulker at +0.60 over cracking
// a Clue (+0.50), in round 11 with every land the bot needed untapped
// (`judged-fb7e8856-1889-s2`, seed 7390111).
//
// It is untap_lands.go's rule for any permanent. The row's target is
// chosen before its cost is paid (CR 601.2c before 601.2g–h, through CR
// 602.2b), so a pick that is untapped now gains only if the bot taps it
// to pay the row's own mana cost, and then the untap gives back at most
// that cost: it nets nothing. A row whose every pick is an untapped
// permanent is priced idleEquipMove's way, below passing. A tapped pick
// of the bot's keeps today's price, and an opponent's tapped pick keeps
// the Beneficial reading (#6715). untap_lands.go runs first and keeps the
// rows that untap only lands.

// untapPermanentEffect matches an ability text whose whole effect untaps
// one target permanent of some kind, with an "Activate only …"
// restriction after it allowed.
var untapPermanentEffect = regexp.MustCompile(`^untap (?:another )?target [a-z ]+?\.?(?: activate only [^.]*\.?)?$`)

// untapPermanentLabel reports whether an ability label's effect only
// untaps one target permanent: the text after its "<card> — " prefix and
// its cost.
func untapPermanentLabel(label string) bool {
	l := strings.ToLower(strings.TrimSpace(label))
	if i := strings.Index(l, "\u2014 "); i >= 0 {
		l = l[i+len("\u2014 "):]
	}
	if i := strings.Index(l, ": "); i >= 0 {
		l = l[i+2:]
	}
	l = strings.TrimSpace(l)
	// "Untap target attacking creature you control and remove it from
	// combat" does more than untap.
	if strings.Contains(l, " and ") || strings.Contains(l, "attacking") {
		return false
	}
	return untapPermanentEffect.MatchString(l)
}

// idleUntapPicks reports whether an activation of the bot's own row that
// only untaps target permanents names nothing that is tapped.
func (p *Policy) idleUntapPicks(st *state, cp activateParams) bool {
	src := st.bf[cp.SourceCardID]
	if !p.cfg.IdleUntapPicks || src == nil || src.Controller != st.me || len(cp.Targets) == 0 {
		return false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !untapPermanentLabel(row.Label) {
		return false
	}
	for _, t := range cp.Targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || c.Tapped {
			return false
		}
	}
	return true
}
