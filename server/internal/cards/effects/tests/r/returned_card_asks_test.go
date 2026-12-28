package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A card returned to the battlefield may ask something as it enters (a Clone
// what to copy, CR 614.12a; a shockland for 2 life), so it isn't there yet on
// the next line of the effect that returned it. What the effect then does with
// it has to wait for the answer.

func returnedAskOracle(t *testing.T, name string) string {
	t.Helper()
	for s := range effects.Each() {
		if s.Name == name {
			return s.OracleID
		}
	}
	t.Fatalf("no card %q", name)
	return ""
}

// returnedAsk is one table: `card` is the creature card an effect of `src`
// returns, and it is a Clone when `asks`.
type returnedAsk struct {
	t       *testing.T
	g       *game.Game
	me, opp *game.Player
	asks    bool
	card    uuid.UUID
	src     uuid.UUID
	giant   uuid.UUID // what the Clone copies
	other   uuid.UUID // a second card of the case's own
}

// newCard is the returned card: legendary, black, an artifact and of mana
// value 2, so that every card here may return it.
func (r *returnedAsk) newCard(owner *game.Player) game.Card {
	c := game.Card{
		InstanceID: uuid.New(), Name: "Plain", TypeLine: "Legendary Artifact Creature — Shapeshifter",
		ManaCost: "{1}{B}", Colors: []string{"B"}, Power: 2, Toughness: 2, Owner: owner.ID, Controller: owner.ID,
	}
	if r.asks {
		c.Name, c.OracleID = "Clone", effectstest.OracleClone
	}
	r.card = c.InstanceID
	return c
}

func (r *returnedAsk) inGraveyard(owner *game.Player) { owner.Graveyard.PushTop(r.newCard(owner)) }

func (r *returnedAsk) inPlay(owner *game.Player) {
	effectstest.PushBattlefieldCardWithTimestamp(r.g, r.newCard(owner))
}

func (r *returnedAsk) source(name, typeLine string) {
	r.src = effectstest.PushCatalogPermanent(r.g, r.me.ID, name, typeLine, returnedAskOracle(r.t, name), false)
}

func (r *returnedAsk) addGiant() {
	r.giant = effectstest.B12Creature(r.g, r.opp.ID, "Giant", "Creature — Giant", 5, 5)
}

func (r *returnedAsk) pass() { effectstest.PassPriorityAroundTable(r.t, r.g) }

func (r *returnedAsk) activate(params game.ActivateAbilityParams) {
	r.t.Helper()
	params.Strict = true
	params.Targets = effectstest.CardRefs(r.card)
	if err := r.g.ActivateCatalogAbility(r.me.ID, r.src, 0, params); err != nil {
		r.t.Fatalf("activate: %v", err)
	}
}

// damageAndKill has `by` deal damage to the card, which then dies.
func (r *returnedAsk) damageAndKill(by uuid.UUID) {
	r.t.Helper()
	effectstest.DealDamageTo(r.t, r.g, by, r.card, 1)
	effectstest.KillCreature(r.t, r.g, r.opp.ID, r.card)
	r.g.RunStateChecksForTest()
}

func (r *returnedAsk) wantHaste() {
	r.t.Helper()
	if !effectstest.HasEffectiveKeyword(r.t, r.g, r.card, "haste") {
		r.t.Error("the returned creature has no haste")
	}
}

// wantZone checks where the card is, for the reason given.
func (r *returnedAsk) wantZone(want game.ZoneKind, why string) {
	r.t.Helper()
	if got := effectstest.ZoneOf(r.g, r.card); got != want {
		r.t.Errorf("%s: the returned card is in %v, want %v", why, got, want)
	}
}

func (r *returnedAsk) wantExiledInsteadOfDying() {
	r.t.Helper()
	effectstest.KillCreature(r.t, r.g, r.me.ID, r.card)
	r.wantZone(game.ZoneExile, "it would leave the battlefield")
}

func (r *returnedAsk) wantAtEndStep(want game.ZoneKind) {
	r.t.Helper()
	effectstest.AdvanceToEndStep(r.t, r.g)
	r.pass()
	r.wantZone(want, "after the end step")
}

func (r *returnedAsk) wantOneDelayedTrigger() {
	r.t.Helper()
	if n := len(r.g.DelayedTriggers); n != 1 {
		r.t.Errorf("%d delayed triggers wait for the end step, want 1", n)
	}
}

type returnedAskCase struct {
	name string
	// scheme is set for a card that is one.
	scheme *effectstest.SchemeFixture
	// start plays the card until its return is about to resolve.
	start func(*returnedAsk)
	// check is the rest of the card, with the creature back.
	check func(*returnedAsk)
}

var returnedAskCases = []returnedAskCase{
	{
		name: "Spirit-Sister's Call",
		start: func(r *returnedAsk) {
			r.source("Spirit-Sister's Call", "Enchantment")
			fodder := effectstest.PushVanillaCreature(r.g, r.me.ID, "Fodder", 1, 1)
			r.inGraveyard(r.me)
			effectstest.AdvanceToEndStepOf(r.t, r.g, r.me.Seat)
			effectstest.PickTriggerTarget(r.t, r.g, r.me.ID, r.card)
			r.pass()
			effectstest.AnswerOwnPermanents(r.t, r.g, r.me.ID, fodder)
		},
		check: (*returnedAsk).wantExiledInsteadOfDying,
	},
	{
		name: "Geth, Thane of Contracts",
		start: func(r *returnedAsk) {
			r.source("Geth, Thane of Contracts", "Legendary Creature — Phyrexian Zombie")
			r.inGraveyard(r.me)
			effectstest.AdvanceToMain(r.t, r.g)
			effectstest.FloatMana(r.t, r.g, r.me, "{C}{B}{B}")
			r.activate(game.ActivateAbilityParams{})
		},
		check: (*returnedAsk).wantExiledInsteadOfDying,
	},
	{
		name: "Moira and Teshar",
		start: func(r *returnedAsk) {
			r.source("Moira and Teshar", "Legendary Creature — Phyrexian Spirit Bird")
			r.inGraveyard(r.me)
			effectstest.CastCatalogSpell(r.t, r.g, "Historic Thing", "Artifact", "", nil)
			effectstest.AnswerPickTarget(r.t, r.g, r.card)
		},
		check: func(r *returnedAsk) {
			r.wantHaste()
			r.wantOneDelayedTrigger()
			r.wantExiledInsteadOfDying()
		},
	},
	{
		name: "Kheru Lich Lord",
		start: func(r *returnedAsk) {
			r.source("Kheru Lich Lord", "Creature — Zombie Wizard")
			r.inGraveyard(r.me)
			effectstest.AdvanceToUpkeepOfSeat(r.t, r.g, r.me.Seat)
			effectstest.PassPriorityUntilChoice(r.t, r.g)
			effectstest.FloatForTest(r.g, r.me, "BBB")
			effectstest.AnswerPayUnless(r.t, r.g, r.me.ID, true)
		},
		check: func(r *returnedAsk) {
			r.wantHaste()
			r.wantOneDelayedTrigger()
			r.wantExiledInsteadOfDying()
		},
	},
	{
		name: "Dreams of the Dead",
		start: func(r *returnedAsk) {
			r.source("Dreams of the Dead", "Enchantment")
			r.inGraveyard(r.me)
			effectstest.AdvanceToMain(r.t, r.g)
			effectstest.B06AddMana(r.me, "U", "U")
			r.activate(game.ActivateAbilityParams{})
		},
		check: func(r *returnedAsk) {
			if n := game.CumulativeUpkeepInstances(effectstest.GaLayered(r.t, r.g, r.card)); n != 1 {
				r.t.Errorf("%d instances of cumulative upkeep, want 1", n)
			}
			r.wantExiledInsteadOfDying()
		},
	},
	{
		name: "Puppeteer Clique",
		start: func(r *returnedAsk) {
			r.inGraveyard(r.opp)
			effectstest.EnterCard(r.t, r.g, r.me.ID, game.Card{Name: "Puppeteer Clique", TypeLine: "Creature — Faerie Wizard",
				OracleID: returnedAskOracle(r.t, "Puppeteer Clique"), Power: 3, Toughness: 2})
			effectstest.B04WaitForPick(r.t, r.g, r.me.ID)
			effectstest.PickCard(r.t, r.g, r.me.ID, r.card)
		},
		check: func(r *returnedAsk) {
			r.wantHaste()
			r.wantAtEndStep(game.ZoneExile)
		},
	},
	{
		name: "Haunted House",
		start: func(r *returnedAsk) {
			r.inGraveyard(r.me)
			effectstest.AdvanceToMain(r.t, r.g)
			effectstest.PushAttraction(r.g, r.me.ID, "Haunted House", returnedAskOracle(r.t, "Haunted House"), effectstest.EveryNumber...)
			effectstest.RollToVisit(r.t, r.g, r.me.ID)
			effectstest.PickCard(r.t, r.g, r.me.ID, r.card)
		},
		check: func(r *returnedAsk) {
			r.wantHaste()
			r.wantAtEndStep(game.ZoneExile)
		},
	},
	{
		name: "Entering",
		start: func(r *returnedAsk) {
			r.inGraveyard(r.opp)
			effectstest.AdvanceToMain(r.t, r.g)
			c := game.Card{
				InstanceID: uuid.New(), OracleID: returnedAskOracle(r.t, "Breaking"), Layout: game.LayoutSplit,
				Owner: r.me.ID, Controller: r.me.ID,
				Faces: []game.Face{
					{Name: "Breaking", TypeLine: "Sorcery", ManaCost: "{U}{B}"},
					{Name: "Entering", TypeLine: "Sorcery", ManaCost: "{4}{B}{R}"},
				},
			}
			c.SettleImported()
			r.me.Hand.PushTop(c)
			if err := r.g.CastSpell(r.me.ID, c.InstanceID, game.CastSpellParams{Face: 1}); err != nil {
				r.t.Fatalf("cast: %v", err)
			}
			r.pass()
			effectstest.AnswerChooseCards(r.t, r.g, r.me.ID, r.card)
		},
		check: (*returnedAsk).wantHaste,
	},
	{
		name: "Scrap Welder",
		start: func(r *returnedAsk) {
			r.source("Scrap Welder", "Creature — Goblin Artificer")
			rock := effectstest.PushBattlefieldCardWithTimestamp(r.g, game.Card{
				InstanceID: uuid.New(), Name: "Four Rock", TypeLine: "Artifact", ManaCost: "{4}", Owner: r.me.ID, Controller: r.me.ID,
			})
			r.inGraveyard(r.me)
			effectstest.AdvanceToMain(r.t, r.g)
			r.activate(game.ActivateAbilityParams{XValue: 4, SacrificeIDs: []uuid.UUID{rock}})
		},
		check: (*returnedAsk).wantHaste,
	},
	{
		name: "Lukka, Wayward Bonder",
		start: func(r *returnedAsk) {
			r.src = effectstest.PushBattlefieldCardWithTimestamp(r.g, game.Card{
				InstanceID: uuid.New(), Name: "Lukka, Wayward Bonder", TypeLine: "Legendary Planeswalker — Lukka",
				OracleID: returnedAskOracle(r.t, "Lukka, Wayward Bonder"), Owner: r.me.ID, Controller: r.me.ID,
				Counters: map[string]int{game.CounterLoyalty: 5},
			})
			r.inGraveyard(r.me)
			effectstest.AdvanceToMain(r.t, r.g)
			if err := effectstest.ActivateOn(r.t, r.g, r.me.ID, r.src, 1, r.card); err != nil {
				r.t.Fatalf("-2: %v", err)
			}
		},
		check: func(r *returnedAsk) {
			r.wantHaste()
			effectstest.AdvanceToUpkeepOfSeat(r.t, r.g, r.me.Seat)
			r.pass()
			r.wantZone(game.ZoneExile, "at my next upkeep")
		},
	},
	{
		name: "Apprentice Necromancer",
		start: func(r *returnedAsk) {
			r.source("Apprentice Necromancer", "Creature — Zombie Wizard")
			r.inGraveyard(r.me)
			effectstest.AdvanceToMain(r.t, r.g)
			effectstest.FloatMana(r.t, r.g, r.me, "{B}")
			r.activate(game.ActivateAbilityParams{})
		},
		check: func(r *returnedAsk) {
			r.wantHaste()
			r.wantAtEndStep(game.ZoneGraveyard)
		},
	},
	{
		name: "Come Back Wrong",
		start: func(r *returnedAsk) {
			r.inPlay(r.opp)
			effectstest.CastCatalogSpell(r.t, r.g, "Come Back Wrong", "Sorcery", returnedAskOracle(r.t, "Come Back Wrong"), effectstest.CardRefs(r.card))
		},
		check: func(r *returnedAsk) { r.wantAtEndStep(game.ZoneGraveyard) },
	},
	{
		name: "Carnage, Crimson Chaos",
		start: func(r *returnedAsk) {
			r.inGraveyard(r.me)
			effectstest.CastHoldCreature(r.t, r.g, "Carnage, Crimson Chaos", "Legendary Creature — Symbiote Villain",
				returnedAskOracle(r.t, "Carnage, Crimson Chaos"), 4, 3)
			effectstest.PickCard(r.t, r.g, r.me.ID, r.card)
		},
		check: func(r *returnedAsk) {
			r.g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(r.g, r.card).SummonedThisTurn = false })
			effectstest.AdvanceTo(r.t, r.g, game.StepDeclareAttackers)
			if err := r.g.PassPriority(); err == nil {
				r.t.Error("the returned creature was let off attacking")
			}
		},
	},
	{
		name: "The Night of the Doctor",
		start: func(r *returnedAsk) {
			effectstest.CastCatalogSpell(r.t, r.g, "The Night of the Doctor", "Enchantment — Saga", returnedAskOracle(r.t, "The Night of the Doctor"), nil)
			r.pass()
			r.addGiant() // chapter I destroyed the first
			r.inGraveyard(r.me)
			effectstest.AdvanceToPrecombatMainOf(r.t, r.g, r.me.Seat)
			r.pass()
			effectstest.HobAnswerTargets(r.t, r.g, r.me.ID, r.card)
		},
		check: func(r *returnedAsk) {
			effectstest.AnswerOptionPick(r.t, r.g, r.me.ID, 2)
			if n := effectstest.CounterCount(r.g, r.card, game.CounterLifelink); n != 1 {
				r.t.Errorf("%d lifelink counters, want 1", n)
			}
		},
	},
	{
		name: "Diabolic Servitude",
		start: func(r *returnedAsk) {
			r.inGraveyard(r.me)
			r.src = effectstest.CastHoldCreature(r.t, r.g, "Diabolic Servitude", "Enchantment", returnedAskOracle(r.t, "Diabolic Servitude"), 0, 0)
			effectstest.AnswerPickTargetIfOpen(r.t, r.g, r.card)
		},
		check: func(r *returnedAsk) {
			effectstest.KillCreature(r.t, r.g, r.me.ID, r.card)
			r.pass()
			r.wantZone(game.ZoneExile, "it died")
			if !r.me.Hand.Contains(r.src) {
				r.t.Error("the Servitude did not return to hand")
			}
		},
	},
	{
		name: "Havengul Mystery",
		start: func(r *returnedAsk) {
			effectstest.AdvanceToMain(r.t, r.g)
			r.src = effectstest.PushBattlefieldCardWithTimestamp(r.g, game.Card{
				InstanceID: uuid.New(), Name: "Havengul Laboratory", OracleID: returnedAskOracle(r.t, "Havengul Laboratory"),
				Layout: game.LayoutTransform, Owner: r.me.ID, Controller: r.me.ID,
				Faces: []game.Face{
					{Name: "Havengul Laboratory", TypeLine: "Legendary Land"},
					{Name: "Havengul Mystery", TypeLine: "Legendary Land"},
				},
			})
			r.inGraveyard(r.me)
			for range 3 {
				clue := effectstest.BlbB1Push(r.g, r.me.ID, "Clue", "Token Artifact — Clue", "", 0, 0)
				if err := r.g.SacrificePermanent(r.me.ID, clue); err != nil {
					r.t.Fatalf("sacrifice Clue: %v", err)
				}
			}
			effectstest.AdvanceTo(r.t, r.g, game.StepEnd)
			r.pass()
			effectstest.CloudDeckPickTargets(r.t, r.g, r.me.ID, r.card)
		},
		check: func(r *returnedAsk) {
			if err := r.g.SacrificePermanent(r.me.ID, r.card); err != nil {
				r.t.Fatalf("sacrifice: %v", err)
			}
			r.pass()
			if c, _ := r.g.LookupCardForEffect(r.src); c.Name != "Havengul Laboratory" {
				r.t.Errorf("the creature left and the land is still %q", c.Name)
			}
		},
	},
	{
		name: "Krovikan Vampire",
		start: func(r *returnedAsk) {
			r.source("Krovikan Vampire", "Creature — Vampire")
			r.inPlay(r.opp)
			effectstest.AdvanceToMain(r.t, r.g)
			r.damageAndKill(r.src)
			effectstest.AdvanceTo(r.t, r.g, game.StepEnd)
		},
		check: func(r *returnedAsk) {
			effectstest.KillCreature(r.t, r.g, r.me.ID, r.src)
			r.pass()
			r.wantZone(game.ZoneGraveyard, "the Vampire was lost")
		},
	},
	{
		name: "Seraph",
		start: func(r *returnedAsk) {
			r.source("Seraph", "Creature — Angel")
			r.inPlay(r.opp)
			effectstest.AdvanceToMain(r.t, r.g)
			r.damageAndKill(r.src)
			r.pass()
			effectstest.AdvanceTo(r.t, r.g, game.StepEnd)
		},
		check: func(r *returnedAsk) {
			effectstest.KillCreature(r.t, r.g, r.me.ID, r.src)
			r.pass()
			r.wantZone(game.ZoneGraveyard, "Seraph was lost")
		},
	},
	{
		name: "Scythe of the Wretched",
		start: func(r *returnedAsk) {
			r.source("Scythe of the Wretched", "Artifact — Equipment")
			bear := effectstest.B12Creature(r.g, r.me.ID, "Bear", "Creature — Bear", 2, 2)
			r.inPlay(r.opp)
			effectstest.AdvanceToMain(r.t, r.g)
			if err := effectstest.StrictEquip(r.t, r.g, r.me.ID, r.src, bear, "{C}{C}{C}{C}"); err != nil {
				r.t.Fatalf("equip: %v", err)
			}
			r.pass()
			r.damageAndKill(bear)
		},
		check: func(r *returnedAsk) {
			if !effectstest.AttachedTo(r.t, r.g, r.src, r.card) {
				r.t.Error("the Scythe is not attached to the returned creature")
			}
		},
	},
	{
		name: "Grave Betrayal",
		start: func(r *returnedAsk) {
			r.source("Grave Betrayal", "Enchantment")
			r.inPlay(r.opp)
			effectstest.AdvanceToMain(r.t, r.g)
			effectstest.KillCreature(r.t, r.g, r.opp.ID, r.card)
			r.pass()
			effectstest.AdvanceTo(r.t, r.g, game.StepEnd)
		},
		check: func(r *returnedAsk) {
			if n := effectstest.CounterCount(r.g, r.card, game.CounterPlusOne); n != 1 {
				r.t.Errorf("%d +1/+1 counters, want 1", n)
			}
			if !effectstest.ContainsString(effectstest.EffectiveSubtypes(r.t, r.g, r.card), "Zombie") {
				r.t.Error("the returned creature is not a Zombie")
			}
		},
	},
	{
		name: "Gift of Immortality",
		start: func(r *returnedAsk) {
			r.inPlay(r.me)
			r.src = effectstest.AuraCast(r.t, r.g, "Gift of Immortality", returnedAskOracle(r.t, "Gift of Immortality"), r.card)
			effectstest.KillCreature(r.t, r.g, r.me.ID, r.card)
		},
		check: func(r *returnedAsk) {
			effectstest.AdvanceToEndStep(r.t, r.g)
			r.pass()
			if host := effectstest.AttachmentHostOf(r.t, r.g, r.src); host.ID != r.card {
				r.t.Errorf("the Aura is attached to %+v, want the returned creature", host)
			}
		},
	},
	{
		name: "Rakdos Joins Up",
		start: func(r *returnedAsk) {
			r.inGraveyard(r.me)
			effectstest.CastCatalogSpell(r.t, r.g, "Rakdos Joins Up", "Legendary Enchantment", returnedAskOracle(r.t, "Rakdos Joins Up"), nil)
			effectstest.B04WaitForPick(r.t, r.g, r.me.ID)
			effectstest.PickCard(r.t, r.g, r.me.ID, r.card)
		},
		check: func(r *returnedAsk) {
			if n := effectstest.CounterCount(r.g, r.card, game.CounterPlusOne); n != 2 {
				r.t.Errorf("%d +1/+1 counters, want 2", n)
			}
		},
	},
	{
		name: "Jailbreak",
		start: func(r *returnedAsk) {
			r.inGraveyard(r.opp)
			r.other = effectstest.PushGraveyardPermanent(r.me, "Cheap Rock", "Artifact", "{1}")
			effectstest.CastCatalogSpell(r.t, r.g, "Jailbreak", "Sorcery", returnedAskOracle(r.t, "Jailbreak"), effectstest.CardRefs(r.card))
		},
		check: func(r *returnedAsk) {
			effectstest.PickCard(r.t, r.g, r.me.ID, r.other)
			r.pass()
			if !r.g.Battlefield.Contains(r.other) {
				r.t.Error("my card did not return")
			}
		},
	},
	{
		name:   "The Dead Shall Serve",
		scheme: &effectstest.SchemeFixture{Name: "The Dead Shall Serve"},
		start: func(r *returnedAsk) {
			r.inGraveyard(r.opp)
			effectstest.AdvanceToMain(r.t, r.g)
			effectstest.HobAnswerTargets(r.t, r.g, r.me.ID, r.card)
		},
		check: func(r *returnedAsk) {
			for _, req := range effectstest.LayeredCard(r.t, r.g, r.card).Effective().AttackRequirements {
				if req.MustAttack == r.opp.ID {
					return
				}
			}
			r.t.Error("the returned creature need not attack its owner")
		},
	},
	{
		name:   "My Undead Horde Awakens",
		scheme: &effectstest.SchemeFixture{Name: "My Undead Horde Awakens", Ongoing: true},
		start: func(r *returnedAsk) {
			r.inGraveyard(r.opp)
			effectstest.AdvanceToMain(r.t, r.g)
			r.pass()
			effectstest.AdvanceToEndStep(r.t, r.g)
			r.pass()
			effectstest.AnswerTriggerTargets(r.t, r.g, r.me.ID, r.card)
			r.pass()
			effectstest.AnswerMayChoice(r.t, r.g, r.me.ID, true)
		},
		check: func(r *returnedAsk) {
			effectstest.KillCreature(r.t, r.g, r.opp.ID, r.card)
			r.pass()
			r.g.RunStateChecksForTest()
			if effectstest.SchemeFaceUp(r.g, r.me, returnedAskOracle(r.t, "My Undead Horde Awakens")) {
				r.t.Error("the creature died and the scheme was not abandoned")
			}
		},
	},
}

