package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// batch29_helpers.go — the shared bodies behind the card-coverage
// roadmap's batch 29 (#391, `edhrec_rank` 3041–3144). Own file per
// the #231 convention; every package-level name carries the b29
// prefix because other batches land beside this one.
//
// What is NOT here, because main already had it: "this permanent
// enters" is b06SelfETB, "another creature you control entered" is
// b13AnotherCreatureYouControlEntered, landfall is
// b13LandYouControlEntered, "another <type> you control entered" is
// b10AnotherPermanentWithSubtypeEnteredUnderYourControl, "you cast
// a noncreature spell" is b10NoncreatureSpellCastByYou, "this
// creature dealt combat damage to a player" is
// combatDamageToPlayerBy, "if you cast it" is b16EnteredFromStack,
// the counters a permanent had when it left are game.LastKnownPermanentForEffect,
// the permanent sacrificed to pay an activation is
// b17PermanentSacrificedToPay, "creatures you control have X" is
// b16GrantKeywords over b16CreaturesYouControl, the per-source
// dedup for a carried token static is b15IsFirstOfItsNameControlledBy,
// the active player is isActivePlayer, the fetchland search is
// fetchDual, the Elf Warrior token is b13GreenElfWarriorToken, and
// the Food, Treasure and flying Spirit tokens are FoodToken,
// TreasureToken and SpiritToken.

// --- token templates ---------------------------------------------

// --- costs ---------------------------------------------------------

// b29SacrificeALand is Hammer of Purphoros's "Sacrifice a land" —
// any land the activator controls, post-layer types.
func B29SacrificeALand() *game.TargetSpec {
	return SacrificeSpec("a land", Land())
}

// --- statics -----------------------------------------------------

// b29AllCreatures is "all creatures" — every player's, the source
// included when it is one (Mass Hysteria).
func B29AllCreatures(target *game.Card, _ *game.Game, _ *game.Card) bool {
	return target.IsCreature()
}

// b29OtherCreaturesYouControlWithFlying is Empyrean Eagle's "other
// creatures you control with flying". Read in layer 7c, so the
// flying is whatever layer 6 left on the creature — a printed
// keyword, a lord's grant or an until-end-of-turn grant all count,
// as printed.
func B29OtherCreaturesYouControlWithFlying(target *game.Card, _ *game.Game, source *game.Card) bool {
	return target.InstanceID != source.InstanceID &&
		target.Controller == source.Controller &&
		target.IsCreature() && game.HasKeyword(target, "flying")
}

// b29SquirrelsYouControlPerAcornCounter is Chitterspitter's
// "Squirrels you control get +1/+1 for each acorn counter on this
// artifact": the scaling lord shape, read off the source's counters
// on every recompute — a counter change bumps the layer version.
func B29SquirrelsYouControlPerAcornCounter() game.StaticAbility {
	return TribalScalingAnthem(
		TribeFilter{Tribes: []string{"Squirrel"}, YoursOnly: true},
		func(source *game.Card, _ *game.Game) int { return source.Counters["acorn"] },
	)
}

// b29CreaturesYouControlWithSevenEnchantments is Hallowed
// Haunting's gate: "as long as you control seven or more
// enchantments, creatures you control …". Counted per recompute,
// post-layer types, the Haunting itself included.
func b29CreaturesYouControlWithSevenEnchantments(target *game.Card, g *game.Game, source *game.Card) bool {
	return B16CreaturesYouControl(target, g, source) && B29EnchantmentsControlled(g, source.Controller) >= 7
}

// --- state reads ---------------------------------------------------

// b29EnchantmentsControlled counts the enchantments `controller`
// controls, post-layer types.
func B29EnchantmentsControlled(g *game.Game, controller uuid.UUID) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == controller && c.IsEnchantment() {
			n++
		}
	}
	return n
}

