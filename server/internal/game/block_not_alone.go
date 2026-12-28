package game

import "github.com/google/uuid"

// block_not_alone.go is "This creature can't block alone" (#5396: the
// 4/4 Beast token Toby, Beastie Befriender makes, which "can't attack or
// block alone"): BlockRule.NotAlone. The attack half is
// AttackLimitNotAlone (attack_not_alone.go).
//
// CR 506.5: "A creature blocks alone if it's the only creature declared
// as a blocker during the declare blockers step." CR 509.1b makes the
// restriction a property of the declaration: "If any restrictions are
// being disobeyed, the declaration of blockers is illegal." And in a
// multiplayer game CR 802.4b says "When determining whether a defending
// player's blocks are legal, ignore any creatures attacking other
// players and any blocking creatures controlled by other players." So
// "alone" is counted among the blockers ONE defending player declares:
// another player's blocker is no company. Under shared team turns the
// defending team has one combined block, "legal as a whole" (CR 805.10d,
// #9159), so a teammate's blocker is company there.
//
// Nothing here forbids the creature; it forbids a declaration whose one
// blocker it is. Two creatures that each can't block alone may block
// together (the block-side reading of CR 508.1c's example), on the same
// attacker or on two.
//
// Judged in two places, like the attack half:
//
//   - the verb (blockAloneRefusalLocked, the validator's last
//     restriction check): a declaration that would leave the creature
//     as its controller's only blocker is refused with
//     cant_block_alone, so the engine never holds a lone block it would
//     refuse (ADR 0045 Decision 13). Another blocker declared first, or
//     both in one declare_blockers, is legal. The option generator, the
//     #328 signal and the view's block_refusals all run the same
//     validator, so none of them offers what the verb refuses.
//   - the completion (takeOutLoneNotAloneBlockerLocked): a declaration
//     can still be left with the creature alone by something the
//     validator does not judge — the sandbox's remove_from_combat
//     taking its companion back, or the companion leaving the
//     battlefield before the defender finishes. The declaration the
//     defender completes would be illegal, so the creature is taken out
//     of it before anything is announced, and the defender has declared
//     no blocks.
//
// Under shared team turns the two players stage their halves one at a
// time, so a lone blocker is accepted, and may be finished with, while a
// teammate who is still declaring could give it the company it lacks
// (blockCompanyMayComeLocked). When the last teammate who could finishes
// without doing so, it is taken out; its controller, if they are still
// declaring, may block some other way.

// blockCompanionRuleLocked is the companion rule `c` prints (or has
// been given through its catalog entry): "this creature can't block
// alone" needs one other blocker, Orcish Conscripts two, Okk one with
// greater power (#6197). ok is false when it prints none. Keyed by
// CatalogAbilityKey, so a creature that has lost all its abilities may
// block alone (CR 613.1f).
//
// Caller must hold g.mu (read or write). Reads only.
func blockCompanionRuleLocked(c *Card) (companionRule, bool) {
	if c == nil || CatalogBlockRules == nil {
		return companionRule{}, false
	}
	key := catalogAbilityKeyOf(c)
	if key == "" {
		return companionRule{}, false
	}
	var out companionRule
	found := false
	for _, r := range CatalogBlockRules(key) {
		if !r.NotAlone {
			continue
		}
		cr := companionRule{need: max(r.NotAloneMinOthers, 1), greater: r.NotAloneOthersPowerGreater}
		if found {
			cr = cr.tighter(out)
		}
		out, found = cr, true
	}
	return out, found
}

// cantBlockAloneLocked reports whether `c` has a block companion rule
// at all (BlockRule.NotAlone).
//
// Caller must hold g.mu (read or write). Reads only.
func cantBlockAloneLocked(c *Card) bool {
	_, ok := blockCompanionRuleLocked(c)
	return ok
}

// CantBlockAlone reports whether `c` can't block alone (BlockRule.NotAlone,
// #5396): the view's cant_block_alone stamp, which the bot's block search
// reads to keep such a creature out of a block set it would be alone in.
// True for every companion rule (#6197), each of which at least forbids
// blocking alone. Reads the catalog only; safe under any lock the caller
// holds.
func CantBlockAlone(c *Card) bool { return cantBlockAloneLocked(c) }

