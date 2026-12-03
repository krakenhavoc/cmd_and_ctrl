package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Treacherous Trapezist — Creature — Porcupine Performer {1}{U}{U}, 2/3
// (Unfinity, S82 f160, #6479):
//
//	"Flying
//	 Whenever you cast an alliterative spell, scry 2. (Anything with two or
//	 more capitalized words in its name that begin with the same letter is
//	 alliterative.)
//	 Other alliterative creatures you control have flying."
//
// Alliterative is read off the name the spell or permanent has now
// (NameIsAlliterative), so a copy or a creature under a name-changing
// effect is judged by the name it shows. The flying is a layer 6 grant to
// the other alliterative creatures its controller controls.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "8db4b43d-aabd-45fd-a5f8-6f2a49eec7cf",
		Name:            "Treacherous Trapezist",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Alliterative(), "Treacherous Trapezist — scry 2", effects.Do(effects.Scry{N: 2})),
		},
		Static: []game.StaticAbility{
			effects.B16GrantKeywords(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID != source.InstanceID && target.IsCreature() &&
					target.Controller == source.Controller && effects.NameIsAlliterative(target.Name)
			}, "flying"),
		},
	})
}
