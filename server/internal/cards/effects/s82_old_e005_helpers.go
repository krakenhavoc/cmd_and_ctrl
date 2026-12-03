package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_e005_helpers.go — shared shapes of S82 GAP6 batch e005 (#6479): the
// Minotaur sorceries of the Theros boss deck. Their "whenever a [type]
// attacks this turn" condition is e004's S82OldE004AnyAttackerHasSubtype
// (s82_old_e004_helpers.go), shared since roll-up 75.

var (
	// S82OldE005AttackerFirstStrikeMustBeBlocked gives the attacker first strike
	// until end of turn and makes it "must be blocked this turn if able"
	// (Descend on the Prey).
	S82OldE005AttackerFirstStrikeMustBeBlocked = game.SimpleDelayedBody("s82-old-e005/attacker-first-strike-must-be-blocked", func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		for _, id := range ctx.PayloadCards() {
			if !OnBattlefield(g, id) {
				continue
			}
			if err := (GrantKeywordUntilEOT{Target: id, Keywords: []string{"first strike"}, Label: "Descend on the Prey — first strike"}).Apply(ctx); err != nil {
				return err
			}
			if err := (BlockRequirementUntilEOT{Target: id, Kind: game.BlockRequirementMustBeBlocked, Label: "Descend on the Prey — must be blocked if able"}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})

	// S82OldE005AttackerDeathtouch gives the attacker deathtouch until end of
	// turn (Touch of the Horned God).
	S82OldE005AttackerDeathtouch = game.SimpleDelayedBody("s82-old-e005/attacker-deathtouch", func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		for _, id := range ctx.PayloadCards() {
			if !OnBattlefield(g, id) {
				continue
			}
			if err := (GrantKeywordUntilEOT{Target: id, Keywords: []string{"deathtouch"}, Label: "Touch of the Horned God — deathtouch"}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})

	// S82OldE005DamageEachCreature3 is Intervention of Keranos's delayed
	// trigger: 3 damage from the spell to each creature, one simultaneous
	// event, the spell being in the graveyard (last-known information).
	S82OldE005DamageEachCreature3 = game.SimpleDelayedBody("s82-old-e005/intervention-damage-each-creature", func(g *game.Game, item *game.StackItem) error {
		return DamageEachMatching(NewContext(g, item), Creature(), 3)
	})
)
