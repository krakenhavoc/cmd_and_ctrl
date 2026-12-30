package heuristic

// filter_fed_like.go is #10309's Config.PlanFilterFedLikeForLike: which
// unit feeds a filter's input in the plan's mana model.
//
// manaAvailable runs every filter it finds (a Signet's "{1}, {T}: Add
// {U}{R}", a filter land's "{G/U}, {T}: …") on the mana already counted,
// and addSource pays the input in the auto-tapper's order
// (engineOrder): painless first, then the fewest colours. Among units
// that tie there, the order left the battlefield's: in judged155's seed
// 15550103 (round 5, seq 728) m3c-creative-energy had a Plains, two
// Mountains and Izzet Signet, and the model fed the Signet the Plains.
// Its four units read {R}{R}{U}{R}, so Stroke of Midnight ({2}{W}, held
// at Atsushi, the Blazing Sky for +12.21) was no hold card it could
// pay, and Sawhorn Nemesis spent the mana. Fed a Mountain, the same four
// units are {W}{R}{U}{R}: the Signet gives the {R} back.
//
// So the filter's input is paid with its own output as the later
// symbols (spendBefore's last tie-break spends first the unit those
// symbols need more): a unit of a colour the filter makes goes first,
// which loses nothing, and a tie it does not break stays as it was.
// The mana counted is the same; only which colour is left changes.

// filterFeedLater is the later symbols addSource pays f's input
// against: f's own output with the switch on, nil (the battlefield's
// order among ties) with it off.
func (mm manaModel) filterFeedLater(f manaSource) []manaUnit {
	if !mm.filterLike {
		return nil
	}
	return f.units
}
