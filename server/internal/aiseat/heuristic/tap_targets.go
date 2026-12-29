package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_targets.go is #6968's Config.PriceTapPicks: the pick of an
// ability of the bot's own whose whole text taps one target ("Sacrifice
// an Eldrazi Scion: Tap target creature.") is priced by what the tap
// stops, not as removal.
//
// Such a row declares no purpose, so targetsValue priced an opposing
// creature as answered, scaled by its worth, whatever its state: Drowner
// of Hope sacrificed a Scion to tap a Steelbane Hydra that was already
// tapped, at +15.99, 17 times in 5 round-12 judged games
// (bbcde329-1415-s3). A tap stops three things, and only for a while:
//
//   - a blocker, on the bot's own turn before blocks: worth the attack it
//     opens, read the way a "can't block" is (cantBlockValue, #4977);
//   - an attacker, on its controller's turn before attackers are
//     declared: a share of the creature (tapAttackShare), for the attack
//     it does not make that turn;
//   - nothing else. An already-tapped creature, or one tapped on a third
//     player's turn or after combat, is worth nothing. A {T} ability is
//     not counted: its controller can use it in response.
//
// A pick of the bot's own creature, or of anything but a creature on the
// battlefield, keeps the ordinary price.

// tapOnlyEffect matches an ability text whose whole effect taps one
// target creature or permanent.
var tapOnlyEffect = regexp.MustCompile(`^tap (?:up to one )?target (?:creature|permanent|artifact or creature|creature or artifact|nonland permanent)(?: an opponent controls| you don't control| defending player controls)?\.?$`)

// tapAttackShare is the part of an opposing creature's removal price a
// tap is worth on its controller's turn before attackers: the attack it
// does not make, once.
const tapAttackShare = 0.25

// tapOnlyLabel reports whether an ability label's effect only taps its
// target: the text after its "<card> — " prefix and its cost.
func tapOnlyLabel(label string) bool {
	l := strings.ToLower(strings.TrimSpace(label))
	if i := strings.Index(l, "\u2014 "); i >= 0 {
		l = l[i+len("\u2014 "):]
	}
	if i := strings.Index(l, ": "); i >= 0 {
		l = l[i+2:]
	}
	return tapOnlyEffect.MatchString(strings.TrimSpace(l))
}

// splitTapPicks splits targets into the opposing creatures on the
// battlefield, which a tap-only ability prices by tapPicksValue, and the
// rest, which keep the ordinary price.
func (st *state) splitTapPicks(targets []targetRef) (rest []targetRef, picks []*protocol.CardView) {
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind != "player" && c != nil && c.Controller != st.me && isCreature(c) {
			picks = append(picks, c)
			continue
		}
		rest = append(rest, t)
	}
	return rest, picks
}

// tapPicksValue is what tapping picks, opposing creatures, stops now.
// With Config.TapsSpareTeammate a teammate's creature stops nothing
// (#10134): it is left out, so every row that prices its picks here (a
// row or mode that declares it only taps, a stun, a trigger's pick)
// gives it nothing, as tapsOwn already refuses a tap-only row's.
func (p *Policy) tapPicksValue(st *state, picks []*protocol.CardView) float64 {
	var untapped []*protocol.CardView
	for _, c := range picks {
		if !c.Tapped && !st.tapsMateCard(c) {
			untapped = append(untapped, c)
		}
	}
	if len(untapped) == 0 {
		return 0
	}
	if st.myTurn {
		// A blocker the bot's attack no longer meets. cantBlockValue is
		// zero once blocks are declared or outside the bot's combat.
		return p.openedAttack(st, untapped, true)
	}
	switch st.step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
	default:
		return 0
	}
	active := ""
	if as := st.view.Turn.ActiveSeat; as >= 0 && as < len(st.view.Seats) {
		active = st.view.Seats[as].ID
	}
	var v float64
	for _, c := range untapped {
		if c.Controller != active || c.Power <= 0 || hasKeyword(c, "defender") ||
			(c.SummoningSick && !hasKeyword(c, "haste")) {
			continue
		}
		v += tapAttackShare * st.w.CreatureValue(c) * p.cfg.RemovalConfidence
	}
	return v
}

// pickTapsOnly reports whether a pick_target answers an ability of the
// bot's own whose text only taps its target.
func (st *state) pickTapsOnly(ch *protocol.PendingChoiceView) bool {
	if ch == nil || ch.PickTarget == nil {
		return false
	}
	if src := st.bf[ch.Source]; src == nil || src.Controller != st.me {
		return false
	}
	return tapOnlyLabel(sharedKeyLabel(ch.SharedTargetKey))
}
