package game

import (
	"sort"
	"strings"

	"github.com/google/uuid"
)

// autotap_held.go — #6857 and #6858: the payment as a whole, against the
// cards the player still holds.
//
// The planner ranks sources one at a time. The generic recruit's colour
// hold (#3604, #6704, #6777) asks, colour by colour, whether the sources
// left could still make what one held card prints, so it misses a card
// that needs two colours from two different sources (Terminate's {B}{R}
// with a Mountain and a Talisman of Indulgence left), the coloured pass
// pays a hybrid with whichever colour it meets first (Boros Reckoner's
// {R/W} with the Plains Seal of Cleansing needs), and a land the player
// can still play this turn is counted as mana but not as a source of its
// colour, so a utility rock is tapped to keep back a Plains the land drop
// would have replaced (#6858).
//
// #6933: the check also runs when the plan makes more mana than the
// cost asks for (overshoots), with no held card at stake: Sol Ring tapped
// for a lone {1} floats a {C} that empties at the end of the step, where
// two lands would have paid in full and left the Sol Ring's two.
//
// So once the planner has a plan, keepHeldCardsLocked asks the question a
// player paying by hand asks: after this payment, which of the cards I
// hold could I still pay for? It tries the plans the planner finds with
// one more of the planned permanents left out, and takes one that
//
//  1. leaves more held cards payable, or as many while tapping fewer
//     utility lands, rocks and mana creatures (#6690's Keep), or as many
//     of both while leaving more mana to make (manaLeftAfter, #6933),
//     or as much while leaving more untapped sources of a colour a held
//     card needs; and
//  2. spends nothing the first plan did not: no more Treasures, cards,
//     life, energy or once-a-turn abilities (dearSource), no more sources
//     than it taps, no frozen source it did not tap, no fewer of the
//     sources the spell asks for (the wish, #1212), and no worse riders.
//     The one exception (#7038, the owner's decision of 2026-12-22): a
//     plan that leaves more held cards payable may tap one source more
//     (oneMoreTapLocked).
//
// "Payable" is the planner's own answer for what the held card would cost
// now (#7677, heldCostLocked) from the sources this payment leaves, a Signet funded from the others
// among them (#6858), the floating pool aside (but see heldScore's
// floatPayable, #7905), with one
// land from hand played first while the player has a land drop left. A
// held card is a card in hand or in the command zone whose cost prints a
// colour or a {C} (#6938), other than the spell being paid for.
//
// ORDERING ONLY, the bound every planner preference has (#1212): the
// alternatives are plans of the same cost from the same candidates, a
// caller's locks and exclusions stay excluded, and a plan that changed is
// carried out on a clone first (planFundsLocked), so a payment that was
// funded stays funded. A payment that is asked only whether it can be
// made (the enumerator's affordability probe) skips it: the answer is
// the same.

// heldSearchCap bounds the alternative plans one payment tries.
const heldSearchCap = 24

// heldCard is one card the player holds, as the check reads it.
type heldCard struct {
	// card and zone say which card this is, for the restricted mana that
	// may pay for it (#7676, restrictedWish).
	card uuid.UUID
	zone ZoneKind

	cost ParsedCost
	// alts is what the card's other faces cost, each one it may be cast
	// as from its zone right now (tap53, #8345): an adventure's
	// instant half, a split card's right half, a modal DFC's spell back
	// face, a prototype's inset. The card stays castable when any of
	// them is payable (heldJudge.payable). Nil for a single-faced card,
	// an ability, and a card cast from the graveyard or exile.
	alts []ParsedCost
	// xs is the X symbols each face prints, cost's first and then alts'
	// (tap119, #10165). cost and alts are weighed at X as zero, which is
	// right for the sources a plan keeps, since X is chosen at the cast.
	// The float credit (#7905) reads it: mana left floating for an X
	// spell at X as zero is a cast that does nothing.
	xs     []int
	colors [5]bool
	// tapSelf is the permanent a held ability's cost taps (tap24): it
	// must stay untapped, and it can't pay toward its own cost. Nil for a
	// card in hand or the command zone, and for an ability with no {T}.
	tapSelf uuid.UUID
	// abilitySource and abilityIndex name a held ability's row (tap50,
	// #8226): its permanent and its index among that permanent's
	// activated abilities, so restricted mana that may pay the ability
	// is planned for it (heldJudge.abilityWish). Nil for a card.
	abilitySource uuid.UUID
	abilityIndex  int
	// now reports whether the card could be cast (or the ability
	// activated) in the current step, before the mana pool empties (CR
	// 500.4): the mana a payment leaves floating counts toward it
	// (#7905, heldNowLocked).
	now bool
}

// heldCardsFor is the cards whose castability a payment by `controller`
// is judged against: every nonland card in hand or the command zone with
// a printed mana cost that prints a colour or another pip only some
// sources pay ({C}, {S}; #6938), or generic mana alone that an untapped
// source's restricted mana may pay for (tap44, #8122), other than `paid`.
// tap24 (#7557): and the payer's own activated abilities on the
// battlefield that print such a pip (heldAbilitiesFor). tap85: and a
// land's channel ability in hand, once no land drop is open
// (heldHandLandAbilitiesFor).
func heldCardsFor(g *Game, controller, paid uuid.UUID) []heldCard {
	p := g.playerByIDLocked(controller)
	if p == nil {
		return nil
	}
	var out []heldCard
	// tap41: each held card at what it costs once `paid` is cast.
	pricer := g.newHeldPricerLocked(controller, paid)
	defer pricer.close()
	restricted := heldRestricted{g: g, controller: controller, paid: paid}
	add := func(z *Zone) {
		if z == nil {
			return
		}
		offHand := z.Kind == ZoneGraveyard || z.Kind == ZoneExile
		for _, c := range z.Cards {
			if c.IsLand() || (paid != uuid.Nil && c.InstanceID == paid) {
				continue
			}
			if offHand {
				// tap47 (#ISSUEA): flashback, escape, a foretold card.
				if !g.heldOffHandOpenLocked(controller, &c, z.Kind) {
					continue
				}
			} else if c.ManaCost == "" || g.heldSignatureShutLocked(controller, paid, &c) {
				continue // tap67 (#8600): a signature spell with no Oathbreaker out
			}
			// tap53 (#8345): the card's other faces, each at its own price
			// and its own timing.
			var alts []ParsedCost
			var altXs []int
			altsNow := false
			if !offHand {
				alts, altXs, altsNow = g.heldOtherFacesLocked(controller, &c, z.Kind)
			}
			h := heldCard{card: c.InstanceID, zone: z.Kind}
			front := g.heldCastableLocked(controller, &c, z.Kind) // #7678: not before the player's permanents untap
			if front {
				if parsed, ok := pricer.cost(&c, z.Kind); ok {
					h.cost = parsed.unfolded()
					h.xs = append(h.xs, h.cost.XSlots)
					h.cost.XSlots = 0
					h.now = g.heldNowLocked(controller, &c, z.Kind)
				} else {
					front = false
				}
			}
			if !front {
				if len(alts) == 0 {
					continue
				}
				h.cost, alts = alts[0], alts[1:]
			}
			h.alts = alts
			if len(h.xs) == 0 && len(altXs) > 0 {
				h.xs, altXs = altXs[:1], altXs[1:]
			}
			h.xs = append(h.xs, altXs...)
			h.now = h.now || altsNow
			pips := false
			for _, cost := range append([]ParsedCost{h.cost}, h.alts...) {
				pips = pips || len(cost.Required) > 0 || (cost.Generic > 0 && restricted.admits(c, z.Kind))
				for _, r := range cost.Required {
					for _, opt := range r.Options {
						if k := strings.Index("WUBRG", opt); len(opt) == 1 && k >= 0 {
							h.colors[k] = true
						}
					}
				}
			}
			// #6938: any pip a particular source must pay counts, a
			// colourless {C} (Eldritch Immunity) as much as a colour.
			// Only a cost of generic mana alone is indifferent to which
			// sources are left, unless restricted mana may pay for it
			// (tap44, heldRestricted).
			if pips {
				out = append(out, h)
			}
		}
	}
	add(p.Hand)
	add(p.Command)
	for _, z := range g.heldOffHandZones(p) {
		add(z)
	}
	out = append(out, heldHandLandAbilitiesFor(g, controller)...) // tap85: a channel land
	return append(out, heldAbilitiesFor(g, controller)...)
}

