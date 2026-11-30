package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b867_helpers.go — Legends, S82 older sets batch 867 (#5639): bodies
// the batch's cards share.

// OldB867PoisonToTheDamagedPlayer is "that player gets a poison counter" for a
// trigger on "whenever this creature deals damage to a player" (Pit Scorpion
// and the Snake Serpent Generator makes): the player the damage was dealt to,
// if still in the game.
func OldB867PoisonToTheDamagedPlayer(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	victim := item.Trigger.Event.Target
	if p := g.PlayerByIDForEffect(victim); p == nil || p.Eliminated {
		return nil
	}
	return g.AddPlayerCounterByForEffect(item.SourceCardID, victim, game.CounterPoison, 1)
}

// OldB867WheneverThisDealsDamageToAPlayerPoison is the printed trigger itself.
func OldB867WheneverThisDealsDamageToAPlayerPoison(name string) game.TriggeredAbility {
	return On(game.EventDealDamage, ThisDealtDamageToAPlayer, name+" — that player gets a poison counter", OldB867PoisonToTheDamagedPlayer)
}

// OldB867SnakeToken is Serpent Generator's 1/1 colorless Snake artifact
// creature with "Whenever this creature deals damage to a player, that player
// gets a poison counter." The slug is an on-disk identity: never renamed,
// never reused.
func OldB867SnakeToken() game.Card { return TokenFromCatalog(PrintedOldB867Snake) }

// PrintedOldB867Snake is that Snake as printed on the card that makes it.
func PrintedOldB867Snake() TokenTemplate {
	return TokenTemplate{
		Slug: "snake-poison",
		Card: game.Card{
			Name:      "Snake",
			TypeLine:  "Token Artifact Creature — Snake",
			Power:     1,
			Toughness: 1,
		},
		Triggered: []game.TriggeredAbility{OldB867WheneverThisDealsDamageToAPlayerPoison("Snake")},
		Text:      "Whenever this creature deals damage to a player, that player gets a poison counter.",
	}
}

// OldB867JovialEvil is "this spell deals X damage to target opponent, where X
// is twice the number of white creatures that player controls", the count read
// as the spell resolves.
func OldB867JovialEvil(_ *game.StackItem, ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		ctx.Game.RecomputeLayersIfStaleLocked()
		n := len(PermanentsControlledByMatching(ctx.Game, t.ID, And(Creature(), OfColor("W"))))
		return DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 2 * n}.Apply(ctx)
	}
	return nil
}

// OldB867ForethoughtAmuletReplacement is "if an instant or sorcery source would
// deal 3 or more damage to you, it deals 2 damage to you instead": a damage
// replacement (CR 614.1a) that rewrites the amount, the source still being the
// one that deals it.
func OldB867ForethoughtAmuletReplacement() game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches:    []game.EventKind{game.EventDealDamage},
		Prevention: false,
		RowLabel:   "If an instant or sorcery source would deal 3 or more damage to you, it deals 2 damage to you instead.",
		Label:      "Forethought Amulet — 2 damage instead",
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if src == nil || ev.Kind != game.RepEventDamage || ev.DamageAmount < 3 || ev.DamageTarget != src.Controller {
				return false
			}
			ch, ok := DamageSourceCharacteristics(ev, g)
			return ok && (HasFold(ch.Types, "instant") || HasFold(ch.Types, "sorcery"))
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.DamageAmount = 2
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
	}
}

// OldB867SwordOfTheAges is Sword of the Ages' effect: X damage to the target,
// X the total last-known power of the creatures sacrificed to pay for it, then
// the Sword and those creature cards, where they now are in a graveyard, are
// exiled.
func OldB867SwordOfTheAges(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var power int
	exile := []uuid.UUID{item.SourceCardID}
	for _, ref := range ctx.Paid().SacrificedObjects {
		info, ok := g.PermanentForEffect(ref)
		if !ok || !HasFold(info.Characteristic.Types, "creature") {
			continue
		}
		power += info.Power
		exile = append(exile, ref.ID)
	}
	power = max(power, 0)
	if err := g.DamageInstanceForEffect(func() error {
		for _, t := range ctx.LegalTargets() {
			if err := (DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: power}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	for _, id := range exile {
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
			continue
		}
		if err := g.ExileCardForEffect(id); err != nil {
			return err
		}
	}
	return nil
}
