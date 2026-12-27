package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// batch34_helpers.go — the shared bodies behind the card-coverage
// roadmap's batch 34 (#397, `edhrec_rank` 3550–3649). Own file per
// the #231 convention; every package-level name carries the b34
// prefix because other batches land beside this one.
//
// What is NOT here, because main already had it: "this permanent
// enters" is b06SelfETB, "a land you control entered" is
// b33LandYouControlEntered, "this creature attacks" is
// attackDeclared and "a creature you control attacks" is
// attackDeclaredByYou, "a card left your graveyard" is
// cardLeftYourGraveyard with the per-label "one or more" dedup
// OncePerBatch, "you sacrificed a Food" is
// b31YouSacrificedAFood, "this died" is cardDied and "a creature
// died" is diedCreature, the historic test is b09IsHistoric, the
// lands-you-control count is b10LandsControlled, "each player draws
// N" is b05EachPlayerDraws, the draw-then-discard-choice loot is
// lootOne, "untap each X you control" is
// b16UntapAllYouControlMatching, "N damage to each opponent" is
// damageToEachOpponent, "target player draws and loses life" is
// b32TargetPlayerDrawsAndLosesLife, the first-legal-target read is
// b16FirstLegalTargetCard, "return the spell's graveyard targets to
// the battlefield" is b24ReturnGraveyardTargetsToBattlefield,
// "exile the top card until the end of your next turn" is
// b20ExileTopUntilEndOfNextTurn, the tapped 2/2 Zombie body is
// createTappedZombie, the Saproling is b11GreenSaprolingToken,
// the Goblin is RedGoblinToken, the Treasure and Food are in
// tokens.go, the basic-land test is b30IsBasicLandCard, "enters
// tapped unless you control a <type>" is
// SelfEntersTappedUnless(youControlLandTyped), the Background gate
// is commanderCreatureYouOwn (a grant since ADR 0093), and the lord builders are
// TribalAnthem / TribalKeywordGrant.

// --- tokens --------------------------------------------------------

// b34WhiteZombieToken is kept as a function because a card passes it as a value; the data lives in tokens_table.go.
func B34WhiteZombieToken() game.Card { return TokenCard("1/1 white Zombie") }

// --- card reads ----------------------------------------------------

// b34ElementalsControlled counts the Elementals `controller`
// controls — Omnath, Locus of the Roil's damage. Effective subtypes,
// so a changeling counts; Omnath himself is one and counts, as
// printed. `elemental` is the type as the counting object's text reads
// it (TextSubtype, CR 612.2, #3984).
func b34ElementalsControlled(g *game.Game, controller uuid.UUID, elemental string) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == controller && c.HasSubtype(elemental) {
			n++
		}
	}
	return n
}

// b34CreaturesYouControlMatching counts the creatures `controller`
// controls that pass `match` — Armorcraft Judge's "creature you
// control with a +1/+1 counter on it", Regal Force's "green
// creature you control". Post-layer types and colours, so an
// animated artifact and a creature something painted green both
// count.
func B34CreaturesYouControlMatching(g *game.Game, controller uuid.UUID, match func(game.Card) bool) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == controller && c.IsCreature() && match(c) {
			n++
		}
	}
	return n
}

// b34HasPlusCounter is "with a +1/+1 counter on it".
func B34HasPlusCounter(c game.Card) bool { return c.Counters[game.CounterPlusOne] > 0 }

// b34IsGreen is "green creature" read off the effective colours.
func B34IsGreen(c game.Card) bool {
	for _, col := range c.EffectiveColors() {
		if col == "G" {
			return true
		}
	}
	return false
}

// b34GraveyardHasAtLeast is threshold's test: `player`'s graveyard
// holds `n` or more cards.
func B34GraveyardHasAtLeast(g *game.Game, player uuid.UUID, n int) bool {
	p := g.PlayerByIDForEffect(player)
	return p != nil && p.Graveyard != nil && p.Graveyard.Size() >= n
}