// landDropColors is the mana each land in `controller`'s hand could make,
// when they may still play a land this turn (nil otherwise).
// tap30 (#7767): only a land that could tap for it this turn. A land
// whose own entry is always tapped (Barren Moor, a guildgate) is left
// out, and so is one that would be a summoning-sick creature (Dryad
// Arbor, CR 302.6). tap56: a conditional entry (a checkland, a
// fastland, a slowland, a battle land, a bond land, a reveal land) is
// read against the board (landEntersTappedNowLocked); a shockland's life
// still counts as paid.
func landDropColors(g *Game, controller uuid.UUID) [][]string {
	return landDropColorsExcept(g, controller, nil)
}

// landDropColorsExcept is landDropColors less each land in hand that
// `skip` names (nil skips none): tap98, a land a retrace cost discards
// is no land drop.
func landDropColorsExcept(g *Game, controller uuid.UUID, skip func(uuid.UUID) bool) [][]string {
	p := g.playerByIDLocked(controller)
	// tap67 (#8599): at a shared-team-turns table the teammate is active
	// too, with a land drop of their own (CR 805.4a, 805.4c).
	if p == nil || p.Hand == nil || !g.IsActiveTeamPlayerLocked(controller) || g.LandDropsRemainingLocked(controller) <= 0 {
		return nil
	}
	var out [][]string
	for _, c := range p.Hand.Cards {
		if c.IsLand() && (skip == nil || !skip(c.InstanceID)) && landTapsTheTurnItIsPlayedLocked(g, c, controller) {
			if made := landDropMadeLocked(g, c); len(made) > 0 {
				out = append(out, made)
			}
		}
	}
	return out
}

// landTapsTheTurnItIsPlayedLocked reports whether land `c`, played from
// hand by `controller` now, could tap for mana this turn: it doesn't
// enter tapped on this board, and it isn't a creature that summoning sickness
// stops tapping.
func landTapsTheTurnItIsPlayedLocked(g *Game, c Card, controller uuid.UUID) bool {
	if landEntersTappedNowLocked(g, &c, controller) {
		return false
	}
	c.Controller = controller
	c.SummonedThisTurn = true
	return !g.ActivationSummoningSickLocked(&c, controller)
}

// landDropMadeLocked is the mana land `c` in hand could make on its own
// once played. tap30 (#7770): a filter land's ability that costs mana
// (Mystic Gate's {W/U}, Darkwater Catacombs' {1}) needs another source,
// and the check strikes one pip per land, so only its free abilities
// count: Mystic Gate makes {C}, Darkwater Catacombs nothing. A land with
// no such ability, or a free ability whose output is computed, reads
// ProducibleManaLocked as before.
func landDropMadeLocked(g *Game, c Card) []string {
	abilities := ManaAbilitiesForCard(c)
	costed := false
	for i := range abilities {
		if abilities[i].ManaCost != "" {
			costed = true
		}
	}
	if !costed {
		return g.ProducibleManaLocked(c)
	}
	seen := map[string]bool{}
	for i := range abilities {
		ab := &abilities[i]
		if ab.ManaCost != "" {
			continue
		}
		if ab.ProducedFunc != nil || ab.ProducedForPaid != nil || ab.DerivesFromOtherSources {
			return g.ProducibleManaLocked(c)
		}
		slots, err := ParseProducedMana(ab.Produced)
		if err != nil {
			return g.ProducibleManaLocked(c)
		}
		for _, slot := range slots {
			for _, opt := range slot.Options {
				seen[opt] = true
			}
		}
	}
	var out []string
	for _, m := range []string{"W", "U", "B", "R", "G", "C"} {
		if seen[m] {
			out = append(out, m)
		}
	}
	return out
}

// heldJudge answers "could this held card still be paid for?" for one
// payment, caching nothing across payments.
type heldJudge struct {
	g          *Game
	controller uuid.UUID
	// wish is the payment's own wish, asked how much of a plan's coloured
	// mana the spell can use (readsUsed, #7330). Nil in a test that judges
	// no colour reader.
	wish  *autoTapWish
	held  []heldCard
	lands [][]string
	base  map[uuid.UUID]bool
	// solves counts the planner runs of the plan being judged, against
	// payable's cap. judge starts it afresh for every plan (tap11,
	// #7144): kept across the judge's life, the first plan judged on a
	// board of many held cards and many lands in hand spent all of it,
	// and every alternative after it read no held card payable, so none
	// could score better than the plan it was weighed against.
	solves int
	// sources is the source memo every solve gathers through
	// (ManaSourceMemo, #6736). A solve's wish is neutral, so its gather
	// is the board's sources less the solve's exclusions: one walk of the
	// battlefield per payment instead of one per solve. Nothing writes
	// the game while a payment is planned, so the kept gather stays
	// current for the judge's life.
	sources *ManaSourceMemo
	// tapped is the permanents the plan being judged only taps: their
	// tapless rows are sources after it (a Ramos artifact's sacrifice,
	// #7326).
	tapped map[uuid.UUID]bool
	// paid is the cost the payment being judged pays, when its caller
	// names it: judge then reads what each plan leaves floating (#7905).
	// Nil counts no floating mana, as before.
	paid *ParsedCost
	// float is the mana the plan being judged leaves floating
	// (floatAfter), one entry of options per mana. A held card the player
	// could cast in this step (heldCard.now) may spend it.
	float [][]string
	// useFloat is set while judge counts the held cards a second time,
	// with float spent (heldScore.floatPayable).
	useFloat bool
	// painless is set while judge counts the payable held cards a third
	// time, with no life to spend (heldScore.painless, tap48).
	painless bool
	// reserved is, by index into held, the held cards the payment's
	// locked sources pay for on their own (tap105, #9973, reservedHeld),
	// worked out on first ask.
	reserved     []bool
	reservedRead bool
}

// solveWish is the neutral wish a solve plans under, reading the memo.
func (j *heldJudge) solveWish() *autoTapWish {
	w := &autoTapWish{sources: j.sources, tapped: j.tapped, painless: j.painless}
	if j.wish != nil {
		w.needs = j.wish.needs
	}
	return w
}

