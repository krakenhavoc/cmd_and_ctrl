package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// protection_combat_color.go is Config.ProtectionReadsCombat (#7641): the
// colour named for a protection grant on a creature in combat is read off
// the opponent it is fighting.
//
// biggestThreatOfColor names the colour of the biggest opposing permanent
// anywhere on the table. In judged-e073b258-1246-s1 Mother of Runes
// targeted Adeline, attacking a mono-green seat with Forests open, and the
// bot named blue, the first colour of a tapped 6/6 of a player it was not
// attacking.
//
// With the switch on, when the prompt's source has an ability or spell on
// the stack that targets one of the bot's creatures, and that creature is
// attacking or blocking, a colour is worth what protection from it stops
// there:
//
//   - an opponent's item on the stack aimed at that creature, and combat
//     damage from creatures of that colour that would kill it, as
//     biggestThreatOfColor and combatGrantThreat rank them;
//   - the creatures of that colour that could still block it, or that it
//     is in combat with once blocks are made;
//   - the removal an opponent could cast: its open mana sources that make
//     the colour. The seat being fought counts in full, another opponent
//     half, and a seat with no cards in hand very little.
//
// What the fought seat has shown of the colour breaks a tie, and the old
// ranking breaks what is left. A creature out of combat, and a protection
// that targets nothing (Story Circle), keep the old ranking.

const (
	// protectionManaShare is how much of the creature one open source of
	// a colour puts at risk, and protectionManaMax the most that counts.
	protectionManaShare = 0.1
	protectionManaMax   = 3
	// protectionOtherSeat discounts an opponent outside this combat, and
	// protectionEmptyHand one with no card in hand to cast.
	protectionOtherSeat = 0.5
	protectionEmptyHand = 0.05
	// protectionShown and protectionElse only break ties.
	protectionShown = 0.01
	protectionElse  = 0.0001
)

// protectionPromptTarget is the bot's creature that the protection prompt
// ch is being answered for: the target of the topmost item of the bot's on
// the stack that comes from the prompt's source. Nil when there is none.
func (st *state) protectionPromptTarget(ch *protocol.PendingChoiceView) *protocol.CardView {
	if ch == nil || ch.Source == "" {
		return nil
	}
	for i := len(st.view.StackItems) - 1; i >= 0; i-- {
		it := &st.view.StackItems[i]
		if it.Controller != st.me || it.SourceCardID != ch.Source {
			continue
		}
		for _, ref := range it.Targets {
			if c := st.bf[ref.ID]; c != nil && c.Controller == st.me && isCreature(c) {
				return c
			}
		}
		return nil
	}
	return nil
}

// combatOpponent is the opponent creature c of the bot's is fighting: the
// seat it attacks (or whose permanent it attacks), or the controller of
// the attacker it blocks. Empty when it is not in combat with one.
func (st *state) combatOpponent(c *protocol.CardView) string {
	seat := ""
	switch {
	case c.BlockingTarget != "":
		if atk := st.bf[c.BlockingTarget]; atk != nil {
			seat = atk.Controller
		}
	case c.AttackingTarget != "":
		seat = c.AttackingTarget
		if w := st.bf[seat]; w != nil {
			seat = w.Controller
		}
	}
	for _, o := range st.opps {
		if o.ID == seat {
			return seat
		}
	}
	return ""
}

// protectionCombatColor prices naming color for the protection prompt ch
// (see the file comment). ok is false when the switch is off or the
// creature being protected is not in combat.
func (st *state) protectionCombatColor(cfg Config, ch *protocol.PendingChoiceView, color string) (float64, bool) {
	if !cfg.ProtectionReadsCombat {
		return 0, false
	}
	c := st.protectionPromptTarget(ch)
	if c == nil {
		return 0, false
	}
	foe := st.combatOpponent(c)
	if foe == "" {
		return 0, false
	}
	worth := st.permanentValue(c)
	v := protectionElse * st.biggestThreatOfColor(cfg, color)

	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me {
			continue
		}
		src := st.stack[it.SourceCardID]
		if src == nil {
			src = st.bf[it.SourceCardID]
		}
		if src != nil && hasColor(src, color) && slices.ContainsFunc(it.Targets, func(r protocol.TargetRefView) bool { return r.ID == c.InstanceID }) {
			v += threatOnTheStack + worth
			break
		}
	}

	var fighting []*protocol.CardView
	switch {
	case c.BlockingTarget != "":
		fighting = []*protocol.CardView{st.bf[c.BlockingTarget]}
	case st.step == "declare_attackers":
		for _, b := range defenderBlockers(st, foe) {
			if couldBlock(st, foe, c, b) {
				fighting = append(fighting, b)
			}
		}
	default:
		fighting = blockersOn(st, c.InstanceID)
	}
	for _, b := range fighting {
		if hasColor(b, color) {
			v += st.w.CombatValue(b)
		}
	}
	if foes, _, dies := combatDeath(st, c); dies && slices.Contains(sharedColors(foes), color) {
		v += threatOnTheStack + worth
	}

	for _, o := range st.opps {
		n := min(st.openSourcesOf(o.ID, color), protectionManaMax)
		risk := protectionManaShare * float64(n) * worth
		if o.ID != foe {
			risk *= protectionOtherSeat
		}
		if o.Hand == 0 {
			risk *= protectionEmptyHand
		}
		v += risk
	}
	for _, b := range st.bfCards() {
		if b.Controller == foe && hasColor(b, color) {
			v += protectionShown
		}
	}
	return v, true
}

// openSourcesOf counts the untapped permanents of seat that can make mana
// of color now.
func (st *state) openSourcesOf(seat, color string) int {
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller == seat && producesMana(c) && producedColors(c)[color] {
			n++
		}
	}
	return n
}
