package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Coveted Jewel — Artifact {6}:
//
//	"When this artifact enters, draw three cards.
//	 {T}: Add three mana of any one color.
//	 Whenever one or more creatures an opponent controls attack you
//	 and aren't blocked, that player draws three cards and gains
//	 control of this artifact. Untap it."
//
// The mana ability is Gilded Lotus's OneColorOfAmount(3).
//
// The steal trigger watches EventBlockersDeclared, the event #1279
// added for CR 509.3's "attacks and isn't blocked" (attacks_unblocked.go):
// one per defending player per combat, emitted once that player's
// blocks are locked in. The Jewel's controller is the defender whose
// declaration it watches, and it triggers when at least one creature an
// opponent controls is attacking THAT PLAYER — not a planeswalker or a
// battle they protect — and nothing was declared blocking it. One event
// per declaration is the "one or more": three unblocked attackers are
// one trigger.
//
// "That player" is the attacking player, which is the active player
// (CR 506.2) — read off the turn as the ability resolves, since the
// event names only the defender. Under shared team turns it is the
// unblocked attackers' controller, and the Jewel's controller chooses when
// both players have one (CR 805.10c). It draws even if the Jewel has left
// by then; the control change and the untap need the Jewel still to be
// the object that triggered (CR 400.7). The control change has no
// stated duration, so it lasts until the Jewel leaves (CR 611.2a), and
// a later Jewel trigger under the new controller takes it on again.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "98492d7d-3b9e-4ae1-ac45-1b508d6d2670",
		Name:         "Coveted Jewel",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Coveted Jewel — draw three cards", effects.Do(effects.DrawCards{N: 3})),
			{
				Watches: []game.EventKind{game.EventBlockersDeclared},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return covetedJewelAttackedAndUnblocked(ev, source, g)
				},
				Key:    "Coveted Jewel — that player draws three cards and gains control of this artifact",
				Effect: covetedJewelSteal,
			},
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: effects.OneColorOfAmount(3),
			Label:    "Add three mana of any one color",
		}},
	})
}

// covetedJewelAttackedAndUnblocked is the trigger condition: `ev` is the
// block declaration of the Jewel's controller, and at least one
// creature an opponent controls is attacking that player directly and
// was not blocked.
//
// Caller holds the game lock (the harvester's contract).
func covetedJewelAttackedAndUnblocked(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind != game.EventBlockersDeclared || source == nil {
		return false
	}
	you := source.Controller
	return you != uuid.Nil && ev.Actor == you && len(covetedJewelUnblockedAttackers(g, you)) > 0
}

// covetedJewelUnblockedAttackers is every creature an opponent of `you`
// controls that is attacking them and isn't blocked.
func covetedJewelUnblockedAttackers(g *game.Game, you uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.AttackingTarget != you || !g.IsOpponent(you, c.Controller) || !c.IsCreature() {
			continue
		}
		if g.UnblockedAttackerForEffect(c.InstanceID) {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// covetedJewelAttackers is the attackers the trigger is about as it
// resolves: those still unblocked and attacking, or, when they have all
// left combat, those that attacked its controller this combat and that
// nothing blocked.
func covetedJewelAttackers(g *game.Game, you uuid.UUID) []uuid.UUID {
	if live := covetedJewelUnblockedAttackers(g, you); len(live) > 0 {
		return live
	}
	blocked := map[uuid.UUID]bool{}
	for _, b := range g.TurnTally.CombatBlocks {
		if b.PhaseID == g.Turn.PhaseID {
			blocked[b.Attacker.ID] = true
		}
	}
	var out []uuid.UUID
	for _, a := range g.TurnTally.Attacks {
		if a.PhaseID == g.Turn.PhaseID && a.Defender == you && !blocked[a.Attacker] {
			out = append(out, a.Attacker)
		}
	}
	return out
}

// covetedJewelSteal is the trigger's resolution: the attacking player
// draws three, then takes the Jewel and untaps it.
func covetedJewelSteal(g *game.Game, item *game.StackItem) error {
	return covetedJewelTaken.ApplyAmong(effects.NewContext(g, item),
		effects.AttackingPlayersOf(g, covetedJewelAttackers(g, effects.TriggeringActor(item))...),
		"Coveted Jewel — choose the attacking player who draws three cards and gains control of it", game.ControlForBenefit)
}

// covetedJewelTaken is what the attacking player gets. An on-disk key: never
// renamed, never reused.
var covetedJewelTaken = effects.TheActivePlayerThen("option-pick/coveted-jewel-attacking-player", func(ctx *effects.Context, attacking uuid.UUID) error {
	g := ctx.Game
	attacker := g.PlayerByIDForEffect(attacking)
	if attacker == nil || attacker.Eliminated {
		return nil
	}
	if err := (effects.DrawCards{Player: attacker.ID, N: 3}).Apply(ctx); err != nil {
		return err
	}
	// CR 400.7: a Jewel that left and came back is a new object the
	// trigger knows nothing about. GainControlForEffect refuses a Jewel
	// that is not on the battlefield at all.
	jewel := ctx.Source()
	if effects.SourceIsNewObject(g, ctx.Item) {
		return nil
	}
	if !g.GainControlForEffect(jewel, jewel, attacker.ID, game.IndefiniteDuration(),
		"Coveted Jewel — gains control of this artifact") {
		return nil
	}
	return g.UntapTargetForEffect(jewel)
})
