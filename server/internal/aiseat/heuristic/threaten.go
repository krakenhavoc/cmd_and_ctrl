package heuristic

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// threaten.go is Config.PriceThreatens (#7025, #7118): "gain control of
// target creature until end of turn. Untap it. It gains haste" is priced
// by what its pick does for the bot this turn, not as removal.
//
// Coercive Recruiter's trigger declared nothing, so the bot took the most
// valuable body on the table: Yawgmoth, a 2/4 whose row eats the bot's own
// creatures, over an Atraxa that would have hit for 4 in the air
// (judged-d7889e01-582-s2); Thassa, no creature under the bot's devotion
// (54106 A); and its own ready Regal Behemoth, where the summoning-sick
// Raging Regisaur was the kill (judged-ca6e3e44-1515-s3).
//
// The catalog now declares the clause (TargetPurpose.Threatens). The pick
// is worth the bot's best swing with it under the bot's control, untapped
// and hasty, less the swing without it (swingAt, so the blocker an
// opponent loses counts too), LethalBonus when it is the kill, and, with a
// row of the bot's that sacrifices creatures for no mana, the removal the
// sacrifice makes of it. A permanent of the bot's that the untap and the
// haste change nothing about is below a pass, and so is one that is no
// creature under the bot. Outside the bot's turn before attackers there is
// no swing.

// threatenTie is the share of an opposing pick's value it keeps with no
// swing to make, so a trigger that must take something takes the most
// useful body.
const threatenTie = 0.02

// threatenValue prices one permanent pick whose entry declares a threaten.
func (p *Policy) threatenValue(st *state, t targetRef, e *protocol.TargetPurposeView) (float64, bool) {
	if !p.cfg.PriceThreatens || e == nil || !e.Threatens || t.Kind == "player" {
		return 0, false
	}
	c := st.bf[t.ID]
	if c == nil {
		return 0, false
	}
	// #10435: at a table that shares its turns (Two-Headed Giant) a
	// teammate's creature attacks this turn without the steal, so it is
	// priced as the bot's own (own_steal.go's team half, #10091).
	mine := c.Controller == st.me || (p.cfg.StealOwnDeclined && st.shareTeam(c.Controller, st.me))
	taken := *c
	taken.Controller = st.me
	taken.Tapped, taken.SummoningSick, taken.AttackingTarget, taken.BlockingTarget = false, false, "", ""
	if !hasKeyword(c, "haste") {
		taken.Abilities = append(slices.Clone(c.Abilities), "haste")
	}
	body := p.castAsGod(st, &taken)
	if mine && (c.AttackingTarget != "" || !isCreature(body) || (!c.Tapped && (!c.SummoningSick || hasKeyword(c, "haste")))) {
		return redundantGrant, true
	}
	v := p.threatenSwing(st, body)
	if !mine {
		v += threatenTie * st.hostWorth(p.cfg, c)
		if isCreature(body) && st.freeSacOutlet(p.cfg) {
			v = max(v, st.cardTargetValue(p.cfg, c.InstanceID))
		}
	}
	return v, true
}

// threatenRow is the purpose of the bot's trigger behind ch when its text
// is "gain control of target ... until end of turn" and its row declares no
// target entry: a card not yet declared, or a position recorded before the
// clause was. Nil for any other trigger.
func (p *Policy) threatenRow(st *state, ch *protocol.PendingChoiceView) *protocol.PurposeView {
	if !p.cfg.PriceThreatens {
		return nil
	}
	text := strings.ToLower(st.ownPickText(ch))
	if !strings.Contains(text, "gain control of target") && !strings.Contains(text, "gain control of another target") ||
		!strings.Contains(text, "until end of turn") {
		return nil
	}
	return &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Threatens: true}}}
}

// threatenSwing is the swing the bot gains with body on its side.
func (p *Policy) threatenSwing(st *state, body *protocol.CardView) float64 {
	if !st.myTurn || !isCreature(body) {
		return 0
	}
	switch st.step {
	case "upkeep", "draw", "precombat_main", "begin_combat":
	default:
		return 0
	}
	seat, err := uuid.Parse(st.me)
	if err != nil {
		return 0
	}
	at := func(cards []protocol.CardView) *state {
		v := *st.view
		v.Battlefield.Cards = cards
		// The swing is the coming combat's, whichever step this is.
		v.Turn.Step = "precombat_main"
		return p.newState(aiseat.Input{Seat: seat, View: v})
	}
	cards := slices.Clone(st.view.Battlefield.Cards)
	before := at(st.view.Battlefield.Cards)
	for i := range cards {
		if cards[i].InstanceID == body.InstanceID {
			cards[i] = *body
		}
	}
	after := at(cards)
	best := 0.0
	// By ID: the opponents are sorted by threat, which the steal changes.
	for _, o := range after.opps {
		was := before.evals[o.ID]
		if was == nil {
			continue
		}
		gain := p.swingAt(after, o) - p.swingAt(before, was)
		if p.lethalPush(after, o) && !p.lethalPush(before, was) {
			gain += p.cfg.LethalBonus
		}
		best = max(best, gain)
	}
	return best
}

// freeSacOutlet reports whether the bot controls a permanent with a
// sac_outlet row that costs no mana and no tap, so a creature it holds
// for the turn need not go back.
//
// #7712: it read st.mine, the bot's hand and command zone, so an outlet
// on the battlefield was never found and one still in hand counted. With
// Config.ThreatenBoardOutlets it reads the permanents the bot controls.
func (st *state) freeSacOutlet(cfg Config) bool {
	from := st.mine
	if cfg.ThreatenBoardOutlets {
		from = map[string]*protocol.CardView{}
		for _, c := range st.bfCards() {
			id := c.InstanceID
			if c.Controller == st.me {
				from[id] = c
			}
		}
	}
	for _, c := range from {
		for i := range c.ActivatedAbilities {
			r := &c.ActivatedAbilities[i]
			if r.Purpose != nil && r.Purpose.Declares("sac_outlet") && r.ManaCost == "" && !r.TapCost {
				return true
			}
		}
	}
	return false
}
