package cardsth

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Cinematic Phoenix — Legendary Creature — Phoenix {3}{B}{R}, 4/4
// (Unknown Event playtest, gap7 f045, #6479):
//
//	"Flying, haste, protection from red
//	 {1}, {T}: Return target legendary creature card from your graveyard
//	 to the battlefield.
//	 Tap six untapped creatures you control: Return The Cinematic Phoenix
//	 from your graveyard to the battlefield. If you tapped six legendary
//	 creatures this way, you win the game."
//
// The first ability is Zombify's return, the target a legendary creature
// card in your graveyard, judged as it is put and as it resolves. The
// second works from the graveyard only (CR 113.6) and taps creatures as a
// cost that is not the {T} symbol, so summoning-sick ones pay (CR 302.6).
// The win reads the six creatures that were tapped, each as it is on the
// battlefield or as it last existed (CR 608.2h), and is Winning the game
// through WinTheGame; it happens whether or not the Phoenix itself still
// returns, because "this way" refers to the tapping.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "35358853-7443-4f3f-8922-fbcfc88bbd81",
		Name:            "The Cinematic Phoenix",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "haste", "protection from red"},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}, {T}: Return target legendary creature card from your graveyard to the battlefield.",
				Purpose: effects.ForTargets(effects.Reanimates(0)), // #7625
				Cost:    effects.Plus(effects.ManaCost("{1}"), effects.TapCost()),
				Targets: effects.TargetCardInGraveyard("target legendary creature card in your graveyard", effects.Creature(), effects.Legendary(), effects.YouOwn()),
				Effect:  effects.S82Mom16PutTargetOntoTheBattlefield,
			},
			{
				Label: "Tap six untapped creatures you control: Return The Cinematic Phoenix from your graveyard to the battlefield. If you tapped six legendary creatures this way, you win the game.",
				Cost: game.AbilityCost{TapOthers: &game.TapOthersCost{
					Count:  6,
					Filter: effects.TargetCreature("six untapped creatures you control"),
					Label:  "six untapped creatures you control",
				}},
				Zones:   []game.ZoneKind{game.ZoneGraveyard},
				Purpose: game.Purpose{Answers: game.AnswerValue}, // returns itself from the graveyard
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					tapped := ctx.TappedToPay()
					legendary := 0
					for _, ref := range tapped {
						if cinematicPhoenixWasLegendary(g, ref) {
							legendary++
						}
					}
					if err := effects.ReturnThisFromGraveyardToBattlefield(g, item); err != nil {
						return err
					}
					if legendary >= 6 {
						return effects.WinTheGame{Player: item.Controller}.Apply(ctx)
					}
					return nil
				},
			},
		},
	})
}

// cinematicPhoenixWasLegendary reports whether the creature tapped to pay is
// legendary, as it is on the battlefield now or, once it has left or become a
// new object, as it last existed (CR 608.2h).
func cinematicPhoenixWasLegendary(g *game.Game, ref game.ObjectRef) bool {
	if live, ok := g.LookupCardForEffect(ref.ID); ok && effects.OnBattlefield(g, ref.ID) && g.ObjectEpochForEffect(ref.ID) == ref.Epoch {
		return live.IsLegendary()
	}
	info, ok := g.LastKnownPermanentForEffect(ref.ID)
	if !ok {
		return false
	}
	for _, s := range info.Characteristic.Supertypes {
		if strings.EqualFold(s, "legendary") {
			return true
		}
	}
	return false
}
