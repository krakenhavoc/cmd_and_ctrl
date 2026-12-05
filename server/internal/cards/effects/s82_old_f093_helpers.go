package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f093_helpers.go — S82 GAP7 batch f093 (#6479): the Alchemy
// "if you weren't the starting player" clause (Alchemy: Bloomburrow,
// Duskmourn, Eldraine, Innistrad, Dominaria United, Kamigawa and
// Aetherdrift riders), read off game.StartingSeat.

// OldF093WasStartingPlayer is "you were the starting player": the seat that
// took the game's first turn is `player`'s. A game with no recorded starting
// seat has none, so nobody was it.
func OldF093WasStartingPlayer(g *game.Game, player uuid.UUID) bool {
	id := startingSeatPlayer(g)
	return id != uuid.Nil && id == player
}

// OldF093NotStartingPlayerCost is "If you weren't the starting player, this
// spell costs {1} less to cast", a SelfCostModifiers entry.
func OldF093NotStartingPlayerCost(n int) game.CostModifier {
	return CostsLess(n, "If you weren't the starting player, this spell costs {"+itoaF093(n)+"} less to cast",
		func(q game.CostQuery) bool { return !OldF093WasStartingPlayer(q.Game, q.Controller) })
}

func itoaF093(n int) string {
	if n >= 0 && n < 10 {
		return string(rune('0' + n))
	}
	return "N"
}

// OldF093IfNotStartingPlayer runs `then` only when the resolving item's
// controller wasn't the starting player.
func OldF093IfNotStartingPlayer(ctx *Context, then func() error) error {
	if OldF093WasStartingPlayer(ctx.Game, ctx.Controller()) {
		return nil
	}
	return then()
}

// OldF093BoonCreatureEntersWithPlusOne is the boon "When you cast a creature
// spell, that creature enters with [an additional] +1/+1 counter on it"
// (Patchplate Resolute, Benalish Knight-Counselor): the trigger marks the
// creature spell it watched, as Tenacious Pup's boon does, so the counter
// rides the creature's entry and every entry replacement sees it; the boon
// is spent whether or not the spell resolves.
func OldF093BoonCreatureEntersWithPlusOne(cardName string) game.TriggeredAbility {
	label := cardName + " boon — that creature enters with a +1/+1 counter on it"
	t := On(game.EventCast, YouCast(Creature()), label, func(g *game.Game, item *game.StackItem) error {
		g.MarkSpellEntersWithCountersForEffect(item.Params.Object, game.PromisedCounter{
			Kind:       game.CounterPlusOne,
			Count:      1,
			Source:     item.SourceCardID,
			SourceName: cardName,
		})
		return nil
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	return t
}

// OldF093ReturnTappedAndPing is Bail Out's granted death trigger body:
// "return it to the battlefield tapped under its owner's control. It deals
// 1 damage to each opponent." "It" is the object that died (CR 400.7), so a
// card that has since left the graveyard is not found and nothing happens;
// otherwise the returned creature deals the damage.
func OldF093ReturnTappedAndPing(g *game.Game, item *game.StackItem) error {
	z := g.FindCardZoneForEffect(item.SourceCardID)
	if z == nil || z.Kind != game.ZoneGraveyard || !SameGraveyardObject(z, item) {
		return nil
	}
	ctx := NewContext(g, item)
	if err := (ReturnFromGraveyard{Target: item.SourceCardID, Dest: game.ZoneBattlefield, Tapped: true}).Apply(ctx); err != nil {
		return err
	}
	return DamageToEachOpponent(g, item, 1)
}

// Goblin Crash Pilot's bodies (S82 GAP7 f093). Body keys are on-disk
// identities: never renamed, never reused.
var (
	oldF093CrashPilotSacrificeBody = game.DelayedBody("goblin-crash-pilot/sacrifice-that-vehicle", oldF093CrashPilotSacrifice)
	oldF093CrashPilotDamageBody    = game.ReflexiveBody("goblin-crash-pilot/damage", oldF093CrashPilotDamage, ConstTargets(TargetAny))
)

// OldF093CrashPilotCrews is the crew trigger's effect: the crewed Vehicle
// gains haste until end of turn, and a delayed trigger of this creature
// sacrifices that Vehicle at the beginning of the next end step.
func OldF093CrashPilotCrews(label string) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		id, ok := CrewedOrSaddledObject(g, item)
		if !ok {
			return nil
		}
		ctx := NewContext(g, item)
		if err := (GrantKeywordUntilEOT{Target: id, Keywords: []string{"haste"}, Label: label}).Apply(ctx); err != nil {
			return err
		}
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			return nil
		}
		return ScheduleDelayedTrigger{
			Label:  "Goblin Crash Pilot — sacrifice that Vehicle",
			Cards:  []uuid.UUID{id},
			Body:   oldF093CrashPilotSacrificeBody,
			Params: game.EffectParams{Object: game.ObjectRef{ID: id, Epoch: c.ObjectEpoch}},
		}.Apply(ctx)
	}
}

