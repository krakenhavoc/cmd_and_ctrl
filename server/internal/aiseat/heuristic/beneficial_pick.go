package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// beneficial_pick.go is #6572's Config.PriceBeneficialPicks: a trigger's
// target that the effect helps.
//
// A pick_target prompt says nothing of what the trigger does to its
// pick, so targetsValue priced it as removal: an opponent's creature at
// its full value, the bot's own at the flat OwnPermanentTarget. Bristly
// Bill's landfall, Duskshell Crawler's and Ivy Lane Denizen's +1/+1
// counter then went on an opponent's Reveillark or Kokusho in 17 strength
// positions. A clause declared Beneficial (game.TargetSpec.Beneficial)
// helps what it picks, so the bot gives it to its own permanent, the best
// creature first (a counter on a creature that can attack is worth more
// than one on a 0/1), and an opponent's is priced below nothing: it is
// taken only when nothing of the bot's is legal, which the prompt does
// not allow it to decline.
//
// A beneficial trigger can feed itself: Ivy Lane Denizen's counter on
// the bot's own Scurry Oak makes a Squirrel, whose entering triggers the
// Denizen again, and a bot that always picks its best creature and
// always takes the Squirrel never stops (the first arena run with this
// price sat in that loop until the wall clock). So the policy remembers
// how often each source gave its pick to each target this turn, and a
// target picked beneficialRepeatLimit times already ranks below every
// other permanent of the bot's own: the counter moves to a Squirrel, and
// the loop ends. Like free_repeat.go's memory, it is keyed by seat and
// turn and written only for the move the policy chose.

// beneficialRepeatLimit is how many times in a turn one source's
// beneficial pick goes to the same target before the bot moves it.
const beneficialRepeatLimit = 2

// turnPickCounts counts the beneficial picks the policy made this turn,
// keyed by source and target.
type turnPickCounts struct {
	seat   string
	turn   int
	counts map[string]int
	// marks is, for a loop-capped key, the board it was last chosen on
	// (winning_loop.go, Config.WinningLoopsRunOn).
	marks map[string]loopMark
}

func benefitKey(source, target string) string { return source + ">" + target }

// beneficialRepeats is, for a pick_target from source, how often this
// turn the policy already gave that source's pick to each target.
func (p *Policy) beneficialRepeats(st *state, source string) map[string]int {
	h := p.benefitsThisTurn
	if h == nil || h.seat != st.me || h.turn != st.turn {
		return nil
	}
	out := map[string]int{}
	for k, n := range h.counts {
		if len(k) > len(source) && k[:len(source)] == source && k[len(source)] == '>' {
			out[k[len(source)+1:]] = n
		}
	}
	return out
}

// noteBeneficialPick remembers the decision's pick when it answers a
// beneficial pick_target. A new turn forgets the last one's.
func (p *Policy) noteBeneficialPick(st *state, moves []legal.Move, d aiseat.Decision) {
	if h := p.benefitsThisTurn; h != nil && (h.seat != st.me || h.turn != st.turn) {
		p.benefitsThisTurn = nil
	}
	if !p.cfg.PriceBeneficialPicks || d.Index < 0 || d.Index >= len(moves) {
		return
	}
	cp := decode[choiceParams](moves[d.Index].Params)
	ch := st.choices[cp.ChoiceID]
	if ch == nil || ch.Kind != choicePickTarget || ch.PickTarget == nil || cp.Target == nil {
		return
	}
	// #6895: a pick among its own creatures counts toward the same limit.
	if !ch.PickTarget.Beneficial && !st.undeclaredCounterPick(p.cfg, ch) && !(p.cfg.PriceOwnPickGain && !ch.PickTarget.Harmful && st.ownPickAllMine(ch)) {
		return
	}
	if p.benefitsThisTurn == nil {
		p.benefitsThisTurn = &turnPickCounts{seat: st.me, turn: st.turn, counts: map[string]int{}}
	}
	p.benefitsThisTurn.counts[benefitKey(ch.Source, cp.Target.ID)]++
}

