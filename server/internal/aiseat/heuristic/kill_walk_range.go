package heuristic

import "slices"

// kill_walk_range.go is Config.KillWalkReadsRange (#10235, data178): the
// next-kill walk (low_life_picks.go) passes over a seat that can't attack
// the bot.
//
// At an Emperor table a general's range of influence is 1 (CR 801.2,
// 809.3a), so a general can attack only the seats beside it, counted
// along the players still in the game (attackableBy, team_mass_goad.go).
// The walk read every opposing seat's board as a swing at the bot. At
// seed 17820104, round 13, the emperor at 32 life looked at the general
// two seats away (Adeline at 23 power and 21 tokens, 48 in all) as the
// attack that kills it next. Austere Command's "enchantments and
// creatures of mana value 3 or less" took that board and 19 of its own
// general's permanents and was the "wipe that stops the attack that
// kills me" (+28.86). "Artifacts and creatures of mana value 4 or more"
// took the board of the general beside it, the only seat that could
// attack, and was −24.00. That general's Giggling Skitterspike, Walking
// Ballista and Endbringer killed the emperor the next round.
//
// At a table without limited ranges every seat reaches every other, so
// the switch changes nothing there.

// cantAttackMe reports a seat whose range of influence keeps the bot
// out of its attacks. False when the seat has no limited range.
func (st *state) cantAttackMe(id string) bool {
	if st.view == nil {
		return false
	}
	for i := range st.view.Seats {
		if s := &st.view.Seats[i]; s.ID == id {
			if s.RangeOfInfluence <= 0 {
				return false
			}
			return !slices.Contains(st.attackableBy(id), st.me)
		}
	}
	return false
}
