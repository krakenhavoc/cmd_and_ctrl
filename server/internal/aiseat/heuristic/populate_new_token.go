package heuristic

import (
	"reflect"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// populate_new_token.go is Config.PopulateMakesNewToken (#7150): a populate
// priced, and answered, by the token it makes.
//
// judged-4ae450d6-1318-s3: Trostani, Selesnya's Voice's "{1}{G}{W}, {T}:
// Populate." declared nothing, so the activation was the flat ActivateBase
// less the tapped blocker (+0.20) and the bot passed with eleven mana open.
// Her row now declares `populate`, as Vitu-Ghazi Guildmage's and Xavier Sal,
// Infested Captain's do, and populate_proliferate.go prices it. That price
// was the best creature token as it stands, though a copy takes the copiable
// values only (CR 707.2) and the pick itself went to the first token listed.
//
// With the switch:
//
//   - the copy has none of the original's counters, is worth nothing when
//     that leaves it no toughness (CR 704.5f) or when the token is
//     legendary (CR 704.5j), and is summoning-sick when made on the bot's
//     own turn before its attack, unless it has haste;
//   - a row that does nothing but populate is priced below passing when no
//     token gives a copy worth having;
//   - the counter such a row removes from another permanent to pay (Xavier
//     Sal) is charged;
//   - "choose a creature token you control to copy" names the token whose
//     copy is worth the most. The prompt declares `choose_destination:
//     "copy"`.

// populateCopyValue is what the token a populate makes from c is worth.
func (p *Policy) populateCopyValue(st *state, c *protocol.CardView) float64 {
	b := copyBody(c)
	if p.cfg.PopulateMakesNewToken {
		if b.Toughness <= 0 || isLegendaryLine(c.TypeLine) {
			return 0
		}
		b.DamageMarked = 0
		b.SummoningSick = st.myTurn && st.attackToCome() && !hasKeyword(&b, "haste")
	} else {
		b = *c
		b.Tapped, b.SummoningSick = false, false
	}
	return st.w.CreatureValue(&b)
}

// bestPopulateCopy is what one populate is worth: a copy of the best
// creature token the bot keeps once `gone` is sacrificed.
func (p *Policy) bestPopulateCopy(st *state, gone *protocol.CardView) float64 {
	best := 0.0
	for _, c := range st.bfCards() {
		if c.Controller != st.me || !c.IsToken || c.InstanceID == gone.InstanceID || !isCreature(c) {
			continue
		}
		best = max(best, p.populateCopyValue(st, c))
	}
	return best
}

// populatePickValue prices one answer to a populate's choice of token. ok is
// false for any other prompt.
func (p *Policy) populatePickValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PopulateMakesNewToken || ch == nil || ch.ChooseDestination != chooseToCopy {
		return 0, false
	}
	v := 0.0
	for _, id := range named {
		switch c := st.bf[id]; {
		case c == nil:
		case isCreature(c):
			v += p.populateCopyValue(st, c)
		default:
			// Summon: Good King Mog XII's "non-Saga token".
			v += st.permanentValue(c)
		}
	}
	return v, true
}

// emptyPopulate reports whether row does nothing but populate and no token
// of the bot's gives a copy worth having.
func (p *Policy) emptyPopulate(st *state, row *protocol.ActivatedAbilityView, targets int) bool {
	return targets == 0 && p.onlyPopulates(row) && p.bestPopulateCopy(st, &protocol.CardView{}) <= 0
}

// onlyPopulates reports whether row declares a populate and nothing else but
// what it answers.
func (p *Policy) onlyPopulates(row *protocol.ActivatedAbilityView) bool {
	if !p.cfg.PopulateMakesNewToken || !p.cfg.PricePopulateProliferate || !p.cfg.PriceRiders ||
		row == nil || row.Purpose == nil || row.Purpose.Populate == 0 {
		return false
	}
	return reflect.DeepEqual(*row.Purpose, protocol.PurposeView{Populate: row.Purpose.Populate, Answers: row.Purpose.Answers})
}

// populateCounterCost is what the counters a populate row removes from the
// bot's other permanents to pay for itself were worth. A +1/+1 counter is
// the body it held up and a loyalty counter its loyalty; a -1/-1 or stun
// counter costs nothing, and any other kind, whose use the wire does not
// say, ActivateBase, so the counter and the row's flat price cancel out.
func (p *Policy) populateCounterCost(st *state, row *protocol.ActivatedAbilityView, cp activateParams) float64 {
	if !p.onlyPopulates(row) {
		return 0
	}
	cost := 0.0
	for i, id := range cp.CounterSourceIDs {
		c := st.bf[id]
		if c == nil || c.Controller != st.me {
			continue
		}
		n, kind := 1, cp.CounterKind
		if i < len(cp.CounterCounts) {
			n = cp.CounterCounts[i]
		}
		if i < len(cp.CounterKinds) {
			kind = cp.CounterKinds[i]
		}
		switch kind {
		case "+1/+1":
			if !isCreature(c) {
				continue
			}
			if c.Toughness-c.DamageMarked <= n {
				cost += st.permanentValue(c)
				continue
			}
			shrunk := *c
			shrunk.Power -= n
			shrunk.Toughness -= n
			cost += max(0, st.w.CreatureValue(c)-st.w.CreatureValue(&shrunk))
		case "loyalty":
			if c.Counters["loyalty"] <= n {
				cost += st.permanentValue(c)
				continue
			}
			cost -= st.w.loyaltyChange(c, -n)
		case "-1/-1", "stun":
		default:
			cost += p.cfg.ActivateBase * float64(n)
		}
	}
	return cost
}
