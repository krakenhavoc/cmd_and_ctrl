package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// life_payments_test.go — "unless they pay N life" asked as an effect
// resolves (#9746, #9747, #9748): the option is offered only to a player who
// can pay it (CR 119.4, 119.8), is a payment (CR 119.4), and one that fails
// leaves the "unless" to happen.

const (
	lifePayVectisOracle     = "1ed63322-f877-4f1c-90bd-e1adb3668d6d"
	lifePayBloodClockOracle = "ef987ddb-25f6-4895-8f83-045254745ea4"
	lifePayFontOracle       = "ab44c6fe-6a66-42f0-9e75-8b25641e1f13"
	lifePayParnesseOracle   = "c6040e8d-dac3-4bed-8d1d-d7d44aa10c86"
	lifePayLordOracle       = "11cc638c-b1c5-4b73-8eac-00cac6ae32b6"
	lifePayPrinceOracle     = "e7f3b4bb-ebf5-4e59-8f0b-aa26f78e9edc"
	lifePayBargainOracle    = "444dea65-9be7-4b64-afd1-eebe44b285be"
	lifePayVaultOracle      = "3f8e7a45-4c6e-4ee6-93d0-b7de9715ec97"
)

// lifePayEmperion locks owner's life total ("Your life total can't change").
func lifePayEmperion(g *game.Game, owner uuid.UUID) {
	effectstest.PushCatalogPermanent(g, owner, "Platinum Emperion", "Artifact Creature — Golem", effectstest.PlatinumEmperionOracle, false)
}

func lifePayFont(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.PushCatalogPermanent(g, owner, "Font of Agonies", "Enchantment", lifePayFontOracle, false)
}

// lifePayOption is the index of the option priced at `life`, or -1 when no
// open question offers it.
func lifePayOption(g *game.Game, chooser uuid.UUID, life int) int {
	if pick := effectstest.LatestOptionPickFor(g, chooser); pick != nil {
		for i, o := range pick.PickOptions {
			if o.LifeCost == life {
				return i
			}
		}
	}
	return -1
}

// lifePayCase is one card's "unless <payer> pays <life> life", stopped where
// the question is open. penalty reports whether the "unless" happened,
// answering the pick it asks for.
type lifePayCase struct {
	name string
	life int
	// ask puts the question to the payer. setup runs before anything that
	// could ask it.
	ask func(t *testing.T, setup func(*game.Game, *game.Player)) (g *game.Game, payer *game.Player, penalty func() bool)
}

func lifePayCases() []lifePayCase {
	return []lifePayCase{
		{"Vectis Dominator", 2, func(t *testing.T, setup func(*game.Game, *game.Player)) (*game.Game, *game.Player, func() bool) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			vectis := effectstest.PushCatalogPermanent(g, me.ID, "Vectis Dominator", "Artifact Creature — Human Wizard", lifePayVectisOracle, false)
			bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
			setup(g, opp)
			if err := g.ActivateCatalogAbility(me.ID, vectis, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear), Strict: true}); err != nil {
				t.Fatal(err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			return g, opp, func() bool { return effectstest.B16Tapped(t, g, bear) }
		}},
		{"Blood Clock", 2, func(t *testing.T, setup func(*game.Game, *game.Player)) (*game.Game, *game.Player, func() bool) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.PushCatalogPermanent(g, g.Seats[1].ID, "Blood Clock", "Artifact", lifePayBloodClockOracle, false)
			effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
			setup(g, me)
			g.Turn.Step = game.StepUntap
			effectstest.AdvanceTo(t, g, game.StepUpkeep)
			effectstest.PassPriorityAroundTable(t, g)
			// The penalty is a pick of its own: which permanent goes back.
			return g, me, func() bool {
				return effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID) != nil
			}
		}},
		{"Indulgent Tormentor", 3, func(t *testing.T, setup func(*game.Game, *game.Player)) (*game.Game, *game.Player, func() bool) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[1], g.Seats[2]
			effectstest.PushCatalogPermanent(g, me.ID, "Indulgent Tormentor", "Creature — Demon", effectstest.IndulgentTormentorOracle, false)
			setup(g, opp)
			effectstest.AdvanceToUpkeepOf(t, g, 1)
			effectstest.PickPlayer(t, g, me.ID, opp.ID)
			effectstest.PassPriorityAroundTable(t, g)
			hand := me.Hand.Size()
			return g, opp, func() bool {
				if pick := effectstest.LatestOptionPickFor(g, opp.ID); pick != nil {
					effectstest.AnswerOptionPick(t, g, opp.ID, 0)
				}
				return me.Hand.Size() == hand+1
			}
		}},
		{"Nazgûl Battle-Mace", 3, func(t *testing.T, setup func(*game.Game, *game.Player)) (*game.Game, *game.Player, func() bool) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			host := effectstest.PushAnnCatalogCreature(g, me.ID, "Knight", "", 3, 3)
			mace := effectstest.PushCatalogPermanent(g, me.ID, "Nazgûl Battle-Mace", "Artifact — Equipment", effectstest.NazgulBattleMaceOracle, false)
			g.WithWriteLock(func() {
				if err := g.AttachForEffect(mace, game.TargetRef{Kind: game.TargetCard, ID: host}); err != nil {
					t.Fatal(err)
				}
			})
			effectstest.AnnCard(t, g, host)
			swamp := effectstest.PushCatalogPermanent(g, opp.ID, "Swamp", "Basic Land — Swamp", "", false)
			setup(g, opp)
			if err := g.SacrificePermanent(opp.ID, swamp); err != nil {
				t.Fatal(err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			return g, opp, func() bool { return effectstest.CardsNamed(g, "Swamp", me.ID) == 1 }
		}},
		{"Prince of Thralls", 3, func(t *testing.T, setup func(*game.Game, *game.Player)) (*game.Game, *game.Player, func() bool) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			effectstest.B12Push(g, me.ID, "Prince of Thralls", "Creature — Demon", lifePayPrinceOracle, 7, 7)
			victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
			setup(g, opp)
			effectstest.KillCreature(t, g, opp.ID, victim)
			effectstest.PassPriorityAroundTable(t, g)
			return g, opp, func() bool {
				if effectstest.LatestOptionPickFor(g, opp.ID) != nil {
					effectstest.AnswerOptionPick(t, g, opp.ID, 0)
				}
				effectstest.PassPriorityAroundTable(t, g)
				return g.Battlefield.Contains(victim)
			}
		}},
	}
}

