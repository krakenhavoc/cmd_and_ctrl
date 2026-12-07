package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Immersturm Battlefield — Enchantment — Realm {1}{R} (Mystery Booster 2
// playtest, #5465):
//
//	"Hosted creatures get +2/+0 and have haste.
//	 Host {1}{R} ({1}{R}: Host target creature at this Realm. A Realm can
//	 host any number of creatures. Host only as a sorcery.)"
//
// Host is the Realm's activated ability, at sorcery speed. Hosting is
// game.HostForEffect: the Realm remembers each creature it hosts as the
// object it was (CR 400.7), so a creature that leaves and returns is no
// longer hosted, and a Realm that leaves hosts nothing. "Hosted creatures"
// are the creatures this Realm hosts (game.Hosts), whoever controls them:
// a layer-7c +2/+0 and a layer-6 haste. The Realm must still be the object
// that activated the ability for the host to land.
//
// No simplification.
func init() {
	const name = "Immersturm Battlefield"
	hosted := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target != nil && target.IsCreature() && game.Hosts(source, target)
	}
	effects.Register(effects.Spec{
		OracleID:     "63640d0d-0e67-4080-8349-f32648cf0fd7",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.Labelled(effects.B16Anthem(hosted, 2, 0), "Hosted creatures get +2/+0."),
			effects.Labelled(effects.B16GrantKeywords(hosted, "haste"), "Hosted creatures have haste."),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "Host {1}{R}",
			Cost:         effects.ManaCost("{1}{R}"),
			SorcerySpeed: true,
			Targets:      effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				for _, t := range effects.NewContext(g, item).LegalTargets() {
					if c, ok := g.LookupCardForEffect(t.ID); ok && t.Kind == game.TargetCard {
						g.HostForEffect(item.SourceCardID, game.ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch})
					}
				}
				return nil
			},
		}},
	})
}
