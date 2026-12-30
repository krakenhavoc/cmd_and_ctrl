package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_trigger_losses.go is Config.TeamTriggerLosses (#8643, #3615
// judged104): TeamLosses (team_losses.go) carried to the bot's own
// triggers and to the enters removal a cast is credited with.
//
// TeamLosses taught the cast and activation paths that the teammate's
// permanent is the bot's own. The pick of a trigger, and the removal an
// enters trigger is priced at, still asked "is it mine?" by the
// controller alone. In judged104's arena games on develop 7a5b0cf71:
//
//   - Emperor, seed 10410000, turn 9: Loran of the Third Path's "destroy
//     up to one target artifact or enchantment" destroyed the teammate
//     emperor's Arcane Signet at +0.40. The bot's own Mind Stone,
//     Thought Vessel and Talisman were priced −1.00 ("a destroy loses
//     our own"), because splitOwn (destroy_targets.go) split off only
//     the bot's own.
//   - Two-Headed Giant, seed 10400003, turn 3: Oblivion Ring's enters
//     exile took the teammate's Izzet Signet. The teammate's Signet and
//     its commander were the only nonland permanents, and an exile
//     trigger's pick went to the generic targetsValue, where any
//     permanent of the bot's side is the flat OwnPermanentTarget (+0.40,
//     a pump's price), so the two tied and the index chose.
//
// With the switch:
//   - a destroy trigger's and a stun trigger's pick of the teammate's
//     permanent is split off as the bot's own is (ownOrMateCard);
//   - an exile trigger's pick of the bot's own or the teammate's
//     permanent is what losing it costs (exileTriggerOwnValue), so a
//     forced pick takes the cheapest, and an opponent's permanent beats
//     any of them. This one also reaches a free-for-all table: before, an
//     Oblivion Ring could take the bot's own Signet over an opponent's
//     Treasure;
//   - enterRemovalValue and enterDestroyValue credit a cast only with
//     the other team's permanents (opposingCard).
//   - a cast whose enters exile must take the bot's own or the
//     teammate's permanent, with no opposing one to take, is charged the
//     cheapest of them (forcedOwnExileCost): the Oblivion Ring above was
//     cast at +1.50 with only the teammate's permanents on the board.
//
// Off (the baseline and `heuristic-without:TeamTriggerLosses`) every path
// reads the controller alone, as before. With no teams on the wire
// st.mates is empty, so only the exile pick and the forced exile of the
// bot's own change a free-for-all table.

// ownOrMateCard reports whether permanent c is the bot's own, or, with
// the switch, its teammate's.
func (p *Policy) ownOrMateCard(st *state, c *protocol.CardView) bool {
	if c == nil {
		return false
	}
	return c.Controller == st.me || (p.cfg.TeamTriggerLosses && p.teamLossCard(st, c))
}

// opposingCard reports whether permanent c is an opponent's: neither the
// bot's own nor, with the switch, its teammate's.
func (p *Policy) opposingCard(st *state, c *protocol.CardView) bool {
	return c != nil && !p.ownOrMateCard(st, c)
}

// exileOnlyLabel reports whether a trigger's text exiles the permanent it
// targets and gives nothing back to its controller: no return (a
// flicker), no "you control" (a blink of the bot's own), no graveyard or
// card (graveyard hate picks no permanent).
func exileOnlyLabel(label string) bool {
	l := strings.ToLower(label)
	hit := false
	// #10272: a key's label may name what it exiles without "target":
	// "Ugin, Eye of the Storms — exile a colored permanent".
	for _, verb := range []string{"exile target", "exile another target", "exile up to one target", "exile up to one other target", "— exile a ", "— exile an "} {
		if strings.Contains(l, verb) {
			hit = true
			break
		}
	}
	if !hit {
		return false
	}
	for _, other := range []string{"return", "you control", "graveyard", " card", "library", "hand"} {
		if strings.Contains(l, other) {
			return false
		}
	}
	return true
}

// pickExilesOnly reports whether a pick_target of the bot's own trigger
// exiles its pick for good: by the label its SharedTargetKey names, else
// by the one triggered row of its source that does.
func (st *state) pickExilesOnly(ch *protocol.PendingChoiceView) bool {
	if ch == nil || ch.PickTarget == nil || ch.PickTarget.Beneficial {
		return false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		// #10272: a cast trigger's source is the bot's spell on the
		// stack (Ugin, Eye of the Storms), read by its key's label.
		if l := sharedKeyLabel(ch.SharedTargetKey); l != "" && st.ownSpellOnStack(ch.Source) {
			return exileOnlyLabel(l)
		}
		return false
	}
	if l := sharedKeyLabel(ch.SharedTargetKey); l != "" {
		return exileOnlyLabel(l)
	}
	n := 0
	for i := range src.AbilityRows {
		if r := &src.AbilityRows[i]; r.Kind == "triggered" && exileOnlyLabel(r.Label) {
			n++
		}
	}
	return n == 1
}

// exileTriggerOwnValue prices an exile trigger's pick that takes the
// bot's own or the teammate's permanent at what losing it costs, the rest
// as before. ok is false when the switch is off, the trigger is no exile,
// or no pick is the bot's side's.
func (p *Policy) exileTriggerOwnValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.TeamTriggerLosses || !st.pickExilesOnly(ch) {
		return 0, false
	}
	var rest, own []targetRef
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind != "player" && p.ownOrMateCard(st, c) {
			own = append(own, t)
			continue
		}
		rest = append(rest, t)
	}
	if len(own) == 0 {
		return 0, false
	}
	v, ok := p.triggerTargetValue(st, ch, rest)
	if !ok {
		v = st.targetsValue(p.cfg, rest)
	}
	// opponentsChoiceValue prices the bot's own permanent, and with
	// TeamLosses the teammate's, at what losing it costs.
	return v + st.opponentsChoiceValue(p.cfg, st.me, own), true
}

