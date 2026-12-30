package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutor_lethal_answer.go is Config.TutorAnswersLethal (#9142): a tutor to
// hand, with the bot dead to the swings before its next turn, takes the
// creature removal that leaves it alive over a castable bomb.
//
// answerPickValue (#7623) prices removal taken from a look by the board,
// and leaves a search of the whole library out on purpose. bot255's
// position: Demonic Tutor resolving on six Swamps, the bot at 6 life with
// 12 commander damage from an opposing Aurelia (4/4 flying haste) and a
// second opponent's 5/5 flying lifelink. The tutor took Wurmcoil Engine
// (11.31) over Doom Blade (2.01), and with the exclusion lifted Doom Blade
// was still only 8.01: the bot was dead before Wurmcoil could block, and it
// can't block a flyer anyway.
//
// The switch leaves #7623's line where it is for an ordinary board. It
// lifts an answer only in the one case where development is worth nothing:
// the bot dies before it untaps, and this card stops that. With it on, a
// creature removal spell a search puts into the bot's hand (its
// search_dest says "hand": a card put on top is drawn too late) is worth
// TutorLethalAnswer more than its answer price when:
//
//   - the opponents who swing before the bot untaps (the active one, if its
//     attack is still to come, then seatsBeforeUntap) together put at least
//     the bot's life through its untapped creatures (crackBackPower, which
//     errs toward "this can kill me"), or one of their commanders connects
//     for lethal commander damage, and
//   - with one creature the card can remove gone, they no longer do;
//   - the bot can pay for the card with the mana it has open now, and cast
//     it at the speed it needs: a sorcery only in the bot's own main phase;
//   - and no removal spell already in hand does the same (held is counted
//     as for answerPickValue).
//
// Every opponent is taken to swing at the bot. That is the pessimistic
// read, as crackBackPower's is; the rule only acts when one card turns
// that read from dead to alive, which at a healthy life total never
// happens. A drain (Sheoldred's) and burn are not counted.

// tutorLethalAnswer is Config.TutorLethalAnswer's default: more than a
// bomb's worth as a card in hand (Wurmcoil Engine's 11.31 in #9142).
const tutorLethalAnswer = 15.0

// tutorLethalAnswerValue is what creature removal c, taken into the bot's
// hand by search ch, is worth because it keeps the bot alive to its next
// turn. Zero when it doesn't.
func (st *state) tutorLethalAnswerValue(cfg Config, ch *protocol.PendingChoiceView, c *protocol.CardView) float64 {
	if !cfg.TutorAnswersLethal || ch == nil || ch.Kind != choiceSearchLibrary || ch.SearchDest != "hand" || !isCreatureRemoval(c) || st.view == nil || st.seat == nil {
		return 0
	}
	if st.myEval != nil && st.myEval.CantLoseLife {
		return 0
	}
	if !st.castsBeforeSwings(cfg, c) {
		return 0
	}
	seats := st.swingersBeforeUntap()
	if len(seats) == 0 || !st.diesToSwings(seats, "") {
		return 0
	}
	hand := st.seatHand()
	for i := range hand {
		if h := &hand[i]; isCreatureRemoval(h) && st.castsBeforeSwings(cfg, h) && st.removalSaves(h, seats) {
			return 0
		}
	}
	if !st.removalSaves(c, seats) {
		return 0
	}
	return cfg.TutorLethalAnswer
}

// removalSaves reports whether removal c, cast now on one opposing
// creature it can remove, leaves the bot alive to the swings of seats.
func (st *state) removalSaves(c *protocol.CardView, seats []string) bool {
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if !slices.Contains(seats, b.Controller) || !removesCreature(c, b) || c.LegalTargets != nil && !slices.Contains(c.LegalTargets.Cards, b.InstanceID) {
			continue
		}
		if !st.diesToSwings(seats, b.InstanceID) {
			return true
		}
	}
	return false
}

// castsBeforeSwings reports whether the bot can cast c with the mana open
// now, at c's speed, before the next opposing swing.
func (st *state) castsBeforeSwings(cfg Config, c *protocol.CardView) bool {
	if !isType(c, "instant") && !hasKeyword(c, "flash") {
		if !st.myTurn || st.step != "precombat_main" && st.step != "postcombat_main" {
			return false
		}
	}
	mm := manaModel{filterLands: cfg.PlanFilterLands, triggerMana: cfg.PlanTriggerMana}
	return canPay(st.manaAvailable(mm), parseManaCost(c.ManaCost, 0))
}

// swingersBeforeUntap is the opponents who attack before the bot's next
// untap: the active player, if it is an opponent whose attack is still to
// come, then seatsBeforeUntap.
func (st *state) swingersBeforeUntap() []string {
	var out []string
	t := &st.view.Turn
	if !st.myTurn && t.ActiveSeat >= 0 && t.ActiveSeat < len(st.view.Seats) {
		switch st.step {
		case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
			if id := st.view.Seats[t.ActiveSeat].ID; st.opposes(&protocol.CardView{Controller: id}) {
				out = append(out, id)
			}
		}
	}
	for _, o := range st.seatsBeforeUntap() {
		if !slices.Contains(out, o.ID) {
			out = append(out, o.ID)
		}
	}
	return out
}

// diesToSwings reports whether seats' creatures, less the one with
// instance id gone, kill the bot through its untapped creatures before it
// untaps: by life all together, or by one commander's damage.
func (st *state) diesToSwings(seats []string, gone string) bool {
	var blockers []*protocol.CardView
	by := map[string][]*protocol.CardView{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		switch {
		case !isCreature(c) || c.InstanceID == gone:
		case c.Controller == st.me:
			if !c.Tapped {
				blockers = append(blockers, c)
			}
		case slices.Contains(seats, c.Controller) && combatPower(c) > 0 && !hasKeyword(c, "defender") && !hasRestriction(c, "cant_attack"):
			by[c.Controller] = append(by[c.Controller], c)
		}
	}
	through := 0
	for _, s := range seats {
		atk := by[s]
		through += crackBackPower(st, atk, blockers)
		for _, a := range atk {
			if a.IsCommander && st.seat.CommanderDamage[a.InstanceID]+crackBackPower(st, []*protocol.CardView{a}, blockers) >= st.commanderLethal() {
				return true
			}
		}
	}
	return through >= st.myLife()
}