// b34NoOpponentHasMoreLifeThan is Guild Artisan's intervening-if: no
// opponent of `controller` has a life total greater than `player`'s.
// The attacked player is normally one of those opponents and never
// has more life than themselves, so the question is about the
// others. A missing player answers false, which drops the trigger.
func b34NoOpponentHasMoreLifeThan(g *game.Game, controller, player uuid.UUID) bool {
	target := g.PlayerByIDForEffect(player)
	if target == nil {
		return false
	}
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || !PlayerIsAnOpponent(g, controller, p.ID) {
			continue
		}
		if p.Life > target.Life {
			return false
		}
	}
	return true
}

// b34YouSacrificedAFoodThisTurn is Elanor Gardner's end-step
// condition: `controller` sacrificed a Food this turn.
//
// Read off the per-turn tally, which records what a permanent was at
// the moment it was sacrificed. This used to walk the event log and
// look the sacrificed card up wherever it had landed, on the grounds
// that "a Food token in a graveyard keeps its type line". Since #596
// it does not keep anything: a Food IS a token, and CR 704.5d removes
// it from the graveyard at the next state-based check — so by the end
// step the lookup found nothing and the commonest case the card is
// printed for (eat the Food Elanor herself made) silently stopped
// counting.
func B34YouSacrificedAFoodThisTurn(g *game.Game, controller uuid.UUID) bool {
	return g.SacrificedWithSubtypeThisTurn(controller, "Food") > 0
}

// b34GoblinsEnteredUnderYourControlThisTurn is Hobgoblin Bandit
// Lord's count: the Goblins that entered the battlefield under
// `controller`'s control this turn.
//
// ONE TALLY READ, and it has to be (#811, CR 603.10 / CR 608.2h).
// This used to walk the event log for EventETB and then look each
// card up to ask what it is NOW, which answers a different question
// in three places at once. A Soldier that entered and has since been
// turned into a Goblin by a Maskwood Nexus counted, and the printed
// card counts what entered. A Goblin that entered under an opponent's
// control and that you have since stolen counted for you, because
// c.Controller is a fact about now. And a Goblin TOKEN that entered
// and has since died counted for nothing, because CR 704.5d had
// already removed it and the lookup found no card — the commonest
// case the card is printed for, on a Goblin board, silently missing.
//
// Game.EnteredWithSubtypeThisTurn records each permanent's subtypes
// and the player it entered under at its EventETB, so it answers the
// printed question directly, and it is the same accessor Lilypad
// Village and Eowyn read. A changeling counts (CR 702.73a, the
// tally's all-creature-types bucket). `goblin` is the creature type as
// the counting object's text now reads it (TextSubtype, CR 612.2, #3984).
func b34GoblinsEnteredUnderYourControlThisTurn(g *game.Game, controller uuid.UUID, goblin string) int {
	return g.EnteredWithSubtypeThisTurn(controller, goblin)
}

// b34DamageSourceController resolves who controls the source of a
// damage event. Combat damage carries the dealing creature's
// controller in Actor; spell and ability damage carries no Actor
// (only Source), so the source card is looked up wherever it is — a
// permanent on the battlefield, or a spell still on the stack while
// its effect deals the damage. A source that cannot be found is
// nobody's, which errs weaker.
func B34DamageSourceController(ev game.Event, g *game.Game) (uuid.UUID, bool) {
	if ev.Kind != game.EventDealDamage {
		return uuid.Nil, false
	}
	if ev.Combat && ev.Actor != uuid.Nil {
		return ev.Actor, true
	}
	if ev.Source == uuid.Nil {
		return uuid.Nil, false
	}
	c, ok := g.LookupCardForEffect(ev.Source)
	if !ok {
		return uuid.Nil, false
	}
	return c.Controller, true
}

// --- trigger conditions --------------------------------------------

