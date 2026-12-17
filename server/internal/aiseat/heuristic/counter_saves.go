package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_saves.go is #6717's Config.PriceCounterSaves: a counter is
// priced by what it saves, not by the spell it names alone.
//
// #3615's round 9 lost games had three counters the blind judge called
// wrong:
//
//   - Counterspell on Withering Torment, one of three removal spells an
//     opponent aimed at the bot's Tatyova. Swords to Plowshares and Path
//     to Exile still took it, and the overloaded Cyclonic Rift that came
//     next found the bot with no counter. A target of the bot's that
//     another opponent's pending removal takes anyway is saved by
//     nothing (stack_doom.go's read, with the countered spell left out),
//     and such a target is no commander the counter must protect.
//   - Force of Negation, hard cast, on Thought Vessel for a seat with
//     eight lands and no cards in hand. A mana rock for a caster who
//     already has LandsWanted mana sources is ramp it barely needs, so
//     it is priced at lateRockShare, as cardValue prices a late land.
//     And an empty-handed table still draws: the kept counter's reserve
//     applies at the share one draw each is (1/threatHand) rather than
//     not at all.
//   - Spell Pierce passed over Doubling Season while its caster had one
//     mana left. A pay-unless counter (Purpose.CounterUnlessPays) is a
//     hard counter only while the caster cannot pay; later spells come
//     with the mana to pay for it. So it is not kept off a permanent, a
//     sweep or a spell aimed at the bot whose caster cannot pay now.

// lateRockShare is the share of its board value a mana rock is priced
// at, as a counter's target, for a caster who already has LandsWanted
// mana sources: cardValue's late land, 0.3 of a mana source.
const lateRockShare = 0.3

// lateRock reports whether permanent spell c, cast by seat, is a mana
// rock its caster no longer needs: no creature and no land, a mana
// ability, and at least LandsWanted mana sources on the caster's side.
func (st *state) lateRock(cfg Config, c *protocol.CardView, seat string) bool {
	if c == nil || isCreature(c) || isLand(c) || isType(c, "planeswalker") || len(c.ManaAbilities) == 0 {
		return false
	}
	n := 0
	cards := st.view.Battlefield.Cards
	for i := range cards {
		bc := &cards[i]
		if bc.Controller == seat && (isLand(bc) || repeatableMana(bc) > 0) {
			n++
		}
	}
	return n >= cfg.LandsWanted
}

// openManaOf is the mana seat could pay with right now: each untapped
// land or mana source it controls, a creature only once it can tap.
// One-shot sources (a Treasure) count one. It reads the battlefield
// only, so a floating pool is not seen.
func (st *state) openManaOf(seat string) int {
	n := 0
	cards := st.view.Battlefield.Cards
	for i := range cards {
		c := &cards[i]
		if c.Controller != seat || c.Tapped {
			continue
		}
		if isCreature(c) && c.SummoningSick && !hasKeyword(c, "haste") {
			continue
		}
		m := repeatableMana(c)
		if m == 0 {
			for j := range c.ManaAbilities {
				if !c.ManaAbilities[j].AddsNoMana {
					m = 1
					break
				}
			}
		}
		n += m
	}
	return n
}

// pierceNow reports whether card is a pay-unless counter whose every
// target, an opponent's spell on the stack worth keeping a counter for
// (a permanent, a sweep, or a spell aimed at the bot's side), has a
// controller that cannot pay the tax now: the counter is at its best in
// this window and is not kept.
func (st *state) pierceNow(card *protocol.CardView, targets []targetRef) bool {
	if card == nil || card.Purpose == nil || card.Purpose.CounterUnlessPays <= 0 || len(targets) == 0 {
		return false
	}
	for _, t := range targets {
		sc := st.stack[t.ID]
		if t.Kind != "card" || sc == nil || sc.Controller == st.me {
			return false
		}
		if !isCreature(sc) && !isPermanentSpell(sc) && !st.spellHitsMe(sc) {
			return false
		}
		if st.openManaOf(sc.Controller) >= card.Purpose.CounterUnlessPays {
			return false
		}
	}
	return true
}

// spellHitsMe reports whether the opponent's spell c on the stack
// declares a sweep or targets the bot, one of its permanents or one of
// its spells.
func (st *state) spellHitsMe(c *protocol.CardView) bool {
	item := st.spellItemOf(c)
	if item == nil {
		return false
	}
	for _, p := range stackItemPurposes(c, item) {
		if p.Sweep != nil {
			return true
		}
	}
	for _, ref := range item.Targets {
		if ref.Kind == "player" && ref.ID == st.me {
			return true
		}
		if bc := st.bf[ref.ID]; bc != nil && bc.Controller == st.me {
			return true
		}
		if sc := st.stack[ref.ID]; sc != nil && sc.Controller == st.me {
			return true
		}
	}
	return false
}

// spellItemOf is the stack item of spell card c, nil if it is not on
// the stack as a spell.
func (st *state) spellItemOf(c *protocol.CardView) *protocol.StackItemView {
	if c == nil {
		return nil
	}
	for i := range st.view.StackItems {
		if it := &st.view.StackItems[i]; it.SourceCardID == c.InstanceID && it.Kind == "spell" {
			return it
		}
	}
	return nil
}

// savedByNothing reports whether the bot's permanent bc, a target of
// the opponent's spell `except`, is removed by the other items on the
// stack anyway (stack_doom.go's read without that spell): countering
// `except` does not save it.
func (st *state) savedByNothing(cfg Config, bc *protocol.CardView, except string) bool {
	h, ok := st.stackHarmToBesides(bc, cfg.PriceStackRemoval, cfg.AbilitiesOnStack, except)
	if !ok {
		return false
	}
	if h.exiled || h.removed {
		return true
	}
	return isCreature(bc) && damageKills(h.source, bc, h.damage)
}