// b29SpiritsControlled counts the Spirits `controller` controls —
// effective subtypes, so a changeling and a Spirit Cleric token both
// count. `spirit` is the creature type as the counting object's text
// now reads it (TextSubtype, CR 612.2, #3984).
func b29SpiritsControlled(g *game.Game, controller uuid.UUID, spirit string) int {
	return B26PermanentsOfSubtypeControlled(g, controller, spirit)
}

// b29LastKnownToughnessOffBattlefield is the toughness a card had
// when it last left the battlefield, read without the harvester's
// LKI characteristic (which only a dies trigger receives): its
// printed toughness plus every P/T counter read back off the log
// (#1664) — b17LastKnownPowerOffBattlefield's other half. A static
// bonus from another permanent is not in it; declared on the card
// that reads this.
func B29LastKnownToughnessOffBattlefield(g *game.Game, cardID uuid.UUID) int {
	if info, ok := g.LastKnownPermanentForEffect(cardID); ok {
		return info.Toughness
	}
	if c, ok := g.LookupCardForEffect(cardID); ok {
		return c.Toughness
	}
	return 0
}

// b29AurasControlled is the Auras `controller` controls — Light-Paws'
// "a different name than each Aura you control", read at resolution.
func b29AurasControlled(g *game.Game, controller uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == controller && c.IsAura() {
			out = append(out, c)
		}
	}
	return out
}

// --- trigger conditions ------------------------------------------

// b29ArtifactSpellCastByYou is Vedalken Archmage's condition — Sai's
// shape, named. The spell is read off the stack, where its type
// line is intact.
func B29ArtifactSpellCastByYou(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Kind != game.EventCast || ev.Actor != source.Controller {
		return false
	}
	spell, ok := g.LookupCardForEffect(ev.CardID)
	return ok && spell.IsArtifact()
}

// b29AnotherLegendaryCreatureYouControlEntered is Gimli's first
// condition: another legendary creature entered under the source's
// controller's control. Effective supertypes, so a token copy of a
// legend counts.
func B29AnotherLegendaryCreatureYouControlEntered(ev game.Event, source *game.Card, g *game.Game) bool {
	c, ok := EnteredUnderYourControl(ev, source, g, true)
	return ok && c.IsCreature() && c.IsLegendary()
}

// b29AuraYouCastEntered is Light-Paws' condition: an Aura entered
// under the source's controller's control, and it was cast — its
// most recent move onto the battlefield came from the stack
// (b16EnteredFromStack). Returns the Aura as it now sits, for its
// mana value.
func B29AuraYouCastEntered(ev game.Event, source *game.Card, g *game.Game) (game.Card, bool) {
	c, ok := EnteredUnderYourControl(ev, source, g, true)
	if !ok || !c.IsAura() || !B16EnteredFromStack(g, c.InstanceID) {
		return game.Card{}, false
	}
	return c, true
}

// b29SpellCastOffTurn is Scytheclaw Raptor's condition: a player
// cast a spell, and it is not that player's turn.
func B29SpellCastOffTurn(ev game.Event, g *game.Game) bool {
	return ev.Kind == game.EventCast && ev.Actor != uuid.Nil && !IsActivePlayer(g, ev.Actor)
}

// b29CreatureWithMinusCounterDied is Blowfly Infestation's
// intervening-if: a creature died, and it had a -1/-1 counter on it
// when it left — read back off the log, because MoveCard cleared
// its counters on the way out (the departure record,
// Game.LastKnownPermanentForEffect).
func B29CreatureWithMinusCounterDied(ev game.Event, g *game.Game) bool {
	if _, ok := DiedCreature(ev, g); !ok {
		return false
	}
	info, ok := g.LastKnownPermanentForEffect(ev.CardID)
	return ok && info.Counters["-1/-1"] > 0
}

