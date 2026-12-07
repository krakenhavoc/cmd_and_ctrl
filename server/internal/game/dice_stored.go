package game

import (
	"fmt"
	"slices"

	"github.com/google/uuid"
)

// dice_stored.go — dice results stored on a permanent (#6479 S9-03):
// Centaur of Attention's "roll five six-sided dice and store those results
// on it", Socketed Sprocketer's "install the result on this creature (put
// the die on this creature)".
//
// The results are plain data on the object (Card.StoredDice), with Notes'
// lifecycle: a new object has none (CR 400.7), a copy does not copy them
// (CR 707.2), and the snapshot carries them. They are public, shown on the
// card (protocol CardView.stored_dice).
//
// Three readers: an ability that reads them (Centaur's +X/+X), the dice
// window's DiceModifier.UseStored (Sprocketer's "uninstall a result from
// this creature to use it for a die you rolled", dice_modifiers.go), and
// the cost AbilityCost.UninstallResult (Sprocketer's "Uninstall a 6 from
// this creature: Draw a card.").

// StoredDiceForEffect returns a copy of the results stored on the
// battlefield permanent, or nil.
//
// Caller must hold g.mu.
func (g *Game) StoredDiceForEffect(id uuid.UUID) []int {
	c := g.diceBattlefieldCardLocked(id)
	if c == nil {
		return nil
	}
	return append([]int(nil), c.StoredDice...)
}

// SetStoredDiceForEffect replaces the results stored on the battlefield
// permanent (nil or empty uninstalls them all). The card shows them.
// Reports whether the permanent is there.
//
// Caller must hold g.mu (write).
func (g *Game) SetStoredDiceForEffect(id uuid.UUID, results []int) bool {
	c := g.diceBattlefieldCardLocked(id)
	if c == nil {
		return false
	}
	if len(results) == 0 {
		c.StoredDice = nil
	} else {
		c.StoredDice = append([]int(nil), results...)
	}
	// A static may read them (Centaur of Attention's +X/+X).
	g.layerVersion.Add(1)
	return true
}

// distinctStoredDice lists the different results among stored, in order of
// first appearance.
func distinctStoredDice(stored []int) []int {
	var out []int
	for _, v := range stored {
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

// uninstallStoredDieLocked removes one stored result equal to v from c.
// False, with nothing removed, when none is stored.
//
// Caller must hold g.mu (write).
func (g *Game) uninstallStoredDieLocked(c *Card, v int) bool {
	if c == nil {
		return false
	}
	i := slices.Index(c.StoredDice, v)
	if i < 0 {
		return false
	}
	out := make([]int, 0, len(c.StoredDice)-1)
	out = append(out, c.StoredDice[:i]...)
	out = append(out, c.StoredDice[i+1:]...)
	if len(out) == 0 {
		out = nil
	}
	c.StoredDice = out
	g.layerVersion.Add(1)
	return true
}

// setNatural makes v die i's natural result: a single die now, whatever it
// was.
func (p *diceRollPause) setNatural(i, v int) {
	if i < 0 || i >= len(p.Rolls) {
		return
	}
	rolls := append([]int(nil), p.Rolls...)
	rolls[i] = v
	p.Rolls = rolls
	if i < len(p.Pairs) && p.Pairs[i] {
		pairs := append([]bool(nil), p.Pairs...)
		pairs[i] = false
		p.Pairs = pairs
	}
}

// validateUninstallResultCostLocked refuses "Uninstall a <n> from this
// creature" when no such result is stored on the source.
func (g *Game) validateUninstallResultCostLocked(sourceID uuid.UUID, cost AbilityCost) error {
	if cost.UninstallResult == 0 {
		return nil
	}
	c := g.diceBattlefieldCardLocked(sourceID)
	if c == nil || !slices.Contains(c.StoredDice, cost.UninstallResult) {
		return ErrInvalidParam
	}
	return nil
}

// payUninstallResultCostLocked uninstalls the result.
func (g *Game) payUninstallResultCostLocked(sourceID uuid.UUID, cost AbilityCost) {
	if cost.UninstallResult == 0 {
		return
	}
	if c := g.diceBattlefieldCardLocked(sourceID); c != nil {
		g.uninstallStoredDieLocked(c, cost.UninstallResult)
	}
}

// The keyed prompt and tail of "you may reroll any number of this
// creature's stored results". On-disk identities: never renamed, never
// reused.
const (
	rerollStoredPickKey = "dice/reroll-stored"
	rerollStoredTailKey = "dice/reroll-stored-rolled"
)

var (
	rerollStoredThen OptionPickThen
	rerollStoredTail TailRef
)

func init() {
	rerollStoredThen = RegisterOptionPickThen(rerollStoredPickKey, rerollStoredAnswered)
	rerollStoredTail = RegisterTail(rerollStoredTailKey, rerollStoredRolled)
}

// RerollStoredDiceForEffect is "you may reroll any number of this
// creature's stored results" (Centaur of Attention, S9-03): `chooser` picks
// the stored results one at a time (or none), then they are rolled
// together as d<sides> through the dice door, so a replacement or a
// modifier of the roll applies and "whenever you roll" sees them, and each
// kept result is stored back where the one it replaced was. Nothing when
// the permanent is gone or stores nothing. `label` heads the question.
//
// Caller must hold g.mu (write).
func (g *Game) RerollStoredDiceForEffect(chooser, sourceID uuid.UUID, sides int, label string) error {
	c := g.diceBattlefieldCardLocked(sourceID)
	if c == nil || len(c.StoredDice) == 0 || sides <= 0 {
		return nil
	}
	return g.askRerollStoredLocked(chooser, c, sides, label, nil)
}

// askRerollStoredLocked asks for one more stored result to reroll.
// Nums carry the sides, the object's epoch and the chosen indices; Words
// the label.
func (g *Game) askRerollStoredLocked(chooser uuid.UUID, c *Card, sides int, label string, chosen []int) error {
	var options []ChoiceOption
	if len(chosen) == 0 {
		options = append(options, ChoiceOption{Label: "Don't reroll any"})
	} else {
		options = append(options, ChoiceOption{Label: fmt.Sprintf("Reroll the %d chosen now", len(chosen))})
	}
	var offered []int
	for i, v := range c.StoredDice {
		if slices.Contains(chosen, i) {
			continue
		}
		offered = append(offered, i)
		options = append(options, ChoiceOption{Label: fmt.Sprintf("Also reroll the stored %d (result %d)", v, i+1)})
	}
	if len(offered) == 0 {
		return g.rollStoredLocked(chooser, c, sides, chosen)
	}
	nums := append([]int{sides, int(c.ObjectEpoch), len(chosen)}, chosen...)
	nums = append(nums, offered...)
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  chooser,
		Source:   c.InstanceID,
		Question: label + " — choose the stored results to reroll.",
		Options:  options,
		ThenKey:  rerollStoredThen,
		Carry:    []uuid.UUID{c.InstanceID},
		Nums:     nums,
		Words:    []string{label},
	})
	return nil
}

