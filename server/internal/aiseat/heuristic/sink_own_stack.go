package heuristic

// sink_own_stack.go is judged50's Config.SinkWaitsOnOwnStack (#7584): a
// targeted mana sink waits, as #6692's untargeted one does
// (sink_stack.go), while every item on the stack is the bot's own.
//
// #6692 left a targeted sink (a graveyard exile) free to fire with an
// item on the stack, since it may answer that item. An item of the bot's
// own needs no answer from it. Meanwhile #4559's "mana sink last" took
// the sink because the window offers no sorcery-speed cast: with its own
// Temple's scry trigger on the stack, the bot paid all 7 mana for
// Ishkanah, Grafwidow's {6}{B} "target opponent loses 1 life for each
// Spider you control" with one Spider (1 life), and Grist, the Hunger
// Tide, Cultivate and Deluge of Doom, offered again as soon as the scry
// resolved, went uncast that turn (judged-67550432-1270-s1). Priority
// comes back once the items resolve (CR 117.3b) with the same sink on
// offer, so waiting costs nothing.

// stackAllMine reports whether the stack holds at least one item and
// every item on it is controlled by the bot.
func (st *state) stackAllMine() bool {
	n := 0
	for _, it := range st.view.StackItems {
		if it.Controller != st.me {
			return false
		}
		n++
	}
	for i := range st.view.Stack.Cards {
		if st.view.Stack.Cards[i].Controller != st.me {
			return false
		}
		n++
	}
	return n > 0
}
