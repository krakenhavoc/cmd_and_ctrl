package heuristic

import (
	"context"
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// holdup.go is #6596's Config.HoldUpMana: in its own main phase the bot
// decides whether the best use of this turn's mana is to pass with an
// instant's mana open.
//
// The turn plan (plan.go) spends the turn's mana on the casts worth most
// now. An instant held for the opponents' turns had no price there, so
// the bot tapped out around it: in 30 games Fact or Fiction was offered
// 64 times and Teferi's Protection 31 times, every one of them on the
// bot's own turn, and the counterspells of izzet-spellslinger rotted in
// hand. A flat bar on the cheapest answer in hand (KeepAnswerBar, tried
// on #6596) lost about 14 Elo: it kept Counterspell's two mana open
// whatever the development it cost, and never Fact or Fiction's four.
//
// So the hold is priced, against the development it costs:
//
//   - THE HOLD. Each instant in hand that is worth more on the
//     opponents' turns is a hold card, with what it is worth when cast
//     and the chance it is cast before the bot's next untap:
//   - a draw instant (Fact or Fiction, Pull from Tomorrow): its cast
//     price, for sure: the end step before the bot's turn casts it with
//     the mana left (ADR 0126 §5), plus Config.EndStepDrawEdge's share
//     of it for choosing with the opponents' turns seen (#6593);
//   - a counterspell: holdCounterShare of CounterValue less the card,
//     at the chance an
//     opponent casts a spell before the bot's turn, one minus
//     holdCounterMiss for each opponent with a card in hand;
//   - a shield (shield_save.go, Teferi's Protection): what it saves at
//     the chance of a wipe (holdWipeChance, for the bot's nonland
//     permanents) plus the chance of a lethal attack (holdLethalChance,
//     shieldLethalSave): an opponent whose power, half of it blocked
//     unless evasive, reaches the bot's life. These are the threat
//     model's danger signals (table_threat.go).
//     A reserve of mana (an anchor) is one hold card's cost, or the best
//     sure card's and a reactive card's together. It serves every hold
//     card that fits in it: the best sure card it casts, plus each
//     reactive card's chance times what it adds over that sure card
//     (nothing of the sure card when the two do not both fit).
//   - THE COST. The decision the window would make, and the turn's casts
//     it starts (the plan's, or the single move), is kept when it leaves
//     the reserve's mana open. When it does not, the best set of this
//     turn's casts that leaves it open (bestSet, with the reserve a held
//     member that the plan pays last) is weighed against the best set
//     without it. The hold wins when it is worth more by
//     Config.PassThreshold. The bot then makes that set's first cast, or
//     passes when the set casts nothing this turn.
//
// A land drop is never held up, and nor is a window with no cast of the
// bot's in its decision.

const (
	// holdCounterMiss is the chance that one opponent with a card in hand
	// casts no spell worth countering before the bot's next turn.
	holdCounterMiss = 0.7
	// holdCounterShare is what the first spell worth countering is
	// worth, as a share of CounterValue: an opponent's next spell is
	// more often a land's worth of development than its best card.
	holdCounterShare = 0.75
	// holdWipeChance is the chance an opponent casts a wipe before the
	// bot's next turn, when one of them holds holdWipeHand cards.
	holdWipeChance = 0.15
	holdWipeHand   = 3
	// holdLethalChance is the chance an opponent who can attack for the
	// bot's life does so before the bot's next turn.
	holdLethalChance = 0.4
	// holdRemovalShare is the share of held removal's price its mana is
	// worth keeping open for (Config.HoldRemovalMana, #6770): the card is
	// not lost when the mana is spent, only the chance to cast it before
	// the bot's next turn, so the hold is worth part of it.
	holdRemovalShare = 0.5
)

// holdKind is what a hold card does on the opponents' turns.
type holdKind uint8

const (
	holdSure    holdKind = iota // cast for sure: a draw, held removal
	holdCounter                 // a counterspell
	holdShield                  // a shield over the bot's side
	holdForced                  // a forced attack on an opponent's turn (forced_attack_hold.go)
)

// holdCard is an instant in hand the bot may keep mana open for.
type holdCard struct {
	card   *protocol.CardView
	cost   manaCost
	kind   holdKind
	value  float64
	chance float64
	// pick is held removal's target (Config.HoldRemovalMana): another
	// cast at it this turn is no development beside the hold.
	pick string
	// morePicks are a held removal's other picks (Config.HoldRemovalEveryPick,
	// hold_removal_picks.go): no development beside the hold either.
	morePicks []string
	// rung is a held X draw at an X smaller than the one offered
	// (drawRungs): a reserve of its own beside the offered one.
	rung bool
	// edgeless is a held draw's value without Config.EndStepDrawEdge:
	// what it keeps when the line casts the draw itself.
	edgeless float64
	// breaksLethal marks held removal whose pick is what makes an
	// opponent's attack lethal (#10400, holdup_removal_lethal.go): its
	// value has the shield's lethal term.
	breaksLethal bool
	// wipe marks a held untargeted removal (heldWipeCard, #10228): with
	// Config.HoldUpWeighsEveryAnchor its reserve is weighed even when the
	// line keeps another hold's mana (holdup_kept_anchor.go, #10328).
	wipe bool
}

// holdUp is HoldUpMana for the decision d the window would make in the
// bot's own main phase (and the plan it starts). It returns the decision
// that keeps the mana open and true, or false to keep d.
func (p *Policy) holdUp(ctx context.Context, st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	if d2, ok := p.sinkOverLine(st, moves, d, plan); ok {
		// judged145 (sink_over_line.go): a sink worth more than the line,
		// which the line would strand, spends the mana first.
		return d2, true
	}
	if !p.cfg.HoldUpMana || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) || ctx.Err() != nil {
		return d, false
	}
	vals := st.generalVals
	if len(vals) != len(moves) {
		return d, false
	}
	if d2, ok := p.burnPairFirst(st, moves, d, plan); ok {
		// #10217 (burn_pair_kill.go): two damage spells that kill a
		// creature together, which neither kills alone.
		return d2, true
	}
	if k := moves[d.Index].Kind; k != legal.KindCast && k != legal.KindActivate {
		// #7115 (hold_specials.go): a special action that costs mana.
		if _, ok := p.chargedSpecial(st, moves[d.Index]); !ok {
			return d, false
		}
	}
	holds := p.holdCards(st, moves, vals)
	if len(holds) == 0 {
		return d, false
	}
	base := st.manaAvailable(p.manaModel(st))
	// The casts the decision starts this turn.
	line := []int{d.Index}
	if len(plan) > 0 {
		line = line[:0]
		for _, pm := range plan {
			if !pm.Held && pm.Index >= 0 && pm.Index < len(moves) {
				line = append(line, pm.Index)
			}
		}
	}
	holds = p.withoutLandDraws(st, moves, line, holds)
	// #7974: nor what the line makes free to cast.
	holds = p.withoutCommanderFreed(st, moves, line, holds)
	holds = p.withoutHandFreed(st, moves, line, holds)
	lineCands, lineVal, ok := p.lineCandidates(st, moves, vals, line)
	if !ok {
		return d, false
	}
	// #6593: Config.EndStepDrawEdge weighs the end step's cast of a draw
	// against other casts this turn. A line that casts the draw itself
	// is endStepDraw's to hold or not (eot_draws.go), so there the draw
	// keeps its plain price.
	if p.cfg.EndStepDrawEdge > 0 {
		for i := range holds {
			if holds[i].kind != holdSure || holds[i].pick != "" {
				continue
			}
			for _, c := range lineCands {
				if sameCard(c.card, holds[i].card) {
					holds[i].value = holds[i].edgeless
					break
				}
			}
		}
	}
	devs := p.eligibleCasts(st, moves, vals)
	// #10202 (tutor_hold.go): a tutor that waits a turn finds the same
	// card, so for a hold worth more than it, its find is worth only what
	// waiting loses.
	waitFor := p.bestHoldValue(st, base, holds)
	devs, _ = p.withTutorsWaiting(st, devs, waitFor)
	// #6770 (holdup_tapped_sources.go): the line pays from the mana its
	// activations' tap costs leave.
	lineBase := base
	if skip := p.lineTappedSources(st, moves, line); len(skip) > 0 {
		lineBase = p.manaWithout(st, skip)
	}
	best := holdChoice{}
	// lineKeeps is the dearest hold whose mana the line keeps open, or
	// -1 when it keeps none (Config.HoldUpWeighsEveryAnchor).
	lineKeeps := -1.0
	wipeBest := holdChoice{}
	for _, anchor := range holdAnchors(holds) {
		if !canPay(base, anchor.cost) || p.holdLosesMana(st, anchor.cost) {
			continue
		}
		h := holdValue(anchor, holds)
		if h <= 0 {
			continue
		}
		hc := &planCandidate{index: -1, card: anchor.card, value: h, cost: anchor.cost, instant: true, annotated: true, class: 3, baseClass: 3}
		// #10205 (hold_keep_colours.go): the auto-tapper keeps its colours.
		hc.keepsColours = p.cfg.HoldKeepsHeldColours
		if p.holdLineLeaves(lineBase, lineCands, hc) {
			// The decision keeps this hold's mana open already. judged146
			// (removal_over_line.go): unless it strands held removal
			// worth more than it, and the removal keeps that mana too.
			if !p.cfg.HoldUpWeighsEveryAnchor {
				return p.removalOverLine(st, moves, d, lineCands, lineVal, base, lineBase, p.keptHolds(st, holds, base, lineBase, lineCands))
			}
			// #10328 (holdup_kept_anchor.go): a held wipe the line
			// strands is still weighed.
			lineKeeps = max(lineKeeps, h)
			continue
		}
		c, ok := p.holdSet(ctx, st, devs, hc, anchor.also, base, anchor.picks())
		if ok && (best.cands == nil || c.value > best.value) {
			best, best.name = c, anchor.name()
		}
		if ok && anchor.wipe && (wipeBest.cands == nil || c.value > wipeBest.value) {
			wipeBest, wipeBest.name = c, anchor.name()
		}
	}
	if lineKeeps >= 0 {
		// #10328: with a hold the line keeps, only a held wipe it strands
		// is weighed against it.
		best = wipeBest
	}
	if best.cands == nil || lineKeeps >= 0 && !p.keptAnchorLoses(best.value, lineVal+lineKeeps, p.holdUpMargin(st, best.hold)) {
		// judged146 (removal_over_line.go): no hold wins, so held
		// removal worth more than the line it would lose its mana to is
		// cast now. #10328: with a hold the line keeps, as before.
		var kept []keptHold
		if lineKeeps >= 0 {
			kept = p.keptHolds(st, holds, base, lineBase, lineCands)
		}
		return p.removalOverLine(st, moves, d, lineCands, lineVal, base, lineBase, kept)
	}
	_, lineOff := p.withTutorsWaiting(st, lineCands, waitFor)
	full := max(lineVal-lineOff, p.fullSetValue(ctx, st, devs, base))
	if lineKeeps >= 0 {
		// #10328: the line keeps a hold of its own.
		full = max(full, lineVal-lineOff+lineKeeps)
	}
	// #6770 (holdup_turn.go): the margin is charged once a turn.
	if best.value <= full+p.holdUpMargin(st, best.hold) {
		return p.removalOverLine(st, moves, d, lineCands, lineVal, base, lineBase, nil)
	}
	hold := best.hold
	p.noteHoldUp(st, hold)
	why := fmt.Sprintf("hold up: %d mana for %s (+%.2f) over %s", hold.cost.total(), best.name, hold.value, d.Reason)
	if best.first == nil || best.value-hold.value <= p.cfg.PassThreshold {
		return aiseat.Decision{Index: passOrDecline(moves), Reason: why}, true
	}
	if held, heldVal := p.ninjaHeldBest(st, moves); p.castSpendsNinjaHold(st, moves, best.first.index, best.value-hold.value, held, heldVal) {
		// #8272 (ninja_hold_casts.go): the line's first cast spends the
		// mana of a cast held for this combat's ninjutsu, worth more.
		return aiseat.Decision{Index: passOrDecline(moves), Reason: fmt.Sprintf("hold for ninjutsu this combat: %s (+%.2f)", moves[held].Label, heldVal)}, true
	}
	return aiseat.Decision{Index: best.first.index, Reason: fmt.Sprintf("%s, %s first", why, best.first.card.Name)}, true
}