// oldF093CrashPilotSacrifice sacrifices that Vehicle if it is still the
// same permanent (CR 400.7) and still a creature. "When you sacrifice a
// creature this way" is a CR 603.12 reflexive trigger made only when the
// creature was sacrificed, carrying its power as it last existed.
func oldF093CrashPilotSacrifice(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	c, ok := g.LookupCardForEffect(p.Object.ID)
	if !ok || c.ObjectEpoch != p.Object.Epoch || !OnBattlefield(g, p.Object.ID) || c.Controller != item.Controller {
		return nil
	}
	ctx := NewContext(g, item)
	if !c.IsCreature() {
		// Not a creature (CR 701.21a still lets it be sacrificed, but the
		// reflexive trigger is only for a creature sacrificed this way).
		return SacrificePermanent{Target: p.Object.ID}.Apply(ctx)
	}
	power := c.CurrentPower()
	if err := (SacrificePermanent{Target: p.Object.ID}).Apply(ctx); err != nil {
		return err
	}
	if OnBattlefield(g, p.Object.ID) {
		return nil
	}
	return ReflexiveTrigger{
		Label:  "Goblin Crash Pilot — that Vehicle deals damage equal to its power to any target",
		Body:   oldF093CrashPilotDamageBody,
		Params: game.EffectParams{Object: p.Object, Amount: power},
	}.Apply(ctx)
}

// oldF093CrashPilotDamage is the reflexive trigger: the sacrificed Vehicle
// deals damage equal to its power to the chosen target.
func oldF093CrashPilotDamage(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	if len(item.Targets) == 0 || p.Amount <= 0 {
		return nil
	}
	return DealDamage{Source: p.Object.ID, Target: item.Targets[0].ID, Amount: p.Amount}.Apply(NewContext(g, item))
}

// OldF093HasAnExhaustAbility is "a creature you control with an exhaust
// ability" (Sala, Deck Boss): the permanent's activated or mana abilities,
// printed or granted, include one marked exhaust.
func OldF093HasAnExhaustAbility(c *game.Card) bool {
	if c == nil {
		return false
	}
	for _, ab := range game.ActivatedAbilitiesForCard(*c) {
		if ab.Exhaust {
			return true
		}
	}
	for _, ab := range game.ManaAbilitiesForCard(*c) {
		if ab.Exhaust {
			return true
		}
	}
	return false
}

// Speedbrood Stalker's two-step edict (S82 GAP7 f093). The ETB controller
// secretly chooses a creature or planeswalker the target opponent controls,
// that opponent sacrifices a creature or planeswalker of their choice, and
// then sacrifices the chosen permanent if it is still the same permanent
// they control. The keys are on-disk identities: never renamed, never
// reused.
var (
	oldF093StalkerChosen = RegisterPermanentsPick("prompt-run/speedbrood-stalker-chosen", PermanentsDef{
		Then: func(ctx *Context, picked game.PromptedPicks) error {
			cards := picked.Cards()
			if len(cards) == 0 {
				return nil
			}
			chosen, ok := ctx.Game.LookupCardForEffect(cards[0])
			if !ok {
				return nil
			}
			victim := chosen.Controller
			return ctx.Game.PlayerSacrificesThenKeyedDataForEffect(ctx.Source(), victim,
				SacrificeSpec("a creature or planeswalker", Or(Creature(), Planeswalker())),
				"Speedbrood Stalker — sacrifice a creature or planeswalker", 1,
				oldF093StalkerThen, game.RunData{
					Carry: []uuid.UUID{chosen.InstanceID, victim},
					Nums:  []int{chosen.ObjectEpoch},
					Asked: game.NewAskedItem(ctx.Item),
				})
		},
	})
	oldF093StalkerThen = RunThenRule("prompt-run/speedbrood-stalker-then", nil, func(ctx *Context, r game.RunDone) error {
		if len(r.Carry) < 2 || len(r.Nums) < 1 {
			return nil
		}
		c, ok := ctx.Game.LookupCardForEffect(r.Carry[0])
		if !ok || c.ObjectEpoch != r.Nums[0] || !OnBattlefield(ctx.Game, r.Carry[0]) || c.Controller != r.Carry[1] {
			return nil
		}
		return SacrificePermanent{Target: r.Carry[0]}.Apply(ctx)
	})
)

// OldF093StalkerEnters is Speedbrood Stalker's trigger body: the first
// still-legal player target is "that player"; the controller picks the
// permanent, which no one else is shown until it is sacrificed.
func OldF093StalkerEnters(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		victim := t.ID
		return ChoosePermanents{
			Question: "Speedbrood Stalker — secretly choose a creature or planeswalker that player controls",
			Of:       []uuid.UUID{victim},
			Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
				var out []uuid.UUID
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.Controller == of && (c.IsCreature() || c.IsPlaneswalker()) {
						out = append(out, c.InstanceID)
					}
				}
				return out, 1, 1
			},
			Keyed: oldF093StalkerChosen,
		}.Apply(ctx)
	}
	return nil
}
