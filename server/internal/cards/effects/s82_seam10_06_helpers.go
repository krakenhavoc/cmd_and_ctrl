package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam10_06_helpers.go — shared pieces for GAP10 seam S10-06, one-offs:
// planes (batch j007 and the Q27 planes, S82 #6479).

// MayReturnTheModesTargetToTheBattlefield is a modal bullet's "You may
// return target <card> from your graveyard to the battlefield": the card
// the bullet targeted, if it is still a card as it resolves, returns only
// on a yes (Event Horizon's chaos ability). The answer is keyed, so a table
// waiting on it is a restore point.
func MayReturnTheModesTargetToTheBattlefield(question string, then game.ConfirmThen) func(*game.StackItem, *Context, int) error {
	return func(_ *game.StackItem, ctx *Context, occ int) error {
		t, ok := ModeTarget(ctx, occ)
		if !ok || t.Kind != game.TargetCard {
			return nil
		}
		return MayChoice{
			Question: question,
			YesLabel: "Return it",
			NoLabel:  "Don't",
			Then:     then,
			Carry:    []uuid.UUID{t.ID},
		}.Apply(ctx)
	}
}

// MayReturnCarriedCardToTheBattlefield is the "yes" of
// MayReturnTheModesTargetToTheBattlefield, registered under `key`: the
// carried graveyard card returns to the battlefield under the asker's
// control.
func MayReturnCarriedCardToTheBattlefield(key string) game.ConfirmThen {
	return MayYes(key, func(ctx *Context, r game.ConfirmAnswer) error {
		if len(r.Carry) == 0 {
			return nil
		}
		return ReturnFromGraveyard{Target: r.Carry[0], Dest: game.ZoneBattlefield}.Apply(ctx)
	})
}

// FlyingCombatDamageDealersToThatPlayer lists, once each and in the order
// they dealt it, the creatures of `controller` with flying that dealt the
// combat damage to `first`'s player in `first`'s event batch: "it" of
// Circus of the Sun's "whenever one or more creatures you control with
// flying deal combat damage to a player, you may return it" under the
// owner's Q27 reading (each such creature). Read off the event log, so one
// that has since left the battlefield is still named; flying is read
// through the layered view as the damage was dealt (the trigger's own
// condition), and here as it is now for the ones still known.
func FlyingCombatDamageDealersToThatPlayer(g *game.Game, first game.Event, controller uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	seen := map[uuid.UUID]bool{}
	for _, ev := range g.Events {
		if ev.Batch != first.Batch || ev.Target != first.Target || seen[ev.Source] {
			continue
		}
		if !CombatDamageToPlayerBy(ev, controller, g) {
			continue
		}
		if c, ok := g.LookupCardForEffect(ev.Source); ok && game.HasKeyword(&c, "flying") && !MovedSince(g, ev.Source, ev.Seq) {
			seen[ev.Source] = true
			out = append(out, ev.Source)
		}
	}
	return out
}

// UntapEachLandThenDrainTheirMana is Jace's Zendikar's "drain target
// player's mana" spelled out by its reminder text: "They untap each land
// they control, then activate a mana ability of each of those lands, then
// they lose all unspent mana. You add the mana they lost this way." The
// untap is every land `player` controls as it resolves; the rest is Drain
// Power's walk (ActivateAManaAbilityOfEachLand, ADR 0200), whose `then`
// adds the lost mana to the resolving ability's controller.
func UntapEachLandThenDrainTheirMana(ctx *Context, player uuid.UUID, card string, then game.TailRef) error {
	for _, land := range ctx.Game.LandsControlledForEffect(player) {
		if err := ctx.Game.UntapTargetForEffect(land); err != nil {
			return err
		}
	}
	return ActivateAManaAbilityOfEachLand{Player: player, Card: card, Then: then}.Apply(ctx)
}
