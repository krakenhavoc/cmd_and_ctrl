package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// AddManaForEachAttacker is "add {C} for each attacking creature" in a
// triggered ability that uses the stack (CR 605.1b): one mana of the fixed
// colour Color for each attacking creature on the battlefield, whoever
// controls it, counted as the item resolves (CR 608.2h), into its
// controller's pool. Tesak, Judith's Hellhound (#8729).
//
// Its footprint is game.FootprintAddMana with PerAttacker: the whole set of
// attackers is read, so a token created attacking, an attacker removed
// and a player who leaves the game still ask beside it.
type AddManaForEachAttacker struct {
	// Color is one mana symbol's colour letter: "R" for {R}.
	Color string
}

func (s AddManaForEachAttacker) Apply(ctx *Context) error {
	n := len(B26AttackingCreatures(ctx.Game))
	if n == 0 {
		return nil
	}
	return AddMana{Amount: ManaN(n, s.Color)}.Apply(ctx)
}

func (s AddManaForEachAttacker) Footprint() (game.FootprintStep, bool) {
	switch s.Color {
	case "W", "U", "B", "R", "G", "C":
	default:
		return game.FootprintStep{}, false
	}
	return game.FootprintStep{Kind: game.FootprintAddMana, N: 1, PerAttacker: true}, true
}
