package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mace of Disruption — Artifact — Equipment {1}{W} (Alchemy: Baldur's
// Gate, S82 GAP7 f114, #6479):
//
//	"Equipped creature gets +0/+2 and has protection from Demons and from
//	 Devils.
//	 Whenever equipped creature attacks, it perpetually gets +1/+0 if it
//	 has the same name as another creature you control or a creature card
//	 in your graveyard.
//	 Equip {1}"
//
// Protection from a creature type is Baneslayer Angel's quality (CR
// 702.16), two abilities. The attack trigger names the attacker as it
// triggers; the "if" is checked only as it resolves (it is not an
// intervening "if", CR 603.4), against the attacker's name then: another
// creature you control with that name, or a creature card in your
// graveyard with it. The +1/+0 is a perpetual change to the card (S7-04,
// game/perpetual.go), and only while the attacker is still that object
// (CR 400.7).
//
// No simplification.
func init() {
	const label = "Mace of Disruption — it perpetually gets +1/+0 if it has the same name as another creature you control or a creature card in your graveyard"
	attack := effects.On(game.EventAttack,
		func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return effects.AttachedCreatureAttacked(ev, source)
		},
		label, maceOfDisruptionAttack)
	attack.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	effects.Register(effects.Spec{
		OracleID:     "80b5d11d-1400-4ff9-a5df-ec2a74bb427a",
		Name:         "Mace of Disruption",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.PumpAttached(0, 2),
			effects.GrantToAttached("protection from Demons", "protection from Devils"),
		},
		Triggered: []game.TriggeredAbility{attack},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{1}")},
	})
}

func maceOfDisruptionAttack(g *game.Game, item *game.StackItem) error {
	obj := item.Params.Object
	c, ok := g.LookupCardForEffect(obj.ID)
	if !ok || c.ObjectEpoch != obj.Epoch || !effects.OnBattlefield(g, obj.ID) {
		return nil
	}
	name := c.Effective().Name
	if name == "" || !maceOfDisruptionNameShared(g, item.Controller, c.InstanceID, name) {
		return nil
	}
	return effects.PerpetuallyModifyCard(effects.NewContext(g, item), obj.ID, game.ModifyPTMod(1, 0))
}

// maceOfDisruptionNameShared reports whether another creature `you`
// control, or a creature card in your graveyard, is named `name`.
func maceOfDisruptionNameShared(g *game.Game, you, self uuid.UUID, name string) bool {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID != self && c.Controller == you && c.IsCreature() && c.Effective().Name == name {
			return true
		}
	}
	if p := g.PlayerByIDForEffect(you); p != nil && p.Graveyard != nil {
		for _, c := range p.Graveyard.Cards {
			if c.IsCreature() && c.Effective().Name == name {
				return true
			}
		}
	}
	return false
}
