package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// exile_self_cost.go: a row that exiles its own source from the
// battlefield as a cost pays for that source (Config.ChargeExileSelf,
// #3615 judged44).
//
// moves.go charges a row that sacrifices its source (selfSacrificeCost,
// #3027, #4318, #7079) and one that returns it to hand or to the bottom
// of the library (selfReturnCost, #2028), but a row whose cost is "Exile
// this <permanent>" (exile_self on a permanent) was charged nothing: its
// source came free. Enhanced Surveillance's "Exile this enchantment:
// Shuffle your graveyard into your library." declares only `value`, so it
// priced the flat ActivateBase (+0.50) over passing, and the bot exiled
// the enchantment its surveil deck was built around to shuffle three
// cards into a 72- and an 82-card library (judged44, two games on
// mkc-deep-clue-sea and mkc-revenant-recon). Exiling a permanent loses it
// as surely as sacrificing it, so the row pays selfSacrificeCost: the
// source's value, scaled by the chance it is dying anyway, and nothing
// for a one-shot cracked with mana that would go unused.
//
// #4318 left an untargeted, unpriced sacrifice row free because its flat
// price stands for what the card was printed to be cracked for (a Food, a
// Treasure), and #7079 and #7438 charged one only where the card has
// another job. The same holds here: Hourglass of the Lost's undeclared
// "{T}, Remove X time counters from this artifact and exile it: …" is the
// card's job and keeps its proxy, while Enhanced Surveillance's static
// surveil boost is a job the exile ends. So the charge applies only to a
// source that does something while it stays: a creature, or a permanent
// with a static ability row.
//
// A sacrifice-self row is already charged (or deliberately left free)
// by moves.go's sacrifice rule, so a row that both sacrifices and exiles
// is left to it. A card exiled from a graveyard or a hand (scavenge,
// embalm, a mana ability's "Exile this card from your hand") is not on
// the battlefield and pays nothing here.

// exileSelfCharged reports whether row, an activated row of src, pays for
// exiling src from the battlefield under Config.ChargeExileSelf.
func (p *Policy) exileSelfCharged(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if !p.cfg.ChargeExileSelf || src == nil || row == nil || !row.ExileSelf || row.SacrificeSelf {
		return false
	}
	if src.Controller != st.me || st.bf[src.InstanceID] == nil {
		return false
	}
	return isCreature(src) || hasOwnStaticRow(src)
}

// hasOwnStaticRow reports whether src shows a static ability row.
func hasOwnStaticRow(src *protocol.CardView) bool {
	for i := range src.AbilityRows {
		if src.AbilityRows[i].Kind == "static" {
			return true
		}
	}
	return false
}