// holdChoice is the best set of this turn's casts that keeps a hold's
// mana open.
type holdChoice struct {
	cands []*planCandidate
	value float64
	hold  *planCandidate
	first *planCandidate
	name  string
}

// holdSet is the best set of this turn's casts with the hold card hc
// (and `also`, the second card of a combined reserve) held for the
// opponents' turns.
func (p *Policy) holdSet(ctx context.Context, st *state, devs []*planCandidate, hc *planCandidate, also *protocol.CardView, base []manaUnit, picks []string) (holdChoice, bool) {
	var cands []*planCandidate
	for _, c := range devs {
		if c.card != nil && (sameCard(c.card, hc.card) || sameCard(c.card, also)) {
			continue
		}
		if castPicksAny(c.move, picks) {
			// #6770: the held removal already takes this pick.
			continue
		}
		cands = append(cands, c)
	}
	cands = p.rankCandidates(st, cands)
	cands = append(cands, hc)
	h := len(cands) - 1
	mask, value, order, held, ok := p.bestSet(ctx, setSearch{
		cands:   cands,
		base:    base,
		want:    st.rampWants(),
		sources: st.manaSourcesTotal(),
		must:    1 << h,
		minSize: 1,
		hold:    true,
	})
	if !ok || held&(1<<h) == 0 {
		return holdChoice{}, false
	}
	out := holdChoice{cands: cands, value: value, hold: hc}
	for _, i := range paySequence(order, mask, held) {
		if held&(1<<i) == 0 {
			out.first = cands[i]
			break
		}
	}
	return out, true
}

