package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f190_helpers.go — S82 GAP7 batches f190 and f192 (#6479): the
// double team cards (seam S7-15, game/double_team.go). A card that prints
// double team declares only the token:
// PrintedKeywords: []string{game.KeywordDoubleTeam}. The trigger, the
// duplicate and the perpetual loss are the engine's.

// NamedCreaturesYouControlPumpRow is "<cost>: Creatures you control named
// <name> get +<power>/+0 until end of turn" (Genasi Rabble-Rouser): the
// set is the creatures you control with that name as the ability resolves
// (CR 611.2c), compared on the effective name (CR 201.2).
func NamedCreaturesYouControlPumpRow(name, cost string, power int) ActivatedAbility {
	label := cost + ": Creatures you control named " + name + " get +" + strconv.Itoa(power) + "/+0 until end of turn."
	return ActivatedAbility{
		Label:   label,
		Purpose: game.Purpose{Answers: game.AnswerPump},
		Cost:    ManaCost(cost),
		Effect: func(g *game.Game, item *game.StackItem) error {
			return BoostUntilEOT{
				Match: And(Creature(), YouControl(), GapB219NamedCard(name)),
				Power: power,
				Label: name + " — +" + strconv.Itoa(power) + "/+0 until end of turn",
			}.Apply(NewContext(g, item))
		},
	}
}

// CreatureSpellPerpetuallyGainsKeyword is "Whenever you cast a creature
// spell, it perpetually gains <keyword>" (Sworn to the Legion). The spell
// is noted as the trigger is put on the stack; the keyword goes on its
// card (Card.PerpetualKeywords) only while it is still that spell (CR
// 400.7), so a spell countered in response gets nothing.
func CreatureSpellPerpetuallyGainsKeyword(label, keyword string) game.TriggeredAbility {
	t := On(game.EventCast, YouCast(Creature()), label, func(g *game.Game, item *game.StackItem) error {
		obj := item.Params.Object
		c, ok := g.LookupCardForEffect(obj.ID)
		if !ok || c.ObjectEpoch != obj.Epoch {
			return nil
		}
		return g.GainKeywordPerpetuallyForEffect(obj.ID, keyword)
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	return t
}

// SharesANameWithAnotherCreatureOrGraveyardCreature reports whether the
// creature `c` has the same name as another creature its controller
// controls or a creature card in its controller's graveyard (Liara of the
// Flaming Fist), on effective names (CR 201.2).
func SharesANameWithAnotherCreatureOrGraveyardCreature(g *game.Game, c game.Card) bool {
	name := c.Effective().Name
	if name == "" {
		name = c.Name
	}
	if name == "" {
		return false
	}
	for _, o := range g.Battlefield.Cards {
		if o.InstanceID == c.InstanceID || o.Controller != c.Controller || !o.IsCreature() {
			continue
		}
		if game.PermanentHasName(o, name) {
			return true
		}
	}
	if p := g.PlayerByIDForEffect(c.Controller); p != nil && p.Graveyard != nil {
		for _, o := range p.Graveyard.Cards {
			if o.IsCreature() && o.Effective().Name == name {
				return true
			}
		}
	}
	return false
}

// SyrJoshuaGrantedBattleCry is the triggered half of "Each other creature
// you control named <name> has battle cry" (Syr Joshua and Syr Saxon): on
// the granting permanent, it triggers whenever another creature its
// controller controls with that name, which still has the granted "battle
// cry" word, is declared as an attacker (CR 508.3a); each attacking
// creature other than that one gets +1/+0 until end of turn, the set fixed
// as it resolves (CR 611.2c).
func SyrJoshuaGrantedBattleCry(name string) game.TriggeredAbility {
	label := name + " — battle cry: each other attacking creature gets +1/+0 until end of turn"
	t := On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.CardID == uuid.Nil || ev.CardID == source.InstanceID {
			return false
		}
		a, ok := g.LookupCardForEffect(ev.CardID)
		return ok && a.IsCreature() && a.Controller == source.Controller &&
			game.PermanentHasName(a, name) && game.HasKeyword(&a, "battle cry")
	}, label, func(g *game.Game, item *game.StackItem) error {
		return BoostUntilEOT{
			Match: And(AttackingCreature(), OtherThan(item.Params.Object.ID)),
			Power: 1,
			Label: name + " — battle cry",
		}.Apply(NewContext(g, item))
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	return t
}

// CostsLessForEachCreatureYouAttackedWith is "This spell costs {1} less to
// cast for each creature you attacked with this turn" (Search Party
// Captain, Gnoll Hunting Party), read at CR 601.2f off this turn's attack
// record (Game.DistinctAttackersThisTurn).
func CostsLessForEachCreatureYouAttackedWith() game.CostModifier {
	return CostsLessEach(func(q game.CostQuery) int {
		if q.Game == nil {
			return 0
		}
		return q.Game.DistinctAttackersThisTurn(q.Controller)
	}, "This spell costs {1} less to cast for each creature you attacked with this turn.")
}
