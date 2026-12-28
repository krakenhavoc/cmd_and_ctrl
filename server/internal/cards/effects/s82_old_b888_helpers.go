package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b888_helpers.go — Antiquities, artifacts and their hosts, batch 888 (S82 OLD, #5640).

// --- Gaea's Avenger -----------------------------------------------------------

// OldB888GaeasAvengerPT is "power and toughness are each equal to 1 plus the number of artifacts
// your opponents control": a layer 7a characteristic-defining ability (CR 604.3), recounted on every
// pass over the artifacts every other player controls.
func OldB888GaeasAvengerPT() game.StaticAbility {
	return game.StaticAbility{
		Label:     "Power and toughness are each equal to 1 plus the number of artifacts your opponents control.",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7A_CDA,
		AppliesTo: SelfOnly,
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
			n := 1
			for _, p := range g.Battlefield.Cards {
				if !g.SeesForEffect(source.Controller, &p) {
					continue
				}
				if g.IsOpponent(source.Controller, p.Controller) && p.IsArtifact() {
					n++
				}
			}
			c.Power, c.Toughness = n, n
		},
	}
}

// --- Argothian Pixies, Argothian Treefolk -----------------------------------------

// OldB888PreventDamageToThisFromArtifactCreatures is "Prevent all damage that would be dealt to this
// creature by artifact creatures": a CR 615.1a prevention judged on the source's types as it deals
// the damage.
func OldB888PreventDamageToThisFromArtifactCreatures(label string) game.ReplacementEffect {
	return PreventAllDamageDealtTo(PreventionStatic{
		To: ToThisCreature,
		From: func(_ *game.ReplacementEvent, _ *game.Game, lki *game.Characteristic, _ *game.Card) bool {
			return lki != nil && HasFold(lki.Types, "artifact") && HasFold(lki.Types, "creature")
		},
		Label: label,
	})
}

// OldB888PreventDamageToThisFromArtifactSources is "Prevent all damage that would be dealt to this
// creature by artifact sources".
func OldB888PreventDamageToThisFromArtifactSources(label string) game.ReplacementEffect {
	return PreventAllDamageDealtTo(PreventionStatic{
		To: ToThisCreature,
		From: func(_ *game.ReplacementEvent, _ *game.Game, lki *game.Characteristic, _ *game.Card) bool {
			return lki != nil && HasFold(lki.Types, "artifact")
		},
		Label: label,
	})
}

// --- Drafna's Restoration, Hurkyl's Recall ----------------------------------------------

// OldB888DrafnasRestorationTargets is "any number of target artifact cards from target player's
// graveyard": the player, then any number of artifact cards in that player's graveyard.
func OldB888DrafnasRestorationTargets() *game.TargetSpec {
	return Clauses(
		TargetPlayer("target player"),
		FromTargetPlayersGraveyard(
			TargetCardInGraveyard("any number of target artifact cards from target player's graveyard", Artifact()).WithCount(0, 0), 0),
	)
}

// OldB888DrafnasRestoration puts the cards still legal on top of the player's library in any order,
// the order named by the spell's controller (CR 401.4).
func OldB888DrafnasRestoration(_ *game.StackItem, ctx *Context) error {
	var ids []uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			ids = append(ids, t.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return PutInLibraryInAnyOrder{
		Cards:     ids,
		From:      game.ZoneGraveyard,
		Placement: game.LibraryPlaceTop,
		Label:     "Drafna's Restoration — put the cards on top of their library in any order",
	}.Apply(ctx)
}

// OldB888HurkylsRecall is "Return all artifacts target player owns to their hand": every artifact on
// the battlefield that player owns, whoever controls it.
func OldB888HurkylsRecall(_ *game.StackItem, ctx *Context) error {
	t, ok := FirstLegalTarget(ctx)
	if !ok || t.Kind != game.TargetPlayer {
		return nil
	}
	owner := t.ID
	return BounceAllMatching{Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return c.IsArtifact() && c.Owner == owner
	}}.Apply(ctx)
}

