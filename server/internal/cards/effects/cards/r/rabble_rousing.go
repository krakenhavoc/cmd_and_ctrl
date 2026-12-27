package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rabble Rousing — Enchantment {4}{W}:
//
//	"Hideaway 5 (When this enchantment enters, look at the top five
//	 cards of your library, exile one face down, then put the rest on
//	 the bottom in a random order.)
//	 Whenever you attack with one or more creatures, create that many
//	 1/1 green and white Citizen creature tokens. Then if you control
//	 ten or more creatures, you may play the exiled card without paying
//	 its mana cost."
//
// The card #1331 was filed for (deck tracker #1306, "Aang is so
// flashy"), and the first hideaway card in the catalog (ADR 0091).
//
// The attack half is one trigger per attack DECLARATION, however many
// creatures it names: OncePerBatch on EventAttack, keyed on the label.
// "That many" is counted in Build, at the first event of the batch,
// when the whole declaration is already staged (every attacker carries
// its AttackingTarget — see b41AnotherLegendaryCreatureYouControlIsAttacking)
// — so a three-creature swing makes three Citizens and a creature that
// dies before the trigger resolves still counted.
//
// "Then if you control ten or more creatures" is asked AFTER the
// tokens land — the Citizens it just made count toward the ten — which
// is why the check is the token creation's continuation rather than
// the next statement: creation can pause on a CR 616 prompt, and a
// check written after it would read the board before the tokens.
//
// The free play is PlayHiddenCard over the card THIS Rabble Rousing
// hid, captured as the object in Build (CR 607.2a). A hidden land is
// played during the resolution — in the declare-attackers step — with
// the turn's land drop (CR 608.2g, CR 305.2a); a hidden spell is a {0}
// grant the player casts afterwards (ADR 0091), which may wait until later
// in the turn (effects.HiddenPlayCaveat).
const RabbleRousingOracleID = "2e420001-2b3d-4eb7-b01c-3a49d5e241c2"

const rabbleRousingLabel = "Rabble Rousing — create that many Citizens"

func init() {
	effects.Register(effects.Spec{
		OracleID:     RabbleRousingOracleID,
		Name:         "Rabble Rousing",
		Completeness: effects.CompletenessCaveats,
		Caveats:      []string{effects.HiddenPlayCaveat},
		Triggered: []game.TriggeredAbility{
			effects.Hideaway("Rabble Rousing", 5),
			effects.OncePerBatch(game.TriggeredAbility{
				Watches: []game.EventKind{game.EventAttack},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return effects.AttackDeclaredByYou(ev, source.Controller)
				},
				Key: rabbleRousingLabel,
				Build: func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
					item := game.NewTriggeredItem(source, rabbleRousingLabel)
					item.Params.Object = game.ObjectRef(game.ObjectRefOf(*source))
					item.Params.Amount = len(effects.B13AttackingCreaturesYouControl(g, source.Controller))
					return item
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					ref := game.PermissionCardRef(item.Params.Object)
					return rabbleRousingResolve(g, item, ref, item.Params.Amount)
				},
			}),
		},
	})
}

// rabbleRousingResolve makes the Citizens, then — with them on the
// battlefield — offers the hidden card if the controller has ten or
// more creatures.
func rabbleRousingResolve(g *game.Game, item *game.StackItem, ref game.PermissionCardRef, n int) error {
	controller := item.Controller
	// The exiled card rides the tail: its ID as Carry, its epoch as N.
	offer := game.KeyedTail{Ref: rabbleRousingOffer, Player: controller, Source: item.SourceCardID, Carry: []uuid.UUID{ref.ID}, N: ref.Epoch}
	if n <= 0 {
		return offer.Run(g, nil)
	}
	return g.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: controller,
		Source:     item.SourceCardID,
		Groups: []game.TokenGroup{{
			Template: effects.NewContext(g, item).TextToken(effects.TokenCard("1/1 green and white Citizen")),
			Count:    n,
		}},
	}, offer)
}

// rabbleRousingOffer is "if you control ten or more creatures, you may play
// the exiled card without paying its mana cost" as a keyed tail (#4253 slice
// 6). An on-disk key.
var rabbleRousingOffer = effects.CardTail("rabble-rousing/offer-the-exiled-card", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	g, controller := ctx.Game, o.Tail.Player
	ref := game.PermissionCardRef{ID: o.Tail.Carry[0], Epoch: o.Tail.N}
	if effects.B14CreaturesControlled(g, controller) >= 10 {
		effects.GrantHiddenPlay(g, controller, ref, "Rabble Rousing — play the exiled card without paying its mana cost")
	}
	return nil
})
