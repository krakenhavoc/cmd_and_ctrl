package game

import (
	"fmt"

	"github.com/google/uuid"
)

// keyword_division.go — "Distribute the sacrificed creature's keyword
// abilities among any number of other target creatures until end of turn"
// (Some Disassembly Required, S82 GAP12, #6479).
//
// # When the division is made
//
// CR 601.2d, through CR 602.2b: a player activating an ability that
// distributes something among targets announces the division as the
// ability is activated, with its targets, before costs are paid (CR
// 601.2h). The thing divided here is the keyword abilities of the
// creature the activation sacrifices, so the activator names that
// creature with the cost and divides its keyword abilities in the same
// activate_ability message: `keyword_division`, keyword ability ID →
// target ID. The wire offers each sacrifice candidate's list beside the
// row (ActivatedAbilityView.divide_keywords). The list is
// KeywordAbilitiesOf the creature as it is then, which is the creature as
// it last existed on the battlefield a moment later (CR 608.2h): its
// keyword tokens, the rows of its own entry, its grants and its borrowed
// rows marked as keyword abilities, and the keywords with neither by name.
//
// The rules of the answer are CR 601.2d's: every ability goes to exactly
// one of the targets, each target gets at least one, so there are never
// more targets than abilities; with no target nothing is divided. A lone
// target may omit the answer and takes them all.
//
// The settled division rides the stack item (StackItem.KeywordDivision):
// plain data, carried by clone, snapshot and copy (CR 707.10) and remapped
// by a retarget like Distribution. At resolution the card gives each
// still-legal target its share until end of turn; an illegal target's
// share is lost, not moved (CR 608.2b).

// DividedKeyword is one keyword ability of the sacrificed creature and the
// target it was announced for.
type DividedKeyword struct {
	KeywordAbility
	Target uuid.UUID `json:"target"`
}

// KeywordAbilitiesForEffect lists the keyword abilities of the battlefield
// permanent `id` (KeywordAbilitiesOf), or nil when there is none.
//
// Caller must hold g.mu, on a caught-up layer cache.
func (g *Game) KeywordAbilitiesForEffect(id uuid.UUID) []KeywordAbility {
	c := findBattlefieldCard(g, id)
	if c == nil {
		return nil
	}
	return KeywordAbilitiesOf(c)
}

// settleKeywordDivisionLocked validates an announced keyword division
// (see the file comment) and returns it in the abilities' order.
//
// Caller must hold g.mu.
func (g *Game) settleKeywordDivisionLocked(sacrifices []uuid.UUID, targets []TargetRef, answer map[string]uuid.UUID) ([]DividedKeyword, error) {
	if len(sacrifices) != 1 {
		return nil, fmt.Errorf("%w: the keyword division needs exactly one sacrificed creature", ErrInvalidParam)
	}
	for _, t := range targets {
		if t.ID == sacrifices[0] {
			return nil, fmt.Errorf("%w: the sacrificed creature cannot be one of the other target creatures", ErrInvalidParam)
		}
	}
	if len(targets) == 0 {
		if len(answer) > 0 {
			return nil, fmt.Errorf("%w: keyword_division names abilities but the ability has no targets", ErrInvalidParam)
		}
		return nil, nil
	}
	abilities := g.KeywordAbilitiesForEffect(sacrifices[0])
	if len(targets) > len(abilities) {
		return nil, fmt.Errorf("%w: %d targets but the sacrificed creature has %d keyword abilities; each target must get at least one", ErrInvalidParam, len(targets), len(abilities))
	}
	isTarget := make(map[uuid.UUID]bool, len(targets))
	for _, t := range targets {
		isTarget[t.ID] = true
	}
	if len(answer) == 0 && len(targets) == 1 {
		answer = make(map[string]uuid.UUID, len(abilities))
		for _, k := range abilities {
			answer[k.ID] = targets[0].ID
		}
	}
	out := make([]DividedKeyword, 0, len(abilities))
	got := make(map[uuid.UUID]int, len(targets))
	for _, k := range abilities {
		to, ok := answer[k.ID]
		if !ok {
			return nil, fmt.Errorf("%w: keyword_division leaves %q undistributed", ErrInvalidParam, k.ID)
		}
		if !isTarget[to] {
			return nil, fmt.Errorf("%w: keyword_division gives %q to something that is not a target", ErrInvalidParam, k.ID)
		}
		got[to]++
		out = append(out, DividedKeyword{KeywordAbility: k, Target: to})
	}
	if len(answer) != len(abilities) {
		return nil, fmt.Errorf("%w: keyword_division names an ability the sacrificed creature does not have", ErrInvalidParam)
	}
	for _, t := range targets {
		if got[t.ID] == 0 {
			return nil, fmt.Errorf("%w: every target must get at least one keyword ability", ErrInvalidParam)
		}
	}
	return out, nil
}

// SuggestKeywordDivisionLocked is a legal division of the sacrificed
// creature's keyword abilities among `targets` (round robin, in order),
// for a seat that enumerates its moves; false when there is none (more
// targets than abilities).
//
// Caller must hold g.mu.
func (g *Game) SuggestKeywordDivisionLocked(sacrificed uuid.UUID, targets []TargetRef) (map[string]uuid.UUID, bool) {
	if len(targets) == 0 {
		return nil, true
	}
	abilities := g.KeywordAbilitiesForEffect(sacrificed)
	if len(targets) > len(abilities) {
		return nil, false
	}
	out := make(map[string]uuid.UUID, len(abilities))
	for i, k := range abilities {
		out[k.ID] = targets[i%len(targets)].ID
	}
	return out, true
}

// cloneKeywordDivision copies a division.
func cloneKeywordDivision(in []DividedKeyword) []DividedKeyword {
	if len(in) == 0 {
		return nil
	}
	return append([]DividedKeyword(nil), in...)
}

// remapKeywordDivisionLocked moves a division with its targets' slots, as
// remapDistributionLocked does for an amount.
func remapKeywordDivisionLocked(div []DividedKeyword, old, next []TargetRef) []DividedKeyword {
	if len(div) == 0 {
		return div
	}
	pairs, err := pairRetargetSlots(old, next)
	if err != nil {
		return div
	}
	to := make(map[uuid.UUID]uuid.UUID, len(pairs))
	for _, p := range pairs {
		to[p.old.ID] = p.next.ID
	}
	out := cloneKeywordDivision(div)
	for i := range out {
		if n, ok := to[out[i].Target]; ok {
			out[i].Target = n
		}
	}
	return out
}
