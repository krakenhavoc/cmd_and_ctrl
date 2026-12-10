package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kamigawa Charm — Sorcery {1}{G}{G} (Unknown Event, S82 gap7 batch f262,
// #6479):
//
//	"Choose one —
//	 • Dosan's Oldest Chant (Gain 6 life, draw a card.)
//	 • Kodama's Reach (Search for two basic lands, put one onto the
//	   battlefield tapped and one to hand.)
//	 • Time of Need (Search for a legend.)"
//
// "Chant" was a false positive of the plan's singing triage. Each mode names a
// printed card and the parenthetical is that card's rules summary, so the
// modes resolve as those cards do: Dosan's Oldest Chant gains 6 life then
// draws; Kodama's Reach is Cultivate's search (up to two basic land cards,
// one onto the battlefield tapped, the other into hand, then shuffle); Time of
// Need finds a legendary creature card, reveals it, puts it into hand and
// shuffles.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "df44f8ba-ee15-4e04-af1b-4c30705d5d7f",
		Name:         "Kamigawa Charm",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Lands: 1, Tutors: 1},
		Modes: effects.ChooseOne(
			effects.Mode("Dosan's Oldest Chant (Gain 6 life, draw a card.)"),
			effects.Mode("Kodama's Reach (Search for two basic lands, put one onto the battlefield tapped and one to hand.)"),
			effects.Mode("Time of Need (Search for a legend.)"),
		),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			switch {
			case ctx.HasMode(0):
				if err := (effects.GainLife{Player: ctx.Controller(), Amount: 6}).Apply(ctx); err != nil {
					return err
				}
				return effects.DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
			case ctx.HasMode(1):
				return effects.TwoLandSearch(ctx, "Kamigawa Charm", "basic land", effects.IsBasicLand, effects.KamigawaCharmHandSearch)
			case ctx.HasMode(2):
				return effects.SearchLibrary{
					Player:    ctx.Controller(),
					Predicate: func(c game.Card) bool { return c.IsLegendary() && c.IsCreature() },
					Dest:      game.ZoneHand,
					Limit:     1,
					Reveal:    true,
					Shuffle:   true,
					Reason:    "Kamigawa Charm — choose a legendary creature card to put into your hand",
				}.Apply(ctx)
			}
			return nil
		},
	})
}
