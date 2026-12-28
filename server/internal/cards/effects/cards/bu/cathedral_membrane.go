package cardsbu

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cathedral Membrane — Artifact Creature — Phyrexian Wall {1}{W/P}, 0/3 (New
// Phyrexia, #5575):
//
//	"({W/P} can be paid with either {W} or 2 life.)
//	 Defender
//	 When this creature dies during combat, it deals 6 damage to each creature
//	 it blocked this combat."
//
// "During combat" is read as the Membrane dies, from the combat step the game is
// in (the intervening condition, CR 603.4, checked as it triggers). The creatures
// it blocked are this combat's block records for that object
// (TurnTally.CombatBlocks), so a Membrane that blocked two attackers damages both
// (#9649), and one since removed from combat still damages what it blocked. Each
// takes 6 damage, in one damage instruction, from the Membrane as it last existed,
// if it is still that creature on the battlefield as the trigger resolves. A Membrane
// that blocked nothing this combat deals none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0297eeb2-47ec-4f9a-b1ad-4e7286994f00",
		Name:            "Cathedral Membrane",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventLTB, func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
				return effects.ThisDied(ev, source, ch, g) && effects.InCombatStep(g.Turn.Step) && g.DeclaredAsBlockerThisCombat(source)
			}, "Cathedral Membrane — it deals 6 damage to each creature it blocked this combat",
				func(g *game.Game, item *game.StackItem) error {
					return g.DealDamageEachKeyedForEffect(item.SourceCardID, cathedralMembraneBlocked(g, item.SourceObject), 6, game.KeyedTail{})
				}),
		},
	})
}

// cathedralMembraneBlocked is "each creature it blocked this combat": every
// attacker this combat's block records name under `membrane`, once each, that is
// still that creature on the battlefield (CR 400.7).
func cathedralMembraneBlocked(g *game.Game, membrane game.ObjectRef) []uuid.UUID {
	var out []uuid.UUID
	for _, b := range g.TurnTally.CombatBlocks {
		if b.Blocker != membrane || b.PhaseID != g.Turn.PhaseID || slices.Contains(out, b.Attacker.ID) {
			continue
		}
		if c, ok := g.LookupCardForEffect(b.Attacker.ID); !ok || c.ObjectEpoch != b.Attacker.Epoch || !c.IsCreature() || !effects.OnBattlefield(g, c.InstanceID) {
			continue
		}
		out = append(out, b.Attacker.ID)
	}
	return out
}