func newReturnedAsk(t *testing.T, tc returnedAskCase, asks bool) *returnedAsk {
	t.Helper()
	r := &returnedAsk{t: t, asks: asks}
	if tc.scheme != nil {
		fx := *tc.scheme
		fx.Oracle = returnedAskOracle(t, fx.Name)
		r.g, r.me = effectstest.NewSchemeGame(t, fx)
	} else {
		r.g = effectstest.NewCatalogGame(t)
		r.me = r.g.Seats[r.g.Turn.ActiveSeat]
	}
	r.opp = r.g.Seats[(r.me.Seat+1)%len(r.g.Seats)]
	r.addGiant()
	return r
}

// settle finishes the return, answering the Clone's question.
func (r *returnedAsk) settle() {
	r.t.Helper()
	r.pass()
	if r.asks {
		effectstest.AnswerCloneCopy(r.t, r.g, r.giant)
		r.pass()
	}
	if !r.g.Battlefield.Contains(r.card) {
		// From exile it is a new object with a new ID (CR 400.7).
		for _, c := range r.g.Battlefield.Cards {
			if c.Owner == r.me.ID && (c.Name == "Plain" || c.Name == "Giant") {
				r.card = c.InstanceID
			}
		}
	}
	if !r.g.Battlefield.Contains(r.card) {
		r.t.Fatalf("the card did not return: %+v", r.g.PendingChoices)
	}
	if r.asks {
		if c, _ := r.g.LookupCardForEffect(r.card); c.Name != "Giant" {
			r.t.Fatalf("the returned Clone is %q, want a copy of the Giant", c.Name)
		}
	}
}

