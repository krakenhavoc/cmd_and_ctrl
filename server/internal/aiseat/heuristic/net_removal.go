package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// net_removal.go prices removal net of what its target's controller
// gets back (#2679, NetRemoval).
//
// targetsValue prices every opposing permanent a spell points at as
// removed: its value × RemovalConfidence × leaderBoost. Two kinds of
// removal hand something back, and that price could see neither.
//
// A COMMANDER comes back. A commander destroyed, exiled, bounced or
// tucked may go to the command zone instead (CR 903.9a, 903.9b), and
// its owner casts it again for an additional {2} for each previous cast
// from there (CR 903.8). What the removal takes is that tax and the
// turn the body is away, not the body. So an opposing commander that
// its opponent owns is priced at
//
//	min(its value, 2 × CommanderTax + DamageToOpponent × power)
//
// before the same RemovalConfidence and leaderBoost: CommanderTax is
// what Strength already charges a seat per cast from the command zone,
// counted twice for the {2}, and one turn of the commander is the
// damage it does not deal while it is away, at the unit the attack
// planner prices a point of damage with. Nothing from the catalog is
// needed: `is_commander` is on the wire. A commander the bot owns that
// an opponent controls keeps its full price, since it comes back to the
// bot.
//
// A declared GIFT comes back. A target entry's `returns` (#2679) says
// what the target's controller is given when it is removed: Rapid
// Hybridization's 3/3, Swords to Plowshares' life, Path to Exile's land.
// It is valued as that seat would value it on its board, and charged on
// the same scale as the removal, value × RemovalConfidence ×
// leaderBoost, so the move is worth the removal less the gift:
//
//   - a creature token at its body (CreatureValue of a token of the
//     printed size);
//   - life equal to the target's power at what Strength counts it;
//   - a land at ManaSource.
//
// An own target with a declared return is priced as a loss, not a helpful
// pick (#4319). Creature tokens can replace a creature's body; they do
// not replace a land, mana rock, planeswalker or commander's role.
// For those resources we conservatively give no credit for the token body.
// With NetRemoval off the old target prices are retained.
//
// A permanent of the bot's that an opponent's item on the stack already
// removes (doomedOnStack) is lost either way (#7206,
// Config.SalvageDoomedOwn): removal with a declared return at it is worth
// the return alone, creature tokens included, and resolving first leaves
// the opponent's spell without its target. Seed 170010, table A: Pongify
// at simic-ramp's own Tatyova under esper-control's Mortify was priced
// at the commander's loss, −5.05, and the bot passed at 5 life.

// commanderRemovalValue is what removing permanent c takes from its
// controller, when c is an opposing commander that comes back: the tax
// and one turn of the body, never more than its value. `full` is the
// value the removal would otherwise be priced at, before
// RemovalConfidence and leaderBoost.
func (st *state) commanderRemovalValue(cfg Config, c *protocol.CardView, full float64) float64 {
	if !cfg.NetRemoval || c == nil || !c.IsCommander || c.Controller == st.me || c.Owner == st.me {
		return full
	}
	back := 2*st.w.CommanderTax + cfg.DamageToOpponent*float64(max(c.Power, 0))
	// #7212 (commander_engine.go): and one turn of what its engine yields.
	back += st.commanderEngineTurn(cfg, c)
	// #6719 (commander_pick.go): in a target prompt, what the recast costs.
	return st.pickedCommanderValue(cfg, c, min(full, back), full)
}

// removalReturnsValue is what the move's declared returns give the
// controllers of the permanents it removes, priced on the removal's
// scale (RemovalConfidence × leaderBoost) so the caller subtracts it
// from the removal's price. Zero with NetRemoval off, for a pick with
// no `returns`, and for a permanent the bot controls.
func (p *Policy) removalReturnsValue(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.NetRemoval {
		return 0
	}
	var v float64
	for _, t := range targets {
		if t.Kind == "player" {
			continue
		}
		e := entryOf(t)
		if e == nil || e.Returns == nil {
			continue
		}
		c := st.bf[t.ID]
		if c != nil && st.passesAway(c) {
			if st.ownItemDooms(c) && st.ownSpellAt(c.InstanceID) {
				// data199 (salvage_pending.go): the bot's own removal on the
				// stack already takes it, and resolving first only trades
				// that spell's return for this one.
				continue
			}
			// #6924: the return is the bot's own (passing_control.go).
			v -= st.returnValue(c, e.Returns) + p.faceDownReturnValue(st, c, e.Returns)
			continue
		}
		if c == nil || c.Controller == st.me {
			continue
		}
		// #7894 (face_down_return.go): and the face-down 2/2 it hands over.
		back := st.returnValue(c, e.Returns) + p.faceDownReturnValue(st, c, e.Returns)
		v += back * p.cfg.RemovalConfidence * st.removalBoost(p.cfg, c)
	}
	return v
}

