package heuristic

import (
	"encoding/json"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fetch_for_draw.go is Config.FetchForEndStepDraw (#7150): in the end step
// before the bot's turn, a fetch whose land pays for a held draw is worth
// the draw.
//
// A fetch land makes no mana, so the enumerator does not offer the card
// its land would pay for, and the crack was priced alone. At 15 life with
// three lands untapped, Flooded Strand and Fact or Fiction in hand, the
// bot passed: the Strand's 1 life, charged at the life the opponents'
// attack would leave, was -1.82, and the mana emptied unused
// (judged-bf0ae8c7-1323-s3). fetch_first.go plans the same for the bot's
// own main phase.
//
// The crack is worth the draw's price less the life the two cost, when:
//
//   - it is activation_wait.go's window: the end step before the bot's
//     turn, the stack empty, the fetch's row costing no mana;
//   - the land enters untapped (Evolving Wilds' does not);
//   - an instant in hand that draws or finds a card and picks no target
//     has no cast on offer, and the untapped mana and one mana of a colour
//     the fetch can find pay for it;
//   - no landfall payoff in hand or the command zone wants the fetch kept,
//     and the player whose turn it is does not stop the bot casting;
//   - the life left is more than the strongest opponent's attack deals.
//
// The life is the fetch's own and one for each mana that only a land that
// hurts can pay (Mana Confluence, City of Brass). It is charged at the
// life the bot has: the last condition already asks what the attack leaves,
// and the fetch's part is paid whenever the land is wanted.
//
// The next window decides the cast itself, with the draw on offer.

// fetchForDraw is the price of cracking the fetch moves[i] for a held draw
// when it is more than v, the fetch's own.
func (p *Policy) fetchForDraw(st *state, moves []legal.Move, i int, v float64) (float64, string, bool) {
	m := moves[i]
	if !p.cfg.FetchForEndStepDraw || st.seat == nil || st.myEval == nil || !p.crackBeforeMyTurn(st, m) || !p.untappedFetch(st, m) {
		return v, "", false
	}
	if as := st.view.Turn.ActiveSeat; as >= 0 && as < len(st.view.Seats) && st.locksMyCasts(st.view.Seats[as].ID) {
		return v, "", false
	}
	offered := map[string]bool{}
	for _, o := range moves {
		if o.Kind == legal.KindCast {
			offered[castID(o)] = true
		}
	}
	for _, zone := range [][]protocol.CardView{st.seat.Hand.Cards, st.seat.Command.Cards} {
		for k := range zone {
			if hasLandfallRow(&zone[k]) || landfallExtraTriggers(&zone[k]) > 0 {
				return v, "", false
			}
		}
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	units := append(st.manaAvailable(p.manaModel(st)), fetchedUnit(rowAt(src, ap.AbilityIndex).Label))
	painless := len(units) - st.painfulMana(p.manaModel(st))
	best, name := v, ""
	for k := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[k]
		if offered[c.InstanceID] || c.ManaCost == "" {
			continue
		}
		params, err := json.Marshal(map[string]any{"instance_id": c.InstanceID, "from_zone": "hand"})
		if err != nil {
			continue
		}
		cast := legal.Move{Type: legal.TypeCastSpell, Player: m.Player, Kind: legal.KindCast, Params: params}
		card, cp, ok := isEndStepDraw(p.cfg, st, cast)
		if !ok {
			continue
		}
		cost, ok := st.planCastCost(cast, card, cp)
		if !ok || !canPay(units, cost) {
			continue
		}
		life := max(0, cost.total()-painless)
		if m.Cost != nil {
			life += m.Cost.Life
		}
		if have := st.myEval.Life; have-life <= p.attackReach(st) {
			continue
		}
		d, _ := p.valueOf(st, cast)
		if d <= p.cfg.PassThreshold {
			continue
		}
		if w := d - st.w.LifeCostValue(st.myEval.Life, life); w > best {
			best, name = w, c.Name
		}
	}
	if name == "" {
		return v, "", false
	}
	return best, " (its land pays for " + name + ")", true
}

// fetchedUnit is one mana of any colour the fetch row's land can make.
func fetchedUnit(label string) manaUnit {
	var u manaUnit
	for col := range fetchColours(label) {
		u |= colorMask(col)
	}
	return u
}

// painfulMana is how much of the bot's untapped mana costs it life: a row
// that says so (Mana Confluence), or a land whose own trigger does (City
// of Brass).
func (st *state) painfulMana(mm manaModel) int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Tapped {
			continue
		}
		src, ok := manaSourceOf(c, mm)
		if !ok || (isCreature(c) && c.ActivationSick()) {
			continue
		}
		hurts := false
		for _, r := range c.AbilityRows {
			hurts = hurts || isLand(c) && r.Kind == "triggered" && strings.Contains(strings.ToLower(r.Label), "damage to you")
		}
		for _, u := range src.units {
			if hurts || u&manaPain != 0 {
				n++
			}
		}
	}
	return n
}