// rerollStoredAnswered adds the chosen result, or rolls the chosen ones.
func rerollStoredAnswered(g *Game, r OptionPicked) error {
	if len(r.Carry) != 1 || len(r.Nums) < 3 || len(r.Words) != 1 {
		return nil
	}
	sides, epoch, n := r.Nums[0], r.Nums[1], r.Nums[2]
	if n < 0 || 3+n > len(r.Nums) {
		return nil
	}
	chosen := append([]int(nil), r.Nums[3:3+n]...)
	offered := r.Nums[3+n:]
	c := g.diceBattlefieldCardLocked(r.Carry[0])
	if c == nil || int(c.ObjectEpoch) != epoch {
		return nil
	}
	if r.Index <= 0 || r.Index-1 >= len(offered) {
		if r.Index < 0 || len(chosen) == 0 {
			return nil
		}
		return g.rollStoredLocked(r.Chooser, c, sides, chosen)
	}
	chosen = append(chosen, offered[r.Index-1])
	return g.askRerollStoredLocked(r.Chooser, c, sides, r.Words[0], chosen)
}

// rollStoredLocked rolls one die for each chosen stored result.
func (g *Game) rollStoredLocked(chooser uuid.UUID, c *Card, sides int, chosen []int) error {
	if len(chosen) == 0 {
		return nil
	}
	return g.RollDiceThenForEffect(DiceRoll{
		Player: chooser, Source: c.InstanceID, Sides: sides, N: len(chosen),
		Then: KeyedTail{Ref: rerollStoredTail, Player: chooser, Source: c.InstanceID, N: int(c.ObjectEpoch), Nums: chosen},
	})
}

// rerollStoredRolled stores each kept result where the one it replaced was
// (its natural result plus every modifier, CR 706.2).
func rerollStoredRolled(g *Game, o TailOutcome) error {
	c := g.diceBattlefieldCardLocked(o.Tail.Source)
	if c == nil || int(c.ObjectEpoch) != o.Tail.N {
		return nil
	}
	stored := append([]int(nil), c.StoredDice...)
	for j, idx := range o.Tail.Nums {
		if j >= len(o.Rolls) || idx < 0 || idx >= len(stored) {
			continue
		}
		v := o.Rolls[j] + o.RollModifier
		if j < len(o.RollAdjust) {
			v += o.RollAdjust[j]
		}
		stored[idx] = v
	}
	c.StoredDice = stored
	g.layerVersion.Add(1)
	return nil
}
