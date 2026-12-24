package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// entry_power_damage.go is Config.PriceEntryPowerDamage (#7381): the target
// of the bot's own "whenever a creature you control enters, it deals damage
// equal to its power to any target" is priced by that damage.
//
// The row declared nothing, so the pick was priced as removal of whatever
// it named. With a copy of Pyrogoyf 6/7 entering and an opponent on 6 life,
// the bot aimed both 6s at a 10/10 that neither kills, and the opponent
// lived. The row now declares which entering creatures fire it
// (Purpose.EntryPowerDamage), and the pick is priced as a declared damage
// entry (trigger_targets.go) of the entering creature's power.
//
// The prompt does not say which creature entered. The view lists the
// battlefield in the order things entered it, so the damage is read off the
// last of the bot's creatures that fires the row.

// entryPowerTargets is the damage src's EntryPowerDamage row deals, as a
// declared target entry. Nil when the Config does not price it, the prompt
// is not that row's, or no creature that fires it is on the battlefield.
func (p *Policy) entryPowerTargets(st *state, ch *protocol.PendingChoiceView, src *protocol.CardView) *protocol.PurposeView {
	if !p.cfg.PriceEntryPowerDamage {
		return nil
	}
	triggered := 0
	var e *protocol.EntryPowerDamageView
	named := false
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind != "triggered" {
			continue
		}
		triggered++
		if r.Purpose != nil && r.Purpose.EntryPowerDamage != nil {
			e = r.Purpose.EntryPowerDamage
			named = strings.Contains(ch.SharedTargetKey, "|"+r.Label+"|")
		}
	}
	if e == nil || !named && triggered > 1 {
		return nil
	}
	cards := st.view.Battlefield.Cards
	for i := len(cards) - 1; i >= 0; i-- {
		c := &cards[i]
		if c.Controller != st.me || !isCreature(c) || !firesEntryPower(e, src, c) {
			continue
		}
		if c.Power <= 0 {
			return nil
		}
		return &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Damage: c.Power}}}
	}
	return nil
}

// firesEntryPower reports whether c entering fires src's row: src itself
// unless the row says others, and any other creature of its subtype.
func firesEntryPower(e *protocol.EntryPowerDamageView, src, c *protocol.CardView) bool {
	if c.InstanceID == src.InstanceID {
		return !e.Others
	}
	return e.Subtype == "" || hasSubtypeWord(c, e.Subtype)
}