// Paying costs the life, stops the penalty, and is a payment: Font of
// Agonies ("Whenever you pay life, put that many blood counters on this
// enchantment") sees it.
func TestUnlessTheyPayLifeIsAPaymentOfLife(t *testing.T) {
	for _, tc := range lifePayCases() {
		t.Run(tc.name, func(t *testing.T) {
			var font uuid.UUID
			g, payer, penalty := tc.ask(t, func(g *game.Game, payer *game.Player) { font = lifePayFont(g, payer.ID) })
			opt := lifePayOption(g, payer.ID, tc.life)
			if opt < 0 {
				t.Fatalf("no option pays %d life", tc.life)
			}
			life := payer.Life
			effectstest.AnswerOptionPick(t, g, payer.ID, opt)
			effectstest.PassPriorityAroundTable(t, g)
			if payer.Life != life-tc.life {
				t.Errorf("life %d -> %d, want %d paid", life, payer.Life, tc.life)
			}
			if penalty() {
				t.Error("the life was paid and the penalty happened anyway")
			}
			if n := effectstest.CountersOn(g, font, "blood"); n != tc.life {
				t.Errorf("Font of Agonies has %d blood counters, want %d", n, tc.life)
			}
		})
	}
}

// CR 119.8: a player whose life total can't change can't pay life, so the
// option isn't there and the penalty happens.
func TestUnlessTheyPayLifeIsNotOfferedUnderALifeLock(t *testing.T) {
	for _, tc := range lifePayCases() {
		t.Run(tc.name, func(t *testing.T) {
			g, payer, penalty := tc.ask(t, func(g *game.Game, payer *game.Player) { lifePayEmperion(g, payer.ID) })
			if lifePayOption(g, payer.ID, tc.life) >= 0 {
				t.Fatalf("a player who can't pay life was offered %d", tc.life)
			}
			if !penalty() {
				t.Error("nobody paid and the penalty didn't happen")
			}
		})
	}
}

// A payment that can no longer be made when the answer arrives is no payment.
func TestUnlessTheyPayLifeFallsBackToThePenaltyWhenThePaymentFails(t *testing.T) {
	for _, tc := range lifePayCases() {
		t.Run(tc.name, func(t *testing.T) {
			g, payer, penalty := tc.ask(t, func(*game.Game, *game.Player) {})
			opt := lifePayOption(g, payer.ID, tc.life)
			if opt < 0 {
				t.Fatalf("no option pays %d life", tc.life)
			}
			lifePayEmperion(g, payer.ID)
			life := payer.Life
			effectstest.AnswerOptionPick(t, g, payer.ID, opt)
			if payer.Life != life {
				t.Errorf("life %d -> %d under a lock", life, payer.Life)
			}
			if !penalty() {
				t.Error("the payment failed and the penalty didn't happen")
			}
		})
	}
}