// payable reports whether `h` could be paid for from the sources not in
// `out`, with a land from hand played first when the player may.
func (j *heldJudge) payable(h heldCard, out map[uuid.UUID]bool) bool {
	if j.solves >= heldSearchCap*8 {
		return false
	}
	if h.tapSelf != uuid.Nil {
		// tap24: an ability whose cost taps its source is lost when the
		// plan taps that source, and the source pays nothing toward it.
		if out[h.tapSelf] {
			return false
		}
		widened := make(map[uuid.UUID]bool, len(out)+1)
		for id := range out {
			widened[id] = true
		}
		widened[h.tapSelf] = true
		out = widened
	}
	solve := func(c ParsedCost) bool {
		j.solves++
		var wish *autoTapWish
		// #8623: each neutral solve below is kept for the pass.
		plain := j.remember(heldSolvePlain, c, out, func() heldSolve {
			wish = j.solveWish()
			_, ok := j.g.autoTapWishedLocked(j.controller, c, 0, out, wish)
			return heldSolve{ok: ok, pairs: wish.pairs}
		})
		if plain.ok {
			return true
		}
		// #7676: and a source of mana that only some spells may spend, when
		// this card is one of them.
		if cast := j.restrictedWish(h); cast != nil {
			if j.painless {
				// the cached cast wish is shared: ask a copy.
				w := *cast
				w.painless = true
				cast = &w
			}
			j.solves++
			if _, ok := j.g.autoTapWishedLocked(j.controller, c, 0, out, cast); ok {
				return true
			}
		}
		// #6858: a Signet or another source whose ability costs mana is
		// a source left too, funded from the others, as the payment
		// itself would fund it (autotap_costed.go). The pool floating
		// before the payment is the payment's, so it pays nothing here;
		// what the payment leaves floating is struck from the cost
		// before the solve (lessFloat, #7905).
		p := j.g.playerByIDLocked(j.controller)
		if p == nil {
			return false
		}
		j.solves++
		if j.remember(heldSolveCheapCosted, c, out, func() heldSolve {
			_, ok := j.g.autoTapCostedPooledLocked(p, nil, c, 0, out, j.solveWish(), cheapSource)
			return heldSolve{ok: ok}
		}).ok {
			return true
		}
		// tap16 (#7292): the payment's own costed fallback
		// (autoTapCostedLocked) takes every candidate, so a filter
		// land's chain beside City of Brass pays there. The judge asks
		// the same, after the cheap candidates and only when a dear one
		// is left to widen to.
		if j.dearLeft(out) {
			j.solves++
			if j.remember(heldSolveCosted, c, out, func() heldSolve {
				_, ok := j.g.autoTapCostedPooledLocked(p, nil, c, 0, out, j.solveWish(), nil)
				return heldSolve{ok: ok}
			}).ok {
				return true
			}
		}
		// #7326: and the payment's last resort, a Ramos artifact's tap and
		// sacrifice together. Free on a board with no such permanent.
		if !plain.pairs {
			return false
		}
		if wish == nil {
			wish = j.solveWish()
			wish.pairs = true
		}
		j.solves++
		_, _, ok := j.g.autoTapPairedLocked(j.controller, pairedAsk{shorts: []ParsedCost{c}, p: p, cost: c, probe: true}, out, wish)
		return ok
	}
	// tap53 (#8345): any face the card may be cast as.
	faces := append([]ParsedCost{h.cost}, h.alts...)
	costs := faces
	if h.now && j.useFloat && len(j.float) > 0 {
		// #7905 (owner decision, 2026-12-24): the mana this payment
		// leaves floating pays toward a held card the player could cast
		// before the step ends (CR 500.4).
		// tap119 (#10165): an X spell at X as one, so a plan does not
		// tap one more land to float a {G} that casts Heaven // Earth's
		// Heaven for X = 0.
		costs = append([]ParsedCost(nil), faces...)
		for i, face := range faces {
			if i < len(h.xs) {
				face.Generic += h.xs[i]
			}
			costs = append(costs, lessFloat(face, j.float)...)
		}
	}
	for _, cost := range costs {
		if cost.Generic == 0 && len(cost.Required) == 0 {
			return true
		}
		if solve(cost) {
			return true
		}
		for _, made := range j.lands {
			if c, ok := lessOneSymbol(cost, made); ok && solve(c) {
				return true
			}
			for _, c := range lessEachColoredSymbol(cost, made) {
				if solve(c) {
					return true
				}
			}
		}
	}
	return false
}

// heldTogetherCap bounds the held cards the joint check (together) adds
// up: past it, the cards a payment leaves castable at once are rarely
// the question, and each one costs a solve of every payment weighed.
const heldTogetherCap = 4

// together is how many of the held cards in `alone` (each payable on its
// own from the sources not in `out`) could be paid for one after another
// from those sources (tap34, #7880). The cards are added cheapest first,
// each kept when the sum of the costs so far is still payable, so one
// land from hand is counted once for all of them. An ability whose cost
// taps its source (tapSelf) counts on its own only. With fewer than two
// such cards it is the count itself, and no solve is spent.
func (j *heldJudge) together(alone []heldCard, out map[uuid.UUID]bool) int {
	var cards []heldCard
	n := 0
	for _, h := range alone {
		if h.tapSelf != uuid.Nil {
			n++
			continue
		}
		cards = append(cards, h)
	}
	if len(cards) < 2 {
		return n + len(cards)
	}
	sort.SliceStable(cards, func(a, b int) bool { return cards[a].cost.ManaValue() < cards[b].cost.ManaValue() })
	sum := cards[0]
	sum.cost.Required = append([]ColorRequirement(nil), sum.cost.Required...)
	// A sum is of the costs counted, not of any other face (tap53).
	sum.alts = nil
	n++
	for i, h := range cards[1:] {
		if i+1 >= heldTogetherCap {
			break
		}
		next := sum
		next.now = sum.now && h.now
		next.cost.Generic += h.cost.Generic
		next.cost.Required = append(append([]ColorRequirement(nil), sum.cost.Required...), h.cost.Required...)
		for k, ok := range h.colors {
			next.colors[k] = next.colors[k] || ok
		}
		if j.payable(next, out) {
			sum = next
			n++
		}
	}
	return n
}

// dearLeft reports whether a dear candidate (dearSource), ordinary or
// costed, is among the sources not in `out`: the widened costed solve of
// payable (#7292) can find nothing the cheap one did not otherwise.
func (j *heldJudge) dearLeft(out map[uuid.UUID]bool) bool {
	return j.remember(heldSolveDearLeft, ParsedCost{}, out, func() heldSolve {
		return heldSolve{ok: j.dearLeftUncached(out)}
	}).ok
}

func (j *heldJudge) dearLeftUncached(out map[uuid.UUID]bool) bool {
	for _, costed := range []bool{false, true} {
		for _, s := range gatherSources(j.g, j.controller, out, j.solveWish(), costed) {
			if dearSource(s) {
				return true
			}
		}
	}
	return false
}

// lessOneSymbol is `cost` with one generic mana paid by a land that makes
// mana at all.
func lessOneSymbol(cost ParsedCost, made []string) (ParsedCost, bool) {
	if cost.Generic == 0 || len(made) == 0 {
		return cost, false
	}
	cost.Generic--
	return cost, true
}

// lessEachColoredSymbol is `cost` with one coloured symbol a land making
// `made` could pay struck, once for each such symbol of a distinct kind.
func lessEachColoredSymbol(cost ParsedCost, made []string) []ParsedCost {
	var out []ParsedCost
	seen := map[string]bool{}
	for i, r := range cost.Required {
		key := strings.Join(r.Options, "/")
		if seen[key] {
			continue
		}
		paid := false
		for _, opt := range r.Options {
			for _, m := range made {
				if opt == m {
					paid = true
				}
			}
		}
		if !paid {
			continue
		}
		seen[key] = true
		c := cost
		c.Required = append(append([]ColorRequirement(nil), cost.Required[:i]...), cost.Required[i+1:]...)
		out = append(out, c)
	}
	return out
}

// heldScore is how a plan leaves the player, best first in the order the
// fields are compared.
type heldScore struct {
	payable int // held cards still payable
	// together is how many of them could be paid for one after another
	// from the same sources (heldTogetherCap, tap34 #7880): Lightning
	// Bolt and Shock are each payable from a lone Mountain, but only
	// one of them is.
	together int
	// floatPayable and floatTogether are payable and together counted
	// again with the mana the plan leaves floating spent on the held
	// cards the player could cast before the step ends (#7905, owner
	// decision of 2026-12-24). They come after the counts from untapped
	// sources: a plan that keeps a card payable from its lands, which
	// stay for a later step, is never traded for one that keeps it
	// payable only from mana that empties with this step.
	floatPayable  int
	floatTogether int
	// afterPayable and afterTogether are payable and together counted
	// again at the costs the held cards would have once the permanent
	// spell being paid for resolves (heldResolvedCostsFor, tap41): Emry,
	// Lurker of the Loch at {U} once Foundry Inspector is out. They come
	// after every count at today's costs, so they only break a tie, and
	// they are zero for a payment no such spell is paid with.
	afterPayable  int
	afterTogether int
	keep          int // Keep sources tapped (fewer is better)
	// painless is how many of the payable held cards the sources left
	// could still pay for without life (tap48 #8184, heldPainlessCount).
	// It ranks after every count of what stays payable, so no held card
	// is stranded to save a point of life, and after keep: a utility land
	// or a mana creature is not tapped now to spare life on a held card
	// that may never be cast.
	painless int
	// free is how many of the payable held cards the sources left could
	// still pay for with neither life nor a source the payment sacrifices
	// (tap65 #8556, heldFreeCount). It ranks just after painless, so it
	// only breaks a tie there: a held card left only to a Treasure.
	free int
	// faces is how many faces of the held cards that have more than one
	// are payable, each face counted (tap53, #8345): Fire // Ice
	// payable as Fire and as Ice counts 2. Zero when none has more.
	faces int
	// counters is how many counters the plan's rows remove from their
	// sources (#8484: a Vivid land's charge counter). keep counts
	// such a row and a mana creature's tap alike, so without this key
	// left decided between them: a creature that makes two mana (Birds of
	// Paradise under Llanowar) stayed untapped and the counter, which no
	// later turn gets back, paid. It ranks below every held-card key, so
	// a counter is still spent where a held card needs the creature.
	counters int
	// locked is how many held cards the sources left could pay for with
	// the caller's locked sources counted too (tap105, #9973,
	// heldJudge.lockedPayable). A lock reserves its sources for the
	// plan's next cast, so every count above leaves them out; this one
	// only breaks a tie between plans that leave the reserve as payable,
	// in favour of the one that keeps the held card castable in its
	// place. Zero for a payment with no locks.
	locked int
	// lockedBoard is locked counted with no land drop (tap108, #10045):
	// Rites of Flourishing kept payable beside the locks by Cinder Glade
	// rather than by City of Brass in hand. Equal to locked with no land
	// to play.
	lockedBoard int
	left        int // mana the untapped sources can still make (#6933)
	// restricted is the mana the untapped sources could add only to some
	// spells (Ancient Ziggurat's, tap17 #7325): it breaks a tie in left.
	restricted int
	// demand is the untapped sources of each colour, each colour counted
	// up to the pips of it the held cards print between them (tap43,
	// #8106). It ranks before coverage: with a held commander that prints
	// {U}{B}{R}, every Grixis land is a source of a needed colour, so
	// coverage is the same whichever two of them pay a {2}, and the climb
	// never left out the two blue-black lands that keep three red for a
	// held Lightning Bolt and {R}{R}.
	demand   int
	coverage int // untapped sources of a colour a held card needs
	colours  int // colours of the deck the untapped plain sources make (follow4, #7248; tap68, #8559)
}

