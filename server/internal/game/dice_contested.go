package game

import "github.com/google/uuid"

// dice_contested.go — "each player rolls a six-sided die ... the player
// with the lowest result. Reroll to break ties, if necessary." (Ricochet,
// #6479 S9-03; CR 706.)
//
// Each player in the game rolls, one at a time in turn order starting with
// the active player, every roll through the one dice door, so a
// replacement or a modifier of any player's roll applies and may pause the
// chain for its question. The chain is plain data on the roll's tail (the
// players, the sides and the results so far, KeyedTail.Carry and Nums) and
// the card's own tail rides KeyedTail.Next, so a table waiting on any of
// the dice is a restore point. When every player has rolled, the players
// tied for the lowest result roll again among themselves, until one is
// lowest; the card's tail is told that player (TailOutcome.IDs).

// The chain's tail. An on-disk identity: never renamed, never reused.
const contestedRollTailKey = "dice/contested-lowest"

var contestedRollTail TailRef

func init() {
	contestedRollTail = RegisterTail(contestedRollTailKey, contestedRollRolled)
}

// RollEachPlayerForLowestForEffect has each player in the game roll a
// d<sides> for `source` (see the file comment) and runs `then` with the
// player whose result is lowest once ties are broken. Nothing when nobody
// is left to roll.
//
// Caller must hold g.mu (write).
func (g *Game) RollEachPlayerForLowestForEffect(source uuid.UUID, sides int, then KeyedTail) error {
	if sides <= 0 || len(g.Seats) == 0 {
		return nil
	}
	var players []uuid.UUID
	for k := range g.Seats {
		s := g.Seats[g.SeatInTurnOrderForEffect(g.Turn.ActiveSeat, k)]
		if s != nil && g.playerInGameLocked(s.ID) {
			players = append(players, s.ID)
		}
	}
	return g.contestedRollNextLocked(source, sides, players, nil, then)
}

// contestedRollNextLocked rolls for the next player of the contest, or
// settles it: the lowest result's player, or a new contest among the tied.
func (g *Game) contestedRollNextLocked(source uuid.UUID, sides int, players []uuid.UUID, results []int, then KeyedTail) error {
	if len(players) == 0 {
		return nil
	}
	if len(results) >= len(players) {
		low := results[0]
		for _, r := range results[1:] {
			low = min(low, r)
		}
		var tied []uuid.UUID
		for i, r := range results[:len(players)] {
			if r == low {
				tied = append(tied, players[i])
			}
		}
		if len(tied) == 1 {
			return g.runKeyedTailLocked(then, tied, low)
		}
		// CR 706: "reroll to break ties" — only the tied players roll.
		return g.contestedRollNextLocked(source, sides, tied, nil, then)
	}
	next := copyKeyedTail(then)
	return g.RollDiceThenForEffect(DiceRoll{
		Player: players[len(results)], Source: source, Sides: sides, N: 1,
		Then: KeyedTail{
			Ref: contestedRollTail, Source: source,
			Carry: append([]uuid.UUID(nil), players...),
			Nums:  append([]int{sides}, results...),
			Next:  &next,
		},
	})
}

// contestedRollRolled records one player's result and goes on.
func contestedRollRolled(g *Game, o TailOutcome) error {
	t := o.Tail
	if len(t.Nums) < 1 || t.Next == nil {
		return nil
	}
	result := 0
	if len(o.Rolls) > 0 {
		result = o.Rolls[0] + o.RollModifier
		if len(o.RollAdjust) > 0 {
			result += o.RollAdjust[0]
		}
	}
	results := append(append([]int(nil), t.Nums[1:]...), result)
	return g.contestedRollNextLocked(t.Source, t.Nums[0], t.Carry, results, *t.Next)
}

// ChangeSoleTargetToPlayerForEffect is "change the target of that spell to
// <player>" for a spell that targets a single player (Ricochet; CR 115.7a):
// every target slot naming that player is changed to `player`, as `cause`'s
// effect. Nothing, and false, when the item is not on the stack, does not
// target a single player, already targets `player`, or `player` would not
// be a legal target (the target is then unchanged).
//
// Caller must hold g.mu (write).
func (g *Game) ChangeSoleTargetToPlayerForEffect(itemID, chooser, cause, player uuid.UUID) bool {
	sole, ok := g.StackItemSoleTargetForEffect(itemID)
	if !ok || sole.Kind != TargetPlayer || sole.ID == player || player == uuid.Nil {
		return false
	}
	item := g.StackMeta[itemID]
	next := append([]TargetRef(nil), item.Targets...)
	for i, t := range next {
		if t.Kind == TargetPlayer && t.ID == sole.ID {
			next[i].ID = player
		}
	}
	return g.retargetStackItemLocked(itemID, chooser, cause, RetargetChangeAll, next) == nil
}
