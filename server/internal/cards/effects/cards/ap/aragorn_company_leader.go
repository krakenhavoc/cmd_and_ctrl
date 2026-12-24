package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aragorn, Company Leader — Legendary Creature — Human Ranger
// {1}{G}{W}, 3/3:
//
//	"Vigilance, deathtouch
//	 Whenever the Ring tempts you, if you chose a creature other than
//	 Aragorn as your Ring-bearer, put your choice of a counter from
//	 among first strike, vigilance, deathtouch, and lifelink on Aragorn.
//	 Whenever you put one or more counters on Aragorn, put one of each
//	 of those kinds of counters on up to one other target creature."
//
// The first ability is Faramir's intervening "if"
// (IfYouChoseAnotherRingBearer) with a four-way pick: the engine
// reads keyword counters itself (CR 122.1b), so a first strike counter
// is first strike. The counter is a counter put by you, so it triggers
// the second ability.
//
// The second is the #2150 shape: ONE trigger for a whole batch of
// counters put on Aragorn at once, whatever their kinds, copying every
// kind in the batch to one target. See counter_batch.go for how the
// batch and the kinds are read. A batch of +1/+1 and a keyword counter
// is one trigger and one target, not two. Counters put on Aragorn by
// another player's effect do not trigger it ("you put").
//
// "Up to one" means the trigger goes on the stack with no target and
// does nothing, as printed. One of each kind is one counter per kind,
// however many were put on Aragorn.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1b841e8f-9484-4737-bd37-dfa11bd06883",
		Name:            "Aragorn, Company Leader",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance", "deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.IfYouChoseAnotherRingBearer(effects.WheneverTheRingTemptsYou(
				"Aragorn, Company Leader — put your choice of a first strike, vigilance, deathtouch or lifelink counter on Aragorn",
				aragornPickACounter)),
			effects.Targeting(
				effects.WheneverYouPutOneOrMoreCountersOnThis(
					"Aragorn, Company Leader — put one of each of those kinds of counters on up to one other target creature",
					aragornCopyTheKinds),
				effects.Another(effects.TargetCreature("up to one other target creature")).WithCount(0, 1),
			),
		},
	})
}

var aragornCounterKinds = []string{game.CounterFirstStrike, game.CounterVigilance, game.CounterDeathtouch, game.CounterLifelink}

func aragornPickACounter(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
		return nil
	}
	options := make([]game.ChoiceOption, len(aragornCounterKinds))
	for i, kind := range aragornCounterKinds {
		// #7834: each option says its keyword stays on Aragorn.
		options[i] = game.ChoiceOption{Label: "A " + kind + " counter", Grants: kind, GrantsTo: []uuid.UUID{item.SourceCardID}, GrantsStays: true}
	}
	return effects.PickOption{
		Question: "Aragorn, Company Leader — put your choice of a counter on Aragorn",
		Options:  options,
		ThenKey:  aragornCounterChosen,
		WithItem: true,
	}.Apply(ctx)
}

// aragornCounterChosen is the chosen counter put on Aragorn, keyed (#4253):
// the trigger rides the prompt as data, so the answer still reads whether
// Aragorn is the object that triggered. An on-disk key: never renamed,
// never reused.
var aragornCounterChosen = effects.OptionPickThen("option-pick/aragorn-company-leader-counter", func(ctx *effects.Context, r game.OptionPicked) error {
	index, item := r.Index, ctx.Item
	if index < 0 || index >= len(aragornCounterKinds) {
		return nil
	}
	if !effects.OnBattlefield(ctx.Game, item.SourceCardID) || effects.SourceIsNewObject(ctx.Game, item) {
		return nil
	}
	return ctx.Game.AddCounterByForEffect(item.Controller, item.SourceCardID, aragornCounterKinds[index], 1)
})

func aragornCopyTheKinds(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ctx := effects.NewContext(g, item)
	kinds := effects.CountersYouPutInTheSameBatch(g, item.Trigger.Event, item.Controller)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		for _, kind := range kinds {
			if err := g.AddCounterByForEffect(item.Controller, t.ID, kind, 1); err != nil {
				return err
			}
		}
	}
	return nil
}
