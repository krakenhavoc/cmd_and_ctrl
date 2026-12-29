package game

import (
	"fmt"
	"sort"

	"github.com/google/uuid"
)

// team_life_rules.go: CR 810.9g and 810.9h, the "can't gain life" and
// "can't lose life" rules of Two-Headed Giant (ADR 0248 slice 5), 810.9b's
// joint payment, and 810.9d's "each player's life total becomes" a number
// (SetEachPlayersLifeForEffect, at the end of the file).
//
// CR 810.9g: "If an effect says that a player can't gain life, no player
// on that player's team can gain life."
// CR 810.9h: "If an effect says that a player can't lose life, no player
// on that player's team can lose life or pay any amount of life other
// than 0."
//
// Each reader below is the one door its rule is asked through
// (lifeChangeForbiddenLocked, the damage tail, CanPayLifeLocked, the
// "instead" life path), so covering the team there covers every caller.
// The per-player statements themselves are unchanged: each reader's own
// half (the *OwnLocked twin) still answers for one player, and this file
// asks it for the player and for each teammate. At a table without teams
// TeammatesLocked is nil and nothing changes.

// teamCoveredLocked reports whether own covers p or, at a team table, any
// of p's teammates (CR 810.9g, 810.9h). Caller must hold g.mu.
func (g *Game) teamCoveredLocked(p *Player, own func(*Player) bool) bool {
	if p == nil {
		return false
	}
	if own(p) {
		return true
	}
	for _, q := range g.TeammatesLocked(p) {
		if own(q) {
			return true
		}
	}
	return false
}

// playerCantGainLifeLocked is THE reader: may this player gain life right
// now? A nil or eliminated player is not covered (the life tail reports
// its absence on its own). At a Two-Headed Giant table a teammate's
// "can't gain life" covers p too (CR 810.9g).
//
// Caller must hold g.mu (read or write). Reads only.
func (g *Game) playerCantGainLifeLocked(p *Player) bool {
	return g.teamCoveredLocked(p, g.playerCantGainLifeOwnLocked)
}

// playerCantLoseLifeLocked reports whether p can't lose life right now
// (ModCantLoseLife), p's own or, at a team table, a teammate's (CR
// 810.9h).
//
// Caller must hold g.mu (read or write).
func (g *Game) playerCantLoseLifeLocked(p *Player) bool {
	return g.teamCoveredLocked(p, g.playerCantLoseLifeOwnLocked)
}

// playerLifeLossLockedLocked reports whether a live stored "can't lose
// life" statement binds p or, at a team table, a teammate (CR 810.9h).
// Caller must hold g.mu.
func (g *Game) playerLifeLossLockedLocked(p *Player) bool {
	return g.teamCoveredLocked(p, g.playerLifeLossLockedOwnLocked)
}

// JointLifePayment is one player's share of a life payment that several
// players make for one cost or effect at the same time.
type JointLifePayment struct {
	Player uuid.UUID
	Amount int
}

// CanPayLifeTogetherLocked reports whether every payment in pays can be
// made together, for one cost or effect. Each player must be able to pay
// their own share (CanPayLifeLocked: CR 119.4, 119.8, 810.9h). At a
// Two-Headed Giant table the shares of one team's members also add up to
// no more than the team's life total (CR 119.4a, 810.9b: "the total
// amount of life they pay may not exceed their team's life total"). A
// share of 0 or less is no payment and always allowed (CR 119.4b).
//
// One player paying alone needs nothing more: every member's Life is
// the team's total (syncTeamTotalsLocked), so CanPayLifeLocked already
// reads CR 119.4a for them. Payments made one after another ("starting
// with you, each player may pay") need nothing more either: the sync
// runs after each one, so the next player's check reads what is left.
// This is the door for payments the players choose before any is made.
//
// Caller must hold g.mu (read or write).
func (g *Game) CanPayLifeTogetherLocked(pays []JointLifePayment) bool {
	byTeam := map[int]int{}
	for _, pay := range pays {
		if pay.Amount <= 0 {
			continue
		}
		p := g.playerByIDLocked(pay.Player)
		if !g.CanPayLifeLocked(p, pay.Amount) {
			return false
		}
		// Only a shared life total caps the team (CR 810.9b): an Emperor
		// or Archenemy team pays from each player's own.
		if p.Team != 0 && g.sharedTeamLocked() {
			byTeam[p.Team] += pay.Amount
		}
	}
	for team, total := range byTeam {
		if total > g.teamLifeLocked(team) {
			return false
		}
	}
	return true
}

