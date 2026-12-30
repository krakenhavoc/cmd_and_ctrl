package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_punisher.go — #7023: a permanent the bot sacrifices under an
// opponent's Bloodroot Apothecary costs it two poison counters.
//
// The bot priced a sacrifice by the permanent alone. Under an opponent's
// Apothecary ("whenever an opponent sacrifices a noncreature token, that
// player gets two poison counters") it kept cracking Treasures and a Blood
// token until it reached ten counters and lost at 34 life (54000 B, turns
// 13 to 28, precon table 0).
//
// The Apothecary's row declares Fires "opponent_sacrifice" with
// SacrificerPoison 2 for a noncreature token. With
// Config.PriceSacrificePunishers, each permanent a move sacrifices (a row
// that sacrifices its source, the permanents its cost names, a mana
// ability's sacrifice) and each Treasure the payment has to crack because
// the bot's repeatable mana does not cover it, gets the bot the poison
// every such opponent row gives. The counters are priced as
// PoisonCostValue, and a move that reaches ten is refused, as costValue
// refuses a payment of the last life (CR 704.5c).
//
// The Treasure count is an estimate: the auto-tapper spends a source that
// sacrifices itself last (autotap.go lastResort), so the move cracks as
// many as its mana exceeds what the bot's untapped repeatable sources
// make, at most the Treasures it has.

// sacrificePunishPoison is the poison sacrificing c gives the bot under
// its opponents' declared per-sacrifice punishers.
func (st *state) sacrificePunishPoison(cfg Config, c *protocol.CardView) int {
	if !cfg.PriceSacrificePunishers || st.view == nil || c == nil {
		return 0
	}
	n := 0
	for i := range st.view.Battlefield.Cards {
		o := &st.view.Battlefield.Cards[i]
		if o.Controller == st.me {
			continue
		}
		for _, r := range o.AbilityRows {
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || pp.Fires != "opponent_sacrifice" || pp.SacrificerPoison <= 0 {
				continue
			}
			if pp.SacrificedNoncreatureToken && (!c.IsToken || isCreature(c)) {
				continue
			}
			n += pp.SacrificerPoison
		}
	}
	return n
}

// moveSacrificePoison is the poison the sacrifices move m makes give the
// bot. Zero when no opponent declares a per-sacrifice punisher.
func (p *Policy) moveSacrificePoison(st *state, m legal.Move) int {
	if !p.cfg.PriceSacrificePunishers || st.view == nil || !st.opponentPunishesSacrifice() {
		return 0
	}
	n := 0
	seen := map[string]bool{}
	add := func(id string) {
		if id == "" || seen[id] {
			return
		}
		seen[id] = true
		n += st.sacrificePunishPoison(p.cfg, st.bf[id])
	}
	switch m.Kind {
	case legal.KindActivate:
		cp := decode[activateParams](m.Params)
		if src := st.bf[cp.SourceCardID]; src != nil {
			if row := activatedRow(src, cp.AbilityIndex); row != nil {
				switch {
				case row.SacrificeSelf:
					add(cp.SourceCardID)
				case row.TapCost:
					// The {T} in the cost taps the source, so its own
					// mana can't pay the rest (#10248: Leechridden
					// Swamp's {B} came from a Treasure).
					seen[cp.SourceCardID] = true
				}
			}
		}
		for _, id := range cp.SacrificeIDs {
			add(id)
		}
	case legal.KindCast:
		for _, id := range decode[castParams](m.Params).SacrificeIDs {
			add(id)
		}
	case legal.KindMana:
		for _, id := range manaSacrificeIDs(m) {
			add(id)
		}
		return n
	}
	n += p.paymentSacrificePoison(st, m, seen)
	return n
}

// opponentPunishesSacrifice reports whether any opponent's permanent
// declares a per-sacrifice punisher, so the common board pays nothing.
func (st *state) opponentPunishesSacrifice() bool {
	for i := range st.view.Battlefield.Cards {
		o := &st.view.Battlefield.Cards[i]
		if o.Controller == st.me {
			continue
		}
		for _, r := range o.AbilityRows {
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "opponent_sacrifice" && r.Purpose.SacrificerPoison > 0 {
				return true
			}
		}
	}
	return false
}

// paymentSacrificePoison is the poison the Treasures m's mana cracks give
// the bot: the mana beyond its untapped repeatable sources, paid by its
// self-sacrificing mana sources the punishers count, most-punished last.
func (p *Policy) paymentSacrificePoison(st *state, m legal.Move, skip map[string]bool) int {
	need := st.manaSpentBy(m)
	if need <= 0 {
		return 0
	}
	repeatable := 0
	var punished []int
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.Tapped || skip[c.InstanceID] {
			continue
		}
		if r := repeatableMana(c); r > 0 {
			repeatable += r
			continue
		}
		if !sacrificesForMana(c) {
			continue
		}
		punished = append(punished, st.sacrificePunishPoison(p.cfg, c))
	}
	short := need - repeatable
	if short <= 0 {
		return 0
	}
	// The unpunished sacrifice sources first: the bot pays poison only
	// for what they cannot cover.
	free := 0
	var costly []int
	for _, x := range punished {
		if x == 0 {
			free++
		} else {
			costly = append(costly, x)
		}
	}
	short -= free
	n := 0
	for i := 0; i < short && i < len(costly); i++ {
		n += costly[i]
	}
	return n
}

// sacrificesForMana reports whether c has a mana ability that sacrifices
// it (a Treasure, a Gold, Lotus Petal).
func sacrificesForMana(c *protocol.CardView) bool {
	for i := range c.ManaAbilities {
		if ab := &c.ManaAbilities[i]; ab.SacrificeCost && !ab.AddsNoMana {
			return true
		}
	}
	return false
}
