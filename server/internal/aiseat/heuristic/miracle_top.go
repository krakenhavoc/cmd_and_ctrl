package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// miracle_top.go is #9590's Config.TopReadsMiracle: a card on top of the
// bot's own library is priced at its miracle cost (CR 702.94a) when that
// is cheaper, since the card is the next draw, and the first card a
// player draws in a turn may be cast for it.
//
// drawValue priced every card at its mana cost. In look16's dsc games,
// Aminatou, Veil Piercer's upkeep surveil kept a Plains on top of
// Athreos, Shroud-Veiled at six lands (its draw step would have cast
// Athreos for {W}{B}), and a Glacial Fortress on top of Archetype of
// Imagination at three ({U}{U} with Aminatou out).
//
// The cost is the bot's own knowledge only, on its decklist (ADR 0247
// §1), read off its cards' catalog rows:
//   - a printed miracle cost (aiseat.DeckCard.Miracle);
//   - the cost a card of the deck that grants miracle would give it in
//     hand (DeckCard.MiracleBy: Aminatou's enchantments at their cost less
//     {4}, Lorehold's instants and sorceries, Terminus, End of the Line's
//     and Molecule Man's every card), read while a permanent of that name
//     is under the bot's control. An opponent's grant reaches only that
//     opponent's hand and is on no list the bot is told.
//
// drawValue applies it, so every price of the bot's next draw reads it.
// Its callers are the prompts that put the bot's own cards on top of its
// library or take them off it (a scry, a surveil, a look at the top, a
// put-back, a clash, an explore's reveal), so nothing else changes.

// miracleCosts is every miracle cost c would have as the first card the
// bot draws in a turn: its printed one and any its permanents grant.
func (st *state) miracleCosts(c *protocol.CardView) []string {
	if c == nil || c.Name == "" || isLand(c) || (c.Owner != "" && c.Owner != st.me) {
		return nil
	}
	var out []string
	if cost := st.miracles[c.Name]; cost != "" {
		out = append(out, cost)
	}
	for granter, cost := range st.miracleBy[c.Name] {
		if cost != "" && st.controlsNamed(granter) {
			out = append(out, cost)
		}
	}
	return out
}

// miracleDrawValue is drawValue for c drawn as a miracle: the best of its
// miracle costs cheaper than its mana cost, each priced as drawValueAt
// prices a card of that cost. ok is false with the switch off, or when c
// has no such cost.
func (st *state) miracleDrawValue(cfg Config, c *protocol.CardView) (float64, bool) {
	if !cfg.TopReadsMiracle || c == nil {
		return 0, false
	}
	best, ok := 0.0, false
	printed := manaValue(c.ManaCost, 0)
	for _, cost := range st.miracleCosts(c) {
		if manaValue(cost, 0) >= printed {
			continue
		}
		cheap := *c
		cheap.ManaCost = cost
		if v := st.drawValueAt(cfg, &cheap); !ok || v > best {
			best, ok = v, true
		}
	}
	return best, ok
}

// miracleWithin reports whether one of c's miracle costs is within mana
// sources (#9590): drawn first, c is castable next turn whatever its mana
// cost.
func (st *state) miracleWithin(c *protocol.CardView, sources int) bool {
	for _, cost := range st.miracleCosts(c) {
		if manaValue(cost, 0) <= sources {
			return true
		}
	}
	return false
}

// controlsNamed reports whether the bot controls a permanent named name.
func (st *state) controlsNamed(name string) bool {
	for _, c := range st.bfCards() {
		if c.Controller == st.me && c.Name == name {
			return true
		}
	}
	return false
}
