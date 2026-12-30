package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_grant.go is Config.GrantCombatSaves (#6637): a protection,
// indestructible or toughness grant the bot holds saves its creature from
// lethal combat damage, and a block is priced on that save.
//
// grant_save.go (#4312) priced a targeted grant only against removal on
// the stack. After blockers are declared nothing is on the stack, so
// Mother of Runes was never activated to save a blocker, and the block
// price could not count her either: in judged-1ac349a3-605-s2 the bot
// declined to block Danitha, Sword of Hope 2/2 first strike with Thalia,
// Heretic Cathar 3/2 first strike (a trade, CR 510.4) though Mother of
// Runes untapped makes Thalia take no damage from white (CR 702.16e), so
// the block kills Danitha for free.
//
// With the switch on:
//
//   - with nothing on the stack, a grant on the bot's creature that is in
//     combat after blocks and would die to the combat damage there saves
//     it when it is protection from a colour every creature dealing that
//     damage shares, indestructible (CR 702.12b), or toughness enough to
//     outlast the damage with no deathtouch among them. The save is worth
//     the creature (permanentValue), as grantSave prices one on the stack,
//     and the colour chosen for protection is that combat's colour;
//   - a block whose new blocker would die is priced as if it lives when
//     the bot controls an untapped grant it can pay for now that saves it
//     (heldGrantSaves) and no blocker already declared needs that grant.

// combatGrantSave is what `pump` saves on the bot's creature c from the
// combat damage it would take. ok is false when it saves nothing there.
func (p *Policy) combatGrantSave(st *state, c *protocol.CardView, pump *protocol.PumpView) (float64, bool) {
	if !p.cfg.GrantCombatSaves || c == nil || pump == nil || c.Controller != st.me || len(st.view.StackItems) > 0 {
		return 0, false
	}
	switch st.step {
	case "declare_blockers", "first_strike_damage":
	default:
		return 0, false
	}
	foes, dmg, dies := combatDeath(st, c)
	if !dies || !grantOutlasts(c, pump, foes, p.grantDeathDamage(c, foes, dmg)) {
		return 0, false
	}
	return st.permanentValue(c), true
}

// combatDeath is the creatures dealing combat damage to c, the damage, and
// whether it kills c: a blocker the attacker's damage kills among its
// group (losses), an attacker its blockers' total damage kills.
func combatDeath(st *state, c *protocol.CardView) ([]*protocol.CardView, int, bool) {
	if c.BlockingTarget != "" {
		atk := st.bf[c.BlockingTarget]
		if atk == nil {
			return nil, 0, false
		}
		return []*protocol.CardView{atk}, combatPower(atk), containsCard(st.losses(atk, blockersOn(st, atk.InstanceID)), c)
	}
	if c.AttackingTarget == "" {
		return nil, 0, false
	}
	blockers := blockersOn(st, c.InstanceID)
	dmg, touch := 0, false
	for _, b := range blockers {
		if protectedFrom(c, b) {
			continue
		}
		dmg += combatPower(b)
		touch = touch || (hasKeyword(b, "deathtouch") && combatPower(b) > 0)
	}
	if hasKeyword(c, "indestructible") || dmg == 0 {
		return blockers, dmg, false
	}
	return blockers, dmg, touch || dmg >= effectiveToughness(c)
}

// grantOutlasts reports whether pump keeps c alive against dmg combat
// damage from foes.
func grantOutlasts(c *protocol.CardView, pump *protocol.PumpView, foes []*protocol.CardView, dmg int) bool {
	for _, k := range pump.Keywords {
		switch k {
		case "indestructible":
			return true
		case "protection":
			if len(sharedColors(foes)) > 0 {
				return true
			}
		}
	}
	if pump.Toughness <= 0 {
		return false
	}
	for _, f := range foes {
		if hasKeyword(f, "deathtouch") {
			return false
		}
	}
	return effectiveToughness(c)+pump.Toughness > dmg
}

// sharedColors is the colours every card in cs has.
func sharedColors(cs []*protocol.CardView) []string {
	if len(cs) == 0 {
		return nil
	}
	common := slices.Clone(cs[0].Colors)
	for _, c := range cs[1:] {
		common = slices.DeleteFunc(common, func(col string) bool { return !slices.Contains(c.Colors, col) })
	}
	return common
}

// combatGrantThreat is what protection from color would keep in combat:
// the bot's creature that dies to combat damage from creatures that all
// share color, the most valuable such. It steers the colour choice of a
// combat grant (choices.go).
func (st *state) combatGrantThreat(cfg Config, color string) float64 {
	if !cfg.GrantCombatSaves || len(st.view.StackItems) > 0 {
		return 0
	}
	best := 0.0
	for _, c := range st.bfCards() {
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		foes, _, dies := combatDeath(st, c)
		if dies && slices.Contains(sharedColors(foes), color) {
			// Ranked with a threat on the stack: a creature about to
			// die outranks any colour merely on the table.
			best = max(best, threatOnTheStack+st.permanentValue(c))
		}
	}
	return best
}

// heldGrantSaves reports whether a grant the bot controls and can use now
// would save blocker b from attacker atk's damage, with no blocker already
// declared needing a grant to live.
func (p *Policy) heldGrantSaves(st *state, atk, b *protocol.CardView) bool {
	if !p.cfg.GrantCombatSaves || atk == nil || b == nil {
		return false
	}
	sources := p.heldGrants(st, b)
	if sources == 0 {
		return false
	}
	// A grant already counted on: each of the bot's blockers that dies
	// where it blocks now takes one.
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.BlockingTarget == "" || c.InstanceID == b.InstanceID {
			continue
		}
		if _, _, dies := combatDeath(st, c); dies {
			sources--
		}
	}
	if sources <= 0 {
		return false
	}
	return grantOutlasts(b, p.heldPumpFor(st, b, atk), []*protocol.CardView{atk}, p.grantDamage(atk))
}

