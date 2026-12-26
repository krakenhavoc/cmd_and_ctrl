package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_war_stake.go is Config.CounterWarByStake (#8483): in a counter
// war, a counter that only protects a spell of the bot's is kept, as one
// at an opponent's spell is, when that spell is worth less than the keep
// bar.
//
// counterThreatOf priced a counter at an opponent's spell aimed at a
// spell of the bot's at the flat CounterValue, and keepsCounter never kept
// one: "a counter war is fought with what is held". So the bot fought for
// anything. In seed 1770000, turn 5, mono-blue-artifacts cast Wayfarer's
// Bauble, the Izzet seat cast a free Fierce Guardianship at it, and the
// Bauble's controller spent Counterspell on the Guardianship (+3.00) to
// keep a one-mana rock that fetches a basic. Two Offers You Can't Refuse
// followed: five cards over the Bauble.
//
// The stake is what the bot's spell would do for it, in the units
// counterThreatOf prices an opponent's spell in:
//
//   - a declared sweep: what the board gains (the fall in the bot's
//     ScoreEval that sweepCostBy reports, negated);
//   - a target of an opponent's permanent: that permanent's value, and
//     a target of an opponent's spell: what countering it is worth
//     (counterThreatOf, so a war over a counter that protects a Wurmcoil
//     is fought);
//   - a permanent spell: its body and the yield of its declared rows;
//   - anything else: SpellPerMana a mana of its mana value, X included,
//     the whole of it, since the bot's own draw spell is cards for it;
//   - a commander, a loop that completes, an alternative win, or an
//     attacking-creatures sweep (Aetherize) while a creature attacks the
//     bot, since a combat answer has no later: never kept.
//
// The largest of these is the stake. A war spell that also aims at the
// bot itself, at a permanent of its, or sweeps it is still never kept:
// that part is priced as before.

// warOnlyTargets returns the bot's spells on the stack that opponent's
// spell item targets, and ok only when that is all it does to the bot:
// no sweep that costs it, no target of its own or of its permanents, no
// shielded pick.
func (st *state) warOnlyTargets(cfg Config, c *protocol.CardView, item *protocol.StackItemView) ([]*protocol.CardView, bool) {
	for _, p := range stackItemPurposes(c, item) {
		if p.Sweep != nil && st.sweepCostBy(cfg, p.Sweep, item.Controller, item.XValue) > 0 {
			return nil, false
		}
	}
	if st.shieldedPickValue(cfg, item) > 0 {
		return nil, false
	}
	var mine []*protocol.CardView
	for _, ref := range item.Targets {
		if ref.Kind == "player" {
			if ref.ID == st.me {
				return nil, false
			}
			continue
		}
		if bc := st.bf[ref.ID]; bc != nil && bc.Controller == st.me {
			return nil, false
		}
		if sc := st.stack[ref.ID]; sc != nil && sc.Controller == st.me {
			mine = append(mine, sc)
		}
	}
	return mine, len(mine) > 0
}

// ownSpellStake is what the bot's spell c on the stack would do for it
// (see the file comment). never is true for a spell the bot never lets go
// for a card: its commander, a loop that completes, an alternative win.
// depth bounds the read of a counter that protects a counter.
func (st *state) ownSpellStake(cfg Config, c *protocol.CardView, depth int) (stake float64, never bool) {
	if c.IsCommander {
		return 0, true
	}
	item := st.spellItemOf(c)
	if item == nil {
		return 0, true
	}
	if st.drainLoopCompletes(cfg, c, st.me) || st.altWinFloor(cfg, c, st.me, true) > 0 {
		return 0, true
	}
	if isCreature(c) || isPermanentSpell(c) {
		stake = st.permanentValue(c) + st.yieldFor(cfg, c, st.me)
	} else {
		stake = cfg.SpellPerMana * float64(manaValue(c.ManaCost, item.XValue))
	}
	for _, p := range stackItemPurposes(c, item) {
		if p.Sweep == nil {
			continue
		}
		if p.Sweep.Matches == "attacking_creatures" && st.attackedNow() {
			// An Aetherize under an attack at the bot (flash_hold.go's
			// attackedNow) answers this combat or none
			// (judged-c5f40132-1937-s3).
			return 0, true
		}
		stake = max(stake, -st.sweepCostBy(cfg, p.Sweep, st.me, item.XValue))
	}
	for _, ref := range item.Targets {
		if bc := st.bf[ref.ID]; bc != nil && bc.Controller != st.me {
			stake = max(stake, st.permanentValue(bc))
			continue
		}
		sc := st.stack[ref.ID]
		if sc == nil {
			continue
		}
		if sc.Controller == st.me {
			// A spell of the bot's countering a counter at another spell of
			// its own: the stake of that one.
			if depth <= 0 {
				return 0, true
			}
			s, nev := st.ownSpellStake(cfg, sc, depth-1)
			if nev {
				return 0, true
			}
			stake = max(stake, s)
			continue
		}
		v, war, ok := st.counterThreatOf(cfg, sc)
		if !ok {
			return 0, true
		}
		if war {
			if depth <= 0 {
				return 0, true
			}
			sit := st.spellItemOf(sc)
			mine, only := st.warOnlyTargets(cfg, sc, sit)
			if !only {
				return 0, true
			}
			for _, m := range mine {
				s, nev := st.ownSpellStake(cfg, m, depth-1)
				if nev {
					return 0, true
				}
				stake = max(stake, s)
			}
			continue
		}
		if st.takesMyCommander(cfg, sc) {
			return 0, true
		}
		stake = max(stake, v)
	}
	return stake, false
}

// warStakeKept reports whether a counter at opponent's spell sc, a war
// spell, is kept against bar: sc only aims at spells of the bot's, and
// none of them is worth the bar.
func (st *state) warStakeKept(cfg Config, sc *protocol.CardView, bar float64) bool {
	if !cfg.CounterWarByStake {
		return false
	}
	item := st.spellItemOf(sc)
	if item == nil {
		return false
	}
	mine, only := st.warOnlyTargets(cfg, sc, item)
	if !only {
		return false
	}
	for _, m := range mine {
		s, never := st.ownSpellStake(cfg, m, 3)
		if never || s >= bar {
			return false
		}
	}
	return true
}