// fullSetValue is the best set of this turn's casts with no mana held.
func (p *Policy) fullSetValue(ctx context.Context, st *state, devs []*planCandidate, base []manaUnit) float64 {
	cands := p.rankCandidates(st, append([]*planCandidate(nil), devs...))
	if len(cands) == 0 {
		return 0
	}
	_, value, _, _, ok := p.bestSet(ctx, setSearch{
		cands:   cands,
		base:    base,
		want:    st.rampWants(),
		sources: st.manaSourcesTotal(),
		minSize: 1,
	})
	if !ok {
		return 0
	}
	return value
}

// lineCandidates are the plan candidates for the moves in line, and what
// they are worth together. ok is false when a member's mana cost cannot
// be read.
func (p *Policy) lineCandidates(st *state, moves []legal.Move, vals []float64, line []int) ([]*planCandidate, float64, bool) {
	var out []*planCandidate
	var total float64
	for _, i := range line {
		m := moves[i]
		total += vals[i]
		switch m.Kind {
		case legal.KindCast:
			cp := decode[castParams](m.Params)
			card := st.castSource(cp.InstanceID)
			if card == nil {
				return nil, 0, false
			}
			cost, ok := st.planCastCost(m, card, cp)
			if !ok {
				return nil, 0, false
			}
			out = append(out, &planCandidate{index: i, move: m, card: card, value: vals[i], cost: cost})
		case legal.KindActivate:
			cost, ok := p.lineActivationCost(st, m)
			if !ok {
				continue
			}
			out = append(out, &planCandidate{index: i, move: m, value: vals[i], cost: cost, annotated: true, class: 2, baseClass: 2})
		case legal.KindSpecialAction:
			cost, ok := p.chargedSpecial(st, m)
			if !ok {
				return nil, 0, false
			}
			out = append(out, &planCandidate{index: i, move: m, value: vals[i], cost: cost, annotated: true, class: 2, baseClass: 2})
		default:
			return nil, 0, false
		}
	}
	var casts, rest []*planCandidate
	for _, c := range out {
		if c.annotated {
			rest = append(rest, c)
		} else {
			casts = append(casts, c)
		}
	}
	if len(casts) > 0 {
		cfg := p.cfg
		cfg.PlanMaxCards = 0
		casts = (&Policy{cfg: cfg}).rankCandidates(st, casts)
	}
	return append(casts, rest...), total, true
}