// b34LandAnOpponentControlsEntered is Polluted Bonds' condition: a
// land entered the battlefield under the control of an opponent of
// the source's controller. Returns the land. Post-layer types, so
// an animated land still counts and a Dryad Arbor is a land.
func B34LandAnOpponentControlsEntered(ev game.Event, source *game.Card, g *game.Game) (game.Card, bool) {
	if ev.Kind != game.EventETB || ev.CardID == uuid.Nil {
		return game.Card{}, false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || !c.IsLand() || !g.IsOpponent(source.Controller, c.Controller) {
		return game.Card{}, false
	}
	if p := g.PlayerByIDForEffect(c.Controller); p == nil || p.Eliminated {
		return game.Card{}, false
	}
	return c, true
}

// b34SelfOrAnotherNontokenHistoricYouControlEntered is Arbaaz Mir's
// condition: Arbaaz himself entered, or another nontoken historic
// permanent — an artifact, a legendary, a Saga — entered under his
// controller's control. Historic is read post-layer (b09IsHistoric),
// so an artifact something else animated still counts and a token
// copy of a legend does not.
func B34SelfOrAnotherNontokenHistoricYouControlEntered(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind == game.EventETB && ev.CardID == source.InstanceID {
		return true
	}
	c, ok := EnteredUnderYourControl(ev, source, g, true)
	return ok && !IsToken(c) && B09IsHistoric(c)
}

// b34VampireYouControlDied is Crossway Troublemakers' second
// condition: a Vampire creature its controller controlled died —
// the Troublemakers' own death included, since a dies trigger looks
// back (CR 603.10). The Vampire is its last-known subtypes
// (leftAsSubtype, #1679), so a creature that was one only through a
// grant counts.
func B34VampireYouControlDied(ev game.Event, source *game.Card, g *game.Game) bool {
	dead, ok := DiedCreature(ev, g)
	return ok && LeftUnderControlOf(ev, dead) == source.Controller && LeftAsSubtype(ev, dead, source.TextSubtype("Vampire"))
}

// b34SourceYouControlDealtDamageToPlayerAtLeast is Dragonborn
// Champion's condition: one damage event of `n` or more from a
// source the source's controller controls to a player. One event
// per source per recipient, as the engine emits them, so two
// creatures connecting for 3 each do not add up to 5 — as printed.
func B34SourceYouControlDealtDamageToPlayerAtLeast(ev game.Event, source *game.Card, g *game.Game, n int) bool {
	if ev.Kind != game.EventDealDamage || ev.Amount < n || g.PlayerByIDForEffect(ev.Target) == nil {
		return false
	}
	controller, ok := B34DamageSourceController(ev, g)
	return ok && controller == source.Controller
}

// --- statics -------------------------------------------------------

// b34ZombieOrTokenYouControl is On Wings of Gold's scope: a creature
// the source's controller controls that is a Zombie and/or a token.
// "Zombie" is a word of the source's text (CR 612.2, #3984).
func b34ZombieOrTokenYouControl(target *game.Card, _ *game.Game, source *game.Card) bool {
	return target.IsCreature() && target.Controller == source.Controller &&
		(target.HasSubtype(source.TextSubtype("Zombie")) || IsToken(*target))
}

// b34ZombiesAndTokensYouControlGetPlusOne is the +1/+1 half of On
// Wings of Gold — layer 7c.
func B34ZombiesAndTokensYouControlGetPlusOne() game.StaticAbility {
	return game.StaticAbility{
		Label:     "Creatures you control that are Zombies and/or tokens get +1/+1.",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7C_Modify,
		AppliesTo: b34ZombieOrTokenYouControl,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power++
			c.Toughness++
		},
	}
}

// b34ZombiesAndTokensYouControlHaveFlying is the flying half of On
// Wings of Gold — layer 6, deduped.
func B34ZombiesAndTokensYouControlHaveFlying() game.StaticAbility {
	return Labelled(KeywordGrant(b34ZombieOrTokenYouControl, "flying"), "Creatures you control that are Zombies and/or tokens have flying.")
}

// --- replacements --------------------------------------------------

// b34DoubleDamageToOpponents is Fiendish Duo's "If a source would
// deal damage to an opponent, it deals double that damage to that
// player instead": every source, combat and noncombat, the
// controller's own included, but only when the recipient is a
// PLAYER who is an opponent of the Duo's controller. Damage to a
// permanent, or to the controller, is untouched.
func B34DoubleDamageToOpponents(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventDealDamage},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if src == nil || ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 {
				return false
			}
			p := g.PlayerByIDForEffect(ev.DamageTarget)
			return p != nil && !p.Eliminated && PlayerIsAnOpponent(g, src.Controller, p.ID)
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.DamageAmount *= 2
			return nil
		},
		Modification: game.ModifyMultiply(2),
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: label,
	}
}

