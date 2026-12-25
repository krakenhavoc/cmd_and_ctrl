package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// turn_grant_hold.go is Config.TurnGrantsSkipHolds (#8253, data93): on
// the bot's own turn, a cast it may make only this turn is not held for a
// later turn.
//
// Three hold rules set a card aside for a window on a later turn: held
// removal (#6596's `hold for an opponent's turn: …`, and #7084's hold
// through a chip attack), the held end-step draw (#6593's `hold for the
// end step before my turn: …`) and the held flash card (#6680). Each
// assumes the card is still castable then. A grant that ends this turn
// breaks that: Mission Briefing's "cast target instant or sorcery card
// from your graveyard this turn", Dire Fleet Daredevil's and Nashi's
// "this turn", Aminatou's Augury's "until end of turn" free casts. Its
// card carries `exile_play.until == "end_of_turn"` for the bot (the
// view stamps it in the graveyard as well as in exile), and on the bot's
// own turn the hold's window comes after that grant has ended. data93's
// games lost three that way: Ephara's Dispersal off Mission Briefing at
// Avenger of Zendikar (+12.52, seed 9393203 round 7), Stroke of Midnight
// off Nashi (+8.36, 9393300 round 5) and a free Resculpt off Aminatou's
// Augury (+5.72, 9393101 round 7).
//
// #7269's castOfferedOnce already keeps every hold off a grant that
// closes on the next pass. This is its end-of-turn twin, and narrower:
// it is read on the bot's own turn with the stack empty only, where every
// one of those holds waits past the turn's end. With the stack busy a hold
// can be waiting for it to resolve (#6691's stack_hold.go: Abrade from
// exile under an opponent's Chain Reaction, the strength suite's
// `judged-5b23f877-3098-s2`), and priority comes back in this turn once it
// does. The main-phase and own-stack waits are left alone too: they wait
// inside the turn. On an opponent's turn the hold's window can still be
// the turn the grant lives in.
//
// Off (the baseline, and `heuristic-without:TurnGrantsSkipHolds`) the
// holds read the card as before.

// permissionEndsThisTurn is protocol's ExilePlayView.Until for a grant
// that ends at the end of this turn (game.PermissionUntilEndOfTurn, which
// this package may not import).
const permissionEndsThisTurn = "end_of_turn"

// turnGrantEnds reports whether m casts a card the bot may cast under a
// grant that ends this turn, on the bot's own turn with the stack empty:
// a hold there waits for a later turn, and no later turn offers it.
func (p *Policy) turnGrantEnds(st *state, m legal.Move) bool {
	if !p.cfg.TurnGrantsSkipHolds || !st.myTurn || st.stackBusy() || m.Kind != legal.KindCast {
		return false
	}
	card := st.castCard(decode[castParams](m.Params))
	return card != nil && card.ExilePlay != nil && card.ExilePlay.Player == st.me &&
		card.ExilePlay.Until == permissionEndsThisTurn
}
