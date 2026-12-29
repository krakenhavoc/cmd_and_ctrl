package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_targets.go is #6896's Config.PriceUnpaidWard: the bot's own
// trigger aimed at an opponent's permanent with ward it cannot pay does
// nothing. Ward's trigger counters the ability unless its controller
// pays the cost (CR 702.21a), so with every land tapped Nelly Borca's
// suspect at Watcher of Hours (ward {3}) is countered, while Morska, with
// no ward, was on offer. Such a pick is priced as no pick at all, as
// destroy_targets.go prices a destroy at an indestructible permanent.
//
// The cost is read from the permanent's "Ward {N}" row or "ward {N}"
// keyword: mana against the bot's untapped sources and pool, "Pay N
// life" against its life (paying down to 0 loses), "Discard a card"
// against its hand. A cost the reader does not know is taken as payable,
// as before.

var wardLifeRe = regexp.MustCompile(`pay (\d+) life`)

// wardCost is the ward cost text of c, lower case, and whether c has
// ward at all.
//
// With readsRow (Config.WardCostReadsRow, #7534, judged48) a bare "ward"
// keyword in Abilities, which is how a game view lists it (Octavia,
// Living Thesis: Abilities ["ward"], row "Ward {8}"), does not end the
// search: the cost is read from the row. Without it the bare keyword
// returned an empty cost, which wardUnpayableAfter takes as payable, so
// Nelly Borca's suspect went at Octavia with every land tapped (seed
// 7585302) and the ward countered it.
func wardCost(c *protocol.CardView, readsRow bool) (string, bool) {
	if c == nil {
		return "", false
	}
	bare := false
	for _, a := range c.Abilities {
		l := strings.ToLower(strings.TrimSpace(a))
		if strings.HasPrefix(l, "ward") {
			cost := strings.TrimSpace(strings.TrimLeft(strings.TrimPrefix(l, "ward"), "—-: "))
			if cost == "" && readsRow {
				bare = true
				continue
			}
			return cost, true
		}
	}
	for i := range c.AbilityRows {
		l := strings.ToLower(strings.TrimSpace(c.AbilityRows[i].Label))
		if c.AbilityRows[i].Kind == "triggered" && strings.HasPrefix(l, "ward") {
			return strings.TrimSpace(strings.TrimLeft(strings.TrimPrefix(l, "ward"), "—-: ")), true
		}
	}
	return "", bare
}

// faceDownWard reports a face-down permanent whose face-down state has
// ward {2}: disguise (CR 702.168a) and cloak (CR 701.58a). The view shows
// a face-down permanent with no abilities (CR 708.2), so wardCost cannot
// see it (#7099, Config.FaceDownWard).
func faceDownWard(c *protocol.CardView) bool {
	if c == nil || !c.FaceDown {
		return false
	}
	switch c.FaceDownKind {
	case "disguised", "disguised_granted", "cloaked":
		return true
	}
	return false
}

// wardUnpayable reports a permanent of an opponent's whose ward the bot
// cannot pay now. With faceDown, a disguised or cloaked permanent's
// ward {2} counts.
func (st *state) wardUnpayable(c *protocol.CardView, faceDown bool) bool {
	return st.wardUnpayableAfter(c, faceDown, 0, 0)
}

// wardUnpayableAfter is wardUnpayable once the bot has spent `mana` of
// its untapped mana and `cards` cards of its hand on the move that
// targets c (ward_cast.go, #7275). faceDown is wardUnpayable's.
func (st *state) wardUnpayableAfter(c *protocol.CardView, faceDown bool, mana, cards int) bool {
	if c == nil || c.Controller == st.me || st.seat == nil {
		return false
	}
	cost, ok := wardCost(c, st.wardReadsRow)
	if !ok && faceDown && faceDownWard(c) {
		cost, ok = "{2}", true
	}
	// #7829: a ward an Equipment or Aura grants is that attachment's
	// triggered row, not one of c's (Config.WardReadsAttached).
	if (!ok || cost == "") && st.wardReadsAttached {
		if ac, aok := st.attachedWardCost(c); aok {
			cost, ok = ac, true
		}
	}
	if !ok || cost == "" {
		return false
	}
	if m := wardLifeRe.FindStringSubmatch(cost); m != nil {
		n, _ := strconv.Atoi(m[1])
		return st.myEval == nil || st.myEval.Life <= n
	}
	if strings.Contains(cost, "discard") {
		return len(st.seat.Hand.Cards)-cards <= 0
	}
	if strings.HasPrefix(cost, "{") {
		mc := parseManaCost(cost, 0)
		have := st.myMana + protocol.ManaPoolTotal(st.seat.ManaPool) - mana
		return mc.total() > have
	}
	return false
}