func (a heldScore) better(b heldScore) bool {
	if a.payable != b.payable {
		return a.payable > b.payable
	}
	if a.together != b.together {
		return a.together > b.together
	}
	if a.floatPayable != b.floatPayable {
		return a.floatPayable > b.floatPayable
	}
	if a.floatTogether != b.floatTogether {
		return a.floatTogether > b.floatTogether
	}
	if a.afterPayable != b.afterPayable {
		return a.afterPayable > b.afterPayable
	}
	if a.afterTogether != b.afterTogether {
		return a.afterTogether > b.afterTogether
	}
	if a.keep != b.keep {
		return a.keep < b.keep
	}
	if a.painless != b.painless {
		return a.painless > b.painless
	}
	if a.free != b.free {
		return a.free > b.free
	}
	if a.faces != b.faces {
		return a.faces > b.faces
	}
	if a.counters != b.counters {
		return a.counters < b.counters
	}
	if a.locked != b.locked {
		return a.locked > b.locked
	}
	if a.lockedBoard != b.lockedBoard {
		return a.lockedBoard > b.lockedBoard
	}
	if a.left != b.left {
		return a.left > b.left
	}
	if a.restricted != b.restricted {
		return a.restricted > b.restricted
	}
	if a.demand != b.demand {
		return a.demand > b.demand
	}
	if a.coverage != b.coverage {
		return a.coverage > b.coverage
	}
	return a.colours > b.colours
}

// heldThrift is what a plan spends besides its taps, for rule 2 above.
//
// tap114 (#10124): gone counts the dear sources a payment uses up (a
// Treasure, a card out of hand, a once-a-turn use, a rider on the
// table: dearSource less life and energy), apart from dear, which counts
// a painful Talisman as one too. With dear alone a swap could crack a
// Treasure in place of a point of life (both plans dear 2, the swap pain
// 1 less), where the planner ranks life above a sacrifice
// (sortTapSources) and rule 2 says no more Treasures.
type heldThrift struct {
	dear, gone, pain, energy, frozen, wanted, reads, rider, taps int
	// sacs is the permanents the plan sacrifices (tapSource.Sacrifices:
	// a Treasure, a Gold, an Eldrazi Spawn). tap131: gone counts a
	// creature's granted mana (ADR 0093's last-resort tier) as used up,
	// though the creature untaps, so a retry traded a Saproling's {G} for
	// a cracked Treasure as no dearer. A plan sacrifices no more than the
	// plan it replaces.
	sacs int
}

// goneSource reports whether paying with the candidate uses it up or
// spends what no later untap step gives back: dearSource without the
// life and energy tiers, which heldThrift counts on their own.
func goneSource(s tapSource) bool {
	return s.lastResort() || s.LeavesHand || s.FreeOncePerTurn || s.Table
}

// noDearerThan reports whether a plan spending `a` spends nothing `b`
// does not.
func (a heldThrift) noDearerThan(b heldThrift) bool {
	return a.dear <= b.dear && a.gone <= b.gone && a.sacs <= b.sacs && a.pain <= b.pain && a.energy <= b.energy &&
		a.frozen <= b.frozen && a.wanted >= b.wanted && a.reads >= b.reads &&
		a.rider <= b.rider && a.taps <= b.taps
}

// sourceFor is the gathered candidate an entry of a plan books.
func sourceFor(sources []tapSource, e plannedTap) (tapSource, bool) {
	for _, s := range sources {
		if s.CardID == e.CardID && s.Ref == e.Ref {
			return s, true
		}
	}
	for _, s := range sources {
		if s.CardID == e.CardID {
			return s, true
		}
	}
	return tapSource{}, false
}

