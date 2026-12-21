package cardsbl

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// B.O.B. (Bevy of Beebles) — Legendary Planeswalker — B.O.B. {3}{U}{U},
// loyalty * (Unsanctioned, gap7 f048, #6479):
//
//	"As B.O.B. enters, create four 1/1 blue Beeble creature tokens.
//	 The number of loyalty counters on B.O.B. is equal to the number of Beebles
//	 you control. (Create or sacrifice Beebles whenever B.O.B. gains or loses
//	 loyalty.)
//	 +1: Up to X target Beebles can't be blocked this turn, where X is the
//	 number of cards in your hand.
//	 −1: Draw a card."
//
// The two counts are kept equal by one reconciling ability that both kinds of
// change trigger: B.O.B. notes the number both counts last agreed on; when
// its loyalty counters moved (an ability's cost, damage, the enter) and the
// Beebles did not, Beebles are created, or sacrificed by their controller's
// choice, until they match; when the Beebles moved and the loyalty did not,
// its loyalty counters are added or removed to match; when both moved before
// it resolves, each change is applied to the other (a change of +1 and one of
// -1 cancel). The four Beebles are created as it enters and it enters with
// four loyalty counters; at zero Beebles it has no loyalty and the
// state-based action puts it into the graveyard (CR 704.5i). These are
// triggered abilities that wait for the stack, so, unlike a characteristic,
// there is a priority window between a change and its answer.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c33af24f-3371-4af9-af33-940078d3cef2",
		Name:            "B.O.B. (Bevy of Beebles)",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: bobStartingLoyalty,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			return effects.CreateToken{Controller: card.Controller, Template: effects.TokenCard("1/1 blue Beeble"), N: 4}.Apply(ctx)
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCounterPlaced, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Target == source.InstanceID && ev.Label == game.CounterLoyalty
			}, "B.O.B. (Bevy of Beebles) — it gained or lost loyalty: create or sacrifice Beebles to match", bobReconcile),
			effects.OnAny([]game.EventKind{game.EventETB, game.EventLTB}, bobABeebleMoved,
				"B.O.B. (Bevy of Beebles) — a Beeble entered or left: its loyalty counters become the number of Beebles", bobReconcile),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Up to X target Beebles can't be blocked this turn, where X is the number of cards in your hand.",
				Cost:    effects.LoyaltyCost(1),
				Purpose: effects.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetBenefit, Pump: &game.Pump{CantBeBlocked: true}}),
				Targets: func() *game.TargetSpec {
					t := effects.TargetCreature("up to X target Beebles, where X is the number of cards in your hand", effects.HasSubtype("Beeble")).WithCount(0, 0)
					t.MaxFrom = bobCardsInHand
					return t
				}(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind != game.TargetCard {
							continue
						}
						if err := (effects.RestrictUntilEOT{Target: t.ID, Restrictions: game.CantBeBlocked, Label: "B.O.B. — can't be blocked this turn"}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Label:   "−1: Draw a card.",
				Purpose: game.Purpose{Draws: 1},
				Cost:    effects.LoyaltyCost(-1),
				Effect:  effects.Do(effects.DrawCards{N: 1}),
			},
		},
	})
}

// bobCardsInHand is "X, where X is the number of cards in your hand", read
// once as the ability is announced (CR 601.2b, 602.2b). An on-disk key.
var bobCardsInHand = game.RegisterDivideAmount("gap7-f048/bob-cards-in-hand",
	func(g *game.Game, a game.DivideAmountArgs) game.DivideSpec {
		p := g.PlayerByIDForEffect(a.Controller)
		if p == nil || p.Hand == nil {
			return game.DivideSpec{}
		}
		return game.DivideSpec{Total: p.Hand.Size()}
	})

// bobSacrificeBeebles sacrifices the Beebles the controller chose. An on-disk
// key: never renamed, never reused.
var bobSacrificeBeebles = effects.RegisterPermanentsPick("prompt-run/bob-bevy-of-beebles-sacrifice", effects.PermanentsDef{Sacrifice: true})

// bobABeebleMoved is "a Beeble entered, or left, under the controller of this
// permanent": the entering one as it is, the leaving one as it last existed.
func bobABeebleMoved(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	switch ev.Kind {
	case game.EventETB:
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.Controller == source.Controller && c.HasSubtype(source.TextSubtype("Beeble")) && c.IsCreature()
	case game.EventLTB:
		if dead, ok := effects.DiedCreature(ev, g); ok {
			return dead.HasSubtype(source.TextSubtype("Beeble")) && effects.LeftUnderControlOf(ev, dead) == source.Controller
		}
		info, ok := g.LastKnownPermanentForEffect(ev.CardID)
		if !ok || info.Controller != source.Controller {
			return false
		}
		for _, s := range info.Characteristic.Subtypes {
			if s == "Beeble" {
				return true
			}
		}
	}
	return false
}

// bobSyncNote is the note that records the number B.O.B.'s loyalty counters and
// its Beebles last agreed on: "sync:<n>:<value>", n counting the notes so a
// value can be noted again.
const bobSyncPrefix = "sync:"

// bobStartingLoyalty is the four Beebles it creates and the loyalty it enters with.
const bobStartingLoyalty = 4

func bobLastSync(notes []string) (int, bool) {
	last, found := 0, false
	for _, n := range notes {
		var seq, v int
		if _, err := fmt.Sscanf(n, bobSyncPrefix+"%d:%d", &seq, &v); err == nil {
			last, found = v, true
		}
	}
	return last, found
}

// bobReconcile makes the Beebles and the loyalty counters equal, applying each
// side's change since they last agreed to the other (see the card comment).
func bobReconcile(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	bob, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok || !effects.OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	loyalty := bob.Counters[game.CounterLoyalty]
	have := effects.CountYouControl(ctx, effects.HasSubtype("Beeble"))
	notes := g.NotesForEffect(item.SourceCardID)
	synced, known := bobLastSync(notes)
	if !known {
		// Nothing has been reconciled yet: the Beebles and the loyalty
		// counters last agreed on what it entered with.
		synced = bobStartingLoyalty
	}
	target := synced + (loyalty - synced) + (have - synced)
	if target < 0 {
		target = 0
	}
	count := 0
	for _, n := range notes {
		if strings.HasPrefix(n, bobSyncPrefix) {
			count++
		}
	}
	if target != synced || !known {
		g.AddNoteForEffect(item.SourceCardID, fmt.Sprintf("%s%d:%d", bobSyncPrefix, count, target))
	}
	if delta := target - loyalty; delta != 0 {
		if err := (effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterLoyalty, N: delta}).Apply(ctx); err != nil {
			return err
		}
	}
	switch {
	case have < target:
		return effects.CreateToken{Template: effects.TokenCard("1/1 blue Beeble"), N: target - have}.Apply(ctx)
	case have > target:
		return effects.ChoosePermanents{
			Question: "B.O.B. (Bevy of Beebles) — sacrifice Beebles to match its loyalty",
			Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
				return effects.PermanentsControlledByMatching(g, of, effects.HasSubtype("Beeble")), have - target, have - target
			},
			Keyed: bobSacrificeBeebles,
		}.Apply(ctx)
	}
	return nil
}
