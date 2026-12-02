package testso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// old_d080_cards_test.go — Fifth Dawn, gap batch d080 (#5604, S82).

const (
	d080Ouphe      = "7bee3848-24e2-4e12-a341-a759214308c0"
	d080Portal     = "33345c43-3e77-4d9c-a9b5-5d723e1e5c69"
	d080Reversal   = "938ba053-35f6-4424-a978-bf915709572c"
	d080Roar       = "a4372c4c-3577-43ca-a801-1f2bd1488a2f"
	d080Salvaging  = "3501ed98-473c-4a17-8b5f-1e0c00ee75da"
	d080Cocoon     = "ba11db54-149d-427e-b9ff-d1e29bbcbb11"
	d080Egg        = "2209ebd4-1131-4b8e-b0f5-aa9506dc0057"
	d080Summoning  = "01bba3b8-6372-437e-ab34-ae2c8105cd28"
	d080TangleAsp  = "b9ea2e9c-a83b-40dd-ad52-b16d65989ba3"
	d080BarrageOgr = "d556c71e-ce16-4229-880b-744790f93797"
)

func TestD080AreFull(t *testing.T) {
	for _, id := range []string{d080Ouphe, d080Portal, d080Reversal, d080Roar, d080Salvaging, d080Cocoon, d080Egg, d080Summoning, d080TangleAsp} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s is not registered Full without caveats", id)
		}
	}
}

func d080ActivatedItemOf(g *game.Game, source uuid.UUID) uuid.UUID {
	for id, item := range g.StackMeta {
		if item != nil && item.Kind == game.StackItemActivated && item.SourceCardID == source {
			return id
		}
	}
	return uuid.Nil
}

// Ouphe Vandals counters an artifact's ability and destroys that artifact.
func TestD080OupheVandalsCountersAndDestroysTheArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ouphe := effectstest.B12Push(g, me.ID, "Ouphe Vandals", "Creature — Ouphe Rogue", d080Ouphe, 2, 2)
	ogre := effectstest.B12Push(g, me.ID, "Barrage Ogre", "Artifact Creature — Ogre Shaman", d080BarrageOgr, 3, 2)
	fodder := effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.AddPool(t, g, me.ID, "{C}{C}{G}")
	if err := g.ActivateCatalogAbility(me.ID, ogre, 0, game.ActivateAbilityParams{
		Strict: true, Targets: effectstest.CardRefs(bear), SacrificeIDs: []uuid.UUID{fodder},
	}); err != nil {
		t.Fatalf("activate Barrage Ogre: %v", err)
	}
	ability := d080ActivatedItemOf(g, ogre)
	if ability == uuid.Nil {
		t.Fatal("the ability is not on the stack")
	}
	if err := g.ActivateCatalogAbility(me.ID, ouphe, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(ability)}); err != nil {
		t.Fatalf("Ouphe Vandals: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Error("the countered ability still dealt damage")
	}
	if g.Battlefield.Contains(ogre) {
		t.Error("the artifact source was not destroyed")
	}
	if g.Battlefield.Contains(ouphe) {
		t.Error("the Ouphe was not sacrificed")
	}
}

// Possessed Portal: a draw is skipped.
func TestD080PossessedPortalSkipsDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.PushPermanentForTest(g, me.ID, "Possessed Portal", d080Portal, "Artifact")
	effectstest.PushLibraryTyped(me, "Top", "Sorcery")
	hand := me.Hand.Size()
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(me.ID, 2); err != nil {
			t.Fatal(err)
		}
	})
	if me.Hand.Size() != hand {
		t.Errorf("hand %d -> %d, want no draw", hand, me.Hand.Size())
	}
}