// --- effect bodies -------------------------------------------------

// b34PutCounterThenDoubleCounters is Invigorating Surge's body: one
// +1/+1 counter on the announced creature, if still legal, then as
// many more as it now has — "double the number of +1/+1 counters on
// that creature", in printed order, so a creature with none ends on
// two. Two placements, so a Hardened Scales sees both.
func B34PutCounterThenDoubleCounters(ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	// #1290: "double the number of +1/+1 counters" reads the count
	// AFTER the first counter LANDS, not on the next line — a
	// Doubling Season / Hardened Scales board pauses that placement
	// on a CR 616 prompt, and reading the count before it resumes
	// would double the pre-placement number.
	then := ctx.ItemTail(thenDoublePlusOneCounters)
	then.Carry = []uuid.UUID{id}
	return ctx.Game.AddCounterByKeyedForEffect(uuid.Nil, id, game.CounterPlusOne, 1, then)
}

// b34DrawPerCreatureYouControlMatching is "draw a card for each
// creature you control that <match>" as a trigger body — Armorcraft
// Judge, Regal Force. Counted at resolution, as printed.
//
// Its footprint is DrawForEach's, a read of the board and a draw of no more
// than the creatures its controller controls (#9070).
func B34DrawPerCreatureYouControlMatching(match func(game.Card) bool) Effect {
	return Do(DrawForEach{Name: "creature you control that matches", Yours: true, Count: func(ctx *Context) int {
		return B34CreaturesYouControlMatching(ctx.Game, ctx.Controller(), match)
	}})
}

// b34DamageChosenTargetPerElemental is Omnath, Locus of the Roil's
// entry body: damage from Omnath to the announced target, if still
// legal, equal to the Elementals his controller controls as the
// trigger resolves. Omnath removed in response deals nothing for
// himself but still counts every other Elemental — the source of
// the damage is Omnath by last known information.
func B34DamageChosenTargetPerElemental(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	n := b34ElementalsControlled(g, item.Controller, ctx.TextSubtype("Elemental"))
	for _, t := range ctx.LegalTargets() {
		return DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: n}.Apply(ctx)
	}
	return nil
}

// b34CounterOnChosenElementalThenDrawAtEightLands is Omnath's
// landfall body: a +1/+1 counter on the announced Elemental, if
// still legal, then a card if the controller controls eight or more
// lands as the trigger resolves. A target that left in response
// counters the whole ability (CR 608.2b), the draw included.
func B34CounterOnChosenElementalThenDrawAtEightLands(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	if err := (AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
		return err
	}
	if B10LandsControlled(g, item.Controller) < 8 {
		return nil
	}
	return DrawCards{Player: item.Controller, N: 1}.Apply(ctx)
}

// b34SearchUpToTwoBasicsToHand is Yavimaya Elder's dies body: up to
// two basic land cards, revealed, to hand, then shuffle. The "may"
// was answered when the trigger fired; the search prompt is where
// the controller picks which two, or fewer.
func B34SearchUpToTwoBasicsToHand(g *game.Game, item *game.StackItem) error {
	return SearchLibrary{
		Player:    item.Controller,
		Predicate: B30IsBasicLandCard,
		Dest:      game.ZoneHand,
		Limit:     2,
		Reveal:    true,
		Shuffle:   true,
		Reason:    "Yavimaya Elder — up to two basic land cards to put into your hand",
	}.Apply(NewContext(g, item))
}

// b34ReturnUpToTwoSmallCreatures is Reveillark's leave body: the
// announced creature cards, up to two, still in the graveyard and
// still power 2 or less, return to the battlefield under their
// owner's control — the controller's own graveyard, so the owner is
// the controller.
func B34ReturnUpToTwoSmallCreatures(g *game.Game, item *game.StackItem) error {
	return B24ReturnGraveyardTargetsToBattlefield(NewContext(g, item), 2)
}

