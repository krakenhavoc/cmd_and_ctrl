package game

import "github.com/google/uuid"

// mana_life_loss.go — S82 seam S11-08: mana "produced by abilities that
// caused you to lose life" (Yawgmoth's Day Planner).
//
//	"You may cast spells from your graveyard. Only mana produced by
//	 abilities that caused you to lose life may be spent to cast spells
//	 this way. (Damage causes loss of life.)"
//
// Whether an ability caused its controller to lose life is a fact about
// one activation, not about the permanent: a painland's {C} ability costs
// nothing, its coloured one deals 1 damage, and the damage loses life only
// if it is not prevented and the life total can change (CR 120.3a; paying
// life is losing it, CR 119.4). So the fact is MEASURED rather than
// predicted: the activation reads its controller's life lost this turn
// (PlayerTurnTally.LifeLost, which counts both paid life and the life
// damage cost) before its cost is paid and again once it has resolved,
// rider and all (CR 605.3b), and only when the second read is larger does
// it tag the mana it made (ManaToken.LifeLoss), and any colour pick it
// left open (PendingChoice.ManaLifeLoss).
//
// The tag is a source kind (ManaSourceLifeLoss), so the restriction is the
// one ManaSpendContext.SourceOnly already enforces for Imperiosaur's "mana
// produced by basic lands": the pool solver skips untagged mana, and the
// auto-tapper plans only abilities that would lose life
// (manaAbilityLosesLife), the same prediction its pain tier makes from
// LifeCost and RiderSelfDamage.

// manaPoolMark is where a production starts in a player's pool: how many
// runs the pool held and how many mana its last run stood for. A
// production appends, so everything after the mark is what it made — a
// run merged into the old last run included (appendRun), which is why
// that run's count is kept too.
type manaPoolMark struct {
	runs  int
	lastN int
}

// markManaPool reads p's pool mark. The zero mark for an empty pool.
func markManaPool(p *Player) manaPoolMark {
	if p == nil || len(p.ManaPool) == 0 {
		return manaPoolMark{}
	}
	return manaPoolMark{runs: len(p.ManaPool), lastN: p.ManaPool[len(p.ManaPool)-1].N()}
}

// lifeLostSoFarLocked is how much life `player` has lost this turn — the
// counter an activation reads before its cost and after its rider.
// Caller must hold g.mu.
func (g *Game) lifeLostSoFarLocked(player uuid.UUID) int {
	return g.TurnTallyFor(player).LifeLost
}

// tagLifeLossManaLocked tags the mana a mana ability produced as mana from
// an ability that caused its controller to lose life, when it did: the
// controller's life lost this turn is now more than `lostBefore`, read
// before the ability's cost was paid. `mark` is the pool before the
// production; `run` is the activation's ManaAbilityRun, naming the colour
// picks it queued (empty when it queued none). Nothing happens when no
// life was lost. Caller must hold g.mu for write.
func (g *Game) tagLifeLossManaLocked(p *Player, lostBefore int, mark manaPoolMark, run string) {
	if p == nil || g.lifeLostSoFarLocked(p.ID) <= lostBefore {
		return
	}
	pool := p.ManaPool
	if mark.runs > len(pool) {
		// The pool shrank under the production: nothing here is known to
		// be its mana, so nothing is tagged (the weaker direction).
		mark = manaPoolMark{runs: len(pool)}
	}
	var out ManaPool
	out = append(out, pool[:mark.runs]...)
	if mark.runs > 0 {
		// A token merged into the old last run: split the new mana off it.
		last := out[mark.runs-1]
		if grew := last.N() - mark.lastN; grew > 0 && !last.LifeLoss {
			out[mark.runs-1] = last.withN(mark.lastN)
			added := last.withN(grew)
			added.LifeLoss = true
			out = append(out, added)
		}
	}
	for _, t := range pool[mark.runs:] {
		t.LifeLoss = true
		out = appendRun(out, t)
	}
	p.ManaPool = out
	if run == "" {
		return
	}
	for i := range g.PendingChoices {
		if g.PendingChoices[i].ManaAbilityRun == run {
			g.PendingChoices[i].ManaLifeLoss = true
		}
	}
}

// manaAbilityLosesLife is the auto-tapper's prediction of the same fact:
// the ability pays life or declares a rider that deals its controller
// damage. A rider the planner cannot read is never planned at all
// (autoTapAbilityAccepts), so these two numbers are the whole answer for
// an ability it may tap.
func manaAbilityLosesLife(a *ManaAbilityShape) bool {
	return a != nil && (a.LifeCost > 0 || a.RiderSelfDamage > 0)
}

// plannedKindsOf is what the mana one planned ability of `c` would carry:
// the permanent's kinds, plus ManaSourceLifeLoss when the ability loses
// life (manaAbilityLosesLife).
func plannedKindsOf(c Card, a *ManaAbilityShape) ManaSourceKinds {
	k := manaSourceKindsOf(c)
	if manaAbilityLosesLife(a) {
		k |= ManaSourceLifeLoss
	}
	return k
}

// hasLifeLosingManaAbility reports whether any mana ability the engine
// reads for c would lose life (manaAbilityLosesLife): the source-level
// half of the auto-tapper's S11-08 exclusion, which keeps a painland and
// drops a Forest. The planner then takes only the losing ability
// (autoTapCandidateQualifies).
func hasLifeLosingManaAbility(c Card) bool {
	for _, a := range manaAbilitiesOf(&c) {
		if manaAbilityLosesLife(&a) {
			return true
		}
	}
	return false
}

// autoTapCandidateQualifies reports whether the mana one planned ability
// of c would make may pay under the wish's spend context: its kinds
// (plannedKindsOf) meet the context's source restriction and the cost's.
// Only the life-loss kind can differ between two abilities of one
// permanent, so this is the ability-level half of
// excludeNonQualifyingSourcesLocked.
func (w *autoTapWish) autoTapCandidateQualifies(c Card, a *ManaAbilityShape) bool {
	if w == nil {
		return true
	}
	only := w.spend.SourceOnly
	cost := w.spend.costSourceOnly
	if !only.Has(ManaSourceLifeLoss) && !cost.Has(ManaSourceLifeLoss) {
		return true
	}
	k := plannedKindsOf(c, a)
	return (only == 0 || k.HasAny(only)) && (cost == 0 || k.HasAny(cost))
}