// heldGrants counts the bot's grant activations that can target b now.
func (p *Policy) heldGrants(st *state, b *protocol.CardView) int {
	n := 0
	for _, src := range st.bfCards() {
		if src.Controller != st.me {
			continue
		}
		for i := range src.ActivatedAbilities {
			if p.grantUsable(st, src, &src.ActivatedAbilities[i], b) != nil {
				n++
			}
		}
	}
	return n
}

// heldPumpFor is the best pump a usable grant gives b against atk: one
// that outlasts its damage if any does.
func (p *Policy) heldPumpFor(st *state, b, atk *protocol.CardView) *protocol.PumpView {
	var any *protocol.PumpView
	for _, src := range st.bfCards() {
		if src.Controller != st.me {
			continue
		}
		for i := range src.ActivatedAbilities {
			pump := p.grantUsable(st, src, &src.ActivatedAbilities[i], b)
			if pump == nil {
				continue
			}
			if grantOutlasts(b, pump, []*protocol.CardView{atk}, p.grantDamage(atk)) {
				return pump
			}
			any = pump
		}
	}
	if any == nil {
		return &protocol.PumpView{}
	}
	return any
}

// grantUsable is ab's benefit pump when ab is an activation of src the bot
// can make now, paid with a tap and mana it has open, that targets b with
// a change until end of turn. Nil otherwise.
func (p *Policy) grantUsable(st *state, src *protocol.CardView, ab *protocol.ActivatedAbilityView, b *protocol.CardView) *protocol.PumpView {
	return grantUsableBy(st, st.me, src, ab, b)
}

// grantUsableBy is grantUsable for seat's activation: paid from the mana
// seat has open (#10066 reads a defender's grant with it).
func grantUsableBy(st *state, seat string, src *protocol.CardView, ab *protocol.ActivatedAbilityView, b *protocol.CardView) *protocol.PumpView {
	if ab.Purpose == nil || ab.Purpose.Targets == nil || len(*ab.Purpose.Targets) == 0 {
		return nil
	}
	e := (*ab.Purpose.Targets)[0]
	if e.UntilEndOfTurn != targetBenefit || e.Pump == nil {
		return nil
	}
	if ab.SacrificeSelf || ab.LifeCost > 0 || ab.SorcerySpeed || ab.CantActivate != "" || ab.TimingClosed ||
		ab.ExileSelf || ab.DiscardSelf || ab.ReturnSelf || ab.EnergyCost > 0 || ab.LoyaltyCost != nil || ab.CrewCost > 0 {
		return nil
	}
	if ab.TapCost && (src.Tapped || (isCreature(src) && src.SummoningSick && !hasKeyword(src, "haste"))) {
		return nil
	}
	if ab.ManaCost != "" && manaValue(ab.ManaCost, 0) > st.openManaOf(seat)-boolInt(ab.TapCost && repeatableMana(src) > 0) {
		return nil
	}
	if lt := ab.LegalTargets; lt != nil && !slices.Contains(lt.Cards, b.InstanceID) {
		return nil
	}
	return e.Pump
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
