package effects

import (
	"sort"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// RemoveACounterOrSacrificeThis registers the body of "At the beginning of
// your upkeep, [you may] remove a counter from a permanent you control. If you
// don't, sacrifice this creature" (Chisei, Heart of Oceans' "sacrifice it
// unless you remove a counter from a permanent you control", Hungry Hungry
// Heifer's "you may remove ... If you don't, sacrifice"; the two read the same,
// since a player who can't or won't remove one sacrifices).
//
// As the trigger resolves a choose_cards prompt names one permanent the
// controller controls that holds a counter, or none; naming none, or
// controlling no counter at all (nothing to pay with, CR 118.3), sacrifices
// the source. The counter is of any kind: with one kind on the permanent it
// comes off at once, and with several a second prompt names the kind. The
// source itself and its own counters may be the ones chosen. A source that
// has left, or come back as a new object (CR 400.7), is not sacrificed.
//
// `name` is the card, for the prompts; `pickKey` and `kindKey` are the two
// on-disk keys (a "choose-cards/..." and an "option-pick/..."): never
// renamed, never reused. Call it once, from a package-level var.
func RemoveACounterOrSacrificeThis(name, pickKey, kindKey string) Effect {
	kindPicked := OptionPickThen(kindKey, func(ctx *Context, r game.OptionPicked) error {
		if r.Option == nil || len(r.Carry) == 0 {
			return SacrificeThisIfStillThere(ctx)
		}
		return AddCounter{Target: r.Carry[0], Kind: r.Option.Label, N: -1}.Apply(ctx)
	})
	pick := AskedPick(pickKey, func(ctx *Context, r game.CardsChosen) error {
		if len(r.Picked) == 0 {
			return SacrificeThisIfStillThere(ctx)
		}
		id := r.Picked[0]
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok || !OnBattlefield(ctx.Game, id) {
			return SacrificeThisIfStillThere(ctx)
		}
		kinds := counterKindsOn(c)
		switch len(kinds) {
		case 0:
			return SacrificeThisIfStillThere(ctx)
		case 1:
			return AddCounter{Target: id, Kind: kinds[0], N: -1}.Apply(ctx.AsGroupMember())
		}
		options := make([]game.ChoiceOption, 0, len(kinds))
		for _, k := range kinds {
			options = append(options, game.ChoiceOption{Label: k})
		}
		return PickOption{
			Question: name + " — which kind of counter do you remove?",
			Options:  options,
			ThenKey:  kindPicked,
			Carry:    []uuid.UUID{id},
			WithItem: true,
		}.Apply(ctx)
	})
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		if !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
			return nil
		}
		var holders []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == ctx.Controller() && len(counterKindsOn(c)) > 0 {
				holders = append(holders, c.InstanceID)
			}
		}
		if len(holders) == 0 {
			return SacrificeThisIfStillThere(ctx)
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    ctx.Controller(),
			FromPlayer: ctx.Controller(),
			Source:     item.SourceCardID,
			Question:   name + " — remove a counter from a permanent you control (or sacrifice " + name + ")",
			Cards:      holders,
			Min:        0,
			Max:        1,
			LiveZone:   game.ZoneBattlefield,
			ThenKey:    pick,
			Asked:      game.NewAskedItem(item),
		})
		return nil
	}
}

// counterKindsOn is the counter kinds a permanent holds, in a fixed order.
func counterKindsOn(c game.Card) []string {
	var kinds []string
	for k, n := range c.Counters {
		if n > 0 {
			kinds = append(kinds, k)
		}
	}
	sort.Strings(kinds)
	return kinds
}

// DrawingPlayerControlsTheReplacement is the Controller of a replacement of a
// draw that any player may make, whoever owns the permanent: the drawing
// player chooses among the replacements that apply to their draw (CR 616.1),
// and the source's controller only when the event names nobody.
func DrawingPlayerControlsTheReplacement(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
	if ev.DrawPlayer != uuid.Nil {
		return ev.DrawPlayer
	}
	return src.Controller
}
