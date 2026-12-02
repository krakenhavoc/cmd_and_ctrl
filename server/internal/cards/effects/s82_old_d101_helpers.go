package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d101_helpers.go — shared bodies for gap batch d101 (Time Spiral, #5596).

// ThickSkinnedGoblinOracleID is Thick-Skinned Goblin's oracle id.
const ThickSkinnedGoblinOracleID = "e7436973-9ac8-45b2-9d79-769bfacef4b9"

// EchoCostWaived is Thick-Skinned Goblin's "You may pay {0} rather than pay
// the echo cost for permanents you control": whether `controller` controls a
// permanent that still has that ability (CatalogAbilityKey is empty once a
// layer-6 effect has removed it). Read as an echo trigger resolves, when the
// echo cost is paid (CR 702.30a).
func EchoCostWaived(g *game.Game, controller uuid.UUID) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == controller && game.CatalogAbilityKey(c) == ThickSkinnedGoblinOracleID {
			return true
		}
	}
	return false
}

// S82OldD101TotemAnimate is the Totem's "This artifact becomes a P/T <colour>
// <subtype> artifact creature with <keywords> until end of turn" (Thunder
// Totem, Weatherseed Totem): one layered record at one timestamp (CR 613.7),
// pinned to this object so a Totem flickered in response stays an artifact
// (CR 400.7). Chronatog Totem's shape.
func S82OldD101TotemAnimate(name string, power, toughness int, colour, subtype string, keywords ...string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if !SourceIsStillThisPermanent(g, item) {
			return nil
		}
		ctx := NewContext(g, item)
		return ScopedEffectFor{
			Target: item.SourceCardID,
			Mods: append([]game.Mod{
				game.AddTypesMod("Artifact", "Creature"),
				game.AddSubtypesMod(ctx.TextSubtypes(subtype)...),
				game.SetColorsMod(ctx.TextColors(colour)...),
				game.AddKeywordsMod(keywords...),
			}, game.SetBasePTMods(power, toughness)...),
			Duration: DurationUntilEndOfTurn(ctx),
			Label:    name + " — becomes a creature",
		}.Apply(ctx)
	}
}

// S82OldD101SporeOnEachFungus is "Put a spore counter on each Fungus on the
// battlefield" (Thelon of Havenwood).
func S82OldD101SporeOnEachFungus(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, c := range g.BattlefieldCardsForEffect() {
		if !c.HasSubtypeWord("Fungus") {
			continue
		}
		if err := (AddCounter{Target: c.InstanceID, Kind: S82OldB853SporeCounter, N: 1}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

// S82OldD101DamagedCreatureDiesCounter is "Whenever a creature dealt damage
// by this creature this turn dies, put a +1/+1 counter on this creature"
// (Vampiric Sliver's grant; Blood Cultist's trigger).
func S82OldD101DamagedCreatureDiesCounter(name string) game.TriggeredAbility {
	return On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		_, died := DiedCreature(ev, g)
		return died && ev.CardID != source.InstanceID && DealtDamageByThisTurn(g, source.InstanceID, ev.CardID)
	}, name+" — put a +1/+1 counter on it",
		Do(CounterOnThis{Kind: game.CounterPlusOne, N: 1}))
}

// S82OldD101ActivatedAbilityOnly is the predicate of "target activated
// ability": the stack item is an activated ability (CR 113.3b), never a
// triggered one.
func S82OldD101ActivatedAbilityOnly() AbilityPredicate {
	return func(_ *game.Game, _ uuid.UUID, item *game.StackItem) bool {
		return item.Kind == game.StackItemActivated
	}
}

// Truth or Tale's piles. "Reveal the top five cards of your library and
// separate them into two piles. An opponent chooses one of those piles. Put a
// card from the chosen pile into your hand, then put all other cards revealed
// this way on the bottom of your library in any order."

// S82OldD101TruthOrTaleChooser is the chosen opponent's turn to take the
// split of the revealed cards. Keyed.
var S82OldD101TruthOrTaleChooser = ChoosePlayerThen("option-pick/truth-or-tale-chooser", func(ctx *Context, chooser uuid.UUID, revealed []uuid.UUID) error {
	if chooser == uuid.Nil {
		// No opponent is left (CR 800.4a): nobody chooses, no pile is chosen.
		return truthOrTaleSettle(ctx.Game, ctx.Controller(), ctx.Source(), nil, revealed)
	}
	return PileSplit{
		Splitter:      ctx.Controller(),
		Chooser:       chooser,
		Owner:         ctx.Controller(),
		SplitQuestion: "Truth or Tale — separate these five cards into two piles",
		PickQuestion:  "Truth or Tale — choose a pile; its controller puts a card from it into their hand",
		Cards:         revealed,
		ThenTail:      ctx.Tail(truthOrTaleTake),
	}.Apply(ctx)
})

var truthOrTaleTake = PileTail("then/truth-or-tale-take", func(ctx *Context, taken, left []uuid.UUID, _ game.TailOutcome) error {
	return truthOrTaleSettle(ctx.Game, ctx.Controller(), ctx.Source(), taken, left)
})

// truthOrTaleSettle asks the caster for a card of the chosen pile (when it has
// one), then puts every other revealed card on the bottom in any order.
func truthOrTaleSettle(g *game.Game, you, source uuid.UUID, chosen, other []uuid.UUID) error {
	if len(CardsStillInALibrary(g, chosen)) == 0 {
		return truthOrTaleBottom(g, you, source, other)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  you,
		Source:   source,
		Question: "Truth or Tale — put a card from the chosen pile into your hand (the rest go on the bottom of your library in any order)",
		Cards:    chosen,
		Min:      1,
		Max:      1,
		Zone:     game.ZoneLibrary,
		LiveZone: game.ZoneLibrary,
		ThenKey:  truthOrTalePick,
		Carry:    other,
	})
	return nil
}

var truthOrTalePick = game.RegisterChooseCardsThen("choose-cards/truth-or-tale-pick", func(g *game.Game, r game.CardsChosen) error {
	var picked []uuid.UUID
	if r.Answered {
		picked = r.Picked
	}
	if len(picked) > 0 {
		g.TakeFromLibraryToHandForEffect(r.Chooser, picked)
	}
	rest := append(append([]uuid.UUID(nil), r.Candidates...), r.Carry...)
	return truthOrTaleBottom(g, r.Chooser, r.Source, CardsStillInALibrary(g, subtractIDs(rest, picked)))
})

func truthOrTaleBottom(g *game.Game, you, source uuid.UUID, rest []uuid.UUID) error {
	rest = CardsStillInALibrary(g, rest)
	if len(rest) == 0 {
		return nil
	}
	return TakeRestOnBottomInAnyOrder(g, TakeFromLibraryResult{Player: you, Source: source, Rest: rest})
}
