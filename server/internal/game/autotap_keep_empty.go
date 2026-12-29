package game

// autotap_keep_empty.go — tap63 (#8507): a utility source kept back for
// an ability the payment leaves no way to use.
//
// #6690's Keep ranks a land or rock with a non-mana activated ability
// (Hedron Archive, Shivan Gorge, Hall of Heliod's Generosity) after plain
// sources, so a plain land pays first and the ability stays open. That
// is worth something only while the ability could still be activated
// before the permanent untaps anyway: a permanent tapped now untaps in
// its controller's next untap step, and so does everything else the
// payment taps. When the sources the payment leaves can't pay the
// ability's mana cost without the permanent's own mana, or the ability
// has no legal target, keeping the permanent back keeps nothing, and the
// payment spent a coloured land, or one tap more, for it. A {2} from a
// Forest, a Swamp and Hedron Archive tapped both lands, where the Archive
// alone pays and both colours stay open.
//
// emptyKeepLocked looks at the finished plan. For each Keep-ranked
// utility source the plan leaves untapped whose every battlefield
// ability is out of reach after it, it plans again with that source
// ranked as a plain one (autoTapWish.emptyKeep, read where every gather
// is stamped), and takes the new plan only when it taps no more
// permanents, spends nothing dearer (heldThrift), leaves the held cards
// as well placed (heldAboveKeep), and funds the cost on a clone.
//
// ORDERING ONLY (#1212), as Keep is: the candidates and the cost are the
// same, and no plan the planner finds today is lost. It is conservative
// where the future is open: it changes nothing while mana floats in the
// pool (it could fund the ability), while the payer may still play a
// land from hand this turn (landDropColors), or for an ability with no
// {T} in its cost (Commander's Sphere's "Sacrifice: draw", which a tap
// does not stop). A manland's animation is read as a {T} ability: a
// tapped creature can neither attack nor block.
// Only the ability's mana cost and its first target clause are read;
// any other cost (a sacrifice, life) counts as payable. The affordability
// probe skips it.

import (
	"maps"

	"github.com/google/uuid"
)

// emptyKeepLocked is the plan with the futile Keep sources of `plan`
// ranked plain, when it is the better payment; ok is false otherwise.
// The returned wish is the one the new plan was made under.
//
// Caller must hold g.mu.
func (g *Game) emptyKeepLocked(p *Player, plan tapPlan, cost ParsedCost, xValue int, ctx ManaSpendContext,
	excluded map[uuid.UUID]bool, wish *autoTapWish) (tapPlan, ParsedCost, *autoTapWish, bool) {
	if p == nil || len(plan) == 0 || p.ManaPool.Total() > 0 || len(wish.landDropColors(g, p.ID)) > 0 {
		return nil, ParsedCost{}, nil, false
	}
	// Each round ranks plain the futile sources of the plan before it.
	// Two futile sources trade places otherwise: beside a lone Swamp,
	// with Shivan Gorge plain, Gavony Township (as futile) is kept back
	// in its place and the Swamp pays. The set only grows, so this ends;
	// emptyKeepRounds bounds the solves.
	var (
		empty    map[uuid.UUID]bool
		best     tapPlan
		bestCost ParsedCost
		bestWish *autoTapWish
	)
	cur := plan
	for round := 0; round < emptyKeepRounds; round++ {
		grew := false
		for id := range g.futileKeepsLocked(p, cur, excluded, wish) {
			if !empty[id] {
				if empty == nil {
					empty = map[uuid.UUID]bool{}
				}
				empty[id], grew = true, true
			}
		}
		if !grew {
			break
		}
		w := *wish
		w.emptyKeep = maps.Clone(empty)
		// A fresh gather: the pass's memo holds the candidates stamped
		// with the old ranks.
		w.sources = nil
		alt, altShort, ok := g.autoTapTopUpPlanLocked(p, cost, xValue, ctx, excluded, &w, false)
		if !ok || samePlan(alt, cur) {
			break
		}
		cur = alt
		if plannedPermanents(alt) > plannedPermanents(plan) || samePlan(alt, plan) {
			continue
		}
		if !g.emptyKeepNoWorseLocked(p, plan, alt, excluded, &w) || !g.planFundsLocked(p, alt, altShort, cost, xValue, ctx) {
			continue
		}
		best, bestCost, bestWish = alt, altShort, &w
	}
	if best == nil {
		return nil, ParsedCost{}, nil, false
	}
	return best, bestCost, bestWish, true
}

