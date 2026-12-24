package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// standing_grants.go is Config.KillCountsStandingGrants (#6724): a
// permanent whose static ability pumps the bot's team joins the kill
// search.
//
// The search read a team pump only from a spell's or an enters effect's
// declaration (Overrun, Craterhoof), so a permanent that gives the same
// thing for as long as it stays was no piece of a kill, though what it
// gives counts from the moment it resolves:
//
//   - judged-6f25a146-1963-s3: Echoing Assault's "Creature tokens you
//     control have menace" gets eight Rabbits past four blockers, at a
//     seat on 7;
//   - judged29's judged-1dffd6a4-1826-s2: Archetype of Imagination gives
//     22 power flying and takes it from the two creatures that could have
//     blocked a flier, at a seat on 14.
//
// The card declares it (Purpose.StandingGrant). The grant becomes a pump
// on each creature it reaches (killPiece's targetPump), the ones in hand
// that a line may cast with haste included. Haste lets a summoning-sick
// creature attack (CR 702.10b), and with the switch on that is so for a
// targeted pump that gives it too.

// addStandingGrants gives k the standing grant of the permanent it casts.
func (p *Policy) addStandingGrants(st *state, k *killPiece, card *protocol.CardView, cp castParams) {
	if !p.cfg.KillCountsStandingGrants || k.pump != nil || card.Unimplemented || !isPermanentSpell(card) ||
		cp.AlternativeCost != "" || card.Purpose == nil || card.Purpose.StandingGrant == nil {
		return
	}
	g := card.Purpose.StandingGrant
	reach := func(c *protocol.CardView) {
		if !isCreature(c) || g.TokensOnly && !c.IsToken {
			return
		}
		if k.targetPump == nil {
			k.targetPump = map[string]*protocol.PumpView{}
		}
		k.targetPump[c.InstanceID] = mergePump(k.targetPump[c.InstanceID], &g.Pump)
	}
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me {
			reach(c)
		}
	}
	// A creature the line casts, the source among them.
	if st.seat != nil {
		for i := range st.seat.Hand.Cards {
			reach(&st.seat.Hand.Cards[i])
		}
		for i := range st.seat.Command.Cards {
			reach(&st.seat.Command.Cards[i])
		}
	}
	if !g.OpponentsLoseFlying || g.TokensOnly || !slices.Contains(g.Pump.Keywords, "flying") {
		return
	}
	// Every attacker flies, so a flier that loses flying and has no reach
	// can block none of them (CR 702.9b).
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me && isCreature(c) && !c.Tapped && hasKeyword(c, "flying") && !hasKeyword(c, "reach") {
			k.removes = append(k.removes, c.InstanceID)
		}
	}
}
