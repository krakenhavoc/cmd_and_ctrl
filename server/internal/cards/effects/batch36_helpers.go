package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// batch36_helpers.go — the shared bodies behind the card-coverage
// roadmap's batch 36 (#399, `edhrec_rank` 3753–3852). Own file per
// the #231 convention; every package-level name carries the b36
// prefix because other batches land beside this one.
//
// What is NOT here, because main already had it: "this permanent
// enters" is b06SelfETB, "another creature you control entered" is
// b13AnotherCreatureYouControlEntered, "an Angel you control
// entered" is b21AngelYouControlEntered, "a creature you control
// attacks" is attackDeclaredByYou with the "one or more" dedup
// OncePerBatch, "a creature you control dealt combat
// damage to a player" is combatDamageToPlayerBy, "a creature died"
// is diedCreature, "an opponent lost N or more life this turn" is
// b06AnOpponentLostAtLeastThisTurn, "each end step" is
// b15EndStepBegan, devotion is devotionTo, "N damage to each
// opponent" is damageToEachOpponent, "the permanent sacrificed to
// pay" is b17PermanentSacrificedToPay, the tutor-to-hand body is
// b06TutorToHand, the first-legal-target read is
// b16FirstLegalTargetCard, "the cards exiled with this permanent"
// is b27ExiledWith, "another" is Another, the basic-land
// test is b30IsBasicLandCard, "enters tapped unless your opponents
// control N lands" is SelfEntersTappedUnless(
// b40CatchUpDualCondition()), the white flying Spirit is
// b28WhiteSpiritFlyingToken, the predicate-scoped anthem is
// b16Anthem, and the lord builders are TribalAnthem /
// TribalKeywordGrant.

// --- tokens --------------------------------------------------------

// b36WhiteCatToken is kept as a function because a card passes it as a value; the data lives in tokens_table.go.
func B36WhiteCatToken() game.Card { return TokenCard("1/1 white Cat") }

// b36WhiteVampireLifelinkToken is kept as a function because a card passes it as a value; the data lives in tokens_table.go.
func B36WhiteVampireLifelinkToken() game.Card { return TokenCard("1/1 white Vampire with lifelink") }

// b36BlueThopterToken is kept as a function because a card passes it as a value; the data lives in tokens_table.go.
func B36BlueThopterToken() game.Card { return TokenCard("1/1 blue Thopter artifact with flying") }

// b36WhiteHumanSoldierToken is kept as a function because a card passes it as a value; the data lives in tokens_table.go.
func B36WhiteHumanSoldierToken() game.Card { return TokenCard("1/1 white Human Soldier") }

// --- costs ---------------------------------------------------------

// b36SacrificeAnotherArtifact is Repurposing Bay's "Sacrifice another
// artifact:" — any artifact the activator controls other than the
// source. Built through the same clause the sac-outlet costs use, so
// the client opens the same picker.
func B36SacrificeAnotherArtifact() game.AbilityCost {
	return game.AbilityCost{SacrificeOther: Another(SacrificeSpec("another artifact", Artifact()))}
}

// --- predicates ----------------------------------------------------

// b36CommanderYouOwn is Sanctum of Eternity's "target commander you
// own": a permanent flagged as a commander whose OWNER is the
// activator — a stolen commander of yours is still yours to return,
// and an opponent's commander you control is not.
func B36CommanderYouOwn() CardPredicate {
	return func(_ *game.Game, caster uuid.UUID, c game.Card) bool {
		return c.CommanderForEffect() && c.CommanderPlayer() == caster
	}
}

// b36ArtifactCreatureYouControl is Tempered Steel's scope — post-
// layer types, so an animated artifact and an artifact-ified
// creature both count.
func B36ArtifactCreatureYouControl(target *game.Card, _ *game.Game, source *game.Card) bool {
	return target.IsCreature() && target.IsArtifact() && target.Controller == source.Controller
}

// b36IsAuraCard is Heliod's Pilgrim's search filter: an Aura card,
// read off the printed type line as every library search does.
func B36IsAuraCard(c game.Card) bool { return c.IsAura() }

// b36IsDragonCreatureCard is Sarkhan's Triumph's search filter: a
// creature card with the Dragon type, on the printed type line.
// SearchLibrary lends the spell's text, so "Dragon" follows a text
// change (CR 612.2, #3984).
func B36IsDragonCreatureCard(c game.Card) bool {
	return c.IsCreature() && c.HasSubtypeWord("Dragon")
}

