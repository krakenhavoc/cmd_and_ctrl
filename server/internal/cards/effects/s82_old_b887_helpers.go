package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b887_helpers.go — Antiquities, combat, library and Auras, batch 887 (S82 OLD, #5640).

// OldB887AttackingCreaturesGet is "Attacking creatures get +P/+0" (Mightstone, Weakstone): a layer 7c
// static over every attacking creature, whoever controls it. Being declared as an attacker or leaving
// combat changes the set, so the layer cache is dropped on those (DependsOnAttackingStatus).
func OldB887AttackingCreaturesGet(power int) game.StaticAbility {
	s := B16Anthem(func(target *game.Card, _ *game.Game, _ *game.Card) bool {
		return target.IsCreature() && target.AttackingTarget != uuid.Nil
	}, power, 0)
	s.Label = "Attacking creatures get " + SignedPT(power, 0) + "."
	s.DependsOnAttackingStatus = true
	return s
}

// --- Urza's Avenger ------------------------------------------------------------

var oldB887AvengerKeywords = []string{game.KeywordBanding, "flying", "first strike", "trample"}

// OldB887UrzasAvengerResolve is "This creature gets -1/-1 and gains your choice of banding, flying,
// first strike, or trample until end of turn." The shrink is immediate and the keyword is chosen as the
// ability resolves.
func OldB887UrzasAvengerResolve(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) {
		return nil
	}
	if err := (BoostUntilEOT{Target: item.SourceCardID, Power: -1, Toughness: -1, Label: "Urza's Avenger — gets -1/-1"}).Apply(ctx); err != nil {
		return err
	}
	return PickOption{
		Question: "Urza's Avenger gains which until end of turn?",
		Options: []game.ChoiceOption{
			{Label: "Banding"}, {Label: "Flying"}, {Label: "First strike"}, {Label: "Trample"},
		},
		ThenKey: oldB887AvengerAnswer,
	}.Apply(ctx)
}

var oldB887AvengerAnswer = OptionPickThen("option-pick/s82-old-b887-urzas-avenger-keyword", func(ctx *Context, r game.OptionPicked) error {
	if r.Index < 0 || r.Index >= len(oldB887AvengerKeywords) {
		return nil
	}
	return GrantKeywordUntilEOT{Target: r.Source, Keywords: []string{oldB887AvengerKeywords[r.Index]}}.Apply(ctx)
})

// OldB887TargetGetsMinusTwoZero is "Target creature gets -2/-0 until end of turn" (Staff of Zegon).
func OldB887TargetGetsMinusTwoZero(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return BoostUntilEOT{Target: id, Power: -2, Label: "Staff of Zegon — -2/-0"}.Apply(ctx)
}

// --- Urza's Miter ----------------------------------------------------------------

// OldB887UrzasMiterTrigger is "Whenever an artifact you control is put into a graveyard from the
// battlefield, if it wasn't sacrificed, you may pay {3}. If you do, draw a card." One trigger per
// artifact, the Miter included; the artifact is yours as it last existed (CR 603.10a) and the
// "wasn't sacrificed" intervening "if" (CR 603.4) reads how it left.
func OldB887UrzasMiterTrigger(label string) game.TriggeredAbility {
	return On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if oldB887LeftBySacrifice(g, ev.CardID) || !B23ArtifactPutIntoGraveyardFromBattlefield(ev, g) {
			return false
		}
		info, ok := g.LastKnownPermanentForEffect(ev.CardID)
		return ok && info.Controller == source.Controller
	}, label, func(g *game.Game, item *game.StackItem) error {
		return MayPay{
			Chooser:  item.Controller,
			Cost:     "{3}",
			Question: "Urza's Miter — pay {3} to draw a card?",
			Then:     MayPayDrawACard,
		}.Apply(NewContext(g, item))
	})
}

// oldB887LeftBySacrifice reports whether the battlefield exit just announced for `id` was a sacrifice:
// the exit's EventZoneMove carries why it left (Event.LeaveCause) and is emitted just before the
// leaves-the-battlefield event.
func oldB887LeftBySacrifice(g *game.Game, id uuid.UUID) bool {
	for i := len(g.Events) - 1; i >= 0; i-- {
		ev := g.Events[i]
		if ev.Kind == game.EventZoneMove && ev.CardID == id && ev.OldZone == game.ZoneBattlefield {
			return ev.LeaveCause == game.LeaveCauseSacrifice
		}
	}
	return false
}

// --- Transmute Artifact ------------------------------------------------------------