// blockCompanionsOfLocked counts the creatures other than `b` that
// `b`'s controller, or their teammate under shared team turns (CR
// 805.10d), blocks with in `assign` and that keep `b` company under `r`
// (CR 802.4b: another player's blocker is no company).
//
// Caller must hold g.mu (read or write). Reads only.
func (g *Game) blockCompanionsOfLocked(b *Card, r companionRule, assign blockAssignment) int {
	n := 0
	for id, atks := range assign {
		if len(atks) == 0 || id == b.InstanceID {
			continue
		}
		c := findBattlefieldCard(g, id)
		if c == nil || !g.DefendsWith(b.Controller, c.Controller) {
			continue
		}
		if r.countsAsCompanion(b, c) {
			n++
		}
	}
	return n
}

// blockCompanyMayComeLocked reports whether teammates who are still
// declaring could add the `missing` companions `b` lacks to `assign`
// (CR 805.10d). `finishing` is a player to count as done. False at a
// table without shared team turns. It reads each creature on its own, so
// it can say yes to company that never comes; the completion settles that.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) blockCompanyMayComeLocked(b *Card, r companionRule, assign blockAssignment, missing int, finishing uuid.UUID) bool {
	if g.Turn.Step != StepDeclareBlockers {
		return false
	}
	for _, q := range g.sharedTeammatesLocked(g.playerByIDLocked(b.Controller)) {
		if q.Eliminated || q.ID == finishing || g.blockDeclarationDoneLocked(q.ID) {
			continue
		}
		var free []*Card
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if len(assign[c.InstanceID]) == 0 && g.blockerEligibleLocked(c, q.ID) {
				free = append(free, c)
			}
		}
		attackers := g.defendedAttackersLocked(q.ID)
		for _, c := range free {
			if r.countsAsCompanion(b, c) && g.couldJoinBlockLocked(c, free, attackers, assign) {
				if missing--; missing <= 0 {
					return true
				}
			}
		}
	}
	return false
}

// couldJoinBlockLocked reports whether `c`, with others of `free` where
// the attacker takes more than one, could be added to `assign`.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) couldJoinBlockLocked(c *Card, free, attackers []*Card, assign blockAssignment) bool {
	counts := assign.blockerCounts()
	for _, atk := range attackers {
		if !g.CanBlockLocked(atk, c) {
			continue
		}
		lo, _ := g.blockerBoundsLocked(atk)
		decls := []BlockDeclaration{{Blocker: c.InstanceID, Attacker: atk.InstanceID}}
		for _, o := range free {
			if counts[atk.InstanceID]+len(decls) >= lo {
				break
			}
			if o.InstanceID != c.InstanceID && g.CanBlockLocked(atk, o) {
				decls = append(decls, BlockDeclaration{Blocker: o.InstanceID, Attacker: atk.InstanceID})
			}
		}
		if g.blockCountRefusalLocked(atk, counts[atk.InstanceID]+len(decls), decls) == nil &&
			g.blockLimitRefusalLocked(assign, withBlocks(assign, decls), decls) == nil {
			return true
		}
	}
	return false
}

// unmetBlockCompanionLocked is the first creature `seat` blocks with in
// `assign`, in battlefield order, whose companion rule `assign` does
// not meet, or nil: for "can't block alone", the one blocker of a
// one-blocker declaration. A creature a teammate could still give company
// is not one (blockCompanyMayComeLocked, which `finishing` is for).
//
// Caller must hold g.mu (read or write) with fresh layers. Reads only.
func (g *Game) unmetBlockCompanionLocked(seat uuid.UUID, assign blockAssignment, finishing uuid.UUID) *Card {
	if g.Battlefield == nil {
		return nil
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != seat || len(assign[c.InstanceID]) == 0 {
			continue
		}
		r, ok := blockCompanionRuleLocked(c)
		if !ok {
			continue
		}
		missing := r.need - g.blockCompanionsOfLocked(c, r, assign)
		if missing > 0 && !g.blockCompanyMayComeLocked(c, r, assign, missing, finishing) {
			return c
		}
	}
	return nil
}