// PayLifeTogetherForEffect makes a joint life payment: it refuses the
// whole of it with ErrInvalidParam unless CanPayLifeTogetherLocked
// allows it, then pays each share in the order given (CR 810.9b).
//
// Caller must hold g.mu in write mode.
func (g *Game) PayLifeTogetherForEffect(source uuid.UUID, pays []JointLifePayment) error {
	if !g.CanPayLifeTogetherLocked(pays) {
		return fmt.Errorf("%w: the team can't pay that much life together (CR 810.9b)", ErrInvalidParam)
	}
	for _, pay := range pays {
		if err := g.payLifeAsCostLocked(source, pay.Player, pay.Amount); err != nil {
			return err
		}
	}
	return nil
}

// teamLifeLocked is team's shared life total (CR 810.4), as the last
// sync left it; every life change runs the sync, so it is current.
//
// Caller must hold g.mu.
func (g *Game) teamLifeLocked(team int) int {
	for _, t := range g.Teams {
		if t.ID == team {
			return t.Life
		}
	}
	return 0
}

// PlayerLifeTotal is one player's new life total in an "each player's
// life total becomes" effect: Player's life total becomes Life.
type PlayerLifeTotal struct {
	Player uuid.UUID
	Life   int
}

// SetEachPlayersLifeForEffect is "each player's life total becomes a
// number", where the number may be different for each player (Biorhythm:
// "the number of creatures they control"). The caller reads every number
// first; each listed player still in the game then gains or loses the
// difference (CR 119.5), in the order given.
//
// At a Two-Headed Giant table the team chooses one of its listed members,
// and on that team only that player is affected (CR 810.9d); their gain
// or loss is applied to the team's total (CR 810.9c, the sync). When the
// members' numbers differ, the team's primary player is asked which
// member (CR 805.2: the primary player decides when the team can't
// agree), with the member whose number is highest offered first. When
// the numbers are the same, either member leaves the team at that number,
// so nothing is asked and the primary player is the one affected. Teams
// are taken in the order their first member is listed; a prompt pauses
// the rest, which is applied once it is answered.
//
// `reason` names the card, for the prompt's header. At a table without
// teams this is each player's change in turn, as before.
//
// Caller must hold g.mu in write mode.
func (g *Game) SetEachPlayersLifeForEffect(source uuid.UUID, reason string, totals []PlayerLifeTotal) error {
	ids := make([]uuid.UUID, 0, len(totals))
	nums := make([]int, 0, len(totals))
	for _, t := range totals {
		ids = append(ids, t.Player)
		nums = append(nums, t.Life)
	}
	return g.setEachPlayersLifeLocked(source, reason, ids, nums)
}

// setPlayerLifeToLocked sets p's life total to n as CR 119.5 says: p gains
// or loses the difference. Caller must hold g.mu in write mode.
func (g *Game) setPlayerLifeToLocked(source uuid.UUID, p *Player, n int) error {
	if p == nil || p.Eliminated || p.Life == n {
		return nil
	}
	return g.ChangePlayerLifeForEffect(source, p.ID, n-p.Life)
}

