package game

import "github.com/google/uuid"

// phyrexian_strike_board.go — tap86, #9283. Under K'rrik, Son of Yawgmoth
// every {B}-bearing symbol can be paid with 2 life (ADR 0131), and a claim
// smaller than the cost's life-payable symbols leaves the engine to pick
// which are struck. PhyrexianLifePlan is pure and reads only the floating
// pool, which is empty under the auto-tapper, and #9258 strikes the
// narrowest symbol first. Two symbols neither of which is narrower ({B/R}
// and {W/B}: the same width, neither's colours inside the other's) went in
// printed order: Evil Boros Charm claiming one beside an Island, Tropical
// Island and Karplusan Forest struck the {B/R} and was refused, where
// striking the {W/B} lets Karplusan's {R} pay.
//
// PhyrexianLifeStrikes lists the strikes such a tie allows (PhyrexianLifePlan's
// first), and phyrexianLifePlanOnBoardLocked picks among them for an
// auto-paid payment: the first the floating pool and the untapped sources
// fund together (ADR 0118's top-up), and of two that both fund, a later one
// only when its plan leaves the held cards strictly better placed
// (heldAboveKeep). The cast's auto-tap plans with it, the auto-tap preview
// shows it, and the move list offers a claim when any strike is
// affordable, so the three agree. The payment that follows strikes from the
// pool the plan filled: PhyrexianLifePlan first strikes a symbol no
// floating mana pays, which is the one the plan left unfunded, and
// phyrexianLifePlanPaid takes another strike only when the pool pays
// it and not the first.
//
// NEVER WEAKER, NEVER STRONGER: the life is the same for every strike (2
// per symbol, CR 107.4f; ADR 0131), the claim is the player's number, and
// the printed-order strike is still taken whenever it funds and nothing
// held does better. Which symbols the life pays for is the caster's choice
// under CR 601.2h, so the engine picking one that can be paid is the
// choice a player paying by hand would make.

// phyrexianLifePlanOnBoardLocked is PhyrexianLifePlan for an auto-paid
// payment by `controller`, choosing among PhyrexianLifeStrikes by what the
// board funds (see the file comment). `excluded` is what the payment's
// auto-tap will not spend.
//
// Read-only. Caller must hold g.mu.
func (g *Game) phyrexianLifePlanOnBoardLocked(controller uuid.UUID, cost ParsedCost, xValue int, ctx ManaSpendContext, n int, excluded map[uuid.UUID]bool) (ParsedCost, int) {
	p := g.playerByIDLocked(controller)
	if p == nil {
		return cost, 0
	}
	first, life := PhyrexianLifePlan(cost, p.ManaPool, ctx, n)
	strikes := PhyrexianLifeStrikes(cost, p.ManaPool, ctx, n)
	if len(strikes) < 2 {
		return first, life
	}
	owed := ctx.WithLifeOwed(life)
	var funded []ParsedCost
	for _, c := range strikes {
		if g.AutoTapTopUpForEffectExcluding(controller, c, xValue, owed, excluded) {
			funded = append(funded, c)
		}
	}
	switch len(funded) {
	case 0:
		return first, life
	case 1:
		return funded[0], life
	}
	return g.heldBestStrikeLocked(p, funded, xValue, owed, excluded), life
}

// heldBestStrikeLocked is the first of `strikes`, each funded, unless a
// later one's plan leaves `p`'s held cards strictly better placed
// (heldAboveKeep).
//
// Caller must hold g.mu.
func (g *Game) heldBestStrikeLocked(p *Player, strikes []ParsedCost, xValue int, ctx ManaSpendContext, excluded map[uuid.UUID]bool) ParsedCost {
	wish := g.autoTapWishFor(p.ID, ctx, 0)
	held := wish.heldCardsRead(g, p.ID)
	if len(held) == 0 {
		return strikes[0]
	}
	sources := gatherWishedSources(g, p.ID, excluded, wish)
	best, bestAt := heldScore{}, -1
	for i, c := range strikes {
		plan, short, ok := g.autoTapTopUpLocked(p.ID, c, xValue, ctx, excluded, 0)
		if !ok {
			continue
		}
		paid := short
		j := &heldJudge{g: g, wish: wish, controller: p.ID, held: held, lands: landDropColors(g, p.ID), base: excluded,
			sources: heldSourceMemo(g, wish), paid: &paid}
		sc, _ := j.judge(plan, sources)
		if bestAt < 0 || sc.heldAboveKeep(best) {
			best, bestAt = sc, i
		}
	}
	if bestAt < 0 {
		return strikes[0]
	}
	return strikes[bestAt]
}

// phyrexianLifePlanPaid is PhyrexianLifePlan for the payment itself,
// after any auto-tap: the first strike, unless the floating pool cannot pay
// it and pays another of PhyrexianLifeStrikes. Pure on the pool.
func phyrexianLifePlanPaid(cost ParsedCost, pool ManaPool, xValue int, ctx ManaSpendContext, n int) (ParsedCost, int) {
	first, life := PhyrexianLifePlan(cost, pool, ctx, n)
	strikes := PhyrexianLifeStrikes(cost, pool, ctx, n)
	if len(strikes) < 2 || pool.CanPayFor(first, xValue, ctx) {
		return first, life
	}
	for _, c := range strikes[1:] {
		if pool.CanPayFor(c, xValue, ctx) {
			return c, life
		}
	}
	return first, life
}

// PhyrexianLifePlanOnBoardForEffect is phyrexianLifePlanOnBoardLocked for
// the auto-tap preview, which reads under the game's lock.
func (g *Game) PhyrexianLifePlanOnBoardForEffect(controller uuid.UUID, cost ParsedCost, xValue int, ctx ManaSpendContext, n int, excluded map[uuid.UUID]bool) (ParsedCost, int) {
	return g.phyrexianLifePlanOnBoardLocked(controller, cost, xValue, ctx, n, excluded)
}