// blockAloneRefusalLocked is the validator's companion check: for each
// defending player whose blockers `decls` names, the refusal when
// `after` leaves one of their blockers with fewer companions than its
// rule needs (alone, for "can't block alone"), or nil.
//
// Only the players the declaration touches are judged, so a short block
// the validator never saw (its companion taken back by the sandbox) does
// not make every other player's block illegal; the completion takes
// that one out.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) blockAloneRefusalLocked(after blockAssignment, decls []BlockDeclaration) *BlockRefusedError {
	if CatalogBlockRules == nil {
		return nil
	}
	var seen []uuid.UUID
	for _, d := range decls {
		b := findBattlefieldCard(g, d.Blocker)
		if b == nil {
			continue
		}
		judged := false
		for _, s := range seen {
			if s == b.Controller {
				judged = true
				break
			}
		}
		if judged {
			continue
		}
		seen = append(seen, b.Controller)
		short := g.unmetBlockCompanionLocked(b.Controller, after, uuid.Nil)
		if short == nil {
			continue
		}
		var attacker *Card
		if atks := after[short.InstanceID]; len(atks) > 0 {
			attacker = findBattlefieldCard(g, atks[0])
		}
		r, _ := blockCompanionRuleLocked(short)
		label := blockCompanionLabel(r)
		if label == "" && len(g.sharedTeammatesLocked(g.playerByIDLocked(short.Controller))) > 0 {
			label = "another creature on your team also blocks"
		}
		return g.blockRefusedErrorLocked(attacker, short,
			BlockRefusal{Reason: BlockReasonCantBlockAlone, Source: short.InstanceID, Label: label})
	}
	return nil
}

// blockCompanionLabel is the refusal's clause for a companion rule
// other than "can't block alone" (#6197), or "" for that one.
func blockCompanionLabel(r companionRule) string {
	switch {
	case r.greater:
		return "a creature with greater power also blocks"
	case r.need > 1:
		return "at least " + countWord(r.need) + " other creatures block"
	}
	return ""
}

// loneNotAloneBlockersLocked is the creatures in the staged block of
// `seat` and, under shared team turns, of their teammate, whose companion
// rule is not met once `seat` is done. Taking one out can leave another
// short, so it repeats. A player whose blocks have been announced is left
// alone.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) loneNotAloneBlockersLocked(seat uuid.UUID) []uuid.UUID {
	if CatalogBlockRules == nil || g.Battlefield == nil {
		return nil
	}
	seats := []uuid.UUID{seat}
	for _, q := range g.sharedTeammatesLocked(g.playerByIDLocked(seat)) {
		if !g.blocksDeclared[q.ID] {
			seats = append(seats, q.ID)
		}
	}
	assign := g.currentBlockAssignmentLocked()
	var out []uuid.UUID
	for i := 0; i < len(seats); {
		short := g.unmetBlockCompanionLocked(seats[i], assign, seat)
		if short == nil {
			i++
			continue
		}
		left := assign[short.InstanceID]
		out = append(out, short.InstanceID)
		delete(assign, short.InstanceID)
		if g.sharedTeamLocked() {
			out = append(out, g.dropShortBlocksLocked(assign, left)...)
		}
		i = 0
	}
	return out
}

// dropShortBlocksLocked removes from `assign`, and returns, the creatures
// blocking those of `attackers` left with fewer blockers than they need
// (CR 509.1b): Orcish Conscripts and one other on a creature with menace,
// once the Conscripts are out.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) dropShortBlocksLocked(assign blockAssignment, attackers []uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, atk := range attackers {
		n := assign.blockerCounts()[atk]
		if lo, _ := g.blockerBoundsLocked(findBattlefieldCard(g, atk)); n >= lo {
			continue
		}
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if assign.has(c.InstanceID, atk) && !g.blocksDeclared[c.Controller] {
				out = append(out, c.InstanceID)
				delete(assign, c.InstanceID)
			}
		}
	}
	return out
}

