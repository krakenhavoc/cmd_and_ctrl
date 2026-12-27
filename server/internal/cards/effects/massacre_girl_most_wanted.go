package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Massacre Girl, Most Wanted — Legendary Creature — Human Assassin
// {4}{B}, 4/4 (Reality Fracture):
//
//		"Whenever another creature or planeswalker you control dies,
//		 Massacre Girl deals 1 damage to target opponent and you gain 1
//		 life.
//		 Whenever an opponent is dealt noncombat damage, put a +1/+1 counter
//		 on Massacre Girl."
//
//	  - The dies trigger reads what the permanent last was (CR 603.10a), so
//	    a planeswalker and an animated manland both count, and "you control"
//	    is who controlled it as it left.
//	  - The damage and the life are one ability: if its target opponent is
//	    gone by resolution, neither happens.
//	  - The counter trigger fires once for each opponent each time they are
//	    dealt damage, however many sources dealt it, combat damage excluded.
func init() {
	Register(Spec{
		OracleID:     "81f35914-73bf-429f-ba20-32e23ac30159",
		Name:         "Massacre Girl, Most Wanted",
		Completeness: CompletenessFull,
		Triggered: []game.TriggeredAbility{
			Targeting(
				On(game.EventLTB, anotherCreatureOrPlaneswalkerYouControlDied,
					"Massacre Girl, Most Wanted — 1 damage to target opponent and you gain 1 life",
					oneDamageToTargetOpponentAndGainOne),
				TargetPlayer("target opponent", Opponent()),
			),
			// #9065: once per opponent however many sources hit them together.
			WithAtBatchEnd(On(game.EventDealDamage, AnOpponentWasDealtNoncombatDamage,
				"Massacre Girl, Most Wanted — put a +1/+1 counter on Massacre Girl",
				Do(CounterOnThis{Kind: game.CounterPlusOne, N: 1})), ThatMuchDamage()),
		},
	})
}

// anotherCreatureOrPlaneswalkerYouControlDied is "another creature or
// planeswalker you control dies": a graveyard arrival of something that
// was a creature or planeswalker as it last existed, under the source's
// controller.
func anotherCreatureOrPlaneswalkerYouControlDied(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventLTB || ev.NewZone != game.ZoneGraveyard || ev.CardID == source.InstanceID {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok {
		return false
	}
	if !LeftAsType(ev, c, "creature") && !LeftAsType(ev, c, "planeswalker") {
		return false
	}
	return LeftUnderControlOf(ev, c) == source.Controller
}

// anOpponentWasDealtNoncombatDamage is "whenever an opponent is dealt
// noncombat damage": a damage event that is not combat damage, to a
// player other than the source's controller.
func AnOpponentWasDealtNoncombatDamage(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || ev.Combat || ev.Amount <= 0 || ev.Target == uuid.Nil || !g.IsOpponent(source.Controller, ev.Target) {
		return false
	}
	return g.PlayerByIDForEffect(ev.Target) != nil
}