// judge scores `plan` and what it spends.
func (j *heldJudge) judge(plan tapPlan, sources []tapSource) (heldScore, heldThrift) {
	j.solves = 0
	var t heldThrift
	var sc heldScore
	var read []tapSource
	bigDear := 0
	out := make(map[uuid.UUID]bool, len(j.base)+len(plan))
	for id := range j.base {
		out[id] = true
	}
	for _, e := range plan {
		out[e.CardID] = true
		t.taps++
		s, ok := sourceFor(sources, e)
		if !ok {
			continue
		}
		if dearSource(s) {
			t.dear++
			if len(s.Slots) > 1 {
				bigDear++
			}
		}
		if goneSource(s) {
			t.gone++
		}
		if s.Sacrifices {
			t.sacs++
		}
		t.pain += s.Pain
		t.energy += s.Energy
		if s.Frozen {
			t.frozen++
		}
		if s.Wanted {
			t.wanted++
		}
		if s.ReadsColor {
			read = append(read, s)
		}
		t.rider += int(s.RiderRank)
		if s.keepLike() {
			sc.keep++
		}
		if s.SpendsCounter {
			sc.counters++
		}
	}
	// #7326: a permanent the plan only taps keeps its tapless rows, unless
	// the payment spends it some other way.
	j.tapped = tapOnlyPlanned(plan, sources)
	for id := range j.tapped {
		if _, named := j.base[id]; named {
			delete(j.tapped, id)
			continue
		}
		delete(out, id)
	}
	t.reads = j.wish.readsUsed(j.g, j.controller, read)
	j.float = nil
	if j.paid != nil {
		j.float = floatAfter(plan, sources, *j.paid, j.castKeep(), j.castKeepC(), j.poolKeeps())
	}
	// #6933: mana left counts only for a plan that spends nothing dear.
	// A dear source (a Treasure, a costless once-each-turn ability) is a
	// last resort by owner decision (#1621), so a plan is never preferred
	// for leaving an ordinary source untapped by leaning on one harder.
	// #7033: a dear source that makes one mana (Talisman of Impulse's
	// {R}, 1 damage) has no surplus to lean on, so beside it mana left
	// still counts; every comparison also asks heldThrift.noDearerThan,
	// so the alternative spends no more of it.
	if bigDear == 0 {
		sc.left = manaLeftAfter(plan, sources, nil)
		sc.restricted = manaLeftRestricted(plan, sources)
	}
	// tap68 (#8559): last, the colours of the deck the plain sources left
	// untapped make (follow4's tie-break, #7248), so between two plans
	// equal on every key above the climb no longer keeps whichever it met
	// first: Birds of Paradise stays beside a donated Llanowar Elves. Not
	// for a spell that reads the colours spent (converge, #3853): its wish
	// ranks first, and the colours it spreads over are what it wants.
	if len(j.wish.colors()) == 0 && !j.wish.distinct() {
		sc.colours = coloursLeftAfter(plan, sources)
	}
	var need [5]bool
	var pips [5]int
	snowPips := 0
	var alone []heldCard
	reserved := j.reservedHeld(sources)
	for i, h := range j.held {
		// tap105 (#9973): a held card the locks alone pay for is the
		// reserve's, payable whichever plan pays.
		ok := (i < len(reserved) && reserved[i]) || j.payable(h, out)
		if ok {
			sc.payable++
			alone = append(alone, h)
		}
		// tap68 (#8560): a held ability adds no colour demand unless what
		// this plan leaves could pay for it. Castle Ardenvale's {2}{W}{W}
		// beside two Plains kept them back from a {1}{W}{U} and spent
		// the only Forest, though neither payment leaves the ability
		// payable. A card in hand still counts as before.
		if !ok && h.abilitySource != uuid.Nil {
			continue
		}
		for k, ok := range h.colors {
			need[k] = need[k] || ok
		}
		for k, n := range heldColorPips(h) {
			pips[k] += n
		}
		snowPips += snowPipCount(h.cost)
	}
	sc.together = j.together(alone, out)
	// #7905: and counted again with the mana the plan floats spent on the
	// held cards the player could cast in this step.
	sc.floatPayable, sc.floatTogether = sc.payable, sc.together
	if len(j.float) > 0 {
		j.useFloat = true
		var withFloat []heldCard
		for _, h := range j.held {
			if j.payable(h, out) {
				withFloat = append(withFloat, h)
			}
		}
		sc.floatPayable = len(withFloat)
		sc.floatTogether = j.together(withFloat, out)
		j.useFloat = false
	}
	// tap41: and again at the costs once the spell being paid for
	// resolves, when that changes any.
	if post := j.wish.heldAfter(j.g, j.controller); len(post) > 0 {
		var afterAlone []heldCard
		for _, h := range j.held {
			if pc, ok := post[h.card]; ok {
				h.cost = pc
			}
			if j.payable(h, out) {
				sc.afterPayable++
				afterAlone = append(afterAlone, h)
			}
		}
		sc.afterTogether = j.together(afterAlone, out)
	}
	// tap48: last, as it spends the most solves: which of them the
	// sources left pay for without life.
	sc.painless = j.heldPainlessCount(alone, out, sources)
	sc.free = j.heldFreeCount(alone, out, sources, sc.painless)
	sc.faces = j.facesPayable(out)
	sc.locked = j.lockedPayable(out)
	// tap108 (#10045): and again with no land drop.
	sc.lockedBoard = sc.locked
	if len(j.lands) > 0 && sc.locked > 0 {
		sc.lockedBoard = j.withoutLandDrop(func() int { return j.lockedPayable(out) })
	}
	counted := map[uuid.UUID]bool{}
	var makes [5]int
	byColor := map[uuid.UUID][5]bool{}
	snowMakes := 0
	snowSeen := map[uuid.UUID]bool{}
	for _, s := range sources {
		if out[s.CardID] || (s.Taps && j.tapped[s.CardID]) {
			continue
		}
		if s.Snow && snowPips > 1 && !snowSeen[s.CardID] {
			snowSeen[s.CardID] = true
			snowMakes++
		}
		cols := byColor[s.CardID]
		for _, k := range sourceColorIdx(s) {
			if k < 5 && need[k] && !cols[k] {
				cols[k] = true
				makes[k]++
			}
		}
		byColor[s.CardID] = cols
		if counted[s.CardID] {
			continue
		}
		for _, k := range sourceColorIdx(s) {
			if need[k] {
				counted[s.CardID] = true
				sc.coverage++
				break
			}
		}
	}
	for k := range makes {
		sc.demand += min(makes[k], pips[k])
	}
	// tap46: and the untapped snow sources, up to the {S} pips the held
	// cards print (CR 107.4h: only mana from a snow source pays one).
	// With two snow lands beside two basics and a held {S}{S}, leaving
	// out one snow land keeps no more held cards payable, so without
	// this the climb stopped with both snow lands paying a {2}.
	if snowPips > 1 {
		sc.demand += min(snowMakes, snowPips)
	}
	return sc, t
}

// snowPipCount is how many {S} pips `cost` prints.
func snowPipCount(cost ParsedCost) int {
	n := 0
	for _, r := range cost.Required {
		if r.Snow {
			n++
		}
	}
	return n
}

// colorPips is how many pips of each colour `cost` prints that only that
// colour pays (a hybrid or Phyrexian pip has another way to pay it).
func colorPips(cost ParsedCost) [5]int {
	var out [5]int
	for _, r := range cost.Required {
		if len(r.Options) != 1 {
			continue
		}
		if k := strings.Index("WUBRG", r.Options[0]); len(r.Options[0]) == 1 && k >= 0 {
			out[k]++
		}
	}
	return out
}

// keepHeldCardsLocked is the check above: `plan` pays `short` for
// `controller`, and the result is it or a plan of the same cost that
// leaves the player better placed. `excluded` is the payment's own
// exclusion set and `wish` its wish.
//
// Caller must hold g.mu.
func (g *Game) keepHeldCardsLocked(controller uuid.UUID, plan tapPlan, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish) tapPlan {
	if len(plan) == 0 {
		return plan
	}
	held := wish.heldCards(g, controller)
	sources := gatherWishedSources(g, controller, excluded, wish)
	keeps := false
	for _, e := range plan {
		if s, ok := sourceFor(sources, e); ok && s.Keep != keepPlain {
			keeps = true
		}
	}
	over := overshoots(plan, sources, short)
	if len(held) == 0 && !keeps && !over {
		return plan
	}
	j := &heldJudge{g: g, wish: wish, controller: controller, held: held, lands: wish.landDropColors(g, controller), base: excluded,
		sources: heldSourceMemo(g, wish), paid: &short}
	best := plan
	bestScore, bestThrift := j.judge(plan, sources)
	// tap53 (#8345): and, beside a held card with more than one face, as
	// many of its faces payable as the untapped board pays.
	boardFaces := 0
	if heldHasFaces(held) {
		boardFaces, _ = j.boardFaces(sources)
		bestScore, bestThrift = j.judge(plan, sources)
	}
	if bestScore.payable == len(held) && bestScore.together == len(held) && bestScore.painless == len(held) && bestScore.keep == 0 && !over &&
		bestScore.faces >= boardFaces {
		return plan
	}
	firstThrift := bestThrift
	best, bestScore = g.climbHeldLocked(j, controller, short, excluded, wish, sources, best, bestScore,
		func(_ heldScore, th heldThrift) bool { return th.noDearerThan(firstThrift) },
		func(a heldScore, _ heldThrift, b heldScore, _ heldThrift) bool { return a.better(b) })
	// #6954 (ADR 0136's amendment of 2026-12-18, option (a)): a firing
	// spend rider (Path of Ancestry's scry) yields to a held card. When
	// the plan still leaves a held card unpayable, a plan that leaves
	// more of them payable may give up riders the first plan fired; it
	// spends nothing else dearer. Between such plans the one that keeps
	// more riders wins, then the usual order. A plan that leaves as many
	// held cards payable never gives up a rider, so Forger's Foundry with
	// nothing held at stake still pays for its rider.
	if bestScore.payable < len(held) {
		floor := bestScore.payable
		riderless := firstThrift
		riderless.rider = 1 << 30
		best, _ = g.climbHeldLocked(j, controller, short, excluded, wish, sources, best, bestScore,
			func(sc heldScore, th heldThrift) bool { return sc.payable > floor && th.noDearerThan(riderless) },
			func(a heldScore, at heldThrift, b heldScore, bt heldThrift) bool {
				if a.payable != b.payable {
					return a.payable > b.payable
				}
				if at.rider != bt.rider {
					return at.rider < bt.rider
				}
				return a.better(b)
			})
	}
	// #6995, #6996: a plan one swap away. Leaving a permanent out lets the
	// planner split the cost afresh, and it may keep the wrong lands: with
	// Arch of Orazca left out it paid Hakbal's {6}{G}{U} with four Forests
	// and four Islands, which strands Alandra's {U}{U}, so the climb never
	// moved. Swapping one planned permanent for one specific unplanned one
	// (a Forest for Arch of Orazca, a Swamp for the Plains a held Doomed
	// Traveler needs) reaches the plan a player paying by hand would pick.
	if sc, _ := j.judge(best, sources); sc.payable < len(held) || sc.together < sc.payable || sc.painless < sc.payable || sc.keep > 0 || sc.faces < boardFaces {
		best = g.swapHeldLocked(controller, short, excluded, wish, held, sources, best, firstThrift)
	}
	// tap59 (#8443): and a plan two swaps away, when a held card the
	// untapped board could pay for is still stranded.
	best = g.swapTwoHeldLocked(j, controller, short, excluded, wish, sources, best, firstThrift)
	best = g.keepBlindHeldLocked(j, controller, short, excluded, wish, held, sources, best, firstThrift)
	// tap66 (#8566): a {2/R} pip paid as {2} by lands a held card can spare.
	best = g.twobridHeldLocked(j, controller, short, excluded, wish, sources, best, firstThrift)
	best = g.oneMoreTapLocked(j, controller, short, excluded, wish, sources, best, firstThrift)
	// tap74 (#8734): and one more tap that floats a spare mana for a held card.
	best = g.floatOneMoreLocked(j, controller, short, excluded, wish, sources, best, firstThrift)
	// #10302: and one Eldrazi Spawn or Scion sacrificed for a held card,
	// when it isn't needed as a blocker.
	best = g.spawnForHeldLocked(j, controller, short, excluded, wish, sources, best, firstThrift)
	return g.trimOvershootLocked(j, controller, short, excluded, wish, sources, best)
}