// b34DestroyChosenAndAllOthersWithItsName is Maelstrom Pulse's body:
// the announced nonland permanent, if still legal, and every other
// permanent on the battlefield that shares its name — everyone's,
// lands included ("all other permanents"), tokens included. Each is
// destroyed through the single-target verb, so an indestructible one
// survives while the rest go. The name is read at resolution, off
// the effective characteristics.
func B34DestroyChosenAndAllOthersWithItsName(ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	chosen, found := ctx.Game.LookupCardForEffect(id)
	if !found {
		return nil
	}
	ids := []uuid.UUID{id}
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.InstanceID != id && game.NamesShared(chosen, c) {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, target := range ids {
		if !OnBattlefield(ctx.Game, target) {
			continue
		}
		if err := (DestroyTarget{Target: target}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

// b34ThatPlayerLosesLifeAndDraws is Seizan, Perverter of Truth's
// upkeep body: the player whose upkeep it is — stamped onto
// item.Params.Player by a fill-in Build — loses `life` life and
// draws `draw` cards, in printed order. A player no longer seated
// does neither.
func B34ThatPlayerLosesLifeAndDraws(life, draw int) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		player := item.Params.Player
		if p := g.PlayerByIDForEffect(player); p == nil || p.Eliminated {
			return nil
		}
		if err := g.ChangePlayerLifeForEffect(item.SourceCardID, player, -life); err != nil {
			return err
		}
		return DrawCards{Player: player, N: draw}.Apply(NewContext(g, item))
	}
}

// b34DamageEachOpponentAndGainLife is Arbaaz Mir's body: `damage`
// from Arbaaz to each opponent, then the controller gains `life`.
func B34DamageEachOpponentAndGainLife(damage, life int) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		if err := DamageToEachOpponent(g, item, damage); err != nil {
			return err
		}
		return GainLife{Player: item.Controller, Amount: life}.Apply(NewContext(g, item))
	}
}

// b34DamageChosenTargetPerGoblinEnteredThisTurn is Hobgoblin Bandit
// Lord's activation body: damage from the Lord to the announced
// target, if still legal, equal to the Goblins that entered under
// the controller's control this turn. Counted as the ability
// RESOLVES (CR 608.2h) — a Goblin that entered in response to the
// activation is in the number — off the per-turn entry tally.
func B34DamageChosenTargetPerGoblinEnteredThisTurn(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	n := b34GoblinsEnteredUnderYourControlThisTurn(g, item.Controller, ctx.TextSubtype("Goblin"))
	for _, t := range ctx.LegalTargets() {
		return DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: n}.Apply(ctx)
	}
	return nil
}

// b34SearchBasicTappedIfSacrificedAFood is Elanor Gardner's end-step
// body: the intervening-if re-checked at resolution (CR 603.4), then
// a basic land card onto the battlefield tapped and a shuffle. The
// "may" was answered when the trigger fired.
func B34SearchBasicTappedIfSacrificedAFood(g *game.Game, item *game.StackItem) error {
	if !B34YouSacrificedAFoodThisTurn(g, item.Controller) {
		return nil
	}
	return SearchLibrary{
		Player:        item.Controller,
		Predicate:     B30IsBasicLandCard,
		Dest:          game.ZoneBattlefield,
		Limit:         1,
		TappedOnEntry: true,
		Shuffle:       true,
		Reason:        "Elanor Gardner — a basic land card to put onto the battlefield tapped",
	}.Apply(NewContext(g, item))
}

// b34ThatPlayerLosesTwoYouGainTwo is Polluted Bonds' body: the
// land's controller — stamped onto item.Params.Player by a fill-in
// Build when the trigger fired — loses 2 life, then the enchantment's
// controller gains 2. A loss and a gain, not damage and not a drain
// of whatever was lost: the gain is 2 even when the loser is already
// gone.
func B34ThatPlayerLosesTwoYouGainTwo(g *game.Game, item *game.StackItem) error {
	victim := item.Params.Player
	if p := g.PlayerByIDForEffect(victim); p != nil && !p.Eliminated {
		if err := g.ChangePlayerLifeForEffect(item.SourceCardID, victim, -2); err != nil {
			return err
		}
	}
	return GainLife{Player: item.Controller, Amount: 2}.Apply(NewContext(g, item))
}

