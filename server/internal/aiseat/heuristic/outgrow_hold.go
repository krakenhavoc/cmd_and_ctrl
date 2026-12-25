package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// outgrow_hold.go is #8065's Config.ReleaseBeforeOutgrow: a held damage
// spell is cast while it still kills its pick.
//
// #6596's hold keeps instant removal for the end step before the bot's
// untap, or for the pick's attack. A damage spell's kill can be gone by
// then: in data83's 60 Standard games, 4 of 40 held Burst Lightnings lost
// their pick that way, and the holder lost all 4 games. Three were a 2/2
// Mossborn Hydra whose controller's land drop doubled it to 4/4; the
// fourth was a kicked Burst at a 4/4 Wildwood Scourge passed with
// Overrun on the stack (+7.08, "hold for an opponent's turn"), which made
// it a 7/7 trampler. #6691's stack release reads only an item that
// targets the pick, and Overrun targets nothing.
//
// So the hold lets go when the damage kills the pick now and would not
// after what is about to grow it:
//
//   - one more land for a landfall row of the pick's own that puts +1/+1
//     counters on it (`counters`) or doubles them (`doubles_counters`),
//     while its controller is the active player with a land drop left
//     before its end step, or while a trigger of the pick's is on the
//     stack (the land is in, its trigger is not resolved);
//   - an opposing spell on the stack whose declared team pump reaches the
//     pick (Overrun's +3/+3).
//
// The bot's own turn is left alone: it gets priority in the controller's
// upkeep, before the land, and casting there spends nothing a sorcery-
// speed cast would keep.

// pickOutgrowsDamage reports whether a held cast's damage at pick t kills
// bc now and would not once bc has grown (Config.ReleaseBeforeOutgrow).
func (p *Policy) pickOutgrowsDamage(st *state, card *protocol.CardView, cp castParams, t targetRef, bc *protocol.CardView) bool {
	if !p.cfg.ReleaseBeforeOutgrow || bc == nil || !isCreature(bc) || bc.Controller == st.me {
		return false
	}
	e := entryAtKicker(castEntryFor(card, cp, t), cp, p.cfg.PriceKickedDamage)
	if e == nil || e.Damage <= 0 || e.DamageIsX || !damageKills(card, bc, e.Damage) {
		return false
	}
	grow := max(st.landfallGrowthAhead(p.cfg, bc), st.teamPumpOnStack(bc))
	if grow <= 0 {
		return false
	}
	grown := *bc
	grown.Toughness += grow
	return !damageKills(card, &grown, e.Damage)
}

// landfallGrowthAhead is the toughness one more land gives bc through its
// own landfall rows, when that land is still to come before the hold's
// window: its controller is the active player and has a land drop left
// this turn, short of its end step, or a trigger of bc's is on the
// stack. Zero otherwise.
func (st *state) landfallGrowthAhead(cfg Config, bc *protocol.CardView) int {
	grow := 0
	for _, r := range bc.AbilityRows {
		if r.Kind != "triggered" || r.Purpose == nil || !landfallRowRead(cfg, r.Purpose.LandfallPayoff) {
			continue
		}
		l := r.Purpose.LandfallPayoff
		switch {
		case l.DoublesCounters && !bc.CantHaveCounters:
			grow += max(bc.Counters["+1/+1"], 1)
		case l.Counters > 0 && !bc.CantHaveCounters:
			grow += l.Counters
		}
	}
	if grow == 0 {
		return 0
	}
	if st.ownTriggerOnStack(bc) {
		return grow
	}
	if st.myTurn || st.activeID() != bc.Controller {
		return 0
	}
	switch st.step {
	case "end", "cleanup":
		return 0
	}
	seat := st.seatByID(bc.Controller)
	if seat == nil || seat.LandsPlayedThisTurn >= seat.LandDropsPerTurn {
		return 0
	}
	return grow
}

// ownTriggerOnStack reports whether an opponent's stack item has bc as
// its source.
func (st *state) ownTriggerOnStack(bc *protocol.CardView) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me && it.SourceCardID == bc.InstanceID {
			return true
		}
	}
	return false
}

// teamPumpOnStack is the most toughness a spell of bc's controller on
// the stack gives bc through a declared team pump that reaches it.
func (st *state) teamPumpOnStack(bc *protocol.CardView) int {
	grow := 0
	for i := range st.view.Stack.Cards {
		c := &st.view.Stack.Cards[i]
		if c.Controller != bc.Controller || c.Controller == st.me || c.Purpose == nil || c.Purpose.TeamPump == nil {
			continue
		}
		if !pumpReaches(c.Purpose, bc) {
			continue
		}
		grow = max(grow, c.Purpose.TeamPump.Toughness)
	}
	return grow
}
