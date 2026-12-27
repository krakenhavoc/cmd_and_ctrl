package cardskr

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lich — Enchantment {B}{B}{B}{B} (Limited Edition Alpha, S82 OLD batch 902,
// #5642):
//
//	"As this enchantment enters, you lose life equal to your life total.
//	 You don't lose the game for having 0 or less life.
//	 If you would gain life, draw that many cards instead.
//	 Whenever you're dealt damage, sacrifice that many nontoken permanents. If
//	 you can't, you lose the game.
//	 When this enchantment is put into a graveyard from the battlefield, you
//	 lose the game."
//
// Five lines, each an existing shape:
//
//   - "As this enchantment enters" is a replacement on its own entry, so the
//     life is gone before the permanent is on the battlefield and no state
//     check sees the empty life total without the gate below.
//   - The gate is Transcendence's "don't lose for 0 or less life" (ADR 0057,
//     LossLife): poison, an empty library and "you lose the game" still end it.
//   - "Draw that many cards instead" is a replacement on the controller's life
//     gain (CR 614.1a): the gain is cancelled and each point is one draw.
//   - The damage trigger reads the damage dealt (Angelheart Vial's
//     B43YouWereDealtDamage), once for the total of every source that dealt it
//     together (Lich's ruling). The sacrifices are the controller's choice among
//     nontoken permanents; with fewer than that many they can't, and lose.
//   - The last is a trigger on this card going from the battlefield to a
//     graveyard (CR 700.4's zone change, an enchantment included).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5b7515f2-7a5a-4e2a-9784-6cbacd768172",
		Name:         "Lich",
		Completeness: effects.CompletenessFull,
		GameEndGates: []game.GameEndGate{{Scope: game.GateYou, CantLose: true, Causes: []game.LossCause{game.LossLife}}},
		Replacements: []game.ReplacementEffect{
			{
				RowLabel:  "As this enchantment enters, you lose life equal to your life total.",
				EntryOnly: true,
				Watches:   []game.EventKind{game.EventZoneMove},
				AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
					return ev.Kind == game.RepEventMove && ev.NewZone == game.ZoneBattlefield &&
						src != nil && ev.CardID == src.InstanceID
				},
				Replace: func(_ *game.ReplacementEvent, g *game.Game, src *game.Card) error {
					p := g.PlayerByIDForEffect(src.Controller)
					if p == nil || p.Life <= 0 {
						return nil
					}
					return g.ChangePlayerLifeForEffect(src.InstanceID, src.Controller, -p.Life)
				},
				Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
					return src.Controller
				},
				Label: "Lich: as it enters, you lose life equal to your life total",
			},
			{
				Watches: []game.EventKind{game.EventChangeLife},
				AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
					return ev.Kind == game.RepEventLife && ev.LifeDelta > 0 && src != nil && ev.LifePlayer == src.Controller
				},
				Replace: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
					n := ev.LifeDelta
					ev.Cancel()
					return g.DrawNForEffect(src.Controller, n)
				},
				Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
					return src.Controller
				},
				Label: "Lich: if you would gain life, draw that many cards instead",
			},
		},
		Triggered: []game.TriggeredAbility{
			{
				Key:        "Lich — sacrifice that many nontoken permanents, or lose the game",
				AtBatchEnd: effects.ThatMuchDamage(),
				Watches:    []game.EventKind{game.EventDealDamage},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					_, ok := effects.B43YouWereDealtDamage(ev, source, g)
					return ok
				},
				Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
					n, _ := effects.B43YouWereDealtDamage(ev, source, g)
					item := game.NewTriggeredItem(source, "Lich — sacrifice "+strconv.Itoa(n)+" nontoken permanents, or lose the game")
					item.Params.Amount = n
					return item
				},
				Effect: lichSacrifice,
			},
			effects.On(game.EventLTB, lichPutIntoGraveyard, "Lich — you lose the game",
				effects.Do(effects.LoseTheGame{})),
		},
	})
}

// lichPutIntoGraveyard is "when this enchantment is put into a graveyard from
// the battlefield": the source went from the battlefield to a graveyard.
func lichPutIntoGraveyard(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return effects.CardDied(ev, source)
}

// lichSacrifice is the damage trigger: the controller sacrifices that many
// nontoken permanents of their choice, and loses the game if they have fewer
// (CR 701.21a: you can't sacrifice what you don't have).
func lichSacrifice(g *game.Game, item *game.StackItem) error {
	n := item.Params.Amount
	if n <= 0 {
		return nil
	}
	ctx := effects.NewContext(g, item)
	you := item.Controller
	if len(effects.PermanentsControlledByMatching(g, you, effects.Not(effects.IsTokenPredicate()))) < n {
		return effects.LoseTheGame{Player: you}.Apply(ctx)
	}
	g.PlayerSacrificesNForEffect(item.SourceCardID, you,
		effects.SacrificeSpec("a nontoken permanent", effects.Not(effects.IsTokenPredicate())),
		"Lich — sacrifice nontoken permanents", n)
	return nil
}
