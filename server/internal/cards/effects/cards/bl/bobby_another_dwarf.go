package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// BobbyAnotherDwarfOracle is Bobby, Another Dwarf's oracle ID.
const BobbyAnotherDwarfOracle = "069beed2-5139-49a2-b723-548fe44fa968"

// bobbyAttach attaches the Equipment that sneaked in to the creature its
// controller picked. An Equipment that has left, or a pick of nothing (no
// creature), does nothing (CR 608.2b); AttachForEffect refuses an illegal
// attachment.
var bobbyAttach = effects.RegisterPermanentsPick("prompt-run/bobby-another-dwarf-attach", effects.PermanentsDef{
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		equipment := ctx.Trigger().Event.CardID
		for _, id := range picked.Cards() {
			if !effects.OnBattlefield(ctx.Game, id) || !effects.OnBattlefield(ctx.Game, equipment) {
				return nil
			}
			return ctx.Game.AttachForEffect(equipment, game.TargetRef{Kind: game.TargetCard, ID: id})
		}
		return nil
	},
})

// Bobby, Another Dwarf — Legendary Creature — Dwarf Warrior {2}{W}, 3/3
// (Unknown Event playtest, S82 GAP9 seam S9-16, #6479):
//
//	"Dwarf creature cards, legendary creature cards, and Equipment cards
//	 in your hand have sneak {2}.
//	 When an Equipment you control sneaks in, attach it to a creature you
//	 control."
//
// The first ability is a granted alternative cost over the hand
// (effects.SneakInHandForSpells): sneak's price (CR 702.190a), {2} and an
// unblocked attacker returned to hand, in its caster's declare blockers
// step, under the granted-sneak key every sneak reader knows. A creature
// cast this way enters tapped and attacking; an Equipment enters tapped
// and is never attacking (CR 702.190b, 506.3a).
//
// The second reads the entering Equipment's cast record
// (effects.SneakedIn): "sneaks in" is entering with its sneak cost paid.
// "Attach it to a creature you control" targets nothing, so the creature
// is chosen as the trigger resolves.
func init() {
	effects.Register(effects.Spec{
		OracleID:     BobbyAnotherDwarfOracle,
		Name:         "Bobby, Another Dwarf",
		Completeness: effects.CompletenessFull,
		GrantedAlternativeCosts: []game.GrantedAlternativeCost{
			effects.SneakInHandForSpells("{2}", "Dwarf creature cards, legendary creature cards, and Equipment cards",
				game.PermissionFilter{CreatureOnly: true, CreatureType: "Dwarf"},
				game.PermissionFilter{CreatureOnly: true, LegendaryOnly: true},
				game.PermissionFilter{SpellSubtype: "Equipment"},
			),
		},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventETB},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && c.HasSubtype("Equipment") && effects.SneakedIn(c)
			},
			Key: "Bobby, Another Dwarf — attach the Equipment that sneaked in to a creature you control",
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.ChooseCreatureYouControl(g, item, "Bobby, Another Dwarf — attach the Equipment to which creature you control?", bobbyAttach)
			},
		}},
	})
}
