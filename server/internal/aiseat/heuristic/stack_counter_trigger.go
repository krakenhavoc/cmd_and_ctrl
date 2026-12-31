package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_counter_trigger.go is judged163's (#10412) narrowing of #6691's
// stack release, under the same Config.HoldRemovalThroughStack: an
// opponent's triggered ability whose only effect on the held removal's
// pick is a +1/+1 or -1/-1 counter does not release the removal.
//
// #6691 lets a held instant go when an opponent's stack item targets its
// pick, because removing the pick then answers the item too: an Aura, an
// Equip's attach, a pump or a protection spell is a card or a cost its
// controller loses. A trigger that puts a counter on the pick costs its
// controller nothing, and the counter changes nothing a destroy, an exile
// or a bounce does. Yet the release made the removal this window's cast,
// at whatever pick the trigger chose, over the pick the hold kept it for.
// In judged163's 24 four-seat games it went this way three times:
//
//   - seed 16310000 seq 908: Pile On at Bristly Bill (+6.64) in answer to
//     Bill's own landfall counter, held until then for Combat Calligrapher
//     (+11.25);
//   - seed 16330002 seq 1232: Withering Torment at Grim Flayer (+6.05) under
//     Obsessive Skinner's enter trigger, held for Wakening Sun's Avatar
//     (+11.32);
//   - seed 16330001 seq 2030: group-hug on 3 life fired Beast Within at
//     Nightmare Shepherd in the active seat's main phase under the same
//     Skinner trigger, instead of keeping it, and Fog's mana, for the attack.
//
// A +1/+1 counter still releases damage removal: it can take the pick out
// of the damage's reach before the window the hold waits for (#8065's
// concern). A -1/-1 counter (Persistent Constrictor's upkeep trigger) only
// helps the removal. The item is read off its printed clause
// (StackItemView.AbilityText); an item with none, or with anything more
// than the trigger condition and the counter, still releases it.

// counterOnlyTrigger reports the counter kind ("+1/+1" or "-1/-1") of a
// triggered ability's printed text when that counter, on one target
// creature, is all it does. The text is read word by word, with no
// pattern (#7519's ratchet): a condition ("when …", "whenever …", "at
// …", after an optional ability word), then "put N <kind> counter(s) on
// [up to one] target creature [who controls it]". Persistent
// Constrictor's "they lose 1 life and you put …" is read too: the removal
// does not touch the life loss.
func counterOnlyTrigger(text string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(text))
	s = strings.TrimSuffix(s, ".")
	if s == "" || strings.Contains(s, ".") || strings.Contains(s, "(") {
		return "", false
	}
	i := strings.LastIndex(s, ", ")
	if i < 0 || !triggerLead(s[:i]) {
		return "", false
	}
	effect := s[i+2:]
	if lead, rest, ok := strings.Cut(effect, " and you put "); ok {
		if !lifeLossLead(lead) {
			return "", false
		}
		effect = "put " + rest
	}
	return counterClause(effect)
}

// lifeLossLead reports whether lead is "they lose N life" (or "that
// player loses N life"), N a number.
func lifeLossLead(lead string) bool {
	w := strings.Fields(lead)
	switch {
	case len(w) == 4 && w[0] == "they" && w[1] == "lose" && w[3] == "life":
		return isCount(w[2])
	case len(w) == 5 && w[0] == "that" && w[1] == "player" && w[2] == "loses" && w[4] == "life":
		return isCount(w[3])
	}
	return false
}

// counterClause reads "put N <kind> counter(s) on [up to one] target
// creature [you control | they control | an opponent controls | you
// don't control | that player controls]" and reports its kind.
func counterClause(effect string) (string, bool) {
	w := strings.Fields(effect)
	if len(w) < 7 || w[0] != "put" || !isCount(w[1]) || (w[3] != "counter" && w[3] != "counters") || w[4] != "on" {
		return "", false
	}
	kind := w[2]
	if kind != "+1/+1" && kind != "-1/-1" {
		return "", false
	}
	rest := strings.Join(w[5:], " ")
	rest = strings.TrimPrefix(rest, "up to one ")
	switch rest {
	case "target creature", "target creature you control", "target creature they control",
		"target creature an opponent controls", "target creature you don't control", "target creature that player controls":
		return kind, true
	}
	return "", false
}

// isCount reports a printed count: a number word up to three, X or digits.
func isCount(w string) bool {
	switch w {
	case "a", "an", "one", "two", "three", "x":
		return true
	}
	if w == "" {
		return false
	}
	for _, r := range w {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// triggerLead reports whether lead, the text before a trigger's effect, is
// only its condition: "when …", "whenever …" or "at …", after an optional
// ability word ("landfall — ").
func triggerLead(lead string) bool {
	if _, after, ok := strings.Cut(lead, " — "); ok {
		lead = after
	}
	for _, w := range []string{"when ", "whenever ", "at "} {
		if strings.HasPrefix(lead, w) {
			return true
		}
	}
	return false
}

// counterTriggerIsNoReason reports whether opponent's stack item it, which
// targets held removal card's pick, gives the removal no reason to go now:
// a triggered counter on the pick, as above.
func (st *state) counterTriggerIsNoReason(cfg Config, card *protocol.CardView, it *protocol.StackItemView) bool {
	if !cfg.HoldRemovalThroughStack || card == nil || it == nil || it.Kind != "triggered" || it.Controller == st.me {
		return false
	}
	kind, ok := counterOnlyTrigger(it.AbilityText)
	if !ok {
		return false
	}
	return kind == "-1/-1" || !dealsTargetDamage(card)
}

// dealsTargetDamage reports whether card's declared purpose deals damage
// to a target: removal a +1/+1 counter can outgrow.
func dealsTargetDamage(card *protocol.CardView) bool {
	if card.Purpose == nil || card.Purpose.Targets == nil {
		return false
	}
	for _, t := range *card.Purpose.Targets {
		if t.Damage > 0 || t.DamageIsX {
			return true
		}
	}
	return false
}

// stackReleasesHeldRemoval is stackReleasesRemoval less the items above:
// an opponent's item at the pick releases held removal only when it is
// neither a no-reason Equip nor a counter-only trigger.
func (st *state) stackReleasesHeldRemoval(cfg Config, card *protocol.CardView, id string) bool {
	return st.stackReleasesRemoval(cfg, card, id) &&
		st.opponentItemTargets(id, func(it *protocol.StackItemView) bool {
			return st.equipIsNoReason(cfg, card, it) || st.counterTriggerIsNoReason(cfg, card, it)
		})
}
