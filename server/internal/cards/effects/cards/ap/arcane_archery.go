package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Arcane Archery — Instant {2}{G} (Alchemy Horizons: Baldur's Gate, S82 GAP7
// f085, #6479):
//
//	"Target creature gets +3/+3 and gains reach and trample until end of turn.
//	 You get a one-time boon with "When you cast a creature spell, that creature
//	 enters with an additional +1/+1 counter, reach counter, and trample counter
//	 on it.""
//
// The pump and the two keywords are Valiant Farewell's until-end-of-turn
// records on the target if it is still legal (CR 608.2b). The boon is
// EmblemSpec{Boon: true}: you get it as the spell resolves, even if the target
// was lost (a spell with no legal target does not resolve at all, CR 608.2b),
// and its cast trigger marks the next creature spell with one +1/+1, one reach
// and one trample counter, then the boon is gone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a9ff9370-ad4e-4363-ab46-7ec48eac9887",
		Name:         "Arcane Archery",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 3, 3, "reach", "trample")), game.AnswerPump|game.AnswerCombatGrant),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			if err := (effects.BoostUntilEOT{Target: id, Power: 3, Toughness: 3, Label: "Arcane Archery — +3/+3"}).Apply(ctx); err != nil {
				return err
			}
			if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"reach", "trample"}, Label: "Arcane Archery — reach and trample"}).Apply(ctx); err != nil {
				return err
			}
			return effects.CreateEmblem{}.Apply(ctx)
		},
		Emblem: &effects.EmblemSpec{
			Label: "Arcane Archery boon",
			Text:  "When you cast a creature spell, that creature enters with an additional +1/+1 counter, reach counter, and trample counter on it.",
			Boon:  true,
			Triggered: []game.TriggeredAbility{
				effects.BoonCreatureSpellEntersWithCounters("Arcane Archery",
					"Arcane Archery boon — that creature enters with an additional +1/+1 counter, reach counter, and trample counter",
					game.CounterPlusOne, game.CounterReach, game.CounterTrample),
			},
		},
	})
}