// lineLeaves reports whether the casts in line, paid in order, leave the
// mana to cast hc after them.
func lineLeaves(base []manaUnit, line []*planCandidate, hc *planCandidate) bool {
	cands := append(append([]*planCandidate(nil), line...), hc)
	h := len(cands) - 1
	_, ok := planWalk(base, cands, identityOrder(len(cands)), uint(1)<<len(cands)-1, 1<<h, -1, nil)
	return ok
}

// canPay reports whether base pays cost on its own.
func canPay(base []manaUnit, cost manaCost) bool {
	_, ok := payMana(append([]manaUnit(nil), base...), cost, nil)
	return ok
}

func sameCard(a, b *protocol.CardView) bool {
	return a != nil && b != nil && a.InstanceID == b.InstanceID
}

// holdAnchor is a reserve of mana: one hold card's cost, or a sure card's
// and a reactive card's together, so that the mana open covers both.
type holdAnchor struct {
	holdCard
	also *protocol.CardView
}

func (a holdAnchor) name() string {
	if a.also != nil {
		return a.card.Name + " and " + a.also.Name
	}
	return a.card.Name
}

// holdAnchors are the reserves worth pricing: each hold card's own cost,
// and the best sure card's beside the best card of each reactive kind.
func holdAnchors(holds []holdCard) []holdAnchor {
	out := make([]holdAnchor, 0, len(holds)+2)
	var sure *holdCard
	for i := range holds {
		out = append(out, holdAnchor{holdCard: holds[i]})
		if h := &holds[i]; h.kind == holdSure && (sure == nil || h.value > sure.value) {
			sure = h
		}
	}
	if sure == nil {
		return out
	}
	for _, kind := range chanceKinds {
		var best *holdCard
		for i := range holds {
			if h := &holds[i]; h.kind == kind && (best == nil || h.chance*h.value > best.chance*best.value) {
				best = h
			}
		}
		if best == nil {
			continue
		}
		both := sure.cost
		both.generic += best.cost.generic
		both.colored = append(append([]manaUnit(nil), sure.cost.colored...), best.cost.colored...)
		a := holdAnchor{holdCard: *sure, also: best.card}
		a.cost = both
		out = append(out, a)
	}
	return out
}

