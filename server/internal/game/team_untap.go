package game

import (
	"slices"

	"github.com/google/uuid"
)

// team_untap.go is ADR 0248 §7's slice 2c for CR 502.3 under shared team
// turns (CR 805.4, 810.2):
//
//	502.3  Third, the active player determines which permanents they
//	       control will untap. Then they untap them all simultaneously.
//
// The team's untap step is each of its players' (CR 805.4a), so each
// active player determines which of the permanents THEY control untap:
// a Winter Orb cap is counted over that player's own permanents, a
// "you may choose not to untap" is that player's to take, and the
// prompt (ADR 0070, untap_choice.go) is asked of that player. Before
// slice 2c the active seat was asked about its own permanents and the
// teammate's untapped with no cap at all.
//
// The players are asked one after another, the active seat first, and
// nothing untaps until the last of them has answered: the whole team's
// set untaps in one loop, as the step always has. The step's pause is
// unchanged. A prompt that has a later player still to ask names a
// second continuation, untapChoiceTeamThen, and carries that player's
// permanents (the deferred set) after its plan, so a paused step is
// still a restore point. Only a team table writes it: a free-for-all
// table's prompt is byte-identical.
//
// Storage Matrix's type pick (untap_type_choice.go) is asked of each
// active player in the same order, each for the permanents they control.

// untapChoiceTeamThen is the answer to one active player's CR 502.3
// determination when a later active player is still to determine theirs.
// An on-disk key: never renamed, never reused. Registered from init for
// untapChoiceThen's reason.
var untapChoiceTeamThen ChooseCardsThen

func init() {
	untapChoiceTeamThen = RegisterChooseCardsThen("choose-cards/untap-choice-team", untapChoiceTeamAnswered)
}

// untapDeterminersLocked is who determines the untap step's set, in
// order: under shared team turns, when `activePlayer` is the active
// seat's, each active player (activeTeamPlayersLocked); otherwise
// `activePlayer` alone.
//
// Caller must hold g.mu.
func (g *Game) untapDeterminersLocked(activePlayer uuid.UUID) []uuid.UUID {
	if players := g.activeTeamPlayersLocked(); len(players) > 1 && players[0] == activePlayer {
		return players
	}
	return []uuid.UUID{activePlayer}
}

// determineUntapForLocked asks each of `players` in turn the CR 502.3
// determination over the permanents they control in `ids`, pausing on
// the first one with a question (paused true). With no question left,
// the whole set untaps at once.
//
// Caller must hold g.mu in write mode.
func (g *Game) determineUntapForLocked(players, ids []uuid.UUID) (paused bool) {
	for i, p := range players {
		cur, deferred := g.splitDeferredUntapsLocked(ids, players[i+1:])
		if plan := g.untapChoicePlanLocked(p, cur); plan != nil {
			g.queueUntapChoiceLocked(p, plan, deferred)
			return true
		}
	}
	for _, id := range ids {
		g.untapPermanentByIDLocked(id)
	}
	return false
}

// splitDeferredUntapsLocked splits the untap set into the permanents
// controlled by none of `later` and those controlled by one of them,
// whose determination comes after this one's.
//
// Caller must hold g.mu.
func (g *Game) splitDeferredUntapsLocked(ids, later []uuid.UUID) (cur, deferred []uuid.UUID) {
	if len(later) == 0 {
		return ids, nil
	}
	for _, id := range ids {
		if c := g.findBattlefieldCardLocked(id); c != nil && slices.Contains(later, c.Controller) {
			deferred = append(deferred, id)
			continue
		}
		cur = append(cur, id)
	}
	return cur, deferred
}

// carryDeferredUntaps is a team prompt's data: the plan's IDs and then
// the deferred ones; the deferred count and then the plan's numbers.
func carryDeferredUntaps(carry []uuid.UUID, nums []int, deferred []uuid.UUID) ([]uuid.UUID, []int, ChooseCardsThen) {
	ids := append(append(make([]uuid.UUID, 0, len(carry)+len(deferred)), carry...), deferred...)
	n := append(append(make([]int, 0, len(nums)+1), len(deferred)), nums...)
	return ids, n, untapChoiceTeamThen
}

// untapChoicePromptPlan is the plan an untap_choice prompt carries and,
// for a team prompt, its deferred permanents; a nil plan when the data
// does not spell one.
func untapChoicePromptPlan(key string, ids []uuid.UUID, nums []int) (*untapChoicePlan, []uuid.UUID) {
	if key != untapChoiceTeamThen.Key() {
		return untapChoicePlanOf(ids, nums), nil
	}
	if len(nums) < 1 || nums[0] < 1 || nums[0] > len(ids) {
		return nil, nil
	}
	split := len(ids) - nums[0]
	plan := untapChoicePlanOf(ids[:split], nums[1:])
	if plan == nil {
		return nil, nil
	}
	return plan, append([]uuid.UUID(nil), ids[split:]...)
}

// untapChoiceTeamAnswered is the rest of a team's untap step after one
// active player's determination: what they chose and the permanents no
// one was asked about stay in the set, and the active players after the
// chooser determine theirs over the deferred permanents. When none has a
// question left, the set untaps and the step ends.
func untapChoiceTeamAnswered(g *Game, r CardsChosen) error {
	plan, deferred := untapChoicePromptPlan(untapChoiceTeamThen.Key(), r.Carry, r.Nums)
	var set []uuid.UUID
	if plan != nil {
		set = append(set, plan.settled...)
	}
	set = append(append(set, r.Picked...), deferred...)
	players := g.activeTeamPlayersLocked()
	if i := slices.Index(players, r.Chooser); i >= 0 {
		players = players[i+1:]
	} else {
		// The chooser is no longer an active player: ask whoever is
		// left of those whose permanents are still undetermined.
		players = slices.DeleteFunc(players, func(id uuid.UUID) bool {
			for _, d := range deferred {
				if c := g.findBattlefieldCardLocked(d); c != nil && c.Controller == id {
					return false
				}
			}
			return true
		})
	}
	if g.determineUntapForLocked(players, set) {
		return nil
	}
	g.finishUntapStepLocked(nil)
	return nil
}