// --- card reads ----------------------------------------------------

// b36TokensControlled counts the tokens `controller` controls, of
// any type — Cadira's "for each token you control". A Treasure and
// a Clue count, as printed.
func B36TokensControlled(g *game.Game, controller uuid.UUID) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == controller && IsToken(c) {
			n++
		}
	}
	return n
}

// --- trigger conditions --------------------------------------------

// b36SelfOrAnotherNontokenCatYouControlEntered is Arahbo, the First
// Fang's condition: Arahbo himself entered, or another nontoken Cat
// entered under his controller's control. Effective subtypes, so a
// changeling counts; his own Cat tokens never do.
func B36SelfOrAnotherNontokenCatYouControlEntered(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind == game.EventETB && ev.CardID == source.InstanceID {
		return true
	}
	c, ok := EnteredUnderYourControl(ev, source, g, true)
	return ok && !IsToken(c) && c.HasSubtype(source.TextSubtype("Cat"))
}

// b36SelfOrAnotherHumanYouControlEntered is Lossarnach Captain's
// condition: the Captain entered, or another Human — token or not —
// entered under his controller's control. His own Human Soldier
// tokens count, as printed.
func B36SelfOrAnotherHumanYouControlEntered(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind == game.EventETB && ev.CardID == source.InstanceID {
		return true
	}
	c, ok := EnteredUnderYourControl(ev, source, g, true)
	// "Human" is a word of the source's text (CR 612.2, #3984).
	return ok && c.HasSubtype(source.TextSubtype("Human"))
}

// b36NontokenVampiresYouControlAttacked is Mavren Fein, Dusk
// Apostle's "whenever one or more nontoken Vampires you control
// attack": a nontoken Vampire the source's controller controls was
// declared as an attacker — Mavren himself included — deduplicated
// per combat through OncePerBatch, because the engine
// emits one attack event per creature and the printed ability fires
// once for the batch.
func B36NontokenVampiresYouControlAttacked(ev game.Event, source *game.Card, g *game.Game) bool {
	if !AttackDeclaredByYou(ev, source.Controller) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.IsCreature() && !IsToken(c) && c.HasSubtype(source.TextSubtype("Vampire"))
}

// b36ArtifactCreatureYouControlDealtCombatDamageToPlayer is Sharding
// Sphinx's condition: a creature the controller controls that is
// also an artifact — the Sphinx itself, a Thopter, an animated
// Treasure — dealt combat damage to a player. One trigger per
// creature that connects, as printed.
func B36ArtifactCreatureYouControlDealtCombatDamageToPlayer(ev game.Event, source *game.Card, g *game.Game) bool {
	if !CombatDamageToPlayerBy(ev, source.Controller, g) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Source)
	return ok && c.IsArtifact()
}

// b36SelfDealtCombatDamageToPlayer is "whenever this creature deals
// combat damage to a player" — Cadira.
func B36SelfDealtCombatDamageToPlayer(ev game.Event, source *game.Card, g *game.Game) bool {
	return ev.Source == source.InstanceID && CombatDamageToPlayerBy(ev, source.Controller, g)
}

// b36AngelYouControlDied is Bishop of Wings' second condition: an
// Angel its controller controlled died — an Angel as it last existed
// (leftAsSubtype, #1679), so a changeling counts and so does a
// creature that was an Angel only through a grant.
func B36AngelYouControlDied(ev game.Event, source *game.Card, g *game.Game) bool {
	dead, ok := DiedCreature(ev, g)
	return ok && LeftUnderControlOf(ev, dead) == source.Controller && LeftAsSubtype(ev, dead, source.TextSubtype("Angel"))
}

// b36AnotherFaerieYouControlDied is Tegwyll, Duke of Splendor's
// condition: another Faerie his controller controlled died —
// Tegwyll's own death does not count, as printed.
func B36AnotherFaerieYouControlDied(ev game.Event, source *game.Card, g *game.Game) bool {
	dead, ok := DiedCreature(ev, g)
	return ok && dead.InstanceID != source.InstanceID &&
		LeftUnderControlOf(ev, dead) == source.Controller && LeftAsSubtype(ev, dead, source.TextSubtype("Faerie"))
}

// b36EndStepAndAnOpponentLostThree is Sygg, River Cutthroat's
// intervening-if at announce (CR 603.4): any player's end step
// began, and some one opponent of the controller has lost 3 or more
// life this turn.
func B36EndStepAndAnOpponentLostThree(ev game.Event, source *game.Card, g *game.Game) bool {
	return B15EndStepBegan(ev) && b06AnOpponentLostAtLeastThisTurn(g, source.Controller, 3)
}