// holdValue is what keeping anchor's mana open is worth: the best sure
// card that mana casts, plus each reactive kind's best card at its chance,
// for what it adds over the sure card it would displace.
func holdValue(anchor holdAnchor, holds []holdCard) float64 {
	limit := anchor.cost.total()
	var sure *holdCard
	for i := range holds {
		h := &holds[i]
		if h.kind == holdSure && h.cost.total() <= limit && (sure == nil || h.value > sure.value) {
			sure = h
		}
	}
	v := 0.0
	if sure != nil {
		v = sure.value
	}
	chance := 0.0
	for _, kind := range chanceKinds {
		var best *holdCard
		var bestGain float64
		for i := range holds {
			h := &holds[i]
			if h.kind != kind || h.cost.total() > limit {
				continue
			}
			gain := h.value
			if sure != nil && h.cost.total()+sure.cost.total() > limit {
				gain -= sure.value
			}
			if best == nil || gain > bestGain {
				best, bestGain = h, gain
			}
		}
		if best == nil || bestGain <= 0 {
			continue
		}
		c := min(best.chance, 1-chance)
		chance += c
		v += c * bestGain
	}
	return v
}

// endStepEdge is a held draw's value for the end step before the bot's
// turn: its price there with the room its cards have through the next
// turn (room, Config.EndStepDrawRoom), or Config.EndStepDrawEdge's share
// over its price now (plain), whichever is more.
func (p *Policy) endStepEdge(room, plain float64) float64 {
	return max(room, plain*(1+p.cfg.EndStepDrawEdge))
}

