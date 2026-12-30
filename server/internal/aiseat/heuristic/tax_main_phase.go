package heuristic

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tax_main_phase.go is Config.TaxReadsMainPhase (#7501): what an
// opponent's tax in the bot's upkeep or draw step costs its main phase.
//
// taxBeforeMain counted the mana the bot can make now plus a land drop,
// and credited every card in hand that mana casts at its card price.
// Judged47's window (seed 7565904, round 4) shows both halves wrong. The
// bot had Forest, Plains, Mountain and Carpet of Flowers, a Karplusan
// Forest in hand, and an opponent with an Island. Smothering Tithe asked
// for {2}. The Carpet's mana was not counted, so paying seemed to cost
// Seize the Spoils {2}{R}, and Seize was credited at +1.80, though its
// cast also discards a card. The bot declined, cast nothing, and the
// opponent had a free Treasure.
//
// With the switch on:
//
//   - The mana. The tax is paid out of what the bot can make now: the
//     land drop and the main phase's triggers come later and cannot pay
//     it. What is left, the land drop and the mana the bot's own
//     main-phase triggers add then pay for the casts.
//   - The casts. Each card is priced as the cast the main phase would
//     weigh (valueOf), its best target and discard included, and the
//     set is the turn plan's own search (bestSet), so a cast worth
//     nothing is not credited. The commander is left out, as before: it
//     stood in for the hand's cast the tax cost (Adeline for Angel of
//     Invention, judged-a4c9ed68-1393-s2), and it can be cast any turn.
//
// A card whose cast the view cannot rebuild (modes, an {X}, several
// target clauses, a cost that is not mana or one discard) keeps its card
// price, and so does an instant or a flash card, whose mana the bot may
// hold past the main phase.

// mainPhaseCasts is what the coming main phase's casts are worth without
// the tax paid and with it. paid is false when the mana the bot can make
// now does not pay it.
func (p *Policy) mainPhaseCasts(st *state, tax manaCost) (without, with float64, paid bool) {
	ms := p.mainPhaseState(st)
	if ms == nil {
		return 0, 0, false
	}
	now := ms.manaAvailable(p.manaModel(ms))
	cands := p.mainPhaseCandidates(ms, len(now))
	// The tax is paid with what the casts need least.
	var later []manaUnit
	for _, c := range cands {
		later = append(later, c.cost.colored...)
	}
	rest, ok := payMana(append([]manaUnit(nil), now...), tax, later)
	if !ok {
		return 0, 0, false
	}
	var drop []manaUnit
	if u, ok := ms.landDropUnit(); ok {
		drop = append(drop, u)
	}
	n := ms.mainPhaseTriggerMana()
	colours := []manaUnit{manaAnyColor}
	if n > 1 {
		// "any one color": every mana is the same colour.
		colours = []manaUnit{manaW, manaU, manaB, manaR, manaG}
	}
	best := func(units []manaUnit) float64 {
		var v float64
		for _, col := range colours {
			base := append(append([]manaUnit(nil), units...), drop...)
			for i := 0; i < n; i++ {
				base = append(base, col)
			}
			v = max(v, p.castSetValue(ms, cands, base))
		}
		return v
	}
	return best(now), best(rest), true
}

// mainPhaseState is the bot's state as its first main phase will read
// it: the same view with the prompt and the stack gone.
func (p *Policy) mainPhaseState(st *state) *state {
	me, err := uuid.Parse(st.me)
	if err != nil {
		return nil
	}
	v := *st.view
	v.Turn.Step = "precombat_main"
	v.PendingChoices = nil
	v.Stack.Cards = nil
	v.StackItems = nil
	q := &Policy{cfg: p.cfg}
	return q.newState(aiseat.Input{View: v, Seat: me})
}

// castSetValue is what the best set of cands that units pays for is
// worth, never below nothing: the bot may pass.
func (p *Policy) castSetValue(st *state, cands []*planCandidate, units []manaUnit) float64 {
	if len(cands) == 0 {
		return 0
	}
	_, v, _, _, ok := p.bestSet(context.Background(), setSearch{
		cands: cands, base: units,
		want: st.rampWants(), sources: st.manaSourcesTotal(), minSize: 1,
	})
	if !ok {
		return 0
	}
	return max(v, 0)
}

// mainPhaseCandidates is the casts of the bot's hand the main phase
// would make, in the turn plan's order. mana is what the bot
// can make now, for the card price of a cast it cannot rebuild.
func (p *Policy) mainPhaseCandidates(st *state, mana int) []*planCandidate {
	if st.seat == nil {
		return nil
	}
	var pool []*planCandidate
	add := func(c *protocol.CardView) {
		if isLand(c) || c.ManaCost == "" {
			return
		}
		cp := castParams{InstanceID: c.InstanceID, FromZone: "hand"}
		m, ok := castMoveOf(c, cp)
		if !ok {
			return
		}
		cost, ok := st.planCastCost(m, c, cp)
		if !ok {
			return
		}
		pc := &planCandidate{index: -1, move: m, card: c, cost: cost}
		if v, vm, ok := p.mainPhaseCastValue(st, c, cp); ok {
			pc.value, pc.move = v, vm
		} else {
			saved := st.myMana
			st.myMana = mana + 1 // castable: no "can't cast it for a while" discount
			pc.value, pc.annotated, pc.class, pc.baseClass = st.cardValue(p.cfg, c), true, 2, 2
			st.myMana = saved
		}
		if pc.value > 0 {
			pool = append(pool, pc)
		}
	}
	for i := range st.seat.Hand.Cards {
		add(&st.seat.Hand.Cards[i])
	}
	return p.rankCandidates(st, pool)
}

// mainPhaseCastValue is the price of c's best cast in the main phase and
// the move it is, over its legal targets and the card a "discard a card"
// cost takes. ok is false when the view cannot rebuild the cast, or its
// mana may be held past the main phase.
func (p *Policy) mainPhaseCastValue(st *state, c *protocol.CardView, cp castParams) (float64, legal.Move, bool) {
	if isType(c, "instant") || hasKeyword(c, "flash") || c.Modes != nil || c.AlternativeCostRequired ||
		len(c.Clauses) > 0 || strings.Contains(c.ManaCost, "{X}") {
		return 0, legal.Move{}, false
	}
	casts := []castParams{cp}
	if lt := c.LegalTargets; lt != nil {
		if lt.CountFromX || lt.CountFromKicks || lt.Max != 1 {
			return 0, legal.Move{}, false
		}
		casts = nil
		if lt.Min == 0 {
			casts = append(casts, cp)
		}
		for _, id := range lt.Players {
			t := cp
			t.Targets = []targetRef{{Kind: "player", ID: id}}
			casts = append(casts, t)
		}
		for _, id := range lt.Cards {
			t := cp
			t.Targets = []targetRef{{Kind: "card", ID: id}}
			casts = append(casts, t)
		}
	}
	if ac := c.AdditionalCost; ac != nil {
		pays, ok := oneDiscard(st, c, ac)
		if !ok {
			return 0, legal.Move{}, false
		}
		var with []castParams
		for _, t := range casts {
			for _, id := range pays {
				t.DiscardIDs = []string{id}
				with = append(with, t)
			}
		}
		casts = with
	}
	// No target or no card to discard: the main phase is not offered it.
	best, move := 0.0, legal.Move{}
	for _, t := range casts {
		m, ok := castMoveOf(c, t)
		if !ok {
			return 0, legal.Move{}, false
		}
		if v, _ := p.valueOf(st, m); v > best {
			best, move = v, m
		}
	}
	return best, move, true
}

// oneDiscard is the cards that may pay c's additional cost when it is
// "discard a card" and nothing else. ok is false for any other cost.
func oneDiscard(st *state, c *protocol.CardView, ac *protocol.AdditionalCostView) ([]string, bool) {
	rest := *ac
	rest.DiscardCards, rest.DiscardOptions = 0, nil
	raw, err := json.Marshal(rest)
	if err != nil || string(raw) != "{}" || ac.DiscardCards != 1 {
		return nil, false
	}
	var out []string
	for _, h := range st.seat.Hand.Cards {
		if h.InstanceID == c.InstanceID {
			continue
		}
		if o := ac.DiscardOptions; o != nil && !slices.Contains(o.Cards, h.InstanceID) {
			continue
		}
		out = append(out, h.InstanceID)
	}
	return out, true
}

// castMoveOf is a cast of c with params cp, as the enumerator would offer
// it.
func castMoveOf(c *protocol.CardView, cp castParams) (legal.Move, bool) {
	raw, err := json.Marshal(cp)
	if err != nil {
		return legal.Move{}, false
	}
	return legal.Move{Kind: legal.KindCast, Type: legal.TypeCastSpell, Params: raw, Label: "Cast " + c.Name}, true
}

// mainPhaseTriggerMana is the mana, of any one colour, the bot's own
// triggers add as its first main phase begins: Carpet of Flowers' "add X
// mana of any one color, where X is the number of Islands target opponent
// controls", at the opponent who controls the most (counted_pick.go).
//
// The view shows a triggered row's label and not when it fires. This
// wording is on no card that fires at another time; the other main-phase
// mana (Hulking Raptor's "add {G}{G}") cannot be told from an attack
// trigger's, so it is not counted.
func (st *state) mainPhaseTriggerMana() int {
	total := 0
	for _, c := range st.bfCards() {
		if c == nil || c.Controller != st.me {
			continue
		}
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			label := strings.ToLower(r.Label)
			if r.Kind != "triggered" || !strings.Contains(label, "add x mana of any one color") {
				continue
			}
			m := countedPickRe.FindStringSubmatch(label)
			if m == nil {
				continue
			}
			most := 0
			for _, o := range st.opps {
				if !o.Eliminated {
					most = max(most, st.subtypeCountOf(o.ID, m[1]))
				}
			}
			total += most
			break
		}
	}
	return total
}
