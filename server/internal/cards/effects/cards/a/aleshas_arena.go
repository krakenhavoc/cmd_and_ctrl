package cardsa

import (
	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Alesha's Arena — Plane — Tarkir (Unknown Event playtest, GAP7 seam S7-02;
// S82 GAP7 batch f194, #6479):
//
//	"When you planeswalk here and at the beginning of your upkeep, You may mill
//	 three cards.
//	 Whenever you attack, return target creature card with power 2 or less from
//	 your graveyard to the battlefield tapped and attacking.
//	 Whenever chaos ensues, put three +1/+1 counters on target creature you
//	 control. It gains first strike until end of turn."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The first
// ability is ONE trigger for both events, with a "you may" asked as it
// resolves. "Whenever you attack" is one trigger per attack declaration
// (OncePerBatch, Adeline's shape); its target is chosen as the trigger goes on
// the stack and the card is put onto the battlefield tapped and attacking
// (CR 506.3c, 508.4: it was never declared as an attacker) at a player,
// planeswalker or battle the controller chooses, through the shared
// PutAttackingYourChoice. A card that left the graveyard in response is not
// returned. The chaos ability is one target and two instructions.
//
// No simplification.
func init() {
	upkeep := effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Alesha's Arena — you may mill three cards", effects.Do(effects.MillCards{N: 3}))
	upkeep.OptionalPrompt = &game.TriggerOptionalPrompt{Question: "Alesha's Arena: mill three cards?"}
	attack := effects.Targeting(
		effects.OncePerBatch(effects.On(game.EventAttack,
			func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttackDeclaredByYou(ev, source.Controller)
			},
			"Alesha's Arena — return target creature card with power 2 or less from your graveyard to the battlefield tapped and attacking",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				ids := effects.LegalTargetCardIDs(ctx)
				if len(ids) == 0 {
					return nil
				}
				return effects.PutAttackingYourChoice(ctx, ids[0], game.ZoneGraveyard, "Alesha's Arena")
			})),
		effects.TargetCardInGraveyard("target creature card with power 2 or less in your graveyard", effects.Creature(), effects.YouOwn(), effects.PowerLE(2)))
	chaos := effects.Targeting(
		effects.WheneverChaosEnsues("Alesha's Arena — put three +1/+1 counters on target creature you control; it gains first strike until end of turn",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id := effects.FirstLegalBattlefieldTarget(ctx)
				if id == uuid.Nil {
					return nil
				}
				if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 3}).Apply(ctx); err != nil {
					return err
				}
				return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"first strike"}, Label: "Alesha's Arena — first strike"}.Apply(ctx)
			}),
		effects.TargetCreature("target creature you control", effects.YouControl()))
	effects.Register(effects.Spec{
		OracleID:     "7e511c6c-901a-4933-96c6-81e9d1e16e95",
		Name:         "Alesha's Arena",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{upkeep, attack, chaos},
	})
}