// OldB887TransmuteArtifact is the spell's resolution: sacrifice an artifact, and only if you did the
// search below. The sacrifice is not a cost, so a countered spell sacrifices nothing.
func OldB887TransmuteArtifact(item *game.StackItem, ctx *Context) error {
	return ctx.Game.PlayerSacrificesThenKeyedForEffect(item.SourceCardID, ctx.Controller(),
		SacrificeSpec("an artifact", Artifact()), "Transmute Artifact — sacrifice an artifact", 1,
		oldB887TransmuteSacrificed, []uuid.UUID{ctx.Controller()})
}

// oldB887TransmuteSacrificed searches the library for an artifact card, which stays in the library
// (CR 701.23, HoldFound) until the comparison with the sacrificed artifact's mana value, as it last
// existed (CR 608.2h), decides where it goes. An on-disk key: never renamed, never reused.
var oldB887TransmuteSacrificed = game.RegisterPromptRunThen("prompt-run/s82-old-b887-transmute-artifact", func(g *game.Game, r game.RunDone) error {
	if len(r.Carry) == 0 {
		return nil
	}
	me := r.Carry[0]
	ids := r.Sacrifices().By(me)
	if len(ids) == 0 {
		return nil
	}
	mv := 0
	if info, ok := g.LastKnownPermanentForEffect(ids[0]); ok {
		mv = info.ManaValue
	}
	ctx := KeyedContext(g, me, r.Source)
	return g.SearchLibraryThenForEffect(game.SearchLibrarySpec{
		Player:    me,
		Source:    r.Source,
		Pred:      func(c game.Card) bool { return c.IsArtifact() },
		Dest:      game.ZoneLibrary,
		HoldFound: true,
		Limit:     1,
		Reason:    "Transmute Artifact — search your library for an artifact card",
		ThenTail:  ctx.TailN(oldB887TransmuteFound, mv),
	})
})

// oldB887TransmuteFound decides where the found card goes: onto the battlefield when its mana value is
// no more than the sacrificed artifact's, otherwise to the battlefield if you pay {X} for the
// difference and to its owner's graveyard if you don't. Then the library is shuffled. The tail's N is
// the sacrificed artifact's mana value.
var oldB887TransmuteFound = CardTail("s82-old-b887/transmute-artifact-found", func(ctx *Context, o game.TailOutcome) error {
	g, me := ctx.Game, ctx.Controller()
	if len(o.IDs) == 0 {
		return g.ShuffleLibraryForEffect(me)
	}
	found := o.IDs[0]
	c, ok := g.LookupCardForEffect(found)
	if !ok {
		return g.ShuffleLibraryForEffect(me)
	}
	if diff := c.ManaValue() - o.Tail.N; diff > 0 {
		return MayPay{
			Chooser:  me,
			Cost:     "{" + strconv.Itoa(diff) + "}",
			Question: "Transmute Artifact — pay {" + strconv.Itoa(diff) + "} to put " + c.Name + " onto the battlefield? (Otherwise it goes to the graveyard)",
			Then:     oldB887TransmuteChoice,
			Carry:    []uuid.UUID{found},
		}.Apply(ctx)
	}
	if _, err := g.PutFromLibraryOntoBattlefieldForEffect(found, game.LibraryEntryOptions{}); err != nil {
		return err
	}
	return g.ShuffleLibraryForEffect(me)
})

// oldB887TransmuteChoice holds both answers to the {X} question: paid puts the card onto the battlefield,
// declined (or unable) puts it into its owner's graveyard; either way the library is then shuffled. An
// on-disk key: never renamed, never reused.
var oldB887TransmuteChoice = PayUnlessBranches("pay-unless/s82-old-b887-transmute-artifact-choice",
	func(ctx *Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) == 0 {
			return nil
		}
		if _, err := ctx.Game.PutFromLibraryOntoBattlefieldForEffect(r.Carry[0], game.LibraryEntryOptions{}); err != nil {
			return err
		}
		return ctx.Game.ShuffleLibraryForEffect(r.Chooser)
	},
	func(ctx *Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) == 0 {
			return nil
		}
		if err := ctx.Game.PutIntoGraveyardForEffect(r.Carry[0]); err != nil {
			return err
		}
		return ctx.Game.ShuffleLibraryForEffect(r.Chooser)
	})

// --- Goblin Artisans -----------------------------------------------------------------

// OldB887NotTargetedByAnotherGoblinArtisans is the clause "that isn't the target of an ability from
// another creature named Goblin Artisans": no activated ability on the stack from a Goblin Artisans
// targets the candidate. The resolving ability has already left the stack, and an ability being
// announced is not on it yet, so what is found is always another one's.
func OldB887NotTargetedByAnotherGoblinArtisans() CardPredicate {
	return func(g *game.Game, _ uuid.UUID, c game.Card) bool {
		for _, other := range g.StackMeta {
			if other == nil || other.Kind != game.StackItemActivated {
				continue
			}
			src, ok := g.LookupCardForEffect(other.SourceCardID)
			if !ok || src.Name != "Goblin Artisans" {
				continue
			}
			for _, t := range other.Targets {
				if t.ID == c.InstanceID {
					return false
				}
			}
		}
		return true
	}
}