// --- Crumble ------------------------------------------------------------------------------

// OldB888Crumble is "Destroy target artifact. It can't be regenerated. That artifact's controller
// gains life equal to its mana value." The mana value and the controller are read before it is
// destroyed (CR 608.2h), and the life is gained whether or not the destroy worked.
func OldB888Crumble(_ *game.StackItem, ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	mv, controller := c.ManaValue(), c.Controller
	if err := (DestroyTarget{Target: id, CantBeRegenerated: true}).Apply(ctx); err != nil {
		return err
	}
	return GainLife{Player: controller, Amount: mv}.Apply(ctx)
}

// --- Gate to Phyrexia ----------------------------------------------------------------------

// OldB888DuringYourUpkeepAndOncePerTurn is "Activate only during your upkeep and only once each
// turn" (CR 602.1b): both halves must hold as the ability is announced.
func OldB888DuringYourUpkeepAndOncePerTurn(label string) ActivationCondition {
	upkeep, once := DuringYourUpkeep(), OncePerTurnActivation(label)
	return func(g *game.Game, controller, source uuid.UUID) bool {
		return upkeep(g, controller, source) && once(g, controller, source)
	}
}

// --- Shapeshifter ----------------------------------------------------------------------------

// OldB888ShapeshifterPT is "Shapeshifter's power is equal to the last chosen number and its toughness is
// equal to 7 minus that number": a layer 7a characteristic-defining ability over the number stored on
// the permanent.
func OldB888ShapeshifterPT() game.StaticAbility {
	return game.StaticAbility{
		Label:     "Power is equal to the last chosen number and toughness is equal to 7 minus that number.",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7A_CDA,
		AppliesTo: SelfOnly,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
			c.Power, c.Toughness = source.ChosenNumber, 7-source.ChosenNumber
		},
	}
}

// OldB888ShapeshifterAsEnters is "As this creature enters, choose a number between 0 and 7": the
// number is stored on the permanent (Card.ChosenNumber), as Minion of the Wastes stores its life.
func OldB888ShapeshifterAsEnters(card *game.Card, ctx *Context) error {
	return ctx.Game.QueueChooseNumberForEffect(game.ChooseNumber{
		Chooser:  card.Controller,
		Source:   card.InstanceID,
		Resource: game.PayResourceNone,
		Min:      0,
		Max:      7,
		Question: "Shapeshifter — choose a number between 0 and 7",
		Branch:   game.NumberBranch{Then: StoreChosenNumber, Carry: []uuid.UUID{card.Controller}},
	})
}

// OldB888ShapeshifterUpkeep is "At the beginning of your upkeep, you may choose a number between 0
// and 7": the prompt opens on the number already chosen, so keeping it is declining the choice.
func OldB888ShapeshifterUpkeep(g *game.Game, item *game.StackItem) error {
	if !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
		return nil
	}
	return ChooseNumber{
		Min:      0,
		Max:      7,
		Question: "Shapeshifter — you may choose a number between 0 and 7 (keep the current one to choose nothing)",
		Goal:     func(ctx *Context) int { return LifePaidAsEntered(ctx) },
		Then:     StoreChosenNumber,
	}.Apply(NewContext(g, item))
}

// --- Tetravus -----------------------------------------------------------------------------------

// printedOldB888Tetravite is Tetravus's token as printed: a 1/1 colorless Tetravite artifact
// creature with flying and "This token can't be enchanted." The slug is an on-disk identity and is
// never renamed.
func PrintedOldB888Tetravite() TokenTemplate {
	return TokenTemplate{
		Slug: "tetravite",
		Card: game.Card{
			Name:      "Tetravite",
			TypeLine:  "Token Artifact Creature — Tetravite",
			Power:     1,
			Toughness: 1,
			Keywords:  []string{"flying"},
		},
		Static: []game.StaticAbility{ThisCantBeEnchanted()},
		Text:   "Flying\nThis token can't be enchanted.",
	}
}

// OldB888TetraviteToken is the template Tetravus creates.
func OldB888TetraviteToken() game.Card { return TokenFromCatalog(PrintedOldB888Tetravite) }