// beneficialPickValue prices the picks of a Beneficial clause.
// repeats is how often this turn the same source already gave its pick
// to each target (beneficialRepeats).
func (st *state) beneficialPickValue(cfg Config, targets []targetRef, repeats map[string]int) float64 {
	return st.beneficialPickValueText(cfg, targets, repeats, "", false, false)
}

// beneficialPickValueText is beneficialPickValue with the prompt's
// wording: with gain (Config.PriceOwnPickGain, #6895) the bot's own
// creature's tiebreak is what the effect adds to it (own_pick_gain.go)
// rather than what it already is. With landOnly (the clause picks a land
// and no creature, Config.BeneficialLandsSkipCreatures, #7098) the bot's
// own land that is also a creature ranks below its other lands.
func (st *state) beneficialPickValueText(cfg Config, targets []targetRef, repeats map[string]int, text string, gain, landOnly bool) float64 {
	var v float64
	for _, t := range targets {
		if st.helpsTheTeammate(t) {
			// #9522: the teammate's side is the bot's (teams.go), but its
			// own comes first: below any pick of its own not fed twice.
			share := cfg.OwnPermanentTarget / 2
			if repeats[t.ID] >= beneficialRepeatLimit {
				share = cfg.OwnPermanentTarget / 8
			}
			v += share
			continue
		}
		if t.Kind != "card" {
			if t.ID == st.me {
				v += cfg.OwnPermanentTarget
			} else {
				v -= cfg.OwnPermanentTarget
			}
			continue
		}
		c := st.bf[t.ID]
		if c == nil {
			continue
		}
		// A small tiebreak by what the creature already is, so the
		// counter goes where it fights: a fraction of its value, kept
		// below OwnPermanentTarget so ownership always decides first.
		tie := 0.0
		if isCreature(c) {
			tie = min(st.w.CreatureValue(c), 10) * cfg.OwnPermanentTarget / 20
		}
		if c.Controller == st.me {
			if gain {
				tie = ownPickTie(cfg, st.ownPickGain(cfg, c, text))
			}
			if landOnly && isCreature(c) {
				// Omo's everything counter on a land: a land that is
				// also a creature dies to what kills creatures and takes
				// the counter with it, so a plain land of its own is
				// better. Still above every opponent's.
				tie = -cfg.OwnPermanentTarget / 8
			}
			if cfg.BeneficialSkipsHeldCounters && heldCounterPick(text, c) {
				// #7536: it already has what the counter grants.
				v += cfg.OwnPermanentTarget / 4
				continue
			}
			if repeats[t.ID] >= beneficialRepeatLimit {
				// Fed enough this turn: below every other of its own.
				v += cfg.OwnPermanentTarget / 4
				continue
			}
			v += cfg.OwnPermanentTarget + tie
		} else {
			v -= cfg.OwnPermanentTarget + tie
		}
	}
	return v
}

// #6715: an activated row's target clause declared Beneficial (Qarsi
// Revenant's Renew, Fertilid's "target player searches") is priced the
// same way when the bot activates it. Without it the pick of an
// opponent's creature or of an opponent was priced as removal, so Renew's
// flying, deathtouch and lifelink went on an opponent's Massacre Wurm and
// Fertilid ramped an opponent's artifact deck. An opponent's pick of such
// a clause is priced below nothing by beneficialPickValue; the bot's own
// keeps the price the row always gave it.

// clauseBeneficial is clauseHarmful's mirror for Beneficial.
func clauseBeneficial(first *protocol.LegalTargetsView, clauses []protocol.LegalTargetsView, slot int) bool {
	if len(clauses) > 0 {
		return slot >= 0 && slot < len(clauses) && clauses[slot].Beneficial
	}
	return slot == 0 && first != nil && first.Beneficial
}

// rowBeneficial is clauseBeneficial for one pick of an activated row:
// a battlefield row, or one activated from another zone (Renew from the
// graveyard, the card's zone_abilities).
func rowBeneficial(src *protocol.CardView, index int, t targetRef) bool {
	if t.Mode != 0 || src == nil {
		return false
	}
	row := rowAt(src, index)
	if row == nil {
		for i := range src.ZoneAbilities {
			if src.ZoneAbilities[i].Index == index {
				row = &src.ZoneAbilities[i]
				break
			}
		}
	}
	return row != nil && clauseBeneficial(row.LegalTargets, row.Clauses, t.Slot)
}

