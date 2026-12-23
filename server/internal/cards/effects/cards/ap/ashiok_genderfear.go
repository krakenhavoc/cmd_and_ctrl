package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ashiok, Genderfear — Legendary Planeswalker — Ashiok {2}{U}{B},
// loyalty 4 (punk playtest card, S82 GAP12, #6479):
//
//	"During your turn, you may cast cards your opponents own in exile with
//	 deceit counters on them by spending loyalty from planeswalkers you
//	 control as though it were mana of any color.
//	 +1: Exile the top two cards of each opponents' library. Put a deceit
//	 counter on each card exiled this way.
//	 −3: Exile target creature and put a deceit counter on it.
//	 Ashiok can be your commander."
//
// The static is a STANDING cast permission (ADR 0066) read off the
// battlefield on every query, Tinybones, Bauble Burglar's shape: "cards
// your opponents own" is NotOwnedByHolder (every other player at a C2
// table is an opponent), "with deceit counters on them" is WithCounter,
// "during your turn" is TimingYourTurnOnly (the card's own timing still
// holds, so a creature is a sorcery-speed cast), and "cast" is CastOnly,
// so a land card is not played. "By spending loyalty from planeswalkers
// you control as though it were mana of any color" is LoyaltyAsAnyColor
// (game/loyalty_as_mana.go): the cast names the loyalty it spends, each
// point pays one mana of any colour (never {C}), and mana may pay the
// rest. A planeswalker's loyalty is spent as a cost, not through a mana
// ability, so nothing that stops its abilities stops the spending.
//
// The +1 exiles two cards from each opponent's library, one library at a
// time in APNAP order, then puts a deceit counter on each card that
// reached exile (an ordinary counter on an exiled card, CR 122.1, which
// the card loses when it leaves exile). The −3 is ExileWithCounterOnIt:
// the counter goes on only if the creature reaches exile, so a commander
// its owner sends to the command zone gets none. A deceit counter put on
// a card Ashiok's controller owns does nothing for them; one an opponent
// puts on a card they own is "theirs" too, and Ashiok reads only the
// counter and the owner, as printed.
//
// "Ashiok can be your commander" is deck construction, read from the
// oracle text by the deck checker.
//
// No simplification.
const ashiokGenderfearDeceit = "deceit"

func init() {
	effects.Register(effects.Spec{
		OracleID:        "addc7c0e-7c68-4189-9335-9f69e6ce36e5",
		Name:            "Ashiok, Genderfear",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 4,
		CastPermissions: []game.CastPermission{{
			Zone: game.ZoneExile,
			Filter: game.PermissionFilter{
				NotOwnedByHolder: true,
				WithCounter:      ashiokGenderfearDeceit,
			},
			CastOnly:          true,
			LoyaltyAsAnyColor: true,
			Timing:            game.TimingYourTurnOnly,
			Label:             "Cast a card an opponent owns with a deceit counter from exile, spending loyalty as mana (Ashiok, Genderfear)",
		}},
		Activated: []effects.ActivatedAbility{
			{
				Label:  "+1: Exile the top two cards of each opponents' library. Put a deceit counter on each card exiled this way.",
				Cost:   effects.LoyaltyCost(1),
				Effect: ashiokGenderfearExileTops,
			},
			{
				Label:   "−3: Exile target creature and put a deceit counter on it.",
				Cost:    effects.LoyaltyCost(-3),
				Targets: effects.TargetCreature("target creature"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.ExileWithCounterOnIt{Target: id, Kind: ashiokGenderfearDeceit}.Apply(ctx)
				},
				Purpose: game.Purpose{RemovesByExile: true},
			},
		},
	})
}

// ashiokGenderfearExileTops exiles the top two cards of each opponent's
// library, one library at a time, then marks every card that landed.
func ashiokGenderfearExileTops(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	return effects.EachPlayerInTurn(g, ctx.ItemTail(ashiokGenderfearExileStep), ctx.Opponents(), nil,
		ctx.ItemTail(ashiokGenderfearMark), ashiokGenderfearExileAct)
}

// ashiokGenderfearExileStep is one library of the chain. An on-disk key.
var ashiokGenderfearExileStep = effects.RegisterEachPlayerStep("ashiok-genderfear/exile-step", ashiokGenderfearExileAct)

func ashiokGenderfearExileAct(ctx *effects.Context, player uuid.UUID, _ int, step game.KeyedTail) error {
	return ctx.Game.ExileTopKeyedForEffect(player, ctx.Controller(), 2, step)
}

// ashiokGenderfearMark puts a deceit counter on each exiled card still in
// exile. An on-disk key.
var ashiokGenderfearMark = effects.CardTail("ashiok-genderfear/mark", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		z := ctx.Game.FindCardZoneForEffect(id)
		if z == nil || z.Kind != game.ZoneExile {
			continue
		}
		if err := ctx.Game.AddCounterForEffect(id, ashiokGenderfearDeceit, 1); err != nil {
			return err
		}
	}
	return nil
})
