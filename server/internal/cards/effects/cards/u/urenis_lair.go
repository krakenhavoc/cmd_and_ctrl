package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ureni's Lair — Plane — Tarkir (Unknown Event playtest, S82 GAP8 g002,
// #6479):
//
//	"Whenever one or more creatures you control enter during your turn, put a
//	 flying counter on one of them. It becomes a Spirit Dragon with base power
//	 and toughness 5/5 in addition to its other types. This ability triggers
//	 only once each turn.
//	 Whenever chaos ensues, Dragons you control gain menace and haste until
//	 end of turn."
//
// A plane (ADR 0216 §6), controlled by the planar controller (CR 901.6).
// The first ability is a batch trigger (CR 603.2c) on the planar controller's
// own turn, and only the first batch of the turn triggers it (the source's
// per-turn trigger tally). "One of them" is a choice among the creatures of
// that batch that are still on the battlefield as it resolves (asked only when
// there is more than one); the flying counter goes on, and the creature is a
// Spirit Dragon in addition to its other types with base power and toughness
// 5/5 for as long as it is that permanent (CR 611.2a, CR 205.1b, Murasa's
// land). The chaos ability (CR 311.7) gives menace and haste to the Dragons
// you control as it resolves (CR 611.2c).
func init() {
	const label = "Ureni's Lair — put a flying counter on one of the creatures; it becomes a Spirit Dragon with base power and toughness 5/5 in addition to its other types"
	effects.Register(effects.Spec{
		OracleID:     "48123bd2-3007-4c94-b43c-a0c3abcccffa",
		Name:         "Ureni's Lair",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.On(game.EventETB,
				func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
					return ok && c.IsCreature() && effects.IsYourTurn(g, source.Controller) && !effects.B11TriggeredThisTurn(g, source.InstanceID, label)
				}, label, ureniEntered)),
			effects.WheneverChaosEnsues("Ureni's Lair — Dragons you control gain menace and haste until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.GrantKeywordUntilEOT{
						Match:    effects.And(effects.Creature(), effects.YouControl(), effects.HasSubtype("Dragon")),
						Keywords: []string{"menace", "haste"},
						Label:    "Ureni's Lair — menace and haste until end of turn",
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

func ureniEntered(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ctx := effects.NewContext(g, item)
	var ids []uuid.UUID
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind != game.EventETB || ev.Batch != item.Trigger.Event.Batch || ev.CardID == uuid.Nil || effects.MovedSince(g, ev.CardID, ev.Seq) {
			continue
		}
		if c, ok := g.LookupCardForEffect(ev.CardID); ok && c.IsCreature() && c.Controller == item.Controller && effects.OnBattlefield(g, ev.CardID) && !ctx.IsNewTriggerSubject(ev.CardID) {
			ids = append(ids, ev.CardID)
		}
	}
	switch len(ids) {
	case 0:
		return nil
	case 1:
		return ureniDragon(ctx, ids[0])
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Ureni's Lair — choose one of the creatures to put a flying counter on; it becomes a Spirit Dragon",
		Cards:    ids,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneBattlefield,
		ThenKey:  ureniPick,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// ureniPick is the planar controller's choice among the creatures. On-disk key.
var ureniPick = effects.AskedPick("choose-cards/urenis-lair-pick", func(ctx *effects.Context, c game.CardsChosen) error {
	if len(c.Picked) == 0 {
		return nil
	}
	return ureniDragon(ctx, c.Picked[0])
})

// ureniDragon puts the flying counter on the creature and makes it a Spirit
// Dragon with base power and toughness 5/5, in addition to its other types.
func ureniDragon(ctx *effects.Context, id uuid.UUID) error {
	g := ctx.Game
	c, ok := g.LookupCardForEffect(id)
	if !ok || !effects.OnBattlefield(g, id) {
		return nil
	}
	if err := (effects.AddCounter{Target: id, Kind: game.CounterFlying, N: 1}).Apply(ctx); err != nil {
		return err
	}
	mods := append([]game.Mod{game.AddSubtypesMod(ctx.TextSubtypes("Spirit", "Dragon")...)}, game.SetBasePTMods(5, 5)...)
	g.RegisterScopedEffectForEffect(ctx.Source(),
		[]game.AffectedObject{game.PinObject(id, c.EnteredBattlefieldAt)}, mods,
		g.PinnedTo(game.IndefiniteDuration(), id),
		"Ureni's Lair — becomes a Spirit Dragon with base power and toughness 5/5")
	return nil
}