// splitBeneficialOpposing splits a row's picks into those it prices as
// before and the picks of a Beneficial clause that help an opponent: an
// opponent's permanent, or an opponent. With Config.BeneficialSelfPick
// (#7898) the clause's pick of the bot itself as a player goes with them,
// since beneficialPickValue prices it as the help it is
// (+OwnPermanentTarget). Left in the ordinary picks, targetsValue charged
// it SelfTargetPenalty, below the same help to an opponent: Fertilid's
// basic land for itself at -2.75, for an opponent at -1.65 (data71 seed
// 7102005, round 10).
func (st *state) splitBeneficialOpposing(cfg Config, src *protocol.CardView, index int, targets []targetRef) (rest, opposing []targetRef) {
	for _, t := range targets {
		// judged49 (row_counter_pick.go): an undeclared +1/+1 counter row.
		beneficial := rowBeneficial(src, index, t) || (cfg.RowCounterPicksBeneficial && rowUndeclaredCounter(src, index, t))
		if beneficial && (st.helpsAnOpponent(t) || (cfg.BeneficialSelfPick && t.Kind == "player" && t.ID == st.me)) {
			opposing = append(opposing, t)
			continue
		}
		rest = append(rest, t)
	}
	return rest, opposing
}

// onlyGifts reports whether every one of an activation's targets is an
// opponent's permanent among opposing, the picks that help an opponent.
func (st *state) onlyGifts(targets, opposing []targetRef) bool {
	if len(targets) == 0 || len(opposing) != len(targets) {
		return false
	}
	for _, t := range opposing {
		if t.Kind != "card" || !st.helpsAnOpponent(t) || st.helpsTheTeammate(t) {
			return false
		}
	}
	return true
}

// helpsTheTeammate reports whether t is the bot's teammate or a permanent
// of theirs: never at a table without teams, or without Config.TeamAware.
func (st *state) helpsTheTeammate(t targetRef) bool {
	if t.Kind == "player" {
		return st.mate(t.ID)
	}
	c := st.bf[t.ID]
	return c != nil && st.mate(c.Controller)
}

// helpsAnOpponent reports whether t is another player or their permanent.
// A teammate is one too: beneficialPickValue prices the two apart.
func (st *state) helpsAnOpponent(t targetRef) bool {
	if t.Kind == "player" {
		return t.ID != st.me
	}
	c := st.bf[t.ID]
	return c != nil && c.Controller != st.me
}

// landOnlyPick reports whether a pick_target's own clause picks a land
// and names no creature: Omo, Queen of Vesuva's "up to one target land".
// The reason is the clause's own wording; the shared key names the whole
// row, whose other clause may be a creature's.
func landOnlyPick(cfg Config, ch *protocol.PendingChoiceView) bool {
	if !cfg.BeneficialLandsSkipCreatures || ch == nil {
		return false
	}
	r := strings.ToLower(ch.Reason)
	return strings.Contains(r, "target land") && !strings.Contains(r, "creature")
}

// landsToPick is Config.BeneficialSelfPick's other half (#7898): a row
// whose Beneficial player clause is its only pick puts its declared lands
// under the player it picks (Fertilid's "target player searches their
// library for a basic land card, puts it onto the battlefield"), so a
// pick of anyone but the bot gains the bot no land.
func (st *state) landsToPick(cfg Config, src *protocol.CardView, cp activateParams, ps *purposeSet) {
	if !cfg.BeneficialSelfPick || ps.lands == 0 || len(cp.Targets) != 1 || cp.Targets[0].Kind != "player" {
		return
	}
	if !rowBeneficial(src, cp.AbilityIndex, cp.Targets[0]) || cp.Targets[0].ID == st.me {
		return
	}
	ps.lands, ps.landsUntapped = 0, 0
}
