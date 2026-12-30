package heuristic

import (
	"math"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_draw_lethal.go is Config.OneDrawFromLethal (#8587, #8474 piece 2,
// ADR 0247 §3): an opponent whose next swing at the bot is lethal now, or
// one card short of lethal, has the creature that puts it there priced at
// the lethal-threat level, scaled by the chance it has that card. The
// chance is read from public information only.
//
// Before, a creature's removal was priced by its body and its seat's
// table threat. #6660's CommanderSwingLethal priced the creature that
// makes a seat's swing lethal only when that creature was a commander,
// and nothing read a swing that was a pump, a burn spell or a hasty body
// short of killing the bot.
//
// For opposing creature c, its controller's next all-in swing at the bot
// is counted as commanderMakesSwingLethal counts it (every creature that
// seat has, grown by its activated rows, with its declared attack tokens,
// against the bot's creatures as blockers, crackBackPower), with c and
// without c:
//
//   - met now: with c the swing reaches the bot's life and without c it
//     does not. Priced at least LethalClockFloor.
//   - one draw away: with c the swing falls short by at most the seat's
//     one-card reach, and without c it falls short by more. Priced at
//     least LethalClockFloor × min(1, chance / OneDrawLethalShare).
//
// The reach and the chance (oneDrawLethalChance) read only what the
// seat's view shows:
//
//   - a card in that seat's hand the bot has seen (KnownByYou: a reveal,
//     a Ninja's hit) that adds at least the gap to the swing, as its
//     declared purpose reads (oneCardReach: burn at a player or each
//     opponent, a pump, a team pump times the attackers, a hasty body),
//     is counterKnownShare;
//   - otherwise the swing must fall short by at most oneDrawReach, and
//     the chance is 1 − (1 − d)^n: n is the seat's unseen hand plus its
//     next draw, and d is a Commander base rate per card of a burn spell,
//     pump or hasty body that adds oneDrawReach, oneDrawReachRG for a
//     seat that may cast red or green (its visible commanders' colours;
//     the wire carries no colour identity), oneDrawReachOther otherwise.
//
// A card in an opponent's hand that the bot has not seen, and every card
// of its library, never reach the estimate, whatever the view carries
// (one_draw_lethal_internal_test.go).

// oneDrawReach is the damage one unseen card is taken to add to a swing:
// a Lightning Bolt, a Giant Growth, a hasty three-power body.
const oneDrawReach = 3

// oneDrawReachRG and oneDrawReachOther are the share of a Commander
// deck's 99 cards that add oneDrawReach to a swing from hand, for a deck
// that may cast red or green (burn, pumps, haste: about 6) and for one
// that may not (an anthem, a drain: about 3). Rough base rates, in the
// style of ADR 0246's counter density.
const (
	oneDrawReachRG    = 0.06
	oneDrawReachOther = 0.03
)

// oneDrawLethalShare is Config.OneDrawLethalShare's default: the chance
// at which a swing one card short is priced as a lethal one.
const oneDrawLethalShare = 0.5

// oneDrawSeat is the PlayerView of seat, or nil.
func (st *state) oneDrawSeat(seat string) *protocol.PlayerView {
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == seat {
			return &st.view.Seats[i]
		}
	}
	return nil
}

// oneDrawMayCast reports whether seat's deck may hold cards of any of
// colours: true unless its commanders are all visible and none of them
// has one. As mayCastBlue reads blue.
func (st *state) oneDrawMayCast(seat string, colours ...string) bool {
	found := false
	check := func(c *protocol.CardView) bool {
		found = true
		for _, col := range colours {
			if hasColor(c, col) {
				return true
			}
		}
		return false
	}
	if pv := st.oneDrawSeat(seat); pv != nil {
		for j := range pv.Command.Cards {
			if c := &pv.Command.Cards[j]; c.IsCommander && check(c) {
				return true
			}
		}
	}
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.IsCommander && c.Owner == seat && check(c) {
			return true
		}
	}
	return !found
}

// oneCardReach is the damage card c, cast from hand by its controller
// before its swing, adds to that swing of attackers creatures, as its
// declared purpose reads it: burn at a player or each opponent, the
// largest pump it gives one creature, a team pump on every attacker, or
// a hasty body's power. 0 for anything else.
func oneCardReach(c *protocol.CardView, attackers int) int {
	if c == nil {
		return 0
	}
	r := 0
	if isCreature(c) && hasKeyword(c, "haste") {
		r = combatPower(c)
	}
	pv := c.Purpose
	if pv == nil {
		return r
	}
	r = max(r, pv.DamageEachOpponent)
	if tp := pv.TeamPump; tp != nil && attackers > 0 {
		r = max(r, tp.Power*attackers)
	}
	if pv.Targets != nil {
		for _, e := range *pv.Targets {
			r = max(r, e.Damage+e.LifeLoss)
			if e.Pump != nil && e.UntilEndOfTurn != "harm" && attackers > 0 {
				r = max(r, e.Pump.Power)
			}
		}
	}
	return r
}

