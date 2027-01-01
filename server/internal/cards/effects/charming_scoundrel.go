package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// Charming Scoundrel — Creature — Human Rogue {1}{R}, 1/1:
//
//	"Haste
//	 When this creature enters, choose one —
//	 • Discard a card, then draw a card.
//	 • Create a Treasure token.
//	 • Create a Wicked Role token attached to target creature you
//	 control. (Enchanted creature gets +1/+0. When this token is put
//	 into a graveyard, each opponent loses 1 life.)"
//
// A modal ETB (CR 603.3c) like Charming Prince's: the third bullet's
// target clause rides its own ModeOption, so choosing another bullet
// asks for no target. The first bullet discards before it draws, and
// the draw happens even from an empty hand (nothing in "then" is
// conditional on the discard).
//
// The first two bullets are declared steps (#10049), so the
// trigger-order check can compare the trigger when either is chosen:
// the rummage is a loot (FootprintLoot reads "draw, then discard" and
// the other way round alike), the Treasure an ordinary token. The
// Wicked Role bullet has no declared step (a Role entering attached
// pumps its host and can put that player's older Role on it into the
// graveyard, which drains), so a batch whose Scoundrel chose it still
// asks.
//
// No simplifications.
func init() {
	// The row does nothing but its bullets: an empty Do, so the
	// trigger-order check reads the chosen bullet's steps (#8381).
	scoundrel := WhenThisEnters("Charming Scoundrel — choose one", Do())
	scoundrel.Modes = ChooseOne(
		ModeSteps("Discard a card, then draw a card.", nil, CharmingScoundrelRummage{}),
		ModeSteps("Create a Treasure token.", nil, CreateToken{Template: TreasureToken(), N: 1}),
		ModeDoing("Create a Wicked Role token attached to target creature you control.",
			TargetCreature("target creature you control", YouControl()),
			func(item *game.StackItem, ctx *Context, occ int) error {
				t, ok := ModeTarget(ctx, occ)
				if !ok {
					return nil
				}
				return CreateRoleToken{Role: RoleWicked, Host: t.ID}.Apply(ctx)
			}),
	)
	Register(Spec{
		OracleID:        "9eec304d-ffcb-4287-b877-280ac1e4f496",
		Name:            "Charming Scoundrel",
		Completeness:    CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered:       []game.TriggeredAbility{scoundrel},
	})
}

// CharmingScoundrelRummage is the first bullet: discard a card, then
// draw a card, the draw keyed (CharmingScoundrelDraw). Its footprint is
// a loot of one (#10049): the hand is read and picked from as it
// resolves, one card drawn and one discarded.
type CharmingScoundrelRummage struct{}

func (CharmingScoundrelRummage) Apply(ctx *Context) error {
	return ctx.Game.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player: ctx.Controller(),
		Source: ctx.Item.SourceCardID,
		N:      1,
	}, CharmingScoundrelDraw, nil)
}

func (CharmingScoundrelRummage) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintLoot, N: 1}, true
}

// charmingScoundrelDraw is the rummage's "then draw a card", keyed
// (#4256): a table waiting on the discard is a restore point.
var CharmingScoundrelDraw = game.RegisterDiscardThen("choose-cards/charming-scoundrel-draw", func(g *game.Game, r game.DiscardsDone) error {
	return g.DrawNForEffect(r.Player, 1)
})