// --- effect bodies -------------------------------------------------

// b36AngelOfSerenityExileLabel is the stack label of Angel of
// Serenity's entry trigger.
const B36AngelOfSerenityExileLabel = "Angel of Serenity — exile up to three other creatures"

// b36ExileChosenCreatures is Angel of Serenity's entry body: every
// announced creature still legal at resolution is exiled, linked to her
// (ExileTarget.Linked), the Angel herself excepted. The "may" was
// answered when the trigger fired.
func B36ExileChosenCreatures(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, id := range LegalTargetCardIDs(ctx) {
		if id != item.SourceCardID {
			ids = append(ids, id)
		}
	}
	link, _ := ctx.SourceRef()
	return g.ExileLinkedKeyedForEffect(link, ids, game.KeyedTail{})
}

// b36ReturnCardsExiledWithToOwnersHands is Angel of Serenity's leave
// body: every card still in exile linked to the Angel object that left
// (her last-known record, the leave trigger's own source object) returns
// to its owner's hand. A card that has since left exile has lost the
// link, so nothing is pulled out of a graveyard or a hand.
func B36ReturnCardsExiledWithToOwnersHands(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		ids = append(ids, c.InstanceID)
	}
	for _, id := range ids {
		if err := (BounceToHand{Target: id}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// b36ReturnAllEnchantmentCards is Replenish's body: every enchantment
// card in the caster's graveyard returns to the battlefield under its
// owner's control, all of them as one entry (#1867), so every ETB
// trigger sees the whole batch (CR 603.6a). Each Aura chooses what it
// enchants as it enters (CR 303.4f, #3158), and one with nothing to
// enchant stays in the graveyard (CR 303.4g). The cards are read before
// anything moves.
func B36ReturnAllEnchantmentCards(ctx *Context) error {
	return ReturnFromGraveyardTogether{
		Targets: GraveyardCardIDs(ctx, ctx.Controller(), func(c game.Card) bool {
			return c.IsEnchantment()
		}),
	}.Apply(ctx)
}

// b36RepurposingBaySearch is Repurposing Bay's body — Oswald
// Fiddlebender's, one mana over: the sacrificed artifact's mana
// value is read back off the event log, and the search accepts only
// artifact cards at exactly that value plus one, put onto the
// battlefield untapped.
func B36RepurposingBaySearch(g *game.Game, item *game.StackItem) error {
	sacrificed, ok := B17PermanentSacrificedToPay(g, item)
	if !ok {
		return nil
	}
	c, ok := g.LookupCardForEffect(sacrificed)
	if !ok {
		return nil
	}
	want := c.ManaValue() + 1
	return SearchLibrary{
		Player: item.Controller,
		Predicate: func(c game.Card) bool {
			return c.IsArtifact() && c.ManaValue() == want
		},
		Dest:    game.ZoneBattlefield,
		Limit:   1,
		Shuffle: true,
		Reason:  "Repurposing Bay — an artifact card with mana value " + strconv.Itoa(want),
	}.Apply(NewContext(g, item))
}

// bounceChosenTarget is Sanctum of Eternity's body: the
// announced commander, if still on the battlefield and still legal,
// goes to its owner's hand — through the shared exit primitive, so
// CR 903.9 offers the command zone on the way (#539).
func BounceChosenTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok || !OnBattlefield(g, id) {
		return nil
	}
	return BounceToHand{Target: id}.Apply(ctx)
}

// B36CounterOnChosenAnimal is Animal Sanctuary's body: a +1/+1
// counter on the announced permanent, if still legal. A Do of
// CounterOnChosenTarget, which does the same (the first legal card
// target gets the counter), so a triggered row built on it declares
// game.FootprintCounterOnTargets and the trigger-order check can read it
// (Deeproot Elite beside Topography Tracker's Map, trig113 audit).
var B36CounterOnChosenAnimal = Do(CounterOnChosenTarget{Kind: game.CounterPlusOne, N: 1})

// b36TapChosenCreature is Lossarnach Captain's entry body: the
// announced creature, if still legal, is tapped.
func B36TapChosenCreature(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return TapTarget{Target: id}.Apply(ctx)
}

// DamageEachOpponentForDevotion is "this deals damage to each opponent
// equal to your devotion to <colour>" (Fanatic of Mogis), counted as it
// resolves (CR 700.5) off the colour word as the source's text says it.
// The Fanatic's own {R} counts while he is still there. None deals
// nothing. Its footprint is a FootprintDamageEachOpponent step
// with AmountFromDevotion (#10346).
type DamageEachOpponentForDevotion struct {
	Color string
}

func (s DamageEachOpponentForDevotion) Apply(ctx *Context) error {
	n := DevotionTo(ctx.Game, ctx.Controller(), ctx.TextColor(s.Color))
	if n <= 0 {
		return nil
	}
	return DamageToEachOpponent(ctx.Game, ctx.Item, n)
}

func (s DamageEachOpponentForDevotion) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageEachOpponent, AmountFromDevotion: s.Color}, s.Color != ""
}