// holdCards are the instants in the bot's hand worth more on the
// opponents' turns, with their prices (see the file comment).
func (p *Policy) holdCards(st *state, moves []legal.Move, vals []float64) []holdCard {
	var out []holdCard
	seen := map[string]int{}
	add := func(h holdCard) {
		id := h.card.InstanceID
		if h.rung {
			// #6770: each X of a held draw is a reserve of its own.
			id = fmt.Sprintf("%s/%d", id, h.cost.total())
		}
		if k, ok := seen[id]; ok {
			// #8230: of two casts worth the same, the one that keeps less
			// mana open (a free cast keeps none).
			cheaper := p.cfg.HoldTakesCheapestCast && h.value >= out[k].value && h.cost.total() < out[k].cost.total()
			if h.value > out[k].value || cheaper {
				out[k] = h
			}
			return
		}
		seen[id] = len(out)
		out = append(out, h)
	}
	// Casts on offer now: a draw instant, held removal, a shield.
	// #10268 (timing_lock_hold.go): none while an opponent's Teferi, Time
	// Raveler shuts the instant-speed windows they are held for.
	shut := p.instantWindowsShut(st)
	for i := range moves {
		m := moves[i]
		if shut && m.Kind == legal.KindCast {
			continue
		}
		if m.Kind != legal.KindCast || !planEligible(m) && !p.sideCostHold(st, m, vals[i]) {
			continue
		}
		cp := decode[castParams](m.Params)
		// #8522 (signature_spell_hold.go): an Oathbreaker's instant
		// signature spell in the command zone is a hold card too.
		sig := p.signatureHoldCast(st, cp)
		// #10351 (exile_hold.go): and an instant cast from exile under a
		// grant that lasts while it is exiled.
		if cp.FromZone != "" && cp.FromZone != "hand" && !sig && !p.lastingExileHold(st, cp) {
			continue
		}
		card := st.castCard(cp)
		shield := p.flashShield(card)
		if card == nil || !shield && (!isType(card, "instant") || isPermanentSpell(card)) {
			continue
		}
		cost, ok := st.planCastCost(m, card, cp)
		if !ok {
			continue
		}
		// #10351: any mana pays a grant that lets it.
		cost = p.exileHoldCost(st, cp, card, cost)
		if shield {
			// #7116 (commander_shield.go): Selfless Squire, against a
			// lethal attack alone.
			if v, c := p.attackBounceHoldValue(st); v > 0 {
				add(holdCard{card: card, cost: cost, kind: holdShield, value: v, chance: c})
			}
			continue
		}
		switch {
		case sig && vals[i] > p.cfg.PassThreshold:
			// #8522: the signature spell, ahead of held removal (whose
			// damage spells add no hold card here): is cast before the bot's
			// next untap at the latest (the end step before its turn), at a
			// face if nothing better. Its mana is worth keeping open for
			// the share held removal's is: what is lost by spending it is
			// this round's cast, not the card.
			add(holdCard{card: card, cost: cost, kind: holdSure, value: holdRemovalShare * vals[i], chance: 1, pick: removalHoldPick(card, cp)})
		case p.holdsRemoval(st, m):
			// Held removal kept #6599's rule (no hold card) until #6770:
			// as a hold card it was counted twice beside another removal
			// of the same creature in the set (Chain Lightning and
			// Lightning Bolt at one commander). With HoldRemovalMana it
			// is a sure hold (the end step before the bot's turn casts
			// it at the latest), at its best pick, and the set that
			// keeps its mana leaves out every other cast at that pick.
			if p.cfg.HoldRemovalMana && vals[i] > p.cfg.PassThreshold {
				// #10296 (held_removal_oneshot.go): less what a Treasure pays.
				kept := p.heldRemovalHoldCost(st, cost)
				if pick := removalHoldPick(card, cp); pick != "" {
					// #10400 (holdup_removal_lethal.go): plus the lethal attack it breaks.
					save := p.heldRemovalLethalSave(st, card, cp, pick)
					add(holdCard{card: card, cost: kept, kind: holdSure, value: holdRemovalShare*vals[i] + save, chance: 1, pick: pick, breaksLethal: save > 0})
				} else if picks := p.removalHoldPicks(card, cp); len(picks) > 1 {
					// #8045 (hold_removal_picks.go): every pick of a
					// cast with several.
					add(holdCard{card: card, cost: kept, kind: holdSure, value: holdRemovalShare * vals[i], chance: 1, pick: picks[0], morePicks: picks[1:]})
				} else if untargetedRemovalHold(card, cp) {
					// #10228 (held_wipe_hold.go): a wipe, at no pick.
					add(heldWipeCard(card, kept, vals[i]))
				}
			}
		case vals[i] > p.cfg.PassThreshold && p.holdsFuel(st, moves, m, vals[i]):
			// #9299 (cast_fuel_hold.go): like held removal, what spending its
			// mana loses is this round's cast, not the card.
			add(holdCard{card: card, cost: cost, kind: holdSure, value: holdRemovalShare * vals[i], edgeless: holdRemovalShare * vals[i], chance: 1})
		case p.shieldSpell(card, cp) && card.Modes == nil:
			v, c := p.shieldHoldValue(st)
			if p.halfLifeFog(card, cp) {
				// #6770: or an attack for half the bot's life.
				if fv, fc := p.halfLifeFogHold(st); fv*fc > v*c {
					v, c = fv, fc
				}
			}
			if v > 0 {
				add(holdCard{card: card, cost: cost, kind: holdShield, value: v, chance: c})
			}
		case len(spellTargets(card, cp)) == 0 && castPurpose(card, cp).drawsAny():
			// #6770: its cards come in the end step before the bot's
			// turn (Config.EndStepDrawRoom), and #6593: the end step's
			// cast is worth more than this main phase's
			// (Config.EndStepDrawEdge).
			//
			// The two are one reason (the end step beats this main
			// phase), so the hold takes the larger, not their sum: summed
			// they held Pull from Tomorrow for 5 of 8 mana over two
			// cheap draws and Mana Drain (judged-0dcc07de-1350-s3).
			if v := p.endStepDrawValue(st, m, vals[i]); v > p.cfg.PassThreshold {
				add(holdCard{card: card, cost: cost, kind: holdSure, value: p.endStepEdge(v, vals[i]), edgeless: v, chance: 1})
			}
			// #6770: and an X draw is held at its smaller X values too,
			// as drawLadder holds it, so the reserve can leave room for
			// development (Config.EndStepDrawRoom with EndStepDrawLadder).
			if p.cfg.EndStepDrawRoom && p.cfg.EndStepDrawLadder {
				for _, r := range p.drawRungs(st, m, card, cp, cost) {
					add(holdCard{card: card, cost: r.cost, kind: holdSure, value: p.endStepEdge(r.value, r.plain), edgeless: r.value, chance: 1, rung: true})
				}
			}
		}
	}
	// Counterspells, which have no cast on offer with an empty stack.
	if st.seat != nil {
		for i := range st.seat.Hand.Cards {
			c := &st.seat.Hand.Cards[i]
			if p.cfg.HoldAttackBounce && c.ManaCost != "" && isAttackBounce(c) {
				// #6770: Aetherize (attack_bounce_hold.go).
				v, chance := p.attackBounceHoldValue(st)
				if bv, bc := p.attackBounceBoardValue(st); bv*bc > v*chance {
					// #6770: or the board it returns, whoever that
					// board attacks.
					v, chance = bv, bc
				}
				if v > 0 {
					cost := st.heldManaCost(c)
					cost.admits = st.castAdmits(c, "hand", 0, 0)
					add(holdCard{card: c, cost: cost, kind: holdShield, value: v, chance: chance})
				}
				continue
			}
			if c.CantCast != "" && c.ManaCost != "" && isType(c, "instant") && c.Modes == nil && p.halfLifeFog(c, castParams{}) {
				// #6770: Take the Bait, castable only in combat on an
				// opponent's turn (half_life_fog.go).
				if v, chance := p.halfLifeFogHold(st); v > 0 {
					cost := st.heldManaCost(c)
					cost.admits = st.castAdmits(c, "hand", 0, 0)
					add(holdCard{card: c, cost: cost, kind: holdShield, value: v, chance: chance})
				}
				continue
			}
			if c.TargetMode != "stack_spell" || !isType(c, "instant") || c.ManaCost == "" {
				continue
			}
			chance := p.counterHoldChance(st)
			v := holdCounterShare*p.cfg.CounterValue - st.w.Hand
			if gv, gc, ok := p.killGuard(st); ok {
				// #6770: it guards next turn's kill (kill_guard.go).
				v, chance = max(v, gv), max(chance, gc)
			}
			if gv, gc, ok := p.lifeGuard(st); ok {
				// #6770: it guards the bot's life against a creature
				// whose enter payoffs kill it (life_guard.go).
				v, chance = max(v, gv), max(chance, gc)
			}
			if gv, gc, ok := p.signatureGuard(st); ok {
				// #10179: against an opponent's signature Overrun
				// (signature_guard.go).
				v, chance = max(v, gv), max(chance, gc)
			}
			if chance <= 0 || v <= 0 {
				continue
			}
			// #8517 (holdup_gas.go): priced by the bot's own next draws.
			v *= p.counterGasFactor(st)
			cost := st.heldManaCost(c)
			cost.admits = st.castAdmits(c, "hand", 0, 0)
			add(holdCard{card: c, cost: cost, kind: holdCounter, value: v, chance: chance})
		}
	}
	// #7164: a forced attack kept for an opponent's turn.
	for _, h := range p.forcedAttackHolds(st) {
		add(h)
	}
	return out
}