// takeOutLoneNotAloneBlockerLocked is the completion's half: as `seat`
// finishes, each creature loneNotAloneBlockersLocked names is taken out of
// combat before the declaration is announced (CR 509.1b: the declaration
// it was in is illegal). `ownOnly` leaves a teammate's for the completion:
// the finish verb runs it before pricing `seat`'s own blocks, and may
// still be refused. Nothing was announced for them yet, so no event or
// trigger is taken back.
//
// Caller must hold g.mu in write mode.
func (g *Game) takeOutLoneNotAloneBlockerLocked(seat uuid.UUID, ownOnly bool) {
	if g.sharedTeamLocked() {
		// What a teammate could still block with reads the layers.
		g.RecomputeLayersIfStaleLocked()
	}
	for _, id := range g.loneNotAloneBlockersLocked(seat) {
		if c := findBattlefieldCard(g, id); c != nil && (!ownOnly || c.Controller == seat) {
			g.removeFromCombatLocked(c)
		}
	}
}

// notAloneBlockerGroupsLocked is the option generator's addition for a
// creature with a block companion rule, offered while `seat` has staged no
// block: the creature and one companion, both on `atk`, as one
// declaration. Without it, the creature's only way into a declaration is
// a second move after a companion's, which a policy that scores one move
// at a time never sees. Companions on another attacker stay reachable as
// that order of singles. Up to `limit` groups, in battlefield order;
// each is put through the validator.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) notAloneBlockerGroupsLocked(seat uuid.UUID, atk *Card, pool []*Card, base blockAssignment, cache blockReachCache, limit int) [][]BlockDeclaration {
	if CatalogBlockRules == nil || limit <= 0 || len(pool) < 2 {
		return nil
	}
	for id, atks := range base {
		if len(atks) == 0 {
			continue
		}
		if c := findBattlefieldCard(g, id); c != nil && c.Controller == seat {
			return nil
		}
	}
	var out [][]BlockDeclaration
	for i, b := range pool {
		r, ok := blockCompanionRuleLocked(b)
		if !ok {
			continue
		}
		if r.need > 1 {
			// #6197: a rule that needs several companions is offered as
			// one group of the first creatures that count, rather than
			// as every combination of them.
			if decls := g.blockCompanionGroupLocked(b, r, atk, pool, base, cache); decls != nil {
				out = append(out, decls)
				if len(out) >= limit {
					return out
				}
			}
			continue
		}
		for j, other := range pool {
			// Two creatures that each can't block alone pair once,
			// from the first of them.
			if j == i || (j < i && cantBlockAloneLocked(other)) {
				continue
			}
			if !r.countsAsCompanion(b, other) {
				continue
			}
			decls := []BlockDeclaration{
				{Blocker: b.InstanceID, Attacker: atk.InstanceID},
				{Blocker: other.InstanceID, Attacker: atk.InstanceID},
			}
			if g.checkBlockDeclarationCachedLocked(base, decls, cache) != nil {
				continue
			}
			out = append(out, decls)
			if len(out) >= limit {
				return out
			}
		}
	}
	return out
}

// blockCompanionGroupLocked is one declaration that meets `b`'s rule:
// `b` and the first r.need creatures of `pool` that count as its
// companions, all blocking `atk`, or nil when the pool cannot fill it
// or the validator refuses the group.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) blockCompanionGroupLocked(b *Card, r companionRule, atk *Card, pool []*Card, base blockAssignment, cache blockReachCache) []BlockDeclaration {
	decls := []BlockDeclaration{{Blocker: b.InstanceID, Attacker: atk.InstanceID}}
	for _, other := range pool {
		if len(decls) > r.need {
			break
		}
		if other.InstanceID == b.InstanceID || !r.countsAsCompanion(b, other) {
			continue
		}
		decls = append(decls, BlockDeclaration{Blocker: other.InstanceID, Attacker: atk.InstanceID})
	}
	if len(decls) <= r.need {
		return nil
	}
	if g.checkBlockDeclarationCachedLocked(base, decls, cache) != nil {
		return nil
	}
	return decls
}