// oneMoreTapLocked is keepHeldCardsLocked's step after the swap (#7038,
// the owner's decision of 2026-12-22): when `best` still leaves a held card unpayable
// that the board could pay for, it climbs once more over plans that may
// tap one source more than the first plan did, and takes one only when it
// leaves strictly more held cards payable. Stone Idol Generator's {5} from
// a Forest and two lands that make {C}{C} strands Eldritch Immunity's {C};
// two Forests, an Island and one of those lands pay it too.
//
// Everything else is still bounded by what was spent: no more Treasures,
// cards, life, energy or once-a-turn abilities, no frozen source more, no
// fewer wished sources, and no more riders given up than `best` already
// gave up. Between such plans the one that taps less wins, then the usual
// order.
//
// Caller must hold g.mu.
func (g *Game) oneMoreTapLocked(j *heldJudge, controller uuid.UUID, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish,
	sources []tapSource, best tapPlan, first heldThrift) tapPlan {
	score, spent := j.judge(best, sources)
	if score.payable == len(j.held) {
		return best
	}
	// A held card the whole board could not pay for, nothing tapped, no
	// plan makes payable.
	if ceiling, _ := j.judge(nil, sources); ceiling.payable <= score.payable {
		return best
	}
	bound := first
	bound.taps++
	bound.rider = max(first.rider, spent.rider)
	floor := score.payable
	best, _ = g.climbHeldLocked(j, controller, short, excluded, wish, sources, best, score,
		func(sc heldScore, th heldThrift) bool { return sc.payable > floor && th.noDearerThan(bound) },
		func(a heldScore, at heldThrift, b heldScore, bt heldThrift) bool {
			if a.payable != b.payable {
				return a.payable > b.payable
			}
			if at.taps != bt.taps {
				return at.taps < bt.taps
			}
			if at.rider != bt.rider {
				return at.rider < bt.rider
			}
			return a.better(b)
		})
	return best
}

// trimOvershootLocked is keepHeldCardsLocked's last step (#7320): while
// `best` makes more mana than `short` asks for (overshoots), it tries the
// plans that tap only `best`'s own permanents with one of them left out,
// and moves to the one the held-cards judge ranks highest while it beats
// the plan it trims and spends nothing that plan does not.
//
// The climbs leave a permanent out and let the planner split the cost
// afresh over every other candidate, so it may tap an unplanned source in
// the left-out one's place. Gaea's Cradle with six creatures out pays
// {3}{G} alone, but the plan tapped a Forest for the {G} beside it, and
// with the Forests left out the planner paid the {G} with Woodland
// Cemetery, which strands a held {B} card: the Cradle alone was never
// tried, and three mana floated (Giant Spider, seed 81400 r12). Here the
// Cemetery stays out of the solve.
//
// It runs after oneMoreTapLocked. That step may change which permanents
// the plan taps, so a trim before it would leave its plan untrimmed, and
// would hand its climb fewer planned permanents to leave out. A trim
// after it cannot undo it: the trimmed plan taps a subset of the same
// permanents, so every source a held card was kept payable with is still
// untapped. The bound is what `best` spends, not what the first plan did,
// because an earlier step may have given up a rider for a held card
// (#6954) and the first plan's riders would then refuse every trim.
//
// Ordering only, as the climbs: the same cost from a subset of the same
// candidates, a caller's locks and exclusions kept, the plan carried out
// on a clone first by the caller. It tries at most heldSearchCap plans.
//
// Caller must hold g.mu.
func (g *Game) trimOvershootLocked(j *heldJudge, controller uuid.UUID, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish,
	sources []tapSource, best tapPlan) tapPlan {
	best = g.trimOwnLocked(j, controller, short, excluded, wish, sources, best)
	if !overshoots(best, sources, short) {
		return best
	}
	return g.swapInFitLocked(j, controller, short, excluded, wish, sources, best)
}

// trimOwnLocked is trimOvershootLocked's trim: while `best` overshoots,
// the plans that tap only its own permanents with one of them left out,
// moving to the one the held-cards judge ranks highest while it beats the
// plan it trims and spends nothing that plan does not. It tries at most
// heldSearchCap plans.
//
// Caller must hold g.mu.
func (g *Game) trimOwnLocked(j *heldJudge, controller uuid.UUID, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish,
	sources []tapSource, best tapPlan) tapPlan {
	bestScore, spent := j.judge(best, sources)
	tries := 0
	for improved := true; improved && overshoots(best, sources, short); {
		improved = false
		// Every candidate the plan does not tap stays out of each solve.
		only := make(map[uuid.UUID]bool, len(excluded)+len(sources))
		for id, full := range excluded {
			only[id] = full
		}
		for _, s := range sources {
			if _, named := only[s.CardID]; !named && !best.hasCard(s.CardID) {
				only[s.CardID] = true
			}
		}
		var next tapPlan
		var nextScore heldScore
		var nextSpent heldThrift
		for _, e := range best {
			// A permanent the cast sacrifices (ADR 0135 §4) leaves anyway.
			if _, named := excluded[e.CardID]; named {
				continue
			}
			if tries >= heldSearchCap {
				break
			}
			tries++
			only[e.CardID] = true
			alt, ok, _ := g.autoTapWishedDearLocked(controller, short, 0, only, wish)
			delete(only, e.CardID)
			if !ok {
				continue
			}
			sc, th := j.judge(alt, sources)
			if !th.noDearerThan(spent) || !sc.better(bestScore) {
				continue
			}
			if next == nil || sc.better(nextScore) {
				next, nextScore, nextSpent = alt, sc, th
			}
		}
		if next != nil {
			best, bestScore, spent = next, nextScore, nextSpent
			improved = true
		}
	}
	return best
}

