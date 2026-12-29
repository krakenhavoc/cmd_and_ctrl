package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_graveyard_target.go is Config.TakeKeepsHeldGraveyardTarget
// (#10145, judged140): a take does not target the graveyard card that a
// move set aside for a later window, and worth more, targets.
//
// decideGeneral sets a move aside when its window is later: a row held
// for the main phase (waited), for a later window (heldAct) or a removal
// held for an opponent's turn (heldRem). A mana sink (sink, #4559) is
// taken only when nothing else is. The take is then the best move that
// is none of these. #8428 (tap_row_wait.go) keeps a take from tapping
// the source of such a row; nothing kept it from taking the row's
// target.
//
// Seed 14010402 (dsc-endless-punishment against mkc-revenant-recon),
// round 9, seat 1, its own first main phase: Lazav, the Multifarious's
// "{X}: becomes a copy of target creature card in your graveyard" at
// Ethereal Investigator (+8.65), an X row and so a sink, waited for the
// rest, and the take was Cemetery Reaper's "Exile target creature card
// from a graveyard" at the same Ethereal Investigator (+6.25), the only
// creature card in the bot's graveyard. Lazav had nothing left to copy.
//
// With the switch on, such a take is dropped: the sink goes in its
// place, or the bot passes for the move that waited, and in the later
// window the two are weighed again. A graveyard card leaves its
// graveyard when any move that targets it resolves (an exile, a return,
// a cast), so the rule asks only that both target it.

// moveTargets is the target refs of m's params: a cast's or an
// activation's.
type moveTargets struct {
	Targets []targetRef `json:"targets"`
}

// graveyardTargets are the ids of the graveyard cards move m targets.
func (st *state) graveyardTargets(m legal.Move) []string {
	if m.Kind != legal.KindCast && m.Kind != legal.KindActivate {
		return nil
	}
	var out []string
	for _, t := range decode[moveTargets](m.Params).Targets {
		if st.graveyard[t.ID] != nil {
			out = append(out, t.ID)
		}
	}
	return out
}

// takeTakesHeldGraveyardTarget reports whether take targets a graveyard
// card that a move set aside (waiting), worth more than takeVal, also
// targets.
func (p *Policy) takeTakesHeldGraveyardTarget(st *state, moves []legal.Move, take int, takeVal float64, waiting []int, waitVals []float64) bool {
	if !p.cfg.TakeKeepsHeldGraveyardTarget || take < 0 {
		return false
	}
	ids := st.graveyardTargets(moves[take])
	if len(ids) == 0 {
		return false
	}
	for k, w := range waiting {
		if w < 0 || w == take || waitVals[k] <= takeVal {
			continue
		}
		for _, h := range st.graveyardTargets(moves[w]) {
			for _, id := range ids {
				if h == id {
					return true
				}
			}
		}
	}
	return false
}

// Config.RefuseSameCopy (#10145) is the other half of the same window.
// With the Reaper's take dropped, Lazav's copy at Copy Catchers was made
// in the replay of seed 14010402, round 8, and then again three more
// times in the same main phase at {2} each: Lazav was a copy of Copy
// Catchers already, before the first of them. The row's "under_own_copy"
// (empty_when.go) saw only a copy still on the stack. A source whose
// type line (less the "Legendary" Lazav's copy adds), mana cost, power
// and toughness are its graveyard pick's is a copy of it already, and
// becoming it again changes nothing. A pumped copy fails the match and
// keeps its price, the side that costs only {X}.

// copiesAlready reports that src already has the copiable values of
// its one graveyard pick, the name and supertype its row keeps aside.
func (st *state) copiesAlready(src *protocol.CardView, targets []targetRef) bool {
	if len(targets) != 1 {
		return false
	}
	pick := st.graveyard[targets[0].ID]
	if pick == nil || pick.Name == src.Name {
		return false
	}
	plain := func(t string) string { return strings.TrimPrefix(t, "Legendary ") }
	return pick.ManaCost != "" && pick.ManaCost == src.ManaCost && plain(pick.TypeLine) == plain(src.TypeLine) &&
		pick.Power == src.Power && pick.Toughness == src.Toughness
}