// forcedOwnExileCost is what casting c costs when its enters trigger must
// exile a permanent and every permanent it could take is the bot's own or
// the teammate's: the cheapest of them, which exileTriggerOwnValue then
// picks. judged104's Oblivion Ring (seed 10400003, turn 3) was cast at
// the bare enchantment's +1.50 with only the teammate's Signet and
// commander to take. A trigger that may take nothing ("up to"), or only
// an opponent's permanent, costs nothing; so does one with an opposing
// permanent to take, or none at all.
func (p *Policy) forcedOwnExileCost(st *state, c *protocol.CardView) float64 {
	if !p.cfg.TeamTriggerLosses || c == nil || st.view == nil {
		return 0
	}
	var cost float64
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || !r.Enters || !exileOnlyLabel(r.Label) {
			continue
		}
		l := strings.ToLower(r.Label)
		if strings.Contains(l, "up to") || strings.Contains(l, "opponent") || strings.Contains(l, "don't control") {
			continue
		}
		least, found := 0.0, false
		opposing := false
		for j := range st.view.Battlefield.Cards {
			b := &st.view.Battlefield.Cards[j]
			if b.InstanceID == c.InstanceID || !exileLabelTakes(l, b) {
				continue
			}
			if p.opposingCard(st, b) {
				opposing = true
				break
			}
			loss := -st.opponentsChoiceValue(p.cfg, st.me, []targetRef{{Kind: "card", ID: b.InstanceID}})
			if !found || loss < least {
				least, found = loss, true
			}
		}
		if !opposing && found && least > 0 {
			cost += least
		}
	}
	return cost
}

// exileLabelTakes reports whether permanent b is of a kind the lowercase
// trigger text l targets: "nonland" rules out a land, and a named card
// type (creature, artifact, enchantment, planeswalker) limits it to those.
func exileLabelTakes(l string, b *protocol.CardView) bool {
	if strings.Contains(l, "nonland") && isType(b, "land") {
		return false
	}
	named := false
	for _, k := range []string{"creature", "artifact", "enchantment", "planeswalker"} {
		if strings.Contains(l, k) {
			named = true
			if isType(b, k) {
				return true
			}
		}
	}
	return !named
}

// ownSpellOnStack reports whether id is a spell of the bot's on the stack.
func (st *state) ownSpellOnStack(id string) bool {
	if st.view == nil || id == "" {
		return false
	}
	for i := range st.view.Stack.Cards {
		if c := &st.view.Stack.Cards[i]; c.InstanceID == id {
			return c.Controller == st.me
		}
	}
	for i := range st.view.StackItems {
		if it := &st.view.StackItems[i]; it.Kind == "spell" && it.SourceCardID == id {
			return it.Controller == st.me
		}
	}
	return false
}