// Possessed Portal at an end step: a player who discards keeps their
// permanents; one who declines sacrifices a permanent of their choice.
func TestD080PossessedPortalEndStep(t *testing.T) {
	for _, discard := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		seat := g.Turn.ActiveSeat
		me := g.Seats[seat]
		effectstest.PushPermanentForTest(g, me.ID, "Possessed Portal", d080Portal, "Artifact")
		keeper := effectstest.PushTypedCard(g, me.ID, "Keeper", "Artifact", "{1}")
		card := effectstest.PushHandCardOfType(me, "Spare", "Sorcery")
		for _, s := range g.Seats {
			if s.ID != me.ID {
				s.Hand.Cards = s.Hand.Cards[:0]
			}
		}
		for i := 0; i < 200 && g.Turn.Step != game.StepEnd; i++ {
			if _, err := g.AdvanceStep(); err != nil {
				t.Fatal(err)
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
		prompt := effectstest.PayUnlessFor(g, me.ID)
		if prompt == nil {
			t.Fatalf("discard=%v: no discard offer for the active player", discard)
		}
		if discard {
			if err := g.ResolvePayUnlessWithCards(prompt.ID, me.ID, true, []uuid.UUID{card}); err != nil {
				t.Fatalf("discard: %v", err)
			}
		} else {
			effectstest.AnswerPayUnless(t, g, me.ID, false)
			p := effectstest.LatestChooseCards(g, me.ID)
			if p == nil {
				t.Fatal("no sacrifice choice")
			}
			if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{keeper}); err != nil {
				t.Fatal(err)
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.InGraveyardOf(g, me.ID, card); got != discard {
			t.Errorf("discard=%v: card in graveyard = %v", discard, got)
		}
		if got := g.Battlefield.Contains(keeper); got != discard {
			t.Errorf("discard=%v: keeper on the battlefield = %v", discard, got)
		}
	}
}

// Reversal of Fortune: copy an instant from their revealed hand and cast it free.
func TestD080ReversalOfFortuneCastsACopyOfTheirInstant(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	boltCard := effectstest.RhBolt()
	boltCard.OracleID = effectstest.LightningBoltOracle
	ids := effectstest.RevealHand(opp, boltCard)
	bolt := ids[0]
	life := opp.Life
	effectstest.CastAt(t, g, "Reversal of Fortune", "Sorcery", d080Reversal, effectstest.PbPlayer(opp.ID))
	pick := effectstest.OpenVariant(t, g)
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{bolt}); err != nil {
		t.Fatalf("choose the Bolt: %v", err)
	}
	offer := effectstest.ResolutionCastOfferFor(g, me.ID)
	if offer == nil {
		t.Fatal("no free cast of the copy was offered")
	}
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, offer.DiscardOptions[0], game.CastSpellParams{
		Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}, Strict: true,
	}); err != nil {
		t.Fatalf("cast the copy: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-3)
	}
	found := false
	for _, c := range opp.Hand.Cards {
		if c.InstanceID == bolt {
			found = true
		}
	}
	if !found {
		t.Error("the original Bolt left their hand")
	}
}

