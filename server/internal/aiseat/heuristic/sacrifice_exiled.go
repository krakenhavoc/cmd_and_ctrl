package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_exiled.go is #6850's Config.SacrificeExiledAnyway: a creature
// an opponent's spell or ability on the stack is about to exile, steal or
// put into a library never reaches the graveyard, so sacrificing it in
// response loses nothing the bot would keep and gains its death triggers.
//
// sacrifice.go's dying-anyway price reads every targeting item at
// RemovalConfidence whatever it does, so a sacrifice in response still cost
// a fifth of the creature and was passed in 31 of 34 such windows in round
// 12 (Butcher of Malakir under Anguished Unmaking with Woe Strider out).
// Under an exile the creature is certainly lost and its own death
// triggers, which a destroy would have set off anyway, are lost with it.
// So such a creature costs nothing to sacrifice, and each of its own
// death payoff or "when this dies" rows is credited at Config.DeathPayoff.
//
// The Altars are mana abilities, which Layer A passes and the scorer
// prices as a float. With the switch on Layer A escalates a window where
// a mana ability sacrifices a permanent an opponent's item targets
// (rules.Options.ManaSacrificeAnswers), and such a mana move is priced
// here as a sacrifice.
//
// What an item does to its target is the purpose's RemovesByExile (#6789),
// which the catalog declares on Path to Exile, Swords to Plowshares,
// Anguished Unmaking and every other instant or sorcery whose Oracle text
// opens by exiling its target. Removal that takes its target without it
// dying in another way declares it too: Chaos Warp's tuck, and Vraska,
// Betrayal's Sting's −2 row, which makes the creature a Treasure. A steal
// loses the death triggers too: an Aura that takes control of what it
// enchants declares it from its static (effects.StealsEnchanted), and so
// does Agent of Treachery's trigger. Under Config.SacrificeExiledTriggers
// a triggered item is read by its source's row, so Oblivion Ring's exile
// and Agent of Treachery's steal count too.

// exiledAnyway reports whether an opponent's spell or ability on the
// stack targets permanent c and takes it without it dying.
func (p *Policy) exiledAnyway(st *state, c *protocol.CardView) bool {
	if !p.cfg.SacrificeExiledAnyway || c == nil || c.Controller != st.me {
		return false
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me || st.doomWaits(i) { // #9176 (doom_ward.go)
			continue
		}
		named := false
		for _, t := range it.Targets {
			if t.ID == c.InstanceID {
				named = true
				break
			}
		}
		if !named {
			continue
		}
		if st.itemRemovesByExile(it) {
			return true
		}
	}
	return false
}

// itemRemovesByExile reports whether stack item it declares that
// what it removes does not die: a spell by the purposes of the way it was
// cast, an activation by its row's.
func (st *state) itemRemovesByExile(it *protocol.StackItemView) bool {
	switch it.Kind {
	case "spell":
		card := st.stack[it.SourceCardID]
		if card == nil {
			return false
		}
		if card.Purpose != nil && card.Purpose.RemovesByExile {
			return true
		}
		for _, pv := range stackItemPurposes(card, it) {
			if pv != nil && pv.RemovesByExile {
				return true
			}
		}
	case "activated":
		if _, row := st.stackItemRow(it); row != nil && row.Purpose != nil {
			return row.Purpose.RemovesByExile
		}
	case "triggered":
		// #6850: Oblivion Ring's exile and Agent of Treachery's steal
		// are triggers on the permanent that made them.
		if st.sacExiledTriggers {
			if _, trig := st.stackItemTrigger(it); trig != nil {
				return trig.RemovesByExile
			}
		}
	}
	return false
}

// ownDeathRows counts c's own rows that pay when it dies: a death payoff
// ("whenever this or another creature dies") or a "when this dies"
// trigger. An exile loses them; a sacrifice keeps them.
func ownDeathRows(c *protocol.CardView) int {
	n := 0
	for _, r := range c.AbilityRows {
		if r.Kind == "triggered" && r.Purpose != nil && (r.Purpose.DeathPayoff || r.Purpose.Fires == "self_dies") {
			n++
		}
	}
	return n
}

// manaSacrificeIDs is what a mana move sacrifices, nil for any other move.
func manaSacrificeIDs(m legal.Move) []string {
	if m.Kind != legal.KindMana {
		return nil
	}
	return decode[struct {
		SacrificeIDs []string `json:"sacrifice_ids"`
	}](m.Params).SacrificeIDs
}

// manaSacrificeValue prices a mana ability that sacrifices only
// permanents being exiled anyway (Ashnod's Altar sacrificing Syr Konrad
// under Swords to Plowshares) as the sacrifice: what it saves less what it
// spends. ok is false for every other mana move.
func (p *Policy) manaSacrificeValue(st *state, m legal.Move) (float64, bool) {
	ids := manaSacrificeIDs(m)
	if len(ids) == 0 || !p.cfg.SacrificeExiledAnyway {
		return 0, false
	}
	for _, id := range ids {
		if !p.exiledAnyway(st, st.bf[id]) {
			return 0, false
		}
	}
	return -p.sacrificeCost(st, ids), true
}
