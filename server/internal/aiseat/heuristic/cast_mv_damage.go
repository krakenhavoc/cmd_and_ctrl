package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cast_mv_damage.go is Config.PriceCastMVDamage (#7213): a trigger whose
// target takes the cast spell's mana value in damage.
//
// Kaervek the Merciless's "whenever an opponent casts a spell, Kaervek
// deals damage equal to that spell's mana value to any target" declared
// nothing, so its pick took the generic target price, which prices every
// creature as removed whatever the damage. In judged-7ddfb4db-1436-s1
// (#3615 judged18) Orzhov Advokist's 3 damage was worth 3.02 at Selvala,
// Explorer Returned (2/4), 2.32 at Kynaios and Tiro (3/7) and 1.84 at Sai
// (1/4), none of which it kills, against 3.12 at Veyran, Voice of Duality
// (2/2), the only creature it does. The judged answer, Veyran, rested on
// the 1.5 leader boost alone, so #7213's near-tie half lost it.
//
// The trigger now declares TargetPurpose.DamageIsCastMV, and with the
// switch its entry is priced as a damage entry of the spell's mana value:
// the newest spell on the stack, which a cast trigger is put above. Off,
// such an entry is not read, and the pick keeps the generic price.

// castMVEntry is e with Damage set to the cast spell's mana value, when e
// declares DamageIsCastMV. ok is false when the rule has no opinion: the
// Config is off, or there is no spell on the stack to read.
func (p *Policy) castMVEntry(st *state, e *protocol.TargetPurposeView) (*protocol.TargetPurposeView, bool) {
	if e == nil || !e.DamageIsCastMV {
		return e, true
	}
	if !p.cfg.PriceCastMVDamage {
		return nil, false
	}
	mv, ok := st.castSpellMV()
	if !ok {
		return nil, false
	}
	out := *e
	out.DamageIsCastMV = false
	out.Damage = mv
	return &out, true
}

// castSpellMV is the mana value of the newest spell on the stack.
func (st *state) castSpellMV() (int, bool) {
	for i := len(st.view.StackItems) - 1; i >= 0; i-- {
		it := &st.view.StackItems[i]
		if it.Kind != "spell" {
			continue
		}
		c := st.stack[it.SourceCardID]
		if c == nil {
			return 0, false
		}
		return manaValue(c.ManaCost, 0), true
	}
	return 0, false
}

// enterDoomed is Config.EnterDoomSkipsClock (#7213): an opponent's
// creature spell is on the stack, and the creature-enter damage that
// opponent's permanents declare (Purphoros, God of the Forge's 2 to each
// opponent) is at least the bot's life. The bot dies when the spell
// resolves, so a commander's next hit (commanderLethalNext) comes too
// late to matter. In judged-c43c79b5-1427-s0 (#3615 judged18), at 2 life
// with Goblin Matron on the stack under Purphoros, the commander floor
// sent Kaervek's 3 at Bello, Bard of the Brambles once the damage was
// read; the judged answers point it at the runaway leader's board.
func (st *state) enterDoomed(cfg Config) bool {
	if !cfg.EnterDoomSkipsClock || st.seat == nil || st.seat.Life <= 0 {
		return false
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "spell" || it.Controller == st.me {
			continue
		}
		c := st.stack[it.SourceCardID]
		if c == nil || !isType(c, "creature") {
			continue
		}
		dmg := 0
		for _, b := range st.bf {
			if b.Controller != it.Controller {
				continue
			}
			for _, r := range b.AbilityRows {
				if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.CreatureEnterPayoff != nil {
					dmg += r.Purpose.CreatureEnterPayoff.DamageEachOpponent
				}
			}
		}
		if dmg >= st.seat.Life {
			return true
		}
	}
	return false
}