// emptyKeepRounds bounds emptyKeepLocked's replans.
const emptyKeepRounds = 3

// futileKeepsLocked is the Keep-ranked utility sources whose every
// ability is out of reach once `plan` is paid (utilityKeepUsableLocked):
// one the plan leaves untapped, read against what the plan leaves, and
// one the plan taps, read against what the rest of the plan leaves. The
// second is what lets a {3} from Hedron Archive, Rogue's Passage and a
// Swamp, with no creature for the Passage to target, be the Archive and
// the Passage: the Archive kept back would have only the Passage's {C}
// for its {2}.
//
// Caller must hold g.mu.
func (g *Game) futileKeepsLocked(p *Player, plan tapPlan, excluded map[uuid.UUID]bool, wish *autoTapWish) map[uuid.UUID]bool {
	sources := gatherWishedSources(g, p.ID, excluded, wish)
	gone := make(map[uuid.UUID]bool, len(excluded)+len(plan))
	for id, v := range excluded {
		if v {
			gone[id] = true
		}
	}
	for _, e := range plan {
		gone[e.CardID] = true
	}
	var out map[uuid.UUID]bool
	asked := map[uuid.UUID]bool{}
	for i := range sources {
		s := sources[i]
		if s.Keep != keepUtility || s.LeavesHand || asked[s.CardID] {
			continue
		}
		asked[s.CardID] = true
		c := findBattlefieldCard(g, s.CardID)
		if c == nil {
			continue
		}
		left := gone
		if plan.hasCard(s.CardID) {
			if excluded[s.CardID] {
				continue
			}
			left = maps.Clone(gone)
			delete(left, s.CardID)
		}
		if g.utilityKeepUsableLocked(p.ID, c, left) {
			continue
		}
		if out == nil {
			out = map[uuid.UUID]bool{}
		}
		out[s.CardID] = true
	}
	return out
}

// emptyKeepNoWorseLocked reports whether `alt` spends nothing `plan` did
// not and leaves `p`'s held cards as well placed, judged under `wish`
// (the futile Keep sources ranked plain).
//
// Caller must hold g.mu.
func (g *Game) emptyKeepNoWorseLocked(p *Player, plan, alt tapPlan, excluded map[uuid.UUID]bool, wish *autoTapWish) bool {
	costed := netPositiveCosted(gatherSources(g, p.ID, excluded, wish.withoutRestricted(), true))
	all := append(append([]tapSource(nil), gatherWishedSources(g, p.ID, excluded, wish)...), costed...)
	j := &heldJudge{g: g, wish: wish, controller: p.ID, held: heldCardsForWish(g, p.ID, wish), lands: wish.landDropColors(g, p.ID), base: excluded,
		sources: heldSourceMemo(g, wish)}
	before, bt := j.judge(plan, all)
	after, at := j.judge(alt, all)
	return at.noDearerThan(bt) && !before.heldAboveKeep(after)
}