// setEachPlayersLifeLocked is SetEachPlayersLifeForEffect over parallel
// lists, the shape its prompt carries (Carry, Nums). Caller must hold g.mu
// in write mode.
func (g *Game) setEachPlayersLifeLocked(source uuid.UUID, reason string, ids []uuid.UUID, nums []int) error {
	for i := 0; i < len(ids) && i < len(nums); i++ {
		p := g.playerByIDLocked(ids[i])
		if p == nil || p.Eliminated {
			continue
		}
		if p.Team == 0 || !g.sharedTeamLocked() {
			if err := g.setPlayerLifeToLocked(source, p, nums[i]); err != nil {
				return err
			}
			continue
		}
		// CR 810.9d: this team's listed members, and everyone after them.
		var members []int
		var restIDs []uuid.UUID
		var restNums []int
		for j := i; j < len(ids) && j < len(nums); j++ {
			if q := g.playerByIDLocked(ids[j]); q != nil && !q.Eliminated && q.Team == p.Team {
				members = append(members, j)
				continue
			}
			restIDs = append(restIDs, ids[j])
			restNums = append(restNums, nums[j])
		}
		if !sameLifeNumbers(nums, members) && g.askTeamLifeMemberLocked(source, reason, p.Team, ids[i:], nums[i:], members, i) {
			return nil
		}
		chosen := members[0]
		primary := g.PrimaryPlayerLocked(p.Team)
		for _, j := range members {
			if ids[j] == primary {
				chosen = j
			}
		}
		if err := g.setPlayerLifeToLocked(source, g.playerByIDLocked(ids[chosen]), nums[chosen]); err != nil {
			return err
		}
		return g.setEachPlayersLifeLocked(source, reason, restIDs, restNums)
	}
	return nil
}

// sameLifeNumbers reports whether every index in idx names the same number.
func sameLifeNumbers(nums []int, idx []int) bool {
	for _, j := range idx {
		if nums[j] != nums[idx[0]] {
			return false
		}
	}
	return true
}

// askTeamLifeMemberLocked queues CR 810.9d's question to the team's
// primary player (CR 805.2): which member is affected. ids and nums are
// the lists from this team's first member on; members index the whole
// lists, offset by `from`. Reports whether a prompt was queued.
//
// Caller must hold g.mu in write mode.
func (g *Game) askTeamLifeMemberLocked(source uuid.UUID, reason string, team int, ids []uuid.UUID, nums []int, members []int, from int) bool {
	order := append([]int(nil), members...)
	sort.SliceStable(order, func(a, b int) bool { return nums[order[a]-from] > nums[order[b]-from] })
	options := make([]ChoiceOption, 0, len(order))
	for _, j := range order {
		id := ids[j-from]
		options = append(options, ChoiceOption{
			Label:  fmt.Sprintf("%s: life total becomes %d", g.seatLabelLocked(id), nums[j-from]),
			Player: id,
		})
	}
	question := "Choose the player on your team whose life total is set; the other player is not affected"
	if reason != "" {
		question = reason + " — " + question
	}
	return g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  g.PrimaryPlayerLocked(team),
		Source:   source,
		Question: question,
		Options:  options,
		ThenKey:  teamLifeMemberChosen,
		Carry:    copyUUIDs(ids),
		Nums:     copyInts(nums),
		Words:    []string{reason},
	}) != uuid.Nil
}

// teamLifeMemberChosen is the answer to CR 810.9d's question: the chosen
// member's life total is set, the rest of the team's members are not
// affected, and the remaining players are set (asking the next team). Its
// Carry and Nums are the lists from the asking team's first member on. An
// on-disk key: never renamed, never reused.
var teamLifeMemberChosen OptionPickThen

func init() {
	teamLifeMemberChosen = RegisterOptionPickThen("option-pick/team-life-set-member", teamLifeMemberAnswered)
}

func teamLifeMemberAnswered(g *Game, r OptionPicked) error {
	ids, nums := r.Carry, r.Nums
	if len(ids) == 0 || len(nums) == 0 {
		return nil
	}
	reason := ""
	if len(r.Words) > 0 {
		reason = r.Words[0]
	}
	team := 0
	if head := g.playerByIDLocked(ids[0]); head != nil {
		team = head.Team
	}
	chosen := chosenSeat(r)
	var restIDs []uuid.UUID
	var restNums []int
	for j := 0; j < len(ids) && j < len(nums); j++ {
		q := g.playerByIDLocked(ids[j])
		if q != nil && team != 0 && q.Team == team {
			if ids[j] == chosen {
				if err := g.setPlayerLifeToLocked(r.Source, q, nums[j]); err != nil {
					return err
				}
			}
			continue
		}
		restIDs = append(restIDs, ids[j])
		restNums = append(restNums, nums[j])
	}
	return g.setEachPlayersLifeLocked(r.Source, reason, restIDs, restNums)
}