// b29PowerAsItLastStood is a creature's power for a "that creature's
// power" clause read after it may have left: its current power
// (counters and anthems included) while it is on the battlefield,
// and otherwise its printed power plus the counters it had when it
// left, read back off the log (b17LastKnownPowerOffBattlefield). A
// reflexive trigger resolves well after the parent ability created
// it, by which time the sacrificed creature is in the graveyard with
// its counters cleared — which is why the second branch exists. A
// anthem's or an Equipment's bonus is in it, because the departure record
// holds the post-layer power (CR 608.2h).
func B29PowerAsItLastStood(g *game.Game, cardID uuid.UUID) int {
	if OnBattlefield(g, cardID) {
		if c, ok := g.LookupCardForEffect(cardID); ok {
			return c.CurrentPower()
		}
	}
	return B17LastKnownPowerOffBattlefield(g, cardID)
}

// --- effect bodies -----------------------------------------------

// b29DamageEachPlayerHalfTheirLife is Heartless Hidetsugu's
// activation: each player takes damage equal to half their life
// total, rounded down. Every amount is read before any is dealt —
// the damage is simultaneous — and a player at 1 or less takes
// nothing.
func B29DamageEachPlayerHalfTheirLife(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	type hit struct {
		player uuid.UUID
		amount int
	}
	var hits []hit
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || p.Life <= 1 {
			continue
		}
		hits = append(hits, hit{player: p.ID, amount: p.Life / 2})
	}
	return ctx.Game.DamageInstanceForEffect(func() error {
		for _, h := range hits {
			if err := (DealDamage{Source: item.SourceCardID, Target: h.player, Amount: h.amount}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

// b29ExileAttackersThenTheyFetchBasics is Settle the Wreckage: exile
// every attacking creature the chosen player controls, then that
// player may search their library for that many basic land cards
// and put them onto the battlefield tapped. The search is theirs —
// their library, their prompt — and "may" means they can decline
// the whole thing; zero exiled is no search at all.
//
// `exiled` is what LANDED in exile (#866), and the clause runs from
// the sweep's continuation, so it may run an action later than the
// sweep — see the card's file.
func B29ExileAttackersThenTheyFetchBasics(ctx *Context, player uuid.UUID) error {
	return ExileAllMatching{
		Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
			return c.Controller == player && c.IsCreature() && c.AttackingTarget != uuid.Nil
		},
		ThenTail: WithCarry(ctx.ItemTail(b29TheyFetchBasics), player),
	}.Apply(ctx)
}

// b29TheyFetchBasics is the sweep's "that player may search for that many
// basic land cards", keyed (#4253 slice 10a): the player is Carry[0].
var b29TheyFetchBasics = MassTailOf("mass/settle-the-wreckage-fetch-basics", func(ctx *Context, _ []game.Card, exiled int, t game.KeyedTail) error {
	if exiled <= 0 || len(t.Carry) == 0 {
		return nil
	}
	return SearchLibrary{
		Player:        t.Carry[0],
		Predicate:     IsBasicLand,
		Dest:          game.ZoneBattlefield,
		Limit:         exiled,
		Shuffle:       true,
		TappedOnEntry: true,
		Optional:      true,
		Reason:        "Settle the Wreckage — basic land cards, onto the battlefield tapped",
	}.Apply(ctx)
})

// b29ReturnZombieCardsTappedThenDestroyHumans is Zombie Apocalypse:
// every Zombie creature card in the controller's graveyard, read
// before anything moves, returns to the battlefield as one entry,
// tapped as it enters (#1867); then every Human is destroyed, once
// that entry has finished.
func B29ReturnZombieCardsTappedThenDestroyHumans(ctx *Context) error {
	// "Zombie" is a word of the spell's text (CR 612.2, #3984).
	zombie := ctx.TextSubtype("Zombie")
	return ReturnFromGraveyardTogether{
		Targets: GraveyardCardIDs(ctx, ctx.Controller(), func(c game.Card) bool {
			return c.IsCreature() && c.HasSubtype(zombie)
		}),
		Tapped:   true,
		ThenTail: zombieApocalypseDestroyHumans,
	}.Apply(ctx)
}

// zombieApocalypseDestroyHumans is "then destroy all Humans" as a keyed
// tail (#4253 slice 6). An on-disk key.
var zombieApocalypseDestroyHumans = TogetherTail("zombie-apocalypse/destroy-humans",
	func(ctx *Context, _ []uuid.UUID, _ int) error {
		return DestroyAllMatching{Match: HasSubtype("Human")}.Apply(ctx)
	})

// b29LightPawsLabel is the stack label of Light-Paws' Aura trigger.
const B29LightPawsLabel = "Light-Paws, Emperor's Voice — search for an Aura to attach to it"

// b29SearchAuraAttachedToSource is Light-Paws' declared Effect: an
// Aura card with mana value at most the entering Aura's — carried on
// item.Params.Amount by a fill-in Build, since it is read at trigger
// time and the entering Aura may be gone by resolution — and a name
// no Aura the controller controls has, put onto the battlefield
// attached to the source. The "may" was answered when the trigger
// fired. Nothing is searched when the source has left the
// battlefield — there is nothing to attach the card to, and printed
// it would stay in the library. The names are read at resolution, as
// printed. The found card enters ATTACHED to the source (#3158,
// SearchLibrary.EntersAttachedTo): one that can't legally enchant it
// stays in the library (CR 303.4i), and the library is shuffled either
// way.
func B29SearchAuraAttachedToSource(g *game.Game, item *game.StackItem) error {
	if !OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	maxMV := item.Params.Amount
	auras := b29AurasControlled(g, item.Controller)
	return SearchLibrary{
		Player: item.Controller,
		Predicate: func(c game.Card) bool {
			if !c.IsAura() || c.ManaValue() > maxMV {
				return false
			}
			for _, a := range auras {
				if game.NamesShared(a, c) {
					return false
				}
			}
			return true
		},
		Dest:             game.ZoneBattlefield,
		Limit:            1,
		Shuffle:          true,
		Reason:           "Light-Paws, Emperor's Voice — an Aura card with mana value " + strconv.Itoa(maxMV) + " or less",
		EntersAttachedTo: game.TargetRef{Kind: game.TargetCard, ID: item.SourceCardID},
	}.Apply(NewContext(g, item))
}

// b29ZiatoraSacrificeLabel is the stack label of Ziatora's end-step
// trigger.
const B29ZiatoraSacrificeLabel = "Ziatora, the Incinerator — sacrifice another creature"

// b29SacrificeChosenCreature is Ziatora's end-step body: "you may
// sacrifice another creature", asked as the trigger resolves
// (maySacrificeOne), and — because one really went — the printed
// "when you do" goes on the stack as a CR 603.12 reflexive trigger
// with its own "any target" clause, carrying the creature that just
// died as its payload.
//
// Nothing follows when nothing was sacrificed: "when you do" is
// conditional on the doing.
func B29SacrificeChosenCreature(g *game.Game, item *game.StackItem) error {
	return MaySacrificeOne(g, item, "Ziatora, the Incinerator — sacrifice another creature to deal damage equal to its power and make three Treasures?", Creature(), true, ziatoraSacrificed)
}

// ziatoraSacrificed raises the reflexive trigger once the creature has
// really gone, keyed (#4290).
var ziatoraSacrificed = RegisterSacrificedOne("prompt-run/ziatora-the-incinerator-sacrifice", func(ctx *Context, sacrificed uuid.UUID) error {
	return ReflexiveTrigger{
		Label: "Ziatora, the Incinerator — damage equal to the sacrificed creature's power to any target, and three Treasures",
		Cards: []uuid.UUID{sacrificed},
		Body:  ziatoraFlingBody,
	}.Apply(ctx)
})

// b29ZiatoraFling is Ziatora's reflexive body: damage equal to the
// power of the creature this trigger carries, as it last stood, to
// the target chosen when the trigger went on the stack — plus three
// Treasures either way, since they are not conditional on the damage
// landing.
func b29ZiatoraFling(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	power := 0
	if sacrificed := ctx.PayloadCards(); len(sacrificed) > 0 {
		power = B29PowerAsItLastStood(g, sacrificed[0])
	}
	if ts := ctx.LegalTargets(); len(ts) > 0 {
		if err := (DealDamage{Source: item.SourceCardID, Target: ts[0].ID, Amount: power}).Apply(ctx); err != nil {
			return err
		}
	}
	return CreateToken{Controller: item.Controller, Template: TreasureToken(), N: 3}.Apply(ctx)
}

// b29SacrificeChosenTokenThenAcorn is Chitterspitter's upkeep body:
// "you may sacrifice a token. If you do, put an acorn counter on this
// artifact". The token is chosen as the trigger resolves (maySacrificeOne),
// and the counter follows only a token that really went, and only while
// the Chitterspitter is still in play.
func B29SacrificeChosenTokenThenAcorn(g *game.Game, item *game.StackItem) error {
	return MaySacrificeOne(g, item, "Chitterspitter — sacrifice a token to put an acorn counter on it?", IsTokenPredicate(), false, chitterspitterAcorn)
}

// chitterspitterAcorn is the acorn counter once a token has really gone,
// keyed (#4290): only while the Chitterspitter is still in play.
var chitterspitterAcorn = RegisterSacrificedOne("prompt-run/chitterspitter-acorn", func(ctx *Context, _ uuid.UUID) error {
	if !OnBattlefield(ctx.Game, ctx.Source()) {
		return nil
	}
	return AddCounter{Target: ctx.Source(), Kind: "acorn", N: 1}.Apply(ctx)
})

// b29FoodForSacrificedCreature is Witch's Oven's activation: one
// Food, or two if the creature sacrificed to pay had toughness 4 or
// greater as it last stood — post-layer toughness with its counters
// (b29LastKnownToughnessOffBattlefield).
func B29FoodForSacrificedCreature(g *game.Game, item *game.StackItem) error {
	n := 1
	if sacrificed, ok := B17PermanentSacrificedToPay(g, item); ok && B29LastKnownToughnessOffBattlefield(g, sacrificed) >= 4 {
		n = 2
	}
	return CreateToken{Controller: item.Controller, Template: FoodToken(), N: n}.Apply(NewContext(g, item))
}

// b29TargetOpponentSacrificesACreatureThenWizard is Cornered by
// Black Mages: the chosen opponent picks a creature of theirs to
// sacrifice (their prompt, not a target — hexproof is irrelevant),
// and the caster gets the Wizard.
//
// In the printed order since #1019. The token used to be created on
// the line after the prompt went up, so it arrived while the opponent
// was still choosing — the clause is about a PLAYER and happens
// either way (ADR 0013 §5m item 5), but the ORDER is observable and
// the run's continuation is what makes it the printed one. A target
// with no creature is never asked and the Wizard still comes, which
// is the continuation running with nothing sacrificed.
func B29TargetOpponentSacrificesACreatureThenWizard(_ *game.StackItem, ctx *Context) error {
	var victims []uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			victims = append(victims, t.ID)
			break
		}
	}
	return ctx.PlayersSacrificeThen(victims,
		SacrificeSpec("a creature", Creature()),
		"Cornered by Black Mages — sacrifice a creature",
		corneredByBlackMagesWizard, ctx.RunData(nil))
}

// corneredByBlackMagesWizard is the Wizard once the sacrifice has landed,
// keyed (#4290).
var corneredByBlackMagesWizard = RunThen("prompt-run/cornered-by-black-mages-wizard", func(ctx *Context, _ game.RunDone) error {
	return CreateToken{Controller: ctx.Controller(), Template: NoncreatureCastWizardToken(), N: 1}.Apply(ctx)
})

// b29TapAllCreaturesControlledBy taps every untapped creature
// `player` controls — Naya Charm's third mode. Snapshot then tap, so
// the tap events don't disturb the walk.
func B29TapAllCreaturesControlledBy(ctx *Context, player uuid.UUID) error {
	var ids []uuid.UUID
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller == player && c.IsCreature() && !c.Tapped {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := (TapTarget{Target: id}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}
