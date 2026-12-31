package game

import "slices"

// devotion_damage_footprint.go — "it deals damage to each opponent equal to
// your devotion to red" (Fanatic of Mogis, #10346 row 8): a
// FootprintDamageEachOpponent step with AmountFromDevotion.
//
// The amount is the item's controller's devotion as the item resolves (CR
// 700.5, CR 608.2h): the mana symbols of that colour among the mana costs of
// the permanents they control. So the step reads what
// FootprintCondDevotion reads (devotionReads, upkeepRowConflictLocked): an
// item that puts a permanent with a mana cost onto the battlefield under
// them, takes one off, or changes one still asks beside it, and one that
// only damages players, draws or makes a token with no mana cost doesn't.
// The count here sizes the life loss the batch's elimination check adds up.

// devotionBonusOracles are the permanents that print "your devotion to each
// colour is increased by N" (Altar of the Pantheon), by oracle id. Filled
// by RegisterDevotionBonus. The count below doesn't add their bonus, so
// with one of them under the controller the step is refused.
var devotionBonusOracles = map[string]bool{}

// RegisterDevotionBonus declares a permanent that adds to its controller's
// devotion (effects.RegisterDevotionBonus calls it).
func RegisterDevotionBonus(oracleID string) {
	devotionBonusOracles[oracleID] = true
}

// footprintDevotionLocked is the amount of an AmountFromDevotion step, or
// false when the check cannot say: the source isn't on the battlefield (its
// text, which names the colour, is not read off a last-known object here),
// a permanent under the controller adds to devotion, a replacement on the
// board changes damage, or the devotion is not above zero (the step deals
// no damage, which its emits do not say).
//
// Caller must hold g.mu.
func (g *Game) footprintDevotionLocked(a *triggerAccess, t *StackItem, color string) (int, bool) {
	src := findBattlefieldCard(g, t.SourceCardID)
	if src == nil || g.damageReplacedOnBoardLocked() {
		return 0, false
	}
	color = src.TextColor(color)
	a.devotionReads = true
	n := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != t.Controller || c.FaceDownIsPermanent() {
			continue
		}
		if devotionBonusOracles[c.OracleID] {
			return 0, false
		}
		cost, err := ParseCost(c.ManaCost)
		if err != nil {
			continue
		}
		for _, req := range cost.Required {
			if slices.Contains(req.Options, color) {
				n++
			}
		}
	}
	if n <= 0 {
		return 0, false
	}
	return n, true
}
