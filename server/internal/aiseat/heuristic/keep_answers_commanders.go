package heuristic

// keep_answers_commanders.go is Config.KeepAnswersForCommanders (#8399):
// an opposing commander that has never been cast is a threat still to
// come, and an instant answer in hand is set aside for it.
//
// keep_answers.go shares KeepAnswerThreat among the instant answers in
// hand, so with two the first is spent at anything priced over 2.0. In
// judged-6d071756-338-s2 (judged85, seed 8585307, round 3) every seat was
// at 40 and none of Pantlaza, Valgavoth or Ms. Bumbleflower had been cast.
// With Anguished Unmaking and Swords to Plowshares in hand, the bar was
// 4.0 / 2 = 2.0, and Unmaking exiled an idle Chitterspitter (a three-mana
// artifact at its flat proxy, 3.60). Both answers were spoken for.
//
// With the switch on, one answer comes off the count while any live
// opponent's commander has never been cast, before KeepAnswerThreat is
// shared among the rest. One, not one per commander: at a four-seat table
// each commander is the whole table's problem, and holding every answer
// for the commanders spent none at a turn-3 engine (#7717's one-sided draw
// engine, with three answers in hand). The bar never rises above
// KeepAnswerThreat, so a Sheoldred-sized target is still answered, and
// once every commander has been cast the rule is spent. A commander cast
// and sent back to the command zone has been seen already and is not
// counted again.

// uncastOpposingCommanders counts the commanders in a live opponent's
// command zone that have never been cast from it.
func (st *state) uncastOpposingCommanders() int {
	n := 0
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID == st.me || !st.liveOpponent(s.ID) {
			continue
		}
		for j := range s.Command.Cards {
			c := &s.Command.Cards[j]
			if c.IsCommander && s.CommanderCasts[c.InstanceID] == 0 {
				n++
			}
		}
	}
	return n
}
