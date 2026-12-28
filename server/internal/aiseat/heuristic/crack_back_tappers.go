package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_back_tappers.go is Config.CrackBackTapRows (#8716): the
// crack-back's blockers at home lose the creatures an opponent can tap
// before blocks with its activated "tap target creature" rows.
//
// The crack-back (crack_back.go) counted every creature the bot kept home
// as a blocker on each opponent's turn. In bot223's seed 22300403, round
// 9, the bot held four creatures home against Satya, Aetherflux Genius
// on 16 commander damage. On the opponent's turn Satya's attack copy of
// Drowner of Hope and an Eldrazi Displacer flicker of the other made four
// Eldrazi Scions, "Sacrifice an Eldrazi Scion: Tap target creature" tapped
// all four blockers, and Satya connected for 21.
//
// With the switch on, each opponent's swing meets the bot's home less the
// creatures its tap rows reach, the biggest first. A row counts when its
// whole effect taps one target creature or permanent (tapOnlyLabel) and
// it is not a {T} row on a creature, which the crack-back already has
// attacking. A row with a mana cost is paid as activatedGrown's rows are
// (growthTimes). A row whose cost sacrifices a permanent is paid with
// the fodder its sacrifice options list, which leaves the attackers if
// it is a creature, and with the tokens of that kind the seat makes on
// its turn: the tokens a nontoken creature of its makes as it enters,
// once for each attack trigger of the seat's that copies it (Satya) and
// each flicker row the seat can pay for (Eldrazi Displacer). Left out: a
// row with X, a loyalty row, one the engine says is spent or barred, and
// fodder from any other source. Off (the baseline and the arena's
// `heuristic-without:CrackBackTapRows`), every creature at home blocks.

// tappedHome is home, the bot's blockers, less those seat's tap rows can
// tap before blocks on its next turn, and theirs, seat's attackers, less
// the creatures sacrificed to pay for them. Copies: the view is not
// touched.
func (p *Policy) tappedHome(st *state, seat string, theirs, home []*protocol.CardView) (attackers, blockers []*protocol.CardView) {
	if !p.cfg.CrackBackTapRows || len(home) == 0 {
		return theirs, home
	}
	taps := 0
	fodder := map[string]bool{}
	made := map[string]int{}
	for i := range st.view.Battlefield.Cards {
		src := &st.view.Battlefield.Cards[i]
		if src.Controller != seat {
			continue
		}
		for j := range src.ActivatedAbilities {
			ab := &src.ActivatedAbilities[j]
			if !tapOnlyLabel(ab.Label) || ab.TapCost && isCreature(src) {
				continue
			}
			taps += st.tapRowUses(seat, src, ab, fodder, made)
		}
	}
	if taps <= 0 {
		return theirs, home
	}
	if len(fodder) > 0 {
		attackers = make([]*protocol.CardView, 0, len(theirs))
		for _, c := range theirs {
			if !fodder[c.InstanceID] {
				attackers = append(attackers, c)
			}
		}
	} else {
		attackers = theirs
	}
	if taps >= len(home) {
		return attackers, nil
	}
	// The opponent taps the blockers that stop the most.
	order := slices.Clone(home)
	slices.SortStableFunc(order, func(a, b *protocol.CardView) int {
		return (b.Toughness + combatPower(b)) - (a.Toughness + combatPower(a))
	})
	gone := map[string]bool{}
	for _, c := range order[:taps] {
		gone[c.InstanceID] = true
	}
	for _, c := range home {
		if !gone[c.InstanceID] {
			blockers = append(blockers, c)
		}
	}
	return attackers, blockers
}

// tapRowUses is how many times seat can activate ab, a tap row of src's,
// on its next turn. Fodder it sacrifices is marked in fodder, and the
// made tokens it spends in made, by kind, so rows that share a pool don't
// count it twice.
func (st *state) tapRowUses(seat string, src *protocol.CardView, ab *protocol.ActivatedAbilityView, fodder map[string]bool, made map[string]int) int {
	if ab.LoyaltyCost != nil || ab.Exhausted || ab.OnceUsed || ab.CantActivate != "" ||
		ab.ConditionUnmet && !strings.Contains(strings.ToLower(ab.Label), "during your turn") {
		return 0
	}
	cost := ab.ManaCost
	if ab.ChargedManaCost != nil {
		cost = *ab.ChargedManaCost
	}
	if strings.Contains(cost, "X") {
		return 0
	}
	most := -1
	if parseManaCost(cost, 0).total() > 0 {
		// Paid as a growth row is: its mana, and its other costs.
		most = st.growthTimes(seat, src, ab, nil)
		if ab.SacrificeOptions == nil {
			return most
		}
	} else if ab.TapCost {
		most = 1
	}
	so := ab.SacrificeOptions
	if so == nil {
		// No mana, no sacrifice: a free row is beyond this read.
		return max(most, 0)
	}
	if so.All || so.CountFromX {
		return 0
	}
	each := max(so.Min, 1)
	have := 0
	for _, id := range so.Cards {
		if !fodder[id] && st.bf[id] != nil {
			have++
		}
	}
	kind := sacrificeKind(ab.SacrificeLabel)
	pool := st.madeFodder(seat, kind) - made[kind]
	n := (have + max(pool, 0)) / each
	if most >= 0 && n > most {
		n = most
	}
	// Spend the cards on the battlefield first, then the made tokens.
	need := n * each
	for _, id := range so.Cards {
		if need == 0 {
			break
		}
		if !fodder[id] && st.bf[id] != nil {
			fodder[id] = true
			need--
		}
	}
	made[kind] += need
	return n
}

// sacrificeKind is the word a token's label must hold to pay a sacrifice
// clause labelled label ("an Eldrazi Scion" → "scion"), "" for any.
func sacrificeKind(label string) string {
	f := strings.Fields(strings.ToLower(label))
	if len(f) == 0 {
		return ""
	}
	w := strings.TrimSuffix(f[len(f)-1], "s")
	switch w {
	case "creature", "permanent", "artifact", "token":
		return ""
	}
	return w
}

// madeFodder is how many tokens holding kind seat makes on its next turn
// by making a nontoken creature of its enter again: each of its attack
// triggers that copies a creature (CopiesCreature) and each flicker row it
// can pay for re-enters its best token maker once.
func (st *state) madeFodder(seat, kind string) int {
	best := 0
	entries := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat {
			continue
		}
		for _, r := range c.AbilityRows {
			pp := r.Purpose
			if pp == nil {
				continue
			}
			switch {
			case r.Enters && pp.CreatureTokens > 0 && isCreature(c) && !c.IsToken && (kind == "" || strings.Contains(strings.ToLower(r.Label), kind)):
				best = max(best, pp.CreatureTokens)
			case pp.Fires == "self_attacks" && pp.CopiesCreature != nil && isCreature(c):
				entries++
			}
		}
		for j := range c.ActivatedAbilities {
			ab := &c.ActivatedAbilities[j]
			if ab.Purpose == nil || ab.Purpose.Targets == nil || !slices.ContainsFunc(*ab.Purpose.Targets, func(t protocol.TargetPurposeView) bool { return t.Flickers }) {
				continue
			}
			if ab.TapCost && isCreature(c) {
				continue
			}
			entries += st.growthTimes(seat, c, ab, nil)
		}
	}
	return best * entries
}
