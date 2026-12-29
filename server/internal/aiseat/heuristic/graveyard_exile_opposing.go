package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// graveyard_exile_opposing.go holds a fix to how the bot spends graveyard
// exiles, from bot276's graveyard-hate audit.
//
// Config.StackExileIsNoReanimation (#9677): stackAimsAtGraveyard
// (graveyard_exile_hold.go, #8219) ends the hold on a one-shot graveyard
// exile when an opposing stack item is aimed at a card in a graveyard the
// row exiles, because that item is presumed to be a reanimation. Some of
// those items are graveyard exiles themselves. At seed 2760006 on turn 6,
// Ghost Vacuum's "{T}: Exile target card from a graveyard." was aimed at
// Garruk's Uprising, the only card in Meren's graveyard. The bot answered by
// sacrificing Nihil Spellbomb at that graveyard, priced at +5.30 (0.3 for
// the card, 2.0 for the pick, 3 for Uprising's mana value), to exile a card
// that was already on its way out. With the switch on, an item counts only
// if it is not itself an exile of the card: neither its row nor its spell
// declares the graveyard answer or exiles that pick (Ghost Vacuum, Withered
// Wretch, Scavenging Ooze, Cling to Dust).
//
// Only the whole-graveyard hold reads this. A single-card exile's price
// of the card (ExileAnswersStackPick, mana_sink.go) still counts such an
// item, and #9678's Relic of Progenitus pricing waits for moves.go.

// stackAimsAtCardFor is stackAimsAtCard with StackExileIsNoReanimation:
// an opposing item that is itself an exile of the card answers nothing.
func (st *state) stackAimsAtCardFor(cfg Config, c *protocol.CardView) float64 {
	if !cfg.StackExileIsNoReanimation {
		return st.stackAimsAtCard(c)
	}
	var v float64
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me || st.mate(it.Controller) || st.itemExilesItsPick(it) {
			continue
		}
		for _, t := range it.Targets {
			if t.ID == c.InstanceID {
				v += stackGraveyardPick + float64(manaValue(c.ManaCost, 0))
			}
		}
	}
	return v
}

// itemExilesItsPick reports whether stack item it is itself a graveyard
// exile, so it is no reanimation for the bot to answer. That holds when the
// item's row (an activated or triggered ability) or its spell declares the
// graveyard answer, or exiles its first pick. A source that cannot be found
// counts as no exile, as before.
func (st *state) itemExilesItsPick(it *protocol.StackItemView) bool {
	exiles := func(p *protocol.PurposeView) bool {
		if p == nil {
			return false
		}
		if p.Declares("graveyard") {
			return true
		}
		e := entryAt(p, 0)
		return e != nil && e.Exiles
	}
	if it.Kind == "spell" {
		card := st.stack[it.SourceCardID]
		if card == nil {
			return false
		}
		for _, p := range stackItemPurposes(card, it) {
			if exiles(p) {
				return true
			}
		}
		return false
	}
	src := st.bf[it.SourceCardID]
	if src == nil {
		src = st.graveyard[it.SourceCardID]
	}
	if src == nil || it.Label == "" {
		return false
	}
	for i := range src.ActivatedAbilities {
		if row := &src.ActivatedAbilities[i]; row.Label == it.Label && exiles(row.Purpose) {
			return true
		}
	}
	for i := range src.AbilityRows {
		if r := &src.AbilityRows[i]; r.Kind == it.Kind && r.Label == it.Label && exiles(r.Purpose) {
			return true
		}
	}
	return false
}