func TestReturnedCardThatAsksAsItEntersStillGetsTheRest(t *testing.T) {
	for _, tc := range returnedAskCases {
		for _, kind := range []struct {
			name string
			asks bool
		}{{"a Clone", true}, {"a creature that asks nothing", false}} {
			t.Run(tc.name+" returns "+kind.name, func(t *testing.T) {
				r := newReturnedAsk(t, tc, kind.asks)
				tc.start(r)
				r.settle()
				tc.check(r)
			})
		}
		// Grafdigger's Cage: the card can't enter and stays where it is.
		t.Run(tc.name+" returns nothing under a Cage", func(t *testing.T) {
			r := newReturnedAsk(t, tc, true)
			effectstest.PushCatalogPermanent(r.g, r.opp.ID, "Grafdigger's Cage", "Artifact", effectstest.GrafdiggersCageOracle, false)
			tc.start(r)
			r.pass()
			r.wantZone(game.ZoneGraveyard, "the Cage is in play")
			if n := len(r.g.PendingChoices); n != 0 {
				t.Errorf("%d questions are open, want none: %+v", n, r.g.PendingChoices[0])
			}
			if n := len(r.g.DelayedTriggers); n != 0 {
				t.Errorf("%d delayed triggers wait for a card that never entered", n)
			}
		})
	}
}