// utilityKeepUsableLocked reports whether some battlefield ability of
// `c` could still be activated with `gone` (the permanents the payment
// taps, and the caller's exclusions) out of reach: its "Activate only if"
// condition met, a legal target for its first clause, and its mana cost
// payable from the sources left without `c`'s own mana. An ability with
// no {T} in its cost (but a manland's animation), or a card with no such
// ability (a computed mana row is its use, tap51), counts as usable:
// those are left as they are.
//
// Caller must hold g.mu.
func (g *Game) utilityKeepUsableLocked(controller uuid.UUID, c *Card, gone map[uuid.UUID]bool) bool {
	seen := false
	for _, ab := range activatedAbilitiesOf(c) {
		if !AbilityFunctionsFromZone(ab, ZoneBattlefield) {
			continue
		}
		if ab.Condition != nil && !ab.Condition(g, c.Controller, c.InstanceID) {
			continue
		}
		seen = true
		// A manland's animation (Mutavault's {1}) has no {T}, but it is
		// worth something only on an untapped land: a tapped creature can
		// neither attack nor block. So it is read as a {T} ability is.
		if (!ab.Cost.Tap && ab.Purpose.Answers != AnswerAnimate) || ab.Cost.Loyalty != nil {
			return true
		}
		if !abilityActivatableNowLocked(g, controller, c, ab) {
			continue
		}
		if ab.Cost.Mana == "" {
			return true
		}
		parsed, err := ParseCost(ab.Cost.Mana)
		if err != nil {
			return true
		}
		parsed.XSlots = 0
		if len(parsed.Required) == 0 && parsed.Generic == 0 {
			return true
		}
		out := make(map[uuid.UUID]bool, len(gone)+1)
		for id := range gone {
			out[id] = true
		}
		out[c.InstanceID] = true
		if _, _, ok := g.autoTapTopUpMemoLocked(controller, parsed, 0, ManaSpendForAbility(*c), out, 0, true, nil, true); ok {
			return true
		}
	}
	// No ability the Keep rank could have been for (tap51's computed
	// mana row): leave it as it is.
	return !seen
}

// stampEmptyKeep ranks the futile Keep sources emptyKeepLocked found as
// plain ones (tap63, #8507).
func stampEmptyKeep(sources []tapSource, wish *autoTapWish) {
	if wish == nil || len(wish.emptyKeep) == 0 {
		return
	}
	for i := range sources {
		if sources[i].Keep == keepUtility && wish.emptyKeep[sources[i].CardID] {
			sources[i].Keep = keepPlain
		}
	}
}

// abilityActivatableNowLocked reports whether nothing but its costs
// stands between `controller` and activating `ab` of `c` now, as far as
// the auto-tapper reads: its "Activate only if" instruction (CR 602.1b) is
// met, and its first target clause has a legal target (CR 601.2c, by way
// of CR 602.2b). A modal ability, and one whose targets are optional
// (Min 0), count as having one.
//
// tap69 (#8608): and a team pump has a creature to pump. A row that
// declares Purpose.TeamPump has that pump as its whole effect (Castle
// Embereth's "{1}{R}{R}, {T}: Creatures you control get +1/+0"), and it
// does nothing while `controller` controls no creature (CR 611.2c fixes
// the affected set as it resolves), unless a permanent of theirs can
// animate itself first (a manland).
//
// Caller must hold g.mu.
func abilityActivatableNowLocked(g *Game, controller uuid.UUID, c *Card, ab ActivatedAbilityShape) bool {
	if ab.Condition != nil && !ab.Condition(g, c.Controller, c.InstanceID) {
		return false
	}
	if ab.Purpose.TeamPump != nil && !g.controlsACreatureLocked(controller) && !g.controlsAnAnimationLocked(controller) {
		return false
	}
	if ab.Targets == nil || ab.Targets.Min <= 0 || ab.Modes != nil {
		return true
	}
	// tap100 (#9909): a row whose whole use is an attack (Labyrinth of
	// Skophos's "Remove target attacking or blocking creature from
	// combat") has no target outside combat, but a source tapped now stays
	// tapped through every opponent's combat before its controller's next
	// untap step, and those combats are when it is used. At instant speed
	// it counts as having one.
	if (ab.Purpose.RemovesAttacker || ab.Purpose.NeedsAttackers) && !ab.SorcerySpeed {
		return true
	}
	lt := g.legalTargetsLocked(SourceActivating(controller, c), ab.Targets)
	return len(lt.Players) > 0 || len(lt.Cards) > 0
}

// controlsAnAnimationLocked reports whether `controller` controls a
// permanent with an activated ability that declares AnswerAnimate (a
// manland's "becomes a creature"), so a creature could be on the
// battlefield before a team pump resolves (tap69, #8608).
//
// Caller must hold g.mu.
func (g *Game) controlsAnAnimationLocked(controller uuid.UUID) bool {
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != controller {
			continue
		}
		for _, ab := range activatedAbilitiesOf(c) {
			if ab.Purpose.Answers&AnswerAnimate != 0 {
				return true
			}
		}
	}
	return false
}