// OldB888TetravusRemoveCounters is "At the beginning of your upkeep, you may remove any number of
// +1/+1 counters from this creature. If you do, create that many 1/1 colorless Tetravite artifact
// creature tokens": the number is asked as the trigger resolves.
func OldB888TetravusRemoveCounters(g *game.Game, item *game.StackItem) error {
	if !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
		return nil
	}
	c, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok || c.Counters[game.CounterPlusOne] <= 0 {
		return nil
	}
	return ChooseNumber{
		Min:      0,
		Max:      c.Counters[game.CounterPlusOne],
		Question: "Tetravus — how many +1/+1 counters to remove for Tetravite tokens?",
		Unit:     game.PayAmountCounters,
		Then:     oldB888TetravusMake,
	}.Apply(NewContext(g, item))
}

// oldB888TetravusMake removes the chosen number of counters and creates that many tokens, linked to this
// Tetravus (CR 607.1d). An on-disk key: never renamed, never reused.
var oldB888TetravusMake = NumberThen("number/s82-old-b888-tetravus-make-tokens", func(ctx *Context, r game.NumberAnswer) error {
	g := ctx.Game
	if r.Number <= 0 || !OnBattlefield(g, ctx.Source()) {
		return nil
	}
	c, ok := g.LookupCardForEffect(ctx.Source())
	if !ok {
		return nil
	}
	n := min(r.Number, c.Counters[game.CounterPlusOne])
	if n <= 0 {
		return nil
	}
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	if err := (AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: -n}).Apply(ctx); err != nil {
		return err
	}
	return g.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: ctx.Controller(),
		Source:     ctx.Source(),
		Groups: []game.TokenGroup{{
			Template:    ctx.TextToken(OldB888TetraviteToken()),
			Count:       n,
			CreatedWith: game.PermissionCardRef(ref),
		}},
	}, game.KeyedTail{})
})

// OldB888TetravusExileTokens is "At the beginning of your upkeep, you may exile any number of tokens
// created with this creature. If you do, put that many +1/+1 counters on this creature."
func OldB888TetravusExileTokens(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
		return nil
	}
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	tokens := g.TokensCreatedWithForEffect(game.PermissionCardRef(ref))
	if len(tokens) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Tetravus — exile any number of tokens created with it; each puts a +1/+1 counter on it",
		Cards:    tokens,
		Min:      0,
		Max:      len(tokens),
		ThenKey:  oldB888TetravusExiled,
		Carry:    []uuid.UUID{item.SourceCardID},
		LiveZone: game.ZoneBattlefield,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// oldB888TetravusExiled exiles the chosen tokens as one event; once they have settled, the tail counts the
// ones that really reached exile. An on-disk key: never renamed, never reused.
var oldB888TetravusExiled = game.RegisterChooseCardsThen("choose-cards/s82-old-b888-tetravus-exile-tokens", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 || len(r.Carry) == 0 {
		return nil
	}
	ctx, _ := AskedContext(g, r.Asked, r.Chooser, r.Source, nil)
	tail := ctx.Tail(oldB888TetravusCounters)
	tail.Carry = []uuid.UUID{r.Carry[0]}
	var live []uuid.UUID
	for _, id := range r.Picked {
		if OnBattlefield(g, id) {
			live = append(live, id)
		}
	}
	return g.ExileCardsKeyedForEffect(live, tail)
})

// oldB888TetravusCounters is "if you do, put that many +1/+1 counters on this creature": one for each
// token that reached exile, on the Tetravus if it is still on the battlefield. The key is an on-disk
// identity: never renamed, never reused.
var oldB888TetravusCounters = CardTail("s82-old-b888/tetravus-counters", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 || len(o.Tail.Carry) == 0 || !OnBattlefield(ctx.Game, o.Tail.Carry[0]) {
		return nil
	}
	return AddCounter{Target: o.Tail.Carry[0], Kind: game.CounterPlusOne, N: len(o.IDs)}.Apply(ctx)
})