// oneDrawLethalChance is the chance opposing seat, whose swing of
// attackers creatures falls gap short of the bot's life, holds or draws
// by its next turn a card that adds gap, from public information only,
// and the reach that card is taken to add: the most a seen card in its
// hand adds, or oneDrawReach.
func (st *state) oneDrawLethalChance(seat string, gap, attackers int) (chance float64, reach int) {
	o := st.evals[seat]
	if o == nil || o.Eliminated || seat == st.me || gap <= 0 {
		return 0, 0
	}
	pv := st.oneDrawSeat(seat)
	if pv == nil {
		return 0, 0
	}
	known, seen := 0, 0
	for i := range pv.Hand.Cards {
		c := &pv.Hand.Cards[i]
		if !c.KnownByYou {
			continue
		}
		known++
		seen = max(seen, oneCardReach(c, attackers))
	}
	top := st.oneDrawKnownTop(pv)
	if top != nil {
		// #9263: its next draw is public; it counts as a seen card.
		seen = max(seen, oneCardReach(top, attackers))
	}
	if seen >= gap {
		return counterKnownShare, seen
	}
	if gap > oneDrawReach {
		return 0, 0
	}
	d := oneDrawReachOther
	if st.oneDrawMayCast(seat, "R", "G") {
		d = oneDrawReachRG
	}
	n := max(o.Hand-known, 0)
	if o.Library > 0 && top == nil {
		n++
	}
	if n == 0 {
		return 0, 0
	}
	return 1 - math.Pow(1-d, float64(n)), oneDrawReach
}

// oneDrawSides is the bot's creatures and opposing seat's that could
// swing at it next turn: theirs, and left, theirs outside gone.
func (st *state) oneDrawSides(seat string, gone map[string]bool) (theirs, left, mine []*protocol.CardView) {
	for i := range st.view.Battlefield.Cards {
		x := &st.view.Battlefield.Cards[i]
		if !isCreature(x) {
			continue
		}
		switch {
		case x.Controller == st.me:
			mine = append(mine, x)
		case x.Controller == seat && !hasKeyword(x, "defender") && combatPower(x) > 0:
			theirs = append(theirs, x)
			if !gone[x.InstanceID] {
				left = append(left, x)
			}
		}
	}
	return theirs, left, mine
}

// oneDrawWithout is opposing seat's next all-in swing at the bot without
// the creatures in gone, as commanderMakesSwingLethal counts it: 0 when
// seat has no creature to swing.
func (st *state) oneDrawWithout(seat string, gone map[string]bool) int {
	theirs, left, mine := st.oneDrawSides(seat, gone)
	if len(theirs) == 0 {
		return 0
	}
	left = st.grownTeam(seat, left, gone)
	if len(left) > 0 {
		for _, t := range st.attackTokensOf(seat, st.me) {
			keep := true
			for id := range gone {
				if strings.HasPrefix(t.InstanceID, "attack-token:"+id+":") {
					keep = false
				}
			}
			if keep {
				left = append(left, t)
			}
		}
	}
	return crackBackPower(st, left, mine)
}

// oneDrawLethalFloor is the least removal of opposing creature c is
// worth because its controller's next swing at the bot is lethal, or one
// card short, with c and not without it: 0 with the switch off, for a
// creature that changes no such swing, and for the bot's own or a
// teammate's.
func (st *state) oneDrawLethalFloor(cfg Config, c *protocol.CardView) float64 {
	if !cfg.OneDrawFromLethal || c == nil || st.view == nil || st.seat == nil || !isCreature(c) {
		return 0
	}
	seat := c.Controller
	if seat == "" || seat == st.me || st.mate(seat) || !st.isOpponent(seat) {
		return 0
	}
	life := st.seat.Life
	if life <= 0 || (st.myEval != nil && (st.myEval.CantLoseLife || st.myEval.NoDamage)) {
		return 0
	}
	// The swing with c is the same for every creature of seat's, so it
	// is kept (one_draw_swing_memo.go); the one without c is asked only
	// where the answer can still be more than 0.
	with, attackers := st.oneDrawWith(seat)
	if with <= 0 {
		return 0
	}
	gone := map[string]bool{c.InstanceID: true}
	if with >= life {
		without := st.oneDrawWithout(seat, gone)
		if with <= without || without >= life {
			// Lethal without it too: its removal saves nothing.
			return 0
		}
		return cfg.LethalClockFloor
	}
	gap := life - with
	chance, reach := st.oneDrawLethalChance(seat, gap, attackers)
	if chance <= 0 {
		return 0
	}
	without := st.oneDrawWithout(seat, gone)
	if with <= without || life-without <= reach {
		// Without c, the same card still finishes the bot.
		return 0
	}
	share := cfg.OneDrawLethalShare
	if share <= 0 {
		share = oneDrawLethalShare
	}
	return min(1, chance/share) * cfg.LethalClockFloor
}