// swapInFitLocked is trimOvershootLocked's last try (tap39, #8059): `best`
// still overshoots after its own permanents are trimmed, and a source it
// does not tap may pay with less. Under Heartbeat of Spring a basic makes
// two mana and Simic Growth Chamber three, so the generic recruit paid a
// {3} with an Island (two, no overshoot yet) and then a Forest for the
// last one, floating a mana, where the Chamber alone pays exactly (seed
// 3939004). The recruit's fit (#3604) swaps only within a size group, and
// the trim and the climbs never offer the planner the Chamber without a
// basic beside it.
//
// For each unplanned candidate (one per name) and each planned permanent
// (one per name), it solves over `best`'s permanents with that one left
// out and that candidate let in, trims the result to its own permanents,
// and takes the plan the held-cards judge ranks highest that beats `best`
// and spends nothing `best` does not. One pass, at most heldSearchCap
// swaps, each trimmed by trimOwnLocked.
//
// Ordering only, as the trim: the same cost from the same candidates, a
// caller's locks and exclusions kept, the plan carried out on a clone
// first by the caller.
//
// Caller must hold g.mu.
func (g *Game) swapInFitLocked(j *heldJudge, controller uuid.UUID, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish,
	sources []tapSource, best tapPlan) tapPlan {
	bestScore, spent := j.judge(best, sources)
	var ins []uuid.UUID
	seenIn := map[string]bool{}
	for _, s := range sources {
		if _, named := excluded[s.CardID]; named || best.hasCard(s.CardID) {
			continue
		}
		if name := g.sourceNameLocked(s.CardID); !seenIn[name] {
			seenIn[name] = true
			ins = append(ins, s.CardID)
		}
	}
	if len(ins) == 0 {
		return best
	}
	var outs []uuid.UUID
	seenOut := map[string]bool{}
	for _, e := range best {
		// A permanent the cast sacrifices (ADR 0135 §4) leaves anyway.
		if _, named := excluded[e.CardID]; named {
			continue
		}
		if name := g.sourceNameLocked(e.CardID); !seenOut[name] {
			seenOut[name] = true
			outs = append(outs, e.CardID)
		}
	}
	next, nextScore := best, bestScore
	tries := 0
	for _, in := range ins {
		for _, out := range outs {
			if tries >= heldSearchCap {
				break
			}
			tries++
			only := make(map[uuid.UUID]bool, len(excluded)+len(sources))
			for id, full := range excluded {
				only[id] = full
			}
			for _, s := range sources {
				if _, named := only[s.CardID]; !named && s.CardID != in && !best.hasCard(s.CardID) {
					only[s.CardID] = true
				}
			}
			only[out] = true
			alt, ok, _ := g.autoTapWishedDearLocked(controller, short, 0, only, wish)
			if !ok {
				continue
			}
			alt = g.trimOwnLocked(j, controller, short, excluded, wish, sources, alt)
			sc, th := j.judge(alt, sources)
			if !th.noDearerThan(spent) || !sc.better(nextScore) {
				continue
			}
			next, nextScore = alt, sc
		}
	}
	return next
}

// heldSourceMemo is the memo a payment's held-card solves gather
// through: the pass's own when the payment runs inside one (the
// enumerator's), else one for this payment alone.
func heldSourceMemo(g *Game, wish *autoTapWish) *ManaSourceMemo {
	if wish != nil && wish.sources != nil && wish.sources.g == g {
		return wish.sources
	}
	return NewManaSourceMemo(g)
}

// swapHeldLocked is keepHeldCardsLocked's swap step (#6995, #6996): from
// `best`, it tries the plans that tap one planned permanent fewer and one
// named unplanned permanent instead (every other unplanned candidate is
// left out for that solve, so the planner must use the one named), and
// moves to the one the held-cards judge ranks highest while it beats the
// plan it climbs from and spends nothing `first` did not. Permanents of
// one name are one choice, a Keep source is swapped out first, and it
// tries at most heldSearchCap alternatives, judged with a budget of their
// own so the climbs before it cannot starve it.
//
// Ordering only, as the climb: the same cost from the same candidates, a
// caller's locks and exclusions kept, the plan carried out on a clone
// first by the caller.
//
// Caller must hold g.mu.
func (g *Game) swapHeldLocked(controller uuid.UUID, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish,
	held []heldCard, sources []tapSource, best tapPlan, first heldThrift) tapPlan {
	j := &heldJudge{g: g, wish: wish, controller: controller, held: held, lands: wish.landDropColors(g, controller), base: excluded, paid: &short,
		sources: heldSourceMemo(g, wish)}
	bestScore, _ := j.judge(best, sources)
	// A held card the whole board could not pay for, nothing tapped, no
	// swap makes payable: with no Keep source tapped and every card that
	// could be payable payable, there is nothing to gain. tap49 (#8211):
	// unless they are not payable together where the board could pay for
	// them together. Command Tower and Tropical Island paid a {5}{G}{U}
	// under Nyxbloom Ancient, and the Island left paid for Opposition or
	// Mana Drain but not both; a Forest in the Tower's place keeps both.
	if bestScore.keep == 0 {
		if ceiling, _ := j.judge(nil, sources); bestScore.payable >= ceiling.payable && bestScore.together >= ceiling.together {
			return best
		}
	}
	tries := 0
	bound := first
	for improved := true; improved && tries < heldSearchCap; {
		improved = false
		planned := make(map[uuid.UUID]bool, len(best))
		for _, e := range best {
			planned[e.CardID] = true
		}
		// The unplanned candidates, one per name, and every one of them.
		var ins []tapSource
		seenIn := map[string]bool{}
		var unplanned []uuid.UUID
		seenID := map[uuid.UUID]bool{}
		for _, s := range sources {
			if planned[s.CardID] || excluded[s.CardID] || seenID[s.CardID] {
				continue
			}
			seenID[s.CardID] = true
			unplanned = append(unplanned, s.CardID)
			if name := g.sourceNameLocked(s.CardID); !seenIn[name] {
				seenIn[name] = true
				ins = append(ins, s)
			}
		}
		if len(ins) == 0 {
			break
		}
		// The planned permanents, one per name, Keep sources first.
		var outs []plannedTap
		seenOut := map[string]bool{}
		for pass := 0; pass < 2; pass++ {
			for _, e := range best {
				s, ok := sourceFor(sources, e)
				if !ok || (s.Keep != keepPlain) != (pass == 0) {
					continue
				}
				// A permanent the cast sacrifices (ADR 0135 §4) leaves anyway.
				if full, named := excluded[e.CardID]; named && !full {
					continue
				}
				if name := g.sourceNameLocked(e.CardID); !seenOut[name] {
					seenOut[name] = true
					outs = append(outs, e)
				}
			}
		}
		var next tapPlan
		var nextScore heldScore
		var nextThrift heldThrift
		for _, e := range outs {
			outName := g.sourceNameLocked(e.CardID)
			for _, in := range ins {
				if tries >= heldSearchCap {
					break
				}
				if g.sourceNameLocked(in.CardID) == outName {
					continue
				}
				tries++
				ex := make(map[uuid.UUID]bool, len(excluded)+len(unplanned)+1)
				for id, full := range excluded {
					ex[id] = full
				}
				for _, id := range unplanned {
					if id != in.CardID {
						ex[id] = true
					}
				}
				ex[e.CardID] = true
				alt, ok, _ := g.autoTapWishedDearLocked(controller, short, 0, ex, wish)
				if !ok {
					continue
				}
				sc, th := j.judge(alt, sources)
				if !sc.better(bestScore) || !swapSpendsNoDearer(th, bound, sc.payable > bestScore.payable) {
					continue
				}
				if next == nil || sc.better(nextScore) || (!nextScore.better(sc) && th.rider < nextThrift.rider) {
					next, nextScore, nextThrift = alt, sc, th
				}
			}
		}
		if next != nil {
			best, bestScore = next, nextScore
			bound.rider = max(bound.rider, nextThrift.rider)
			improved = true
		}
	}
	return best
}

// swapSpendsNoDearer is the swap step's bound (tap74, #8730). A swap
// spends nothing `bound` does not, except that one that leaves more held
// cards payable may give up spend riders: #6954's rule for the climb
// (ADR 0136's amendment of 2026-12-18, option (a)) and #7366's "one more
// mana beats a rider kept for a later spell". So a Forger's Foundry held
// back for a later instant pays a creature's {U} when Training Center's
// {R} is what a held {3}{R}{R} needs. A swap that leaves as many payable
// keeps every rider.
func swapSpendsNoDearer(th, bound heldThrift, morePayable bool) bool {
	if morePayable {
		bound.rider = 1 << 30
	}
	return th.noDearerThan(bound)
}

// sourceNameLocked is the name of the permanent or card a candidate
// belongs to, "" when it is not found.
func (g *Game) sourceNameLocked(id uuid.UUID) string {
	if c, ok := g.cardInZoneLocked(g.Battlefield, id); ok {
		return c.Name
	}
	return id.String()
}