// Cauldron Dance goes on after the returned creature, whether or not it asked
// or entered: the creature card from hand is put after it.
func TestCauldronDanceWaitsForTheReturnedCard(t *testing.T) {
	for _, tc := range []struct {
		name        string
		asks, caged bool
	}{{"a Clone", true, false}, {"a creature that asks nothing", false, false}, {"nothing, under a Cage", true, true}} {
		t.Run(tc.name, func(t *testing.T) {
			r := newReturnedAsk(t, returnedAskCase{}, tc.asks)
			if tc.caged {
				effectstest.PushCatalogPermanent(r.g, r.opp.ID, "Grafdigger's Cage", "Artifact", effectstest.GrafdiggersCageOracle, false)
			}
			r.inGraveyard(r.me)
			ogre := effectstest.HandCard(r.me, "Hand Ogre", "Creature — Ogre")
			effectstest.AdvanceTo(t, r.g, game.StepBeginCombat)
			dance := game.Card{InstanceID: uuid.New(), Name: "Cauldron Dance", TypeLine: "Instant",
				OracleID: returnedAskOracle(t, "Cauldron Dance"), Owner: r.me.ID, Controller: r.me.ID}
			r.me.Hand.PushTop(dance)
			if err := r.g.CastSpell(r.me.ID, dance.InstanceID, game.CastSpellParams{Targets: effectstest.CardRefs(r.card)}); err != nil {
				t.Fatalf("cast: %v", err)
			}
			if tc.caged {
				r.pass()
				r.wantZone(game.ZoneGraveyard, "the Cage is in play")
			} else {
				r.settle()
				r.wantHaste()
			}
			effectstest.AnswerChooseCards(t, r.g, r.me.ID, ogre)
			r.pass()
			if !r.g.Battlefield.Contains(ogre) {
				t.Error("the creature card from hand was not put onto the battlefield")
			}
			if tc.caged {
				return
			}
			effectstest.AdvanceToEndStep(t, r.g)
			r.pass()
			r.wantZone(game.ZoneHand, "after the end step")
		})
	}
}