// attachedWardCost is the cost of a ward that a permanent attached to c
// grants it, lower case, and whether one does (#7829,
// Config.WardReadsAttached). The engine gives "Equipped creature has
// flying and ward {4}" (Winged Boots, and every effects.WardAttached
// card: Lavaspur Boots, Plate Armor, Sheltered by Ghosts, ...) to the
// attachment as a triggered "Ward {4}" row, and the host's own view
// shows no ward, so wardCost alone read Pteramander in Winged Boots as
// unwarded (data68, seed 680100: three Walking Ballista pings countered).
// The first attachment in battlefield order with a cost wins.
//
// A creature that lost all abilities after the attachment's grant has no
// ward from it (CR 613.7): Turn to Frog on a creature wearing Lavaspur
// Boots. The view marks such an attachment host_lost_grants, and
// Config.WardReadsLostGrant skips it (#9608).
func (st *state) attachedWardCost(c *protocol.CardView) (string, bool) {
	if c == nil || st.view == nil {
		return "", false
	}
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.AttachedTo == nil || a.AttachedTo.Kind != "card" || a.AttachedTo.ID != c.InstanceID {
			continue
		}
		if st.wardReadsLostGrant && a.HostLostGrants {
			continue
		}
		for j := range a.AbilityRows {
			l := strings.ToLower(strings.TrimSpace(a.AbilityRows[j].Label))
			if a.AbilityRows[j].Kind != "triggered" || !strings.HasPrefix(l, "ward") {
				continue
			}
			if cost := strings.TrimSpace(strings.TrimLeft(strings.TrimPrefix(l, "ward"), "—-: ")); cost != "" {
				return cost, true
			}
		}
	}
	return "", false
}

// dropUnpaidWard drops the picks of opposing permanents whose ward the
// bot cannot pay.
func (st *state) dropUnpaidWard(targets []targetRef, faceDown bool) []targetRef {
	var out []targetRef
	for _, t := range targets {
		if t.Kind != "player" && st.wardUnpayable(st.bf[t.ID], faceDown) {
			continue
		}
		out = append(out, t)
	}
	return out
}

// A suspect or goad (Nelly Borca, #6896) neither kills its pick nor
// lasts only a turn: a goaded creature must attack someone other than
// the bot until the bot's next turn (CR 701.15b), and a suspected one
// has menace and can't block for as long as it stays suspected (CR
// 701.60c). The removal price discounted a tapped creature and a
// commander (which "comes back"), so Morska, Undersea Sleuth, a tapped
// 4/5 commander, ranked under a summoning-sick 1/3. Such a pick is
// priced by the creature's whole body: untapped, as it will be when it
// attacks.

// goadsPick reports wording that suspects or goads its pick.
func goadsPick(text string) bool {
	return strings.Contains(text, "goad") || strings.Contains(text, "suspect")
}

// goadTargetsValue prices the picks of a suspect or goad. Its own
// creature is priced as before.
//
// suspects is a pick whose wording suspects it (Nelly Borca). With
// Config.SuspectSkipsSuspected (#7534, judged48) an opposing creature
// that is already suspected is worth nothing to it: a suspected
// permanent can't become suspected again (CR 701.60d), and Nelly's
// "goad all suspected creatures" goads it whatever the pick.
//
// cantBlocks is a pick whose wording also says it can't block this turn
// (Puppet Master, String Puller). With Config.HeadsUpGoadPicks
// (goad_heads_up.go) a goad-only pick, heads-up, is worth nothing unless
// the bot holds its attack or the rider stops a block this turn.
func (st *state) goadTargetsValue(cfg Config, targets []targetRef, goads, suspects, cantBlocks bool) float64 {
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if suspects && cfg.SuspectSkipsSuspected && t.Kind == "card" && c != nil && c.Controller != st.me && c.Suspected {
			continue
		}
		// judged25 (Config.GoadSkipsGoaded, goad_regoad.go): the bot's
		// second goad on a creature does nothing.
		if goads && cfg.GoadSkipsGoaded && t.Kind == "card" && c != nil && c.Controller != st.me && st.goadedByMe(t.ID) {
			continue
		}
		// #10118 (goad_team_cost.go): at a team table, the team's own
		// creature is a cost, not targetsValue's pump plus.
		if cost, ok := st.teamGoadPickCost(cfg, t, goads, suspects); ok {
			v -= cost
			continue
		}
		if t.Kind != "card" || c == nil || !isCreature(c) || c.Controller == st.me || st.goadSparesMate(cfg, c) {
			v += st.targetsValue(cfg, []targetRef{t})
			continue
		}
		if goads && cfg.HeadsUpGoadPicks && st.headsUpWith(c.Controller) && !st.holdsAttack(c) && (!cantBlocks || !st.mayBlockThisTurn(c)) {
			continue
		}
		body := *c
		body.Tapped, body.SummoningSick = false, false
		v += st.w.CreatureValue(&body)
	}
	return v
}