// climbHeldLocked is keepHeldCardsLocked's hill-climb: from `best`, it
// leaves out one more planned permanent at a time and moves to the
// alternative that `accept` admits and `better` ranks highest, while that
// one beats the plan it climbs from. It tries at most heldSearchCap
// alternatives.
//
// Caller must hold g.mu.
func (g *Game) climbHeldLocked(j *heldJudge, controller uuid.UUID, short ParsedCost, excluded map[uuid.UUID]bool, wish *autoTapWish,
	sources []tapSource, best tapPlan, bestScore heldScore,
	accept func(heldScore, heldThrift) bool, better func(a heldScore, at heldThrift, b heldScore, bt heldThrift) bool) (tapPlan, heldScore) {
	_, bestThrift := j.judge(best, sources)
	first := best
	left := map[uuid.UUID]bool{}
	tries := 0
	for improved := true; improved && tries < heldSearchCap; {
		improved = false
		var nextPlan tapPlan
		var nextScore heldScore
		var nextThrift heldThrift
		var nextOut []uuid.UUID
		for _, e := range best {
			// A permanent the cast sacrifices (ADR 0135 §4) leaves anyway.
			if full, named := excluded[e.CardID]; named && !full {
				continue
			}
			// tapaudit8: permanents of one name are one choice, as in the
			// swap below. Leaving out one of two Forests lets the planner
			// take the other, which scores the same, so a Simic Growth
			// Chamber that pays {G}{U} alone was never reached. The second
			// try leaves the permanent's unplanned twins out with it.
			outs := [][]uuid.UUID{{e.CardID}}
			twins := g.unplannedTwinsLocked(e.CardID, best, sources, excluded, left)
			if len(twins) > 0 {
				outs = append(outs, append([]uuid.UUID{e.CardID}, twins...))
			}
			// tapaudit9 (#7161): and when the plan taps its twins too, every one of
			// that name at once. With Golgari Rot Farm beside two planned
			// Swamps, leaving one Swamp out lets the planner take the Rot
			// Farm beside the other and float a mana, which scores no
			// better, so the plan that taps the Rot Farm and neither Swamp
			// (Mask of Griselbrand's {B}{B} kept, seed 39406 r6) was never
			// reached.
			if planned := g.plannedTwinsLocked(e.CardID, best, excluded, left); len(planned) > 0 {
				outs = append(outs, append(append([]uuid.UUID{e.CardID}, planned...), twins...))
			}
			for _, out := range outs {
				if tries >= heldSearchCap {
					break
				}
				tries++
				ex := make(map[uuid.UUID]bool, len(excluded)+len(left)+len(out))
				for id, full := range excluded {
					ex[id] = full
				}
				for id := range left {
					ex[id] = true
				}
				for _, id := range out {
					ex[id] = true
				}
				alt, ok, _ := g.autoTapWishedDearLocked(controller, short, 0, ex, wish)
				if !ok {
					continue
				}
				// tap65 (#8555): an alternative that costs more life than the
				// plan it climbs from is re-split as the finished plan is
				// (#7919's painless half). With the Forest left out, a {1}{U}
				// beside Mana Confluence booked Yavimaya Coast's {U} and
				// Confluence's {1}, two points; Confluence's {U} and the
				// Coast's {C} pay one, as the plan did, and the Forest stays
				// for a held {G}. Only when the re-split costs less life and
				// sacrifices nothing the first plan did not: a point of life
				// is not traded for a Treasure.
				if pain := planPain(alt, sources); pain > planPain(best, sources) {
					if split := g.painlessHalfLocked(controller, alt, short, 0, ex, wish); !samePlan(split, alt) &&
						planPain(split, sources) < pain && !sacrificesBeyond(split, first, sources) {
						alt = split
					}
				}
				// tap39 (#8058): the planner's generic recruit takes the
				// one-mana sources first and a bounce land last, so with
				// one of three Islands left out it paid a {4} with two
				// Islands, the Forest and Simic Growth Chamber and floated
				// a mana. That scores no better, so the climb never reached
				// the Chamber, an Island and the Forest, which pay it
				// exactly and keep two Islands for a held {1}{U}{U}. An
				// alternative that makes more than the cost is trimmed to
				// its own permanents first, as the plan is at the end.
				if overshoots(alt, sources, short) {
					alt = g.trimOwnLocked(j, controller, short, excluded, wish, sources, alt)
				}
				sc, th := j.judge(alt, sources)
				if !accept(sc, th) {
					continue
				}
				if better(sc, th, bestScore, bestThrift) && (nextPlan == nil || better(sc, th, nextScore, nextThrift)) {
					nextPlan, nextScore, nextThrift, nextOut = alt, sc, th, out
				}
			}
		}
		if nextPlan != nil {
			best, bestScore, bestThrift = nextPlan, nextScore, nextThrift
			for _, id := range nextOut {
				left[id] = true
			}
			improved = true
		}
	}
	return best, bestScore
}

// unplannedTwinsLocked is the candidates named like `id` that `plan`
// does not tap and that are not already left out: the permanents the
// planner takes in its place when `id` alone is left out.
//
// Caller must hold g.mu.
func (g *Game) unplannedTwinsLocked(id uuid.UUID, plan tapPlan, sources []tapSource, excluded, left map[uuid.UUID]bool) []uuid.UUID {
	name := g.sourceNameLocked(id)
	var out []uuid.UUID
	seen := map[uuid.UUID]bool{id: true}
	for _, s := range sources {
		if seen[s.CardID] || excluded[s.CardID] || left[s.CardID] || plan.hasCard(s.CardID) {
			continue
		}
		seen[s.CardID] = true
		if g.sourceNameLocked(s.CardID) == name {
			out = append(out, s.CardID)
		}
	}
	return out
}

// plannedTwinsLocked is the other permanents named like `id` that `plan`
// taps, that are not already left out and that the cast does not
// sacrifice.
//
// Caller must hold g.mu.
func (g *Game) plannedTwinsLocked(id uuid.UUID, plan tapPlan, excluded, left map[uuid.UUID]bool) []uuid.UUID {
	name := g.sourceNameLocked(id)
	var out []uuid.UUID
	seen := map[uuid.UUID]bool{id: true}
	for _, e := range plan {
		// A permanent the cast sacrifices (ADR 0135 §4) leaves anyway.
		if _, named := excluded[e.CardID]; named || seen[e.CardID] || left[e.CardID] {
			continue
		}
		seen[e.CardID] = true
		if g.sourceNameLocked(e.CardID) == name {
			out = append(out, e.CardID)
		}
	}
	return out
}

// overshoots reports whether `plan` makes more mana than `short` asks for
// (#6933): Sol Ring tapped for a lone {1}, or a land tapped beside a
// Thran Dynamo that pays the generic alone. The rest floats and empties
// at the end of the step, so a plan of the same cost that uses its mana
// in full may leave more for later.
//
// A plan that spends a dear source of more than one mana (dearSource: a
// Treasure under Goldspan Dragon, Ancient Tomb's life, a costless
// once-each-turn ability such as Vivi Ornitier's {0}) does not count:
// those are last resorts by owner decision (#1621), and a plan that
// floats their surplus is the one that reached for them last. A dear
// source of one mana (Talisman of Impulse's {R}) has no surplus, so a
// plan beside it still overshoots when another source floats (#7033:
// Urza's Tower tapped for a lone {1} beside the Talisman).
func overshoots(plan tapPlan, sources []tapSource, short ParsedCost) bool {
	made := 0
	for _, e := range plan {
		s, ok := sourceFor(sources, e)
		if !ok {
			continue
		}
		if dearSource(s) && len(s.Slots) > 1 {
			return false
		}
		made += len(s.Slots)
	}
	return made > short.Generic+len(short.Required)
}

// samePlan reports whether two plans tap the same abilities.
func samePlan(a, b tapPlan) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].CardID != b[i].CardID || a[i].Ref != b[i].Ref {
			return false
		}
	}
	return true
}

// sacrificesBeyond reports whether `plan` books a source sacrificed for its
// mana (tapSource.lastResort) that `base` does not book (tap65, #8555).
func sacrificesBeyond(plan, base tapPlan, sources []tapSource) bool {
	for _, e := range plan {
		if base.hasCard(e.CardID) {
			continue
		}
		if s, ok := sourceFor(sources, e); ok && s.lastResort() {
			return true
		}
	}
	return false
}