// Roar of Reclamation returns every player's artifacts at once.
func TestD080RoarOfReclamation(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.PushGraveyardTyped(me, "My Rock", "Artifact")
	theirs := effectstest.PushGraveyardTyped(opp, "Their Rock", "Artifact")
	other := effectstest.PushGraveyardTyped(opp, "Their Bear", "Creature — Bear")
	effectstest.CastCatalogSpell(t, g, "Roar of Reclamation", "Sorcery", d080Roar, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.BattlefieldCardFor(g, mine); c == nil || c.Controller != me.ID {
		t.Errorf("my rock = %+v", c)
	}
	if c := effectstest.BattlefieldCardFor(g, theirs); c == nil || c.Controller != opp.ID {
		t.Errorf("their rock = %+v", c)
	}
	if effectstest.BattlefieldCardFor(g, other) != nil {
		t.Error("a creature card returned")
	}
}

// Salvaging Station returns a cheap noncreature artifact and untaps on a death.
func TestD080SalvagingStation(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	station := effectstest.PushCatalogPermanent(g, me.ID, "Salvaging Station", "Artifact", d080Salvaging, false)
	cheap := effectstest.PushGraveyardPermanent(me, "Cheap Rock", "Artifact", "{1}")
	dear := effectstest.PushGraveyardPermanent(me, "Dear Rock", "Artifact", "{2}")
	if err := g.ActivateCatalogAbility(me.ID, station, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(dear)}); err == nil {
		t.Error("targeted an artifact with mana value 2")
	}
	if err := g.ActivateCatalogAbility(me.ID, station, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(cheap)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldCardFor(g, cheap) == nil {
		t.Error("the artifact did not return")
	}
	if !effectstest.IsTapped(g, station) {
		t.Fatal("the Station did not tap")
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(bear); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.IsTapped(g, station) {
		t.Error("the Station did not untap")
	}
}

// Stasis Cocoon stops the artifact attacking, blocking and activating.
func TestD080StasisCocoon(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	opp := g.Seats[(seat+1)%len(g.Seats)]
	ogre := effectstest.B12Push(g, opp.ID, "Barrage Ogre", "Artifact Creature — Ogre Shaman", d080BarrageOgr, 3, 2)
	effectstest.CastCatalogSpell(t, g, "Stasis Cocoon", effectstest.AuraTypeLine, d080Cocoon, effectstest.CardTarget(ogre))
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.BattlefieldCardFor(g, ogre)
	if c == nil || !c.Effective().Restrictions.Has(game.CantAttackOrBlock) {
		t.Fatalf("the ogre is not restricted: %+v", c)
	}
	effectstest.AddPool(t, g, opp.ID, "{C}{C}{R}")
	if err := g.ActivateCatalogAbility(opp.ID, ogre, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(me.ID)}); err == nil {
		t.Error("an activated ability of the enchanted artifact was activated")
	}
}

// Summoner's Egg imprints a card and, on death, gives it back.
func TestD080SummonersEggReturnsAnImprintedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	bear := effectstest.PushHandCardOfType(me, "Imprinted Bear", "Creature — Bear")
	effectstest.CastCatalogSpell(t, g, "Summoner's Egg", "Artifact Creature — Egg", d080Egg, nil)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChooseCards(g, me.ID)
	if p == nil {
		t.Fatal("no imprint choice")
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{bear}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(bear) {
		t.Fatal("the card was not exiled")
	}
	var egg uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Summoner's Egg" {
			egg = c.InstanceID
		}
	}
	if egg == uuid.Nil {
		t.Fatal("the Egg is not on the battlefield")
	}
	effectstest.KillCreature(t, g, me.ID, egg)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	var found bool
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Imprinted Bear" && c.Controller == me.ID {
			found = true
		}
	}
	if !found {
		t.Error("the imprinted creature did not return")
	}
}

func TestD080SummonersEggLeavesANoncreatureCardFaceUpInExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	spell := effectstest.PushHandCardOfType(me, "Imprinted Spell", "Sorcery")
	effectstest.CastCatalogSpell(t, g, "Summoner's Egg", "Artifact Creature — Egg", d080Egg, nil)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChooseCards(g, me.ID)
	if p == nil {
		t.Fatal("no imprint choice")
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{spell}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var egg uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Summoner's Egg" {
			egg = c.InstanceID
		}
	}
	effectstest.KillCreature(t, g, me.ID, egg)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(spell) {
		t.Error("the sorcery left exile")
	}
	for _, c := range g.Exile.Cards {
		if c.InstanceID == spell && c.FaceDown {
			t.Error("the sorcery is still face down")
		}
	}
}

// Summoning Station makes a Pincher and untaps when an artifact dies.
func TestD080SummoningStation(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	station := effectstest.PushCatalogPermanent(g, me.ID, "Summoning Station", "Artifact", d080Summoning, false)
	if err := g.ActivateCatalogAbility(me.ID, station, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	toks := effectstest.TokensNamed(g, "Pincher")
	if len(toks) != 1 || toks[0].Power != 2 || toks[0].Toughness != 2 {
		t.Fatalf("pinchers = %+v", toks)
	}
	rock := effectstest.PushTypedCard(g, me.ID, "Rock", "Artifact", "{1}")
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(rock); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.IsTapped(g, station) {
		t.Error("the Station did not untap")
	}
}

// Tangle Asp destroys what it blocks at end of combat.
func TestD080TangleAspDestroysItsBlockedCreatureAtEndOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	asp := effectstest.PushCatalogPermanent(g, opp.ID, "Tangle Asp", "Creature — Snake", d080TangleAsp, false)
	bear := effectstest.B12Creature(g, me.ID, "Big Bear", "Creature — Bear", 0, 9)
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	if err := g.DeclareBlocker(asp, bear); err != nil {
		t.Fatalf("block: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 40 && g.Battlefield.Contains(bear); i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if g.Battlefield.Contains(bear) {
		t.Error("the blocked creature survived end of combat")
	}
}
