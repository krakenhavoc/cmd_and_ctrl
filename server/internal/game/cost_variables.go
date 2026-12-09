package game

import (
	"strings"

	"github.com/google/uuid"
)

// cost_variables.go — S82 seam S11-08: a spell whose extra cost
// variables are its target counts (The Ultimate Nightmare of Wizards of the
// Coast® Customer Service).
//
//	{X}{Y}{Z}{R}{R} Sorcery: "… deals X damage to each of Y target
//	creatures and Z target players or planeswalkers."
//
// CR 601.2b announces X, Y and Z; CR 601.2c then chooses exactly Y target
// creatures and exactly Z target players or planeswalkers, so the two
// counts are fixed by the values and the values by nothing else. The engine
// takes the same choice in the other order, which leaves every legal cast
// and its cost unchanged: the caster announces X (the {X} the engine
// already prices) and chooses any number of targets in each clause, and
// each further variable IS the number of targets declared in the clause of
// the same position — {Y} the first clause's, {Z} the second's. Each is
// paid as generic mana (CR 107.3p: Y follows the rules of X) and counts
// toward the spell's mana value on the stack (CR 202.3e), and both are 0
// everywhere else (CR 107.3g), which ParseCost gives by adding nothing for
// them (ParsedCost.VarSlots). The declaration is the catalog's
// (CardDef.VariableTargetCounts); a card without it whose cost prints {Y}
// pays nothing for it and is not in the catalog.

// isCostVariableToken reports whether a "{…}" token of cost s is one of
// the variables after X: {Y}, and {Z} in a cost that also prints {Y} (see
// ParsedCost.VarSlots).
func isCostVariableToken(token, s string) bool {
	switch strings.ToUpper(token) {
	case "Y":
		return true
	case "Z":
		return strings.Contains(strings.ToUpper(s), "{Y}")
	}
	return false
}

// CatalogVariableTargetCounts is the catalog hook behind
// CardDef.VariableTargetCounts: true when the card's cost variables after X
// are the target counts of its clauses, in order.
var CatalogVariableTargetCounts func(key string) bool

// variableTargetCount is how much the variables after X of a spell `c`
// announce when its declared targets are `targets`: the number of targets
// in each of its first VarSlots clauses (TargetRef.Slot), for a card whose
// catalog declares VariableTargetCounts; 0 otherwise.
func variableTargetCount(c Card, targets []TargetRef) int {
	if CatalogVariableTargetCounts == nil || !CatalogVariableTargetCounts(CatalogKey(c)) {
		return 0
	}
	cost, err := ParseCost(manaCostForValue(c))
	if err != nil || cost.VarSlots == 0 {
		return 0
	}
	n := 0
	for _, t := range targets {
		if t.Slot >= 0 && t.Slot < cost.VarSlots && t.Mode == 0 {
			n++
		}
	}
	return n
}

// announcedVarsOnStackLocked is variableTargetCount for the spell with
// InstanceID id while it is on the stack, read off its stack entry's
// declared targets (a target that became illegal still counts: the values
// were announced). 0 off the stack. Caller must hold g.mu.
func (g *Game) announcedVarsOnStackLocked(id uuid.UUID) int {
	if g == nil || g.Stack == nil || g.StackMeta == nil || CatalogVariableTargetCounts == nil {
		return 0
	}
	item := g.StackMeta[id]
	if item == nil {
		return 0
	}
	for _, c := range g.Stack.Cards {
		if c.InstanceID == id {
			return variableTargetCount(c, item.Targets)
		}
	}
	return 0
}