// returnValue is what one declared return is worth to the controller of
// the removed permanent c.
func (st *state) returnValue(c *protocol.CardView, r *protocol.TargetReturnView) float64 {
	var v float64
	if r.CreatureTokens > 0 {
		token := protocol.CardView{Power: r.TokenPower, Toughness: r.TokenToughness, IsToken: true, Controller: c.Controller}
		v += float64(r.CreatureTokens) * st.w.CreatureValue(&token)
	}
	if r.LifeEqualToPower && c.Power > 0 {
		if e := st.evals[c.Controller]; e != nil {
			v += st.w.lifeChange(e, c.Power)
		}
	}
	v += float64(r.Lands) * st.w.ManaSource
	return v
}

// salvagesDoomed reports whether permanent c of the bot's is one an
// opponent's item on the stack already removes (doomedOnStack) and no
// item on the stack answers that removal (#7206, Config.SalvageDoomedOwn):
// a counter already aimed at the Swords (judged-c423cb4b-1455-s0) means
// the permanent is not lost, and the salvage would be.
func (p *Policy) salvagesDoomed(st *state, c *protocol.CardView) bool {
	if !p.cfg.SalvageDoomedOwn || c == nil || !st.doomedOnStack(c, p.cfg.PriceStackRemoval, p.cfg.AbilitiesOnStack) {
		return false
	}
	if p.bounceOnlyDoom(st, c) {
		// #10366 (salvage_bounce.go): a bounce keeps the card.
		return false
	}
	items := st.view.StackItems
	for i := range items {
		it := &items[i]
		if it.Controller == c.Controller || !targetsID(it, c.InstanceID) {
			continue
		}
		for j := range items {
			if a := &items[j]; a.Controller != it.Controller && targetsID(a, it.SourceCardID) {
				return false
			}
		}
		if p.cfg.SalvageYieldsToOwnAnswer && c.IsCommander && c.Owner == st.me && st.canCounterItem(it) {
			// data31 (salvage_answer.go): the bot's own counter keeps
			// its commander.
			return false
		}
		if c.IsCommander && c.Owner == st.me && p.undoOnOffer(st, it) {
			// #9449 (undone_exiles.go): and so does removing the source of
			// an exile that ends when it leaves.
			return false
		}
	}
	return true
}

// targetsID reports whether stack item it targets the object id.
func targetsID(it *protocol.StackItemView, id string) bool {
	for _, ref := range it.Targets {
		if ref.ID == id {
			return true
		}
	}
	return false
}

// ownRemovalReturnValue replaces the generic own-target bonus with the
// return minus the permanent lost. Reporting a priced target also removes
// the spell's mana-value proxy, so spending a card must buy a real gain.
// self is the card being cast (nil when unknown).
func (p *Policy) ownRemovalReturnValue(st *state, t targetRef, e *protocol.TargetPurposeView, self *protocol.CardView) (float64, bool) {
	if !p.cfg.NetRemoval || t.Kind == "player" || e == nil || e.Returns == nil {
		return 0, false
	}
	c := st.bf[t.ID]
	if c == nil || c.Controller != st.me || st.passesAway(c) {
		return 0, false
	}
	if p.cfg.SalvageReadsOwnSalvage && st.ownSalvagePending(c) {
		// #10085 (salvage_pending.go): the bot's own salvage on the
		// stack already takes it.
		return 0, true
	}
	if p.salvagesDoomed(st, c) {
		// #7206: the stack takes it anyway.
		v := st.returnValue(c, e.Returns) + p.ownFaceDownReturn(st, c, e.Returns)
		if p.cfg.SalvageNetsDoomReturn {
			// data86 (salvage_doom_return.go): less what the removal
			// that takes it would have given back.
			v -= p.doomReturnValue(st, c)
			// #10452 (salvage_doom_return.go): and the tokens its own
			// death makes, which an exile salvage forfeits.
			v -= p.forfeitedDiesTokens(st, c, self, e)
		}
		return v, true
	}
	loss := p.ownLossValue(st, c)
	r := *e.Returns
	if !isCreature(c) || c.IsCommander {
		r.CreatureTokens, r.FaceDown = 0, 0
	}
	return st.returnValue(c, &r) + p.ownFaceDownReturn(st, c, &r) - loss, true
}

// untappedLoss is c as an own pick's loss is priced (#7749,
// Config.OwnLossUntapped): a tapped land or mana rock that untaps in its
// controller's next untap step is read untapped. TappedManaSource is the
// mana it can't make this turn, and removal takes every turn after that
// too. A source that won't untap keeps its frozen price, and a creature
// is left as it is. Read by ownRemovalReturnValue and, for a harmful
// pick of the bot's own permanent, opponentsChoiceValue.
func untappedLoss(cfg Config, c *protocol.CardView) *protocol.CardView {
	if !cfg.OwnLossUntapped || c == nil || !c.Tapped || WontUntap(c) || isCreature(c) {
		return c
	}
	u := *c
	u.Tapped = false
	return &u
}