// CR 119.8, 614.17b, 702.21a: "Ward—Pay 3 life" against a player who can't
// lose life is not asked and counters.
func TestLifeWardCountersWithoutAPromptUnderALifeLock(t *testing.T) {
	for name, lock := range map[string]func(*game.Game, *game.Player){
		"Platinum Emperion":                 func(g *game.Game, p *game.Player) { lifePayEmperion(g, p.ID) },
		"players can't lose life this turn": func(g *game.Game, p *game.Player) { xrCantLose(t, g, p.ID) },
	} {
		t.Run(name, func(t *testing.T) {
			g, _, opp, witch := effectstest.WardTable(t, "Sedgemoor Witch", "Creature — Human Warlock", effectstest.SedgemoorWitchOracle)
			lock(g, opp)
			blade := effectstest.CastAtWardedCreature(t, g, opp, witch)
			if prompt := effectstest.PassUntilConfirmFor(t, g, opp.ID); prompt != nil {
				t.Fatalf("offered %q to a player who can't pay life", prompt.Reason)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if !g.Battlefield.Contains(witch) || !opp.Graveyard.Contains(blade) {
				t.Error("the ward was not paid and the spell was not countered")
			}
		})
	}
}

func TestLifeWardCountersWhenThePaymentFailsAtTheAnswer(t *testing.T) {
	g, _, opp, witch := effectstest.WardTable(t, "Sedgemoor Witch", "Creature — Human Warlock", effectstest.SedgemoorWitchOracle)
	blade := effectstest.CastAtWardedCreature(t, g, opp, witch)
	prompt := effectstest.PassUntilConfirmFor(t, g, opp.ID)
	if prompt == nil {
		t.Fatal("no ward prompt")
	}
	lifePayEmperion(g, opp.ID)
	if err := g.ResolveConfirm(prompt.ID, opp.ID, true); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(witch) || !opp.Graveyard.Contains(blade) {
		t.Error("the payment failed and the spell was not countered")
	}
}

func TestParnesseCountersWithoutAPromptUnderALifeLock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Parnesse, the Subtle Brush", "Legendary Creature — Vampire Wizard", lifePayParnesseOracle, false)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	lifePayEmperion(g, opp.ID)
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	blade := effectstest.CastAtWardedCreature(t, g, opp, bear)
	if prompt := effectstest.PassUntilConfirmFor(t, g, opp.ID); prompt != nil {
		t.Fatalf("offered %q to a player who can't pay life", prompt.Reason)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) || !opp.Graveyard.Contains(blade) {
		t.Error("the 4 life was not paid and the spell was not countered")
	}
}

// Glissa Sunslayer: "You draw a card and lose 1 life" is a loss (CR 119.3),
// so Font of Agonies doesn't see it.
func TestGlissaSunslayersLifeLossIsNotAPayment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	glissa := effectstest.B12Push(g, me.ID, "Glissa Sunslayer", "Legendary Creature — Phyrexian Zombie Elf", effectstest.GlissaSunslayerOracle, 3, 3)
	font := lifePayFont(g, me.ID)
	effectstest.B64ReadyToAttack(g, glissa)
	effectstest.DeclareAttack(t, g, opp.ID, glissa)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no mode prompt")
	}
	if err := g.ResolveModePick(c.ID, me.ID, []int{0}); err != nil {
		t.Fatal(err)
	}
	life, hand := me.Life, me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 || me.Hand.Size() != hand+1 {
		t.Fatalf("life %d -> %d, hand %d -> %d; want 1 lost and a card", life, me.Life, hand, me.Hand.Size())
	}
	if n := effectstest.CountersOn(g, font, "blood"); n != 0 {
		t.Errorf("losing 1 life put %d blood counters on Font of Agonies", n)
	}
}

// lifePayLordTable is Tresserhorn's Lord, Returned with its enter trigger
// resolved: "sacrifice him unless you sacrifice three creatures, pay 3 life,
// and have target opponent draw three cards."
func lifePayLordTable(t *testing.T, setup func(*game.Game, *game.Player)) (g *game.Game, me, opp *game.Player, lord uuid.UUID, bears []uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	for range 3 {
		bears = append(bears, effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2))
	}
	setup(g, me)
	effectstest.EnterFromHand(t, g, me.ID, "Tresserhorn's Lord, Returned", "Legendary Creature — Zombie Noble", lifePayLordOracle)
	for _, c := range g.Battlefield.Cards {
		if c.OracleID == lifePayLordOracle {
			lord = c.InstanceID
		}
	}
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp, lord, bears
}

