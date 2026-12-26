package legal

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// survive_sweep.go is #7704 (ADR 0009's amendment of 2026-12-24): what
// an opponent's sweep lets `survive` answer.
//
// Indestructible stops only destruction, and lethal damage, which
// destroys (CR 702.12b, 704.5g); a regeneration shield replaces only a
// destruction (CR 701.19a). Neither does anything against an exile
// (Farewell), a bounce (Aetherize, Evacuation), a toughness cut to 0
// (Toxic Deluge: CR 704.5f puts the creature into its owner's graveyard,
// which is not destruction) or a sacrifice. So a sweep whose every
// declared way of removing (Sweep.How) is one of those matches the
// saving kinds except `survive`, and leaves `survive`'s Saves check
// (#7396) narrowed to the targets. #7396 read the same rule for an item
// that targets; a sweep, until now, kept `survive` whatever it did.
//
// The sweep is read where the card declares it: its own Purpose, or each
// chosen mode's (Farewell). A spell with no declared sweep, a mode that
// declares none, or a sweep whose How is empty or destroys or deals
// damage keeps `survive`: a missed response costs the player more than
// an extra stop. An ability's sweep is its row's Purpose.Sweep.

// sweepSavingKinds is what an opponent's sweep, read as `sweeps` (ok
// false when what it does can't be read), lets the saving kinds answer.
//
// #8281: `pump` (power and toughness) saves a permanent only from damage
// or a toughness cut (CR 704.5f, 704.5g), and `prevent` only from damage
// (CR 615). A sweep that only destroys, exiles or bounces leaves both
// out: Elspeth, Sun's Champion's "Destroy all creatures with power 4 or
// greater" is nothing a +1/+1 counter saves anything from. A sacrifice
// (an edict) keeps them for now: what answers an edict waits on #7915.
func sweepSavingKinds(sweeps []game.Sweep, ok bool) game.Answers {
	if !ok || len(sweeps) == 0 {
		return savingAnswers
	}
	kinds := savingAnswers &^ (game.AnswerSurvive | game.AnswerPump | game.AnswerPrevent)
	for _, s := range sweeps {
		if sweepCouldDestroy(s) {
			kinds |= game.AnswerSurvive
		}
		if sweepToughnessCounts(s) {
			kinds |= game.AnswerPump
		}
		if sweepCouldDamage(s) {
			kinds |= game.AnswerPrevent
		}
	}
	return kinds
}

// sweepToughnessCounts reports whether a higher toughness could save a
// permanent from the sweep (#8281): it deals damage, cuts toughness,
// makes players sacrifice (#7915), or does something not declared.
func sweepToughnessCounts(s game.Sweep) bool {
	switch s.How {
	case game.SweepDestroy, game.SweepExile, game.SweepBounce:
		return false
	}
	return true
}

// sweepCouldDamage reports whether preventing damage could save a
// permanent from the sweep (#8281): it deals damage, makes players
// sacrifice (#7915), or does something not declared.
func sweepCouldDamage(s game.Sweep) bool {
	switch s.How {
	case game.SweepDestroy, game.SweepExile, game.SweepBounce, game.SweepMinus:
		return false
	}
	return true
}

// sweepCouldDestroy reports whether indestructible or regeneration could
// save a permanent from the sweep: it destroys, deals damage, or does
// something not declared.
func sweepCouldDestroy(s game.Sweep) bool {
	switch s.How {
	case game.SweepExile, game.SweepBounce, game.SweepMinus, game.SweepSacrifice:
		return false
	}
	return true
}

// spellSweeps is the sweeps an opponent's untargeted spell declares: the
// card's own Sweep, or, for a modal spell with chosen modes, each chosen
// mode's. ok is false when one of them declares none.
func spellSweeps(e stackEntry) ([]game.Sweep, bool) {
	c := e.card
	if c == nil {
		return nil, false
	}
	p := game.CardPurposeOfPtr(c)
	var modes []int
	if e.item != nil {
		modes = e.item.Modes
	}
	spec := game.ModeSpecFor(game.CatalogKey(*c))
	if spec == nil || len(modes) == 0 {
		if p.Sweep.IsZero() {
			return nil, false
		}
		return []game.Sweep{p.Sweep}, true
	}
	out := make([]game.Sweep, 0, len(modes))
	for _, i := range modes {
		s := p.Sweep
		if i >= 0 && i < len(spec.Options) && !spec.Options[i].Purpose.Sweep.IsZero() {
			s = spec.Options[i].Purpose.Sweep
		}
		if s.IsZero() {
			return nil, false
		}
		out = append(out, s)
	}
	return out, true
}

// abilitySweeps is the sweep an opponent's ability's row declares. A
// triggered edict with no Sweep whose effect only makes players sacrifice
// (Purpose.EdictSacrifices, #7915: Grave Pact) reads as a sweep whose How
// is a sacrifice: indestructible saves nothing from it (CR 701.21a).
func abilitySweeps(g *game.Game, item *game.StackItem) ([]game.Sweep, bool) {
	p, ok := item.AbilityPurpose(battlefieldCardByID(g, item.SourceCardID))
	if ok && p.Sweep.IsZero() && p.EdictSacrifices {
		return []game.Sweep{{How: game.SweepSacrifice}}, true
	}
	if !ok || p.Sweep.IsZero() {
		return nil, false
	}
	return []game.Sweep{p.Sweep}, true
}