// drawsAny reports whether a purpose puts cards into its controller's
// hand.
func (ps purposeSet) drawsAny() bool {
	return ps.draws > 0 || ps.drawsX || ps.drawsCounted != "" || ps.pileSplit > 1
}

// counterHoldChance is the chance an opponent casts a spell worth
// countering before the bot's next turn.
func (p *Policy) counterHoldChance(st *state) float64 {
	miss := 1.0
	for _, o := range st.opps {
		if o.Hand > 0 {
			miss *= holdCounterMiss
		}
	}
	return 1 - miss
}

// shieldHoldValue is what a shield in hand is expected to save before the
// bot's next turn, as a value when it is cast and the chance it is: a
// wipe of the bot's nonland permanents, and a lethal attack.
func (p *Policy) shieldHoldValue(st *state) (float64, float64) {
	var board float64
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && !isLand(c) {
			board += st.permanentValue(c)
		}
	}
	wipe, lethal := 0.0, 0.0
	for _, o := range st.opps {
		if p.cfg.ShieldHoldReadsSeenWipe {
			// #9262 (seen_wipe.go): a wipe seen in that hand.
			wipe = max(wipe, st.seenWipeHoldChance(o))
			continue
		}
		if o.Hand >= holdWipeHand {
			wipe = holdWipeChance
		}
	}
	if p.heldLethalReach(st) {
		lethal = holdLethalChance
	}
	saved := wipe*board + lethal*shieldLethalSave
	chance := wipe + lethal
	if chance <= 0 || saved <= 0 {
		return 0, 0
	}
	return saved/chance - st.w.Hand, chance
}

// removalHoldPick is the creature a held removal cast picks: its one card
// target, or "" for a cast with several picks or none, and for a damage
// pick, which is priced by whether it kills this pick and may kill no
// bigger one later (keep_answers.go's reading): early burn is not worth
// a turn's development held up.
func removalHoldPick(card *protocol.CardView, cp castParams) string {
	ts := spellTargets(card, cp)
	if len(ts) != 1 || ts[0].Kind != "card" {
		return ""
	}
	if e := castEntryFor(card, cp, ts[0]); e != nil && (e.Damage > 0 || e.DamageIsX || e.DamagePerTapped > 0) {
		return ""
	}
	return ts[0].ID
}

// castPicks reports whether move m is a cast with a card target id.
func castPicks(m legal.Move, id string) bool {
	if m.Kind != legal.KindCast {
		return false
	}
	for _, t := range decode[castParams](m.Params).Targets {
		if t.Kind == "card" && t.ID == id {
			return true
		}
	}
	return false
}