func TestTresserhornsLordPaysTheWholeCost(t *testing.T) {
	var font uuid.UUID
	g, me, opp, lord, bears := lifePayLordTable(t, func(g *game.Game, me *game.Player) { font = lifePayFont(g, me.ID) })
	life, hand := me.Life, opp.Hand.Size()
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.AnswerChooseCards(t, g, me.ID, bears...)
	effectstest.BlbGLSettleTriggerOrder(g, me.ID)
	for range 4 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if me.Life != life-3 || opp.Hand.Size() != hand+3 || !g.Battlefield.Contains(lord) {
		t.Errorf("life %d -> %d, opponent's hand %d -> %d, Lord stayed %v; want 3 paid, 3 drawn, stayed",
			life, me.Life, hand, opp.Hand.Size(), g.Battlefield.Contains(lord))
	}
	if n := effectstest.CountersOn(g, font, "blood"); n != 3 {
		t.Errorf("Font of Agonies has %d blood counters, want 3", n)
	}
}

func TestTresserhornsLordIsSacrificedWhenTheLifeCantBePaid(t *testing.T) {
	g, me, _, lord, bears := lifePayLordTable(t, func(g *game.Game, me *game.Player) { lifePayEmperion(g, me.ID) })
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("the payment was offered to a player who can't pay life")
	}
	if g.Battlefield.Contains(lord) || !g.Battlefield.Contains(bears[0]) {
		t.Error("want the Lord sacrificed and the other creatures kept")
	}
}

// No part of the cost is paid when the life can't be (CR 118.3).
func TestTresserhornsLordTakesNoCreaturesWhenThePaymentFails(t *testing.T) {
	g, me, opp, lord, bears := lifePayLordTable(t, func(*game.Game, *game.Player) {})
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	lifePayEmperion(g, me.ID)
	hand := opp.Hand.Size()
	effectstest.AnswerChooseCards(t, g, me.ID, bears...)
	if g.Battlefield.Contains(lord) || opp.Hand.Size() != hand {
		t.Error("the life was not paid: want the Lord sacrificed and nothing drawn")
	}
	for _, id := range bears {
		if !g.Battlefield.Contains(id) {
			t.Error("a creature was sacrificed for a cost that couldn't be paid")
		}
	}
}

func TestMoonlightBargainDoesNotOfferLifeUnderALifeLock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	lifePayEmperion(g, me.ID)
	effectstest.CastCatalogSpell(t, g, "Moonlight Bargain", "Instant", lifePayBargainOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil {
		t.Fatal("no question")
	}
	if len(pick.PickOptions) != 1 {
		t.Errorf("offered %+v, want only the graveyard", pick.PickOptions)
	}
}

func TestLimDulsVaultDoesNotOfferLifeUnderALifeLock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	lifePayEmperion(g, me.ID)
	effectstest.CastCatalogSpell(t, g, "Lim-Dûl's Vault", "Instant", lifePayVaultOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	look := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceLookAtTop, me.ID)
	if look == nil {
		t.Fatal("no look at the top five")
	}
	var top []uuid.UUID
	g.ReadSnapshot(func() { top = g.LookAtTopOfLibraryForEffect(me.ID, 5) })
	if err := g.ResolveLookAtTop(look.ID, me.ID, top); err != nil {
		t.Fatal(err)
	}
	if ask := effectstest.LatestConfirmFor(g, me.ID); ask != nil {
		t.Errorf("offered %q to a player who can't pay life", ask.Reason)
	}
}

// Sylvan Library: "For each of those cards, pay 4 life or put the card on top
// of your library." A player who can't pay keeps neither card.
func TestSylvanLibraryPutsBothCardsBackUnderALifeLock(t *testing.T) {
	for _, when := range []string{"before the question", "before the answer"} {
		t.Run(when, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			owner, pick := effectstest.SylvanOpening(t, g)
			chosen := []uuid.UUID{pick.ChooseCards[0], pick.ChooseCards[1]}
			if when == "before the question" {
				lifePayEmperion(g, owner.ID)
			}
			if err := g.ResolveChooseCards(pick.ID, owner.ID, chosen); err != nil {
				t.Fatal(err)
			}
			ask := effectstest.LatestConfirmFor(g, owner.ID)
			if when == "before the question" {
				if ask != nil {
					t.Fatalf("offered %q to a player who can't pay life", ask.Reason)
				}
			} else {
				lifePayEmperion(g, owner.ID)
				if err := g.ResolveConfirm(ask.ID, owner.ID, true); err != nil {
					t.Fatal(err)
				}
			}
			for _, id := range chosen {
				if owner.Hand.Contains(id) {
					t.Error("a card that wasn't paid for stayed in hand")
				}
			}
			for _, m := range legal.EnumerateFor(g, owner.ID) {
				if m.Cost != nil && m.Cost.Life > 0 {
					t.Errorf("a life payment is offered: %s", m.Label)
				}
			}
		})
	}
}
