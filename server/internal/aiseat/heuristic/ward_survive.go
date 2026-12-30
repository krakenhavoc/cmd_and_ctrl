package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_survive.go is Config.WardPaysToSurvive (#7168): a ward's
// life paid below the floor when the removal it guards is what keeps the
// bot alive this combat.
//
// A ward that asks for life (Valgavoth, Harrower of Souls: "Ward—Pay 2
// life") reaches the bot as a confirm whose accept branch costs that life,
// and costValue prices life quadratically near death, so below about ten
// life the bot let its own spell be countered. In survive1's seed 153001
// (round 10) m3c-tricky-terrain sat on 9 life with Valgavoth (9/9) and
// Pitiless Plunderer (1/4) attacking it: 10 damage. It cast Beast Within
// at Valgavoth, declined the ward's 2 life, and took 10. Paying leaves 7
// life and 1 damage to take.
//
// The payment is worth the game when all of these hold:
//   - the prompt is a ward's ("Ward — …"), on an opponent's turn in
//     combat, and its source is a creature attacking the bot;
//   - the bot's own spell or ability on the stack targets that creature
//     and declares `remove` (the spell ward counters);
//   - the combat damage coming at the bot (unblocked, or trampling over
//     its blockers) is lethal with that creature, by life or by one
//     commander's damage;
//   - without that creature it is not lethal from the life left after
//     paying.
//
// The damage is attacker_save.go's incomingCombatDamage. Before blockers
// are declared every attacker at the bot counts as unblocked, which can
// only make the lethal test easier to meet; the survival test is read the
// same way, so the bot pays only when it lives even if it blocks nothing.

// wardSurviveValue is the price of a ward confirm's accept branch when
// paying its life keeps the bot alive: above the decline's 0.5 by what a
// shield that stops lethal damage saves. ok is false when this rule does
// not apply.
func (p *Policy) wardSurviveValue(st *state, ch *protocol.PendingChoiceView, life int) (float64, string, bool) {
	if !p.cfg.WardPaysToSurvive || ch == nil || life <= 0 || !st.wardSavesMe(ch, life) {
		return 0, "", false
	}
	return 1 + shieldLethalSave, "ward: pay the life, the removal it guards keeps me alive", true
}

// wardSavesMe reports whether paying life for ward ch keeps the bot's
// removal on an attacker whose damage would otherwise kill it.
func (st *state) wardSavesMe(ch *protocol.PendingChoiceView, life int) bool {
	if st.myTurn || st.myEval == nil || st.myEval.CantLoseLife || !strings.HasPrefix(ch.Reason, "Ward") {
		return false
	}
	switch st.step {
	case "declare_attackers", "declare_blockers", "first_strike_damage":
	default:
		return false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller == st.me || !st.atUs(src.AttackingTarget) || !st.myRemovalTargets(src.InstanceID) {
		return false
	}
	if life >= st.myEval.Life || !st.combatKills(nil, 0) {
		return false
	}
	return !st.combatKills(map[string]bool{src.InstanceID: true}, -life)
}

// myRemovalTargets reports whether a spell or ability of the bot's on the
// stack targets the permanent id and declares `remove`.
func (st *state) myRemovalTargets(id string) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me {
			continue
		}
		hit := false
		for _, ref := range it.Targets {
			if ref.ID == id {
				hit = true
				break
			}
		}
		if !hit {
			continue
		}
		card := st.stack[it.SourceCardID]
		if card == nil {
			card = st.bf[it.SourceCardID]
		}
		if card != nil && card.Purpose.Declares("remove") {
			return true
		}
		// #10224 (ward_trigger_pick.go): a trigger or an activation is
		// also read by its own row, which a card that declares nothing
		// carries: Summon: Ixion's chapter I exiles until it leaves.
		if it.Kind != "spell" && rowRemoves(st.stackAbilityPurpose(it)) {
			return true
		}
	}
	return false
}
