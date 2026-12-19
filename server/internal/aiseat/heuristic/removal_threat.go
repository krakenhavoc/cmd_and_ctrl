package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// removal_threat.go is Config.RemovalByThreat (#6719, #6660): a removal
// target priced by the threat its controller poses to the bot.
//
// A removal pick is priced at what it takes (the permanent's value),
// times RemovalConfidence, times LeaderBoost when the pick's controller
// is the "leader". That leader was Weights.Threat's: the seat to point
// damage at, which counts the life a seat has already lost, so a seat at
// 8 with a small board ranks above a seat at 40 with the engine that
// wins the game. In round 9 and round 11's lost games (#3615) the bot
// spent removal on a non-threat while the eventual winner's engine
// stayed: 14 decisive games in each set. And an opposing commander was
// priced at its tax and one turn of its body (#2679's cap) even when its
// next hit was the bot's 21st point of commander damage (#6660).
//
// With RemovalByThreat on:
//
//   - LeaderBoost on a removal pick goes to the table threat model's
//     leader (table_threat.go): the opponent closest to winning, by its
//     board, its hand, the power and evasion it swings with and the
//     commander damage it has dealt. Weights.Threat still picks where
//     damage goes.
//   - An opposing commander whose next hit kills the bot by commander
//     damage (what it has dealt the bot plus its combat power reaching
//     the table's limit, 21 by CR 903.10a, checked by CR 704.6c) is
//     not capped at its tax: it does not come back in time to matter.
//     It is priced at least LethalClockFloor, above developing the
//     board.

// lethalClockFloor is Config.LethalClockFloor's default: about the
// removal price of Sheoldred, the Apocalypse (9.8 in
// judged-e3028884-1446-s3), above a five-drop's development.
const lethalClockFloor = 10.0

// removalBoost is LeaderBoost for a removal pick of permanent c, or 1.
func (st *state) removalBoost(cfg Config, c *protocol.CardView) float64 {
	if !cfg.RemovalByThreat {
		return st.leaderBoost(cfg, c.Controller)
	}
	if l := st.table().Leader(); l != nil && l.ID == c.Controller && c.Controller != st.me {
		return cfg.LeaderBoost
	}
	return 1
}

// commanderLethalNext reports whether opposing commander c kills the bot
// with its next hit by commander damage (CR 903.10a, 704.6c), or, with
// Config.LethalHitByLife, by the life it has left (CR 704.5a), or, with
// Config.CommanderSwingLethal, whether it is what makes its seat's next
// swing lethal (commanderMakesSwingLethal).
func (st *state) commanderLethalNext(cfg Config, c *protocol.CardView) bool {
	if !cfg.RemovalByThreat || c == nil || !c.IsCommander || c.Controller == st.me || st.seat == nil || !isCreature(c) {
		return false
	}
	p := combatPower(c)
	if p <= 0 {
		return false
	}
	limit := 21
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		limit = s.CommanderDamage
	}
	if st.seat.CommanderDamage[c.InstanceID]+p >= limit {
		return true
	}
	// #6771: a hit for the bot's whole life total kills it as surely
	// (CR 704.5a), and the commander is no less back in time for it.
	// Ureni's 6 at 2 life went at a Lyra and left Adeline, 9 power.
	if cfg.LethalHitByLife && st.seat.Life > 0 && p >= st.seat.Life {
		return true
	}
	return cfg.CommanderSwingLethal && st.commanderMakesSwingLethal(c)
}

// commanderMakesSwingLethal reports whether opposing commander c's
// controller kills the bot by life with its next swing only with c in
// it (#6660): every creature that seat controls (no defender) attacks
// the bot, against every creature the bot controls as a blocker, and
// what goes through (crackBackPower, which errs toward lethal) reaches
// the bot's life with c and falls short without it. The seat's
// declared "whenever you attack" tokens join the swing (attackTokensOf,
// #6723's seam from the other side), as 1/1s, when anything attacks.
// The bot's creatures all blocking errs the other way, toward
// "survivable". In judged-c3ad5edc-1189-s2 a 19/4 Adeline beside
// fifteen Humans against three blockers at 32 life is that commander:
// 29 goes through without her, 31 and her Human with her. Her removal
// is the bot's next turn, and #2679's "it comes back" is too late.
func (st *state) commanderMakesSwingLethal(c *protocol.CardView) bool {
	life := st.seat.Life
	if life <= 0 {
		return false
	}
	var theirs, without, mine []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		x := &st.view.Battlefield.Cards[i]
		if !isCreature(x) {
			continue
		}
		switch {
		case x.Controller == st.me:
			mine = append(mine, x)
		case x.Controller == c.Controller && !hasKeyword(x, "defender"):
			theirs = append(theirs, x)
			if x.InstanceID != c.InstanceID {
				without = append(without, x)
			}
		}
	}
	tokens := st.attackTokensOf(c.Controller, st.me)
	theirs = append(theirs, tokens...)
	if len(without) > 0 {
		own := "attack-token:" + c.InstanceID + ":"
		for _, t := range tokens {
			if !strings.HasPrefix(t.InstanceID, own) {
				without = append(without, t)
			}
		}
	}
	return crackBackPower(st, theirs, mine) >= life && crackBackPower(st, without, mine) < life
}

// threatRemovalValue is the price of removing opposing permanent c whose
// value before RemovalConfidence and the boost is full: the commander cap
// (net_removal.go) unless its next hit kills the bot, then the boost, and
// the LethalClockFloor under a commander that would.
func (st *state) threatRemovalValue(cfg Config, c *protocol.CardView, full float64) float64 {
	lethal := st.commanderLethalNext(cfg, c)
	base := full
	if !lethal {
		// #2679: a commander comes back from the command zone.
		base = st.commanderRemovalValue(cfg, c, full)
	}
	v := base * cfg.RemovalConfidence * st.removalBoost(cfg, c)
	if lethal {
		v = max(v, cfg.LethalClockFloor)
	}
	return v
}