// b36RabbitsPerTokenYouControl is Cadira's body: one 1/1 white
// Rabbit for each token the controller controls as the trigger
// resolves — the Rabbits enter together, so none of them counts
// itself.
var B36RabbitsPerTokenYouControl = Do(CreateTokensForEach{
	Template: TokenCard("1/1 white Rabbit"),
	Name:     "token you control",
	Count: func(ctx *Context) int {
		return B36TokensControlled(ctx.Game, ctx.Controller())
	},
})

// b36DrawAndLoseOne is Tegwyll's dies body: the controller draws a
// card, then loses 1 life, in printed order.
func B36DrawAndLoseOne(g *game.Game, item *game.StackItem) error {
	if err := (DrawCards{Player: item.Controller, N: 1}).Apply(NewContext(g, item)); err != nil {
		return err
	}
	return g.ChangePlayerLifeForEffect(item.SourceCardID, item.Controller, -1)
}

// b36DrawIfAnOpponentLostThree is Sygg's end-step body: the
// intervening-if re-checked at resolution (CR 603.4), then a card.
// The "may" was answered when the trigger fired.
func B36DrawIfAnOpponentLostThree(g *game.Game, item *game.StackItem) error {
	if !b06AnOpponentLostAtLeastThisTurn(g, item.Controller, 3) {
		return nil
	}
	return DrawCards{Player: item.Controller, N: 1}.Apply(NewContext(g, item))
}

// b36GainLife is "you gain N life" as a trigger body — Lifecreed
// Duo's 1, Bishop of Wings' 4.
func B36GainLife(n int) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		return GainLife{Player: item.Controller, Amount: n}.Apply(NewContext(g, item))
	}
}

// b36DrawOne is "draw a card" as a trigger body — Llanowar
// Visionary's entry.
func B36DrawOne(g *game.Game, item *game.StackItem) error {
	return DrawCards{Player: item.Controller, N: 1}.Apply(NewContext(g, item))
}

// b36DesertDual is the Outlaws of Thunder Junction tapped Desert
// dual — Abraded Bluffs' and Bristling Backwoods' shape:
//
//	"This land enters tapped.
//	 When this land enters, it deals 1 damage to target opponent.
//	 {T}: Add {A} or {B}."
//
// The tapped entry is the real CR 614 self-replacement; the enters
// trigger is targeted ("target opponent") and dealt by the land, so
// it is colourless noncombat damage; the two printed colours are not
// narrowed to the commander's identity (the painland posture).
func B36DesertDual(oracleID, name, a, b string) Spec {
	return Spec{
		OracleID:     oracleID,
		Name:         name,
		Completeness: CompletenessFull,
		Replacements: []game.ReplacementEffect{SelfEntersTapped()},
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventETB},
			AppliesTo: B06SelfETB,
			Targets:   TargetPlayer("target opponent", Opponent()),
			Key:       name + " — 1 damage to target opponent",
			Effect:    B36DesertDualDamage,
			Purpose:   ForTargets(DamageToTarget(0, 1)),
		}},
		ManaAbilities: []ManaAbility{{
			Cost:     ManaAbilityCost{Tap: true},
			Produced: "{" + a + "|" + b + "}",
			Label:    "Add {" + a + "} or {" + b + "}",
		}},
	}
}

// b36DesertDualDamage is the desert dual's ETB: 1 damage to the
// chosen target opponent, dealt by the land itself (item.SourceCardID),
// read off item.Targets rather than a captured value (ADR 0041 P9).
func B36DesertDualDamage(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, Target: item.Targets[0].ID, Amount: 1}.Apply(NewContext(g, item))
}
