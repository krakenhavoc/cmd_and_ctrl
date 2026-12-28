package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d039_helpers.go — shared pieces of the Onslaught cards in gap batch
// d039 (#5610, S82).

// OldD039LookAtTargetFaceDownCreature is "Look at target face-down creature."
// (Smoke Teller, Aven Soulgazer): each target still legal as the ability
// resolves is looked at privately by the controller (CR 608.2b).
func OldD039LookAtTargetFaceDownCreature(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			g.LookAtFaceDownCreatureForEffect(ctx.Controller(), t.ID)
		}
	}
	return nil
}

// OldD039EachPlayersLifeBecomesTheirCreatureCount is Biorhythm: every
// player's creature count is read first, then each life total becomes that
// number (CR 119.5), a gain or loss of the difference. At a Two-Headed
// Giant table each team chooses the one member affected (CR 810.9d,
// SetEachPlayersLifeForEffect).
func OldD039EachPlayersLifeBecomesTheirCreatureCount(ctx *Context) error {
	counts := map[uuid.UUID]int{}
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if !ctx.Game.SeesForEffect(ctx.Controller(), &c) {
			continue
		}
		if c.IsCreature() {
			counts[c.Controller]++
		}
	}
	var totals []game.PlayerLifeTotal
	for _, p := range ctx.Game.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		totals = append(totals, game.PlayerLifeTotal{Player: p.ID, Life: counts[p.ID]})
	}
	return ctx.Game.SetEachPlayersLifeForEffect(ctx.Source(), "Biorhythm", totals)
}

// OldD039RevealTopTakeCreatureOfTypeElseGraveyard is Bloodline Shaman's
// resolution: reveal the top card of the controller's library; a creature card
// of the chosen type goes to their hand, anything else to their graveyard.
func OldD039RevealTopTakeCreatureOfTypeElseGraveyard(ctx *Context, creatureType, reason string) error {
	player := ctx.Controller()
	ids := ctx.Game.RevealTopOfLibraryForEffect(player, ctx.Source(), 1, reason)
	if len(ids) == 0 {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(ids[0])
	if !ok {
		return nil
	}
	if c.IsCreature() && c.HasSubtypeWord(creatureType) {
		ctx.Game.TakeFromLibraryToHandForEffect(player, ids)
		return nil
	}
	return RestIntoGraveyard(ctx.Game, ids)
}

// OldD039DiscardRevealedCard moves the card the effect's controller chose
// from the revealed ones to its owner's graveyard as a discard.
func OldD039DiscardRevealedCard(ctx *Context, owner, card uuid.UUID) error {
	return ctx.Game.DiscardCardsKeyedForEffect(owner, []uuid.UUID{card}, ctx.Source(), game.KeyedTail{})
}

// OldD039CreatureDealtDamageToYou is Aurification's "whenever a creature deals
// damage to you": any creature, any amount above zero, to the source's
// controller as a player.
func OldD039CreatureDealtDamageToYou(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || ev.Amount <= 0 || ev.Target != source.Controller {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Source)
	return ok && c.IsCreature() && OnBattlefield(g, ev.Source)
}

// OldD039HasGoldCounter is a creature with a gold counter on it.
func OldD039HasGoldCounter(target *game.Card) bool {
	return target.IsCreature() && target.Counters["gold"] > 0
}
