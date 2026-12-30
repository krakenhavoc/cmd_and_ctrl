package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// destroy_targets.go is #6699's Config.PriceDestroyIndestructible: a
// trigger or an activated row of the bot's own whose text says it
// destroys what it picks does nothing to an indestructible permanent
// (CR 702.12b), so that pick is priced at nothing.
//
// targetsValue prices every opposing permanent as removed, so Acidic
// Slime's and Loran of the Third Path's "destroy target …" went to
// Purphoros, God of the Forge, the costliest permanent on the board and
// the one they cannot touch, over a Sol Ring or the dual land of an
// opponent on four lands (four judged windows, two decks). A cast keeps
// wasted_targets.go's quarter because its view does not say what the
// spell does; a trigger's and a row's label does, so a label that
// destroys and does nothing else drops the pick outright, and the bot
// takes a permanent it can remove, or, when there is none, the
// indestructible one over one of its own.

// destroyOnlyLabel reports whether an ability's text destroys its target
// and says nothing that would still act on an indestructible one: an
// exile, a return, damage, a sacrifice, a counter or a tap. With
// Config.DestroyAnotherOnly (#3615 judged23) "destroy another target"
// counts too: Noxious Gearhulk's life is gained only "if a creature is
// destroyed this way", so an indestructible pick gives nothing at all.
// With Config.PriceCycledPayoffs (#8753) "destroy up to X target" does:
// Rampaging War Mammoth's cycle trigger took the bot's own artifacts too.
func destroyOnlyLabel(cfg Config, label string) bool {
	l := strings.ToLower(label)
	if cfg.DestroyLabelSkipsCost {
		l = destroyEffectText(l)
	}
	if !strings.Contains(l, "destroy target") && !strings.Contains(l, "destroy up to one target") &&
		!(cfg.DestroyAnotherOnly && strings.Contains(l, "destroy another target")) &&
		!(cfg.PriceCycledPayoffs && strings.Contains(l, destroysUpToX)) {
		return false
	}
	for _, other := range []string{"exile", "return", "damage", "sacrifice", "counter", "tap ", "owner's hand", "library", "-x/-x", "gets -", "get -"} {
		if strings.Contains(l, other) {
			return false
		}
	}
	return true
}

// destroyEffectText is a row label without its cost: the text after the
// first ": " (an activated ability is written "[Cost]: [Effect.]").
// With Config.DestroyLabelSkipsCost (#3615 judged42) the cost's own
// words do not count as what the row does: Seal of Cleansing's
// "Sacrifice this enchantment: Destroy target artifact or enchantment."
// sacrifices the Seal, not the pick, so an indestructible Thassa, God of
// the Sea is still a pick it does nothing to. A label with no ": " is
// kept whole.
func destroyEffectText(l string) string {
	if i := strings.Index(l, ": "); i >= 0 {
		return l[i+2:]
	}
	return l
}

// sharedKeyLabel is the ability label inside a pick_target's
// SharedTargetKey ("<source>|triggered|0|<label>|step0"), or "".
func sharedKeyLabel(key string) string {
	parts := strings.Split(key, "|")
	if len(parts) < 4 {
		return ""
	}
	return parts[3]
}

// pickDestroysOnly reports whether a pick_target of the bot's own
// trigger destroys its pick and nothing else: by the label its
// SharedTargetKey names, else by its source's only triggered row.
func (st *state) pickDestroysOnly(cfg Config, ch *protocol.PendingChoiceView) bool {
	if ch == nil || ch.PickTarget == nil {
		return false
	}
	if l := sharedKeyLabel(ch.SharedTargetKey); l != "" {
		return destroyOnlyLabel(cfg, l)
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return false
	}
	var label string
	n := 0
	for i := range src.AbilityRows {
		if src.AbilityRows[i].Kind == "triggered" {
			label = src.AbilityRows[i].Label
			n++
		}
	}
	// #10272: or the reflexive destroy of a sacrifice payoff its rows
	// declare (stack_reflexive_destroy.go), Grist's −2.
	return (n == 1 && destroyOnlyLabel(cfg, label)) || reflexivePickDestroys(src, ch.Reason)
}

// indestructibleOpposing reports whether t names an opposing
// indestructible permanent.
func (st *state) indestructibleOpposing(t targetRef) bool {
	if t.Kind == "player" {
		return false
	}
	c := st.bf[t.ID]
	return c != nil && c.Controller != st.me && hasKeyword(c, "indestructible")
}

// dropIndestructible is targets without the opposing indestructible
// permanents, which a destroy does nothing to, so they are priced at
// nothing.
func (st *state) dropIndestructible(targets []targetRef) []targetRef {
	var out []targetRef
	for _, t := range targets {
		if !st.indestructibleOpposing(t) {
			out = append(out, t)
		}
	}
	return out
}

// splitOwn splits targets into the picks that are not the bot's own
// permanents and those that are.
func (st *state) splitOwn(targets []targetRef, mine func(*protocol.CardView) bool) (rest, own []targetRef) {
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind != "player" && c != nil && mine(c) {
			own = append(own, t)
			continue
		}
		rest = append(rest, t)
	}
	return rest, own
}