// b34DestroyChosenThenSearchBasicTapped is Deathsprout's body: the
// announced creature is destroyed, then a basic land card is put
// onto the battlefield tapped and the library shuffled — the search
// is not conditional on the destroy, as printed, so an
// indestructible creature still ramps the caster. A creature that
// left in response never reaches here: the engine fizzles a
// single-target spell before its body runs (CR 608.2b).
func B34DestroyChosenThenSearchBasicTapped(ctx *Context) error {
	if id, ok := B16FirstLegalTargetCard(ctx); ok {
		if err := (DestroyTarget{Target: id}).Apply(ctx); err != nil {
			return err
		}
	}
	return SearchLibrary{
		Player:        ctx.Controller(),
		Predicate:     B30IsBasicLandCard,
		Dest:          game.ZoneBattlefield,
		Limit:         1,
		TappedOnEntry: true,
		Shuffle:       true,
		Reason:        "Deathsprout — a basic land card to put onto the battlefield tapped",
	}.Apply(ctx)
}

// b34IsBasicLandOrDesertCard is Map the Frontier's predicate: a basic
// land card, or any card with the Desert land type.
func B34IsBasicLandOrDesertCard(c game.Card) bool {
	return B30IsBasicLandCard(c) || (c.IsLand() && c.HasSubtype("Desert"))
}

// b34SearchUpToTwoBasicsOrDesertsTapped is Map the Frontier's body:
// up to two cards, each a basic land or a Desert, onto the
// battlefield tapped, then shuffle.
func B34SearchUpToTwoBasicsOrDesertsTapped(ctx *Context) error {
	return SearchLibrary{
		Player:        ctx.Controller(),
		Predicate:     B34IsBasicLandOrDesertCard,
		Dest:          game.ZoneBattlefield,
		Limit:         2,
		TappedOnEntry: true,
		Shuffle:       true,
		Reason:        "Map the Frontier — up to two basic land cards and/or Desert cards to put onto the battlefield tapped",
	}.Apply(ctx)
}

// b34CreateScionIfThreshold is Kiora, the Rising Tide's attack body:
// threshold re-checked at resolution (CR 603.4), then Scion of the
// Deep. The "may" was answered when the trigger fired.
func B34CreateScionIfThreshold(g *game.Game, item *game.StackItem) error {
	if !B34GraveyardHasAtLeast(g, item.Controller, 7) {
		return nil
	}
	return CreateToken{Controller: item.Controller, Template: TokenCard("8/8 blue Scion of the Deep"), N: 1}.Apply(NewContext(g, item))
}

// b34UntapAllCreaturesYouControl is "untap all creatures you
// control" — Vitalize's resolution and Village Bell-Ringer's entry.
func B34UntapAllCreaturesYouControl(g *game.Game, item *game.StackItem) error {
	return B16UntapAllYouControlMatching(NewContext(g, item), item.Controller, func(c game.Card) bool { return c.IsCreature() })
}

// b34CreateTokens is "create N <token>s" as a trigger body, under the
// item's controller. It is an effects.Do of the CreateToken primitive, so
// the registry declares its footprint as it does for every other token
// row and the trigger-order check can compare it (#8374). Before, it was
// a closure, and every batch with Sporemound's Saproling asked.
func B34CreateTokens(template func() game.Card, n int) func(g *game.Game, item *game.StackItem) error {
	return Do(CreateToken{Template: template(), N: n})
}

// b34ReturnChosenGraveyardCardToHand is Auroral Procession's body
// and Lord of the Undead's activation: the announced card, if still
// in a graveyard, to its owner's hand.
func B34ReturnChosenGraveyardCardToHand(ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if z := ctx.Game.FindCardZoneForEffect(t.ID); z == nil || z.Kind != game.ZoneGraveyard {
			return nil
		}
		return ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneHand}.Apply(ctx)
	}
	return nil
}