// Realmbreaker, the Invasion Tree takes a shockland, which asks for 2 life.
func TestRealmbreakerExilesATakenShocklandInsteadOfLettingItLeave(t *testing.T) {
	for _, asks := range []bool{true, false} {
		r := newReturnedAsk(t, returnedAskCase{}, false)
		r.source("Realmbreaker, the Invasion Tree", "Legendary Artifact")
		land := effectstest.BasicShockland()
		if !asks {
			land = game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"}
		}
		r.card = effectstest.PushGraveyardMaterial(r.opp, land)
		effectstest.AdvanceToMain(t, r.g)
		effectstest.FloatMana(t, r.g, r.me, "{C}{C}")
		if err := r.g.ActivateCatalogAbility(r.me.ID, r.src, 0, game.ActivateAbilityParams{
			Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: r.opp.ID}},
		}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		r.pass()
		effectstest.AnswerChooseCards(t, r.g, r.me.ID, r.card)
		if asks {
			effectstest.AnswerEntryPayLife(t, r.g, r.me.ID, true)
		}
		r.pass()
		r.wantZone(game.ZoneBattlefield, "taken")
		effectstest.B25Destroy(r.g, r.card)
		r.wantZone(game.ZoneExile, "destroyed")
	}
}

// Vengeful Regrowth counts the lands that entered once the last shockland has
// been answered for.
func TestVengefulRegrowthMakesAPlantWarriorForEachShockland(t *testing.T) {
	r := newReturnedAsk(t, returnedAskCase{}, false)
	lands := []uuid.UUID{
		effectstest.PushGraveyardMaterial(r.me, effectstest.BasicShockland()),
		effectstest.PushGraveyardMaterial(r.me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}),
		effectstest.PushGraveyardMaterial(r.me, effectstest.BasicShockland()),
	}
	effectstest.CastCatalogSpell(t, r.g, "Vengeful Regrowth", "Sorcery", returnedAskOracle(t, "Vengeful Regrowth"), effectstest.CardRefs(lands...))
	r.pass()
	asked := 0
	for ; asked < 5 && effectstest.EntryPayLifeChoiceFor(r.g, r.me.ID) != nil; asked++ {
		effectstest.AnswerEntryPayLife(t, r.g, r.me.ID, asked == 0)
	}
	r.pass()
	if asked != 2 {
		t.Errorf("%d shocklands asked for life, want 2", asked)
	}
	for _, id := range lands {
		if c, ok := effectstest.BattlefieldCard(r.g, id); !ok || !c.Tapped {
			t.Errorf("land %s: on the battlefield %v, tapped %v, want both", id, ok, c.Tapped)
		}
	}
	if n := effectstest.TokensNamedControlledBy(r.g, "Plant Warrior", r.me.ID); n != 3 {
		t.Errorf("%d Plant Warriors, want 3", n)
	}
}