// OldB887GoblinArtisansFlip is "Flip a coin. If you win the flip, draw a card. If you lose the flip,
// counter target artifact spell you control...".
func OldB887GoblinArtisansFlip(g *game.Game, item *game.StackItem) error {
	g.FlipCoinForEffect(game.CoinFlipSpec{
		Flipper:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Goblin Artisans — call the coin flip",
		ThenKey:  oldB887GoblinArtisansFlipped,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

var oldB887GoblinArtisansFlipped = CoinFlipThen("coin-flip/s82-old-b887-goblin-artisans", func(ctx *Context, r game.CoinFlipped) error {
	if WonFirstFlip(r) {
		return DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
	}
	t, ok := ctx.ClauseTarget(0)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	return CounterTarget{StackID: t.ID}.Apply(ctx)
})

// --- Artifact Possession ----------------------------------------------------------------

// OldB887ArtifactPossessionWhen is "Whenever enchanted artifact becomes tapped or a player activates an
// ability of enchanted artifact without {T} in its activation cost": the enchanted artifact tapped, or
// any activation of one of its abilities (mana abilities too, CR 605.3) whose cost has no {T}
// (CR 107.5).
func OldB887ArtifactPossessionWhen(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	if source == nil || source.AttachedTo.Kind != game.TargetCard || ev.CardID != source.AttachedTo.ID {
		return false
	}
	switch ev.Kind {
	case game.EventTapCard:
		return true
	case game.EventActivateAbility, game.EventManaAbilityActivated:
		return !ev.TapSymbol
	}
	return false
}

// OldB887ArtifactPossessionBuild fixes the damaged player as the trigger is put on the stack: the
// enchanted artifact's controller as it last existed (CR 608.2h).
func OldB887ArtifactPossessionBuild(label string) func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		if c, ok := g.LookupCardForEffect(ev.CardID); ok && g.Battlefield.Contains(ev.CardID) {
			item.Params.Player = c.Controller
		} else if info, ok := g.LastKnownPermanentForEffect(ev.CardID); ok {
			item.Params.Player = info.Controller
		}
		return item
	}
}

// OldB887ArtifactPossessionDamage is "this Aura deals 2 damage to that artifact's controller".
func OldB887ArtifactPossessionDamage(g *game.Game, item *game.StackItem) error {
	if item.Params.Player == uuid.Nil || g.PlayerByIDForEffect(item.Params.Player) == nil {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, Target: item.Params.Player, Amount: 2}.Apply(NewContext(g, item))
}

// --- Power Artifact -------------------------------------------------------------------------

// OldB887OfTheEnchantedArtifact matches an activation whose source is the permanent the modifier's own Aura
// enchants.
func OldB887OfTheEnchantedArtifact() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.FromZone == game.ZoneBattlefield && q.Source.AttachedTo.Kind == game.TargetCard &&
			q.Card.InstanceID == q.Source.AttachedTo.ID
	}
}

// --- Artifact Ward ------------------------------------------------------------------------------

// OldB887AbilitiesFromArtifactSourcesCantTargetEnchanted is "Enchanted creature can't be the target of
// abilities from artifact sources": an ability, not a spell, whose source is an artifact (as it last
// existed, if it has left), whoever controls it.
func OldB887AbilitiesFromArtifactSourcesCantTargetEnchanted(label string) game.TargetingRestriction {
	return game.TargetingRestriction{
		Label: label,
		Zones: []game.ZoneKind{game.ZoneBattlefield},
		Forbids: func(q game.TargetingQuery) bool {
			if !q.Source.IsAttachedTo(q.Card.InstanceID) || q.By.IsSpell() {
				return false
			}
			ch := q.By.Characteristics()
			return ch != nil && HasFold(ch.Types, "artifact")
		},
	}
}

// OldB887PreventDamageFromArtifactSources is "Prevent all damage that would be dealt to enchanted
// creature by artifact sources": a CR 615.1a prevention judged on the source as the damage would be
// dealt.
func OldB887PreventDamageFromArtifactSources(label string) game.ReplacementEffect {
	return PreventAllDamageDealtTo(PreventionStatic{
		To: ToEquippedCreature,
		From: func(_ *game.ReplacementEvent, _ *game.Game, lki *game.Characteristic, _ *game.Card) bool {
			return lki != nil && HasFold(lki.Types, "artifact")
		},
		Label: label,
	})
}
