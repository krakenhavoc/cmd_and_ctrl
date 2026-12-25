package game

// named_option_rows.go — ADR 0245 (#7952): what each word of an "as this
// enters, choose <A> or <B>" prompt turns on.
//
// The ability printed after an anchor word already says so: it carries
// ActiveWhen: ChosenOptionIs(word) (choose_option.go), in whatever CardDef
// slot it sits. So the answer is read off the gates, for every card that
// has them, and no card file declares it.

// AsEntersOptionRows is, for the open prompt c of an as-enters named
// option, the ability rows each option turns on: rows[i] is what the
// permanent will list with option i chosen and does not list with none
// chosen. Nil for any other prompt, and once the permanent has left the
// battlefield. The rows are those of the face-up permanent's own art tile
// (AbilityRowsOnBattlefield), so a word that gates only keywords has none.
//
// Caller must hold either lock.
func (g *Game) AsEntersOptionRows(c *PendingChoice) [][]AbilityRow {
	if c == nil || c.Kind != PendingChoiceOptionPick || c.PickThen != chooseOptionAsEntersThen.Key() || len(c.PickWords) != len(c.PickOptions) {
		return nil
	}
	i := findCardOnBattlefield(g, c.Source)
	if i < 0 {
		return nil
	}
	as := g.Battlefield.Cards[i]
	as.ChosenOption = ""
	without := AbilityRowsOnBattlefieldPtr(&as)
	out := make([][]AbilityRow, len(c.PickWords))
	for w, word := range c.PickWords {
		as.ChosenOption = word
		out[w] = addedRows(without, AbilityRowsOnBattlefieldPtr(&as))
	}
	return out
}

// addedRows is the rows of `with` that are not in `without`. A gate only
// adds rows and never reorders them, so `without` is a subsequence.
func addedRows(without, with []AbilityRow) []AbilityRow {
	var out []AbilityRow
	k := 0
	for _, r := range with {
		if k < len(without) && without[k].Kind == r.Kind && without[k].Label == r.Label {
			k++
			continue
		}
		out = append(out, r)
	}
	return out
}
