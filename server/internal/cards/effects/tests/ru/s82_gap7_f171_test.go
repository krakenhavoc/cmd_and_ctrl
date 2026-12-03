package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f171_test.go — gap7 batches f171 and f172 (#6479): S7-11,
// non-token card creation ("token cards" put into a zone, tokens named
// after cards).

const (
	f171BoneRattler = "52014814-4086-465c-9a2e-a63aebc53d66"
	f171LeechMedic  = "1f33dbe2-e1e7-4312-bce3-7863391a3e17"
	f171Dreadmaws   = "82f1e02b-7a1a-4771-b435-e00214a73e07"
	f171Herald      = "92008320-088f-4ea1-a690-c5bb83ad7d3f"
	f171Numot       = "1c6d4322-1588-4fc2-a60a-5b5e724638c5"
	f171Shen        = "15feddee-9e2a-48a9-842b-3e9e9b5664c2"
	f171Globe       = "f6de5bd7-7704-4a0c-a27a-9e565e49f5e9"
	f171Brutal      = "d0fec445-a2fd-4168-b9b9-86084244f005"
	f171MayTheMana  = "9007b1ae-5938-41cf-a190-76c514c3c253"
	f171Incubob     = "eacb0f82-87ea-4f7c-9c06-6d7a96f7435b"
	f171Sidewalk    = "f3b10d09-50d5-4c79-9dff-6c194ac119f1"
	f172WouldYou    = "545290b0-1e8b-4589-b68e-f1d2883a0a79"
)

func f171Registered(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: registered %v, %+v", name, ok, spec)
	}
}

func f171Named(zone []game.Card, name string) []game.Card {
	var out []game.Card
	for _, c := range zone {
		if c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

func TestF171DreadmawsMakesXNamedDinosaurTokens(t *testing.T) {
	f171Registered(t, f171Dreadmaws, "Then, Dreadmaws Ate Everyone")
	g, me, _ := effectstest.EoTable(t)
	effectstest.Pr8CastX(t, g, "Then, Dreadmaws Ate Everyone", "Sorcery", f171Dreadmaws, 3, nil)
	maws := f171Named(g.BattlefieldCardsForEffect(), "Colossal Dreadmaw")
	if len(maws) != 3 {
		t.Fatalf("%d Colossal Dreadmaws, want 3", len(maws))
	}
	for _, m := range maws {
		eff := m.Effective()
		if !m.IsToken() || m.Controller != me.ID || eff.Power != 6 || eff.Toughness != 6 || !game.HasKeyword(&m, "trample") ||
			!m.HasSubtype("Dinosaur") || len(eff.Colors) != 1 || eff.Colors[0] != "G" || m.ManaCost != "" {
			t.Errorf("token %+v: want a 6/6 green Dinosaur token with trample and no mana cost", m)
		}
	}
}

func TestF171DreadmawsWithXZeroMakesNothing(t *testing.T) {
	g, _, _ := effectstest.EoTable(t)
	effectstest.Pr8CastX(t, g, "Then, Dreadmaws Ate Everyone", "Sorcery", f171Dreadmaws, 0, nil)
	if n := len(f171Named(g.BattlefieldCardsForEffect(), "Colossal Dreadmaw")); n != 0 {
		t.Errorf("%d Dreadmaws for X = 0", n)
	}
}

func TestF171LeechMedicPutsALeechesTokenCardIntoTheHand(t *testing.T) {
	f171Registered(t, f171LeechMedic, "Leech Medic")
	g, me, opp := effectstest.EoTable(t)
	effectstest.EnterFromHand(t, g, me.ID, "Leech Medic", "Creature — Leech Cleric", f171LeechMedic)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	leeches := f171Named(me.Hand.Cards, "Leeches")
	if len(leeches) != 1 {
		t.Fatalf("%d Leeches in hand, want 1", len(leeches))
	}
	l := leeches[0]
	if !l.TokenCard || l.IsToken() || l.Conjured || l.Owner != me.ID || l.ManaCost != "{1}{W}{W}" || !l.IsKnownTo(me.ID) || l.IsKnownTo(opp.ID) {
		t.Errorf("Leeches %+v: want a token card in my hand, known to me only", l)
	}
	if _, ok := effects.Lookup(l.OracleID); !ok {
		t.Error("the Leeches token card has no catalog entry")
	}
}

func TestF171BoneRattlerFillsTheGraveyardWithSkeletonTokenCards(t *testing.T) {
	f171Registered(t, f171BoneRattler, "Bone Rattler")
	g, me, _ := effectstest.EoTable(t)
	rattler := effectstest.PushCatalogPermanent(g, me.ID, "Bone Rattler", "Creature — Skeleton", f171BoneRattler, false)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, rattler); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g) // the trigger: exile it
	effectstest.PassPriorityAroundTable(t, g) // when you do: the Skeletons
	g.RunStateChecksForTest()
	if !g.Exile.Contains(rattler) {
		t.Fatal("Bone Rattler was not exiled")
	}
	skels := f171Named(me.Graveyard.Cards, "Reassembling Skeleton")
	if len(skels) != 4 {
		t.Fatalf("%d Reassembling Skeletons in the graveyard, want 4", len(skels))
	}
	for _, s := range skels {
		if !s.TokenCard || s.IsToken() {
			t.Errorf("skeleton token=%v tokenCard=%v, want a token card", s.IsToken(), s.TokenCard)
		}
	}
	// A Skeleton returns itself, as a token, and is a card again when it
	// dies.
	skel := skels[0].InstanceID
	if err := g.ActivateCatalogAbility(me.ID, skel, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate the Skeleton from the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := g.LookupCardForEffect(skel)
	if !ok || !g.Battlefield.Contains(skel) || !c.IsToken() || !c.Tapped {
		t.Fatalf("returned Skeleton: on battlefield %v, token %v, tapped %v", g.Battlefield.Contains(skel), c.IsToken(), c.Tapped)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, skel); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if c, ok := g.LookupCardForEffect(skel); !ok || !me.Graveyard.Contains(skel) || c.IsToken() {
		t.Error("the Skeleton did not stay in the graveyard as a card")
	}
}

// A Bone Rattler that left the graveyard before its trigger resolved is
// not exiled, so the reflexive trigger never exists.
func TestF171BoneRattlerGoneFromTheGraveyardMakesNothing(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	rattler := effectstest.PushCatalogPermanent(g, me.ID, "Bone Rattler", "Creature — Skeleton", f171BoneRattler, false)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, rattler); err != nil {
		t.Fatal(err)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, rattler); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f171Named(me.Graveyard.Cards, "Reassembling Skeleton")); n != 0 || g.Exile.Contains(rattler) {
		t.Errorf("%d Skeletons, rattler exiled %v; want none and not exiled", n, g.Exile.Contains(rattler))
	}
}

func f171Pending(g *game.Game, kind game.PendingChoiceKind, chooser uuid.UUID) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == kind && c.Chooser == chooser {
			return c
		}
	}
	return nil
}

func f171TokenCardsIn(zone []game.Card, name string) int {
	n := 0
	for _, c := range zone {
		if c.Name == name && c.TokenCard && !c.IsToken() {
			n++
		}
	}
	return n
}

func TestF171HeraldShufflesANumotTokenCardIn(t *testing.T) {
	f171Registered(t, f171Herald, "The Herald of Numot")
	g, me, opp := effectstest.EoTable(t)
	herald := effectstest.PushCatalogPermanent(g, me.ID, "The Herald of Numot", "Legendary Creature — Dragon", f171Herald, false)
	lib := me.Library.Size()
	effectstest.DealCombatDamageToPlayer(g, herald, opp.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if me.Library.Size() != lib+1 || f171TokenCardsIn(me.Library.Cards, "Numot, the Devastator") != 1 {
		t.Fatalf("library %d (want %d) with %d Numot token cards, want 1", me.Library.Size(), lib+1, f171TokenCardsIn(me.Library.Cards, "Numot, the Devastator"))
	}
}

func TestF171HeraldGrantsAndExemptsOnlyYourNumots(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "The Herald of Numot", "Legendary Creature — Dragon", f171Herald, false)
	mine := []uuid.UUID{
		effectstest.PushCatalogPermanent(g, me.ID, "Numot, the Devastator", "Legendary Creature — Dragon", f171Numot, true),
		effectstest.PushCatalogPermanent(g, me.ID, "Numot, the Devastator", "Legendary Creature — Dragon", f171Numot, true),
	}
	theirs := effectstest.PushCatalogPermanent(g, opp.ID, "Numot, the Devastator", "Legendary Creature — Dragon", f171Numot, true)
	g.RunStateChecksForTest()
	for _, id := range mine {
		c, ok := g.LookupCardForEffect(id)
		if !ok || !g.Battlefield.Contains(id) {
			t.Fatal("one of my two Numots left: the legend rule applied")
		}
		if !game.HasKeyword(&c, "vigilance") || !game.HasKeyword(&c, "haste") {
			t.Error("my Numot lacks vigilance or haste")
		}
	}
	if c, _ := g.LookupCardForEffect(theirs); game.HasKeyword(&c, "haste") {
		t.Error("the opponent's Numot has haste")
	}
	if p := f171Pending(g, game.PendingChoiceChooseCards, me.ID); p != nil {
		t.Errorf("a legend-rule prompt for my Numots: %+v", p)
	}
}

func TestF171ShenScattersTheGlobesOnce(t *testing.T) {
	f171Registered(t, f171Shen, "Shen, Wish Granter")
	g, me, _ := effectstest.EoTable(t)
	lib := me.Library.Size()
	shen := effectstest.EnterFromHand(t, g, me.ID, "Shen, Wish Granter", "Legendary Creature — Dragon", f171Shen)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if n := f171TokenCardsIn(me.Library.Cards, "Dragonstorm Globe"); n != 7 || me.Library.Size() != lib+7 {
		t.Fatalf("%d Dragonstorm Globe token cards in a library of %d, want 7 in %d", n, me.Library.Size(), lib+7)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, shen); err != nil {
		t.Fatal(err)
	}
	effectstest.EnterFromHand(t, g, me.ID, "Shen, Wish Granter", "Legendary Creature — Dragon", f171Shen)
	effectstest.PassPriorityAroundTable(t, g)
	if n := f171TokenCardsIn(me.Library.Cards, "Dragonstorm Globe"); n != 7 {
		t.Errorf("a second Shen scattered again: %d Globes", n)
	}
}

func TestF171ShenDrawsAndWinsAtSevenGlobes(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Shen, Wish Granter", "Legendary Creature — Dragon", f171Shen, false)
	for i := 0; i < 5; i++ {
		effectstest.PushCatalogPermanent(g, me.ID, "Dragonstorm Globe", "Artifact", f171Globe, false)
	}
	hand := me.Hand.Size()
	effectstest.EnterFromHand(t, g, me.ID, "Dragonstorm Globe", "Artifact", f171Globe)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Fatalf("hand %d, want %d after the sixth Globe", me.Hand.Size(), hand+1)
	}
	if g.State != game.StateActive {
		t.Fatal("six Globes won the game")
	}
	effectstest.EnterFromHand(t, g, me.ID, "Dragonstorm Globe", "Artifact", f171Globe)
	effectstest.PassPriorityAroundTable(t, g)
	if g.State == game.StateActive || g.Outcome.Winner != me.ID {
		t.Errorf("seven Globes: state %v, winner %v; want me to win", g.State, g.Outcome.Winner)
	}
}

func TestF172WouldYouOffersTheVictimAnArrest(t *testing.T) {
	f171Registered(t, f172WouldYou, "Would You Have Done the Same?")
	g, me, opp := effectstest.EoTable(t)
	mine := effectstest.PushVanillaCreature(g, me.ID, "My Bear", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Would You Have Done the Same?", "Instant", f172WouldYou, []game.TargetRef{{Kind: game.TargetCard, ID: theirs}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Fatal("the target was not destroyed")
	}
	pick := f171Pending(g, game.PendingChoiceChooseCards, opp.ID)
	if pick == nil || len(pick.ChooseCards) != 1 || pick.ChooseCards[0] != mine {
		t.Fatalf("the destroyed creature's controller is not offered my creature: %+v", pick)
	}
	if err := g.ResolveChooseCards(pick.ID, opp.ID, []uuid.UUID{mine}); err != nil {
		t.Fatal(err)
	}
	arrests := f171Named(g.BattlefieldCardsForEffect(), "Arrest")
	if len(arrests) != 1 {
		t.Fatalf("%d Arrests, want 1", len(arrests))
	}
	a := arrests[0]
	if !a.IsToken() || a.Controller != opp.ID || a.AttachedTo.ID != mine || a.OracleID == "" {
		t.Errorf("Arrest %+v: want a token controlled by the opponent attached to my creature", a)
	}
}

func TestF172WouldYouDeclinedMakesNoArrestAndNeedsACreature(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	if !effectstest.B03CastRefused(t, g, "Would You Have Done the Same?", "Instant", f172WouldYou, game.CastSpellParams{}) {
		t.Error("cast with no creature of mine")
	}
	effectstest.PushVanillaCreature(g, me.ID, "My Bear", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Would You Have Done the Same?", "Instant", f172WouldYou, []game.TargetRef{{Kind: game.TargetCard, ID: theirs}})
	effectstest.PassPriorityAroundTable(t, g)
	pick := f171Pending(g, game.PendingChoiceChooseCards, opp.ID)
	if pick == nil {
		t.Fatal("no offer")
	}
	if err := g.ResolveChooseCards(pick.ID, opp.ID, nil); err != nil {
		t.Fatal(err)
	}
	if n := len(f171Named(g.BattlefieldCardsForEffect(), "Arrest")); n != 0 {
		t.Errorf("%d Arrests after declining", n)
	}
}

func TestF171BrutalCommandMakesGingerbruteAndBruteSuit(t *testing.T) {
	f171Registered(t, f171Brutal, "Brutal Command")
	g, me, _ := effectstest.EoTable(t)
	effectstest.CastCatalogSpellWithModes(t, g, "Brutal Command", "Instant", f171Brutal, []int{0, 1})
	effectstest.PassPriorityAroundTable(t, g)
	for _, name := range []string{"Gingerbrute", "Brute Suit"} {
		got := f171Named(g.BattlefieldCardsForEffect(), name)
		if len(got) != 1 || !got[0].IsToken() || got[0].Controller != me.ID {
			t.Errorf("%s: %d, want one token of mine", name, len(got))
		}
	}
}

func TestF171BrutalCommandAttachesTheBruteAndMustCastBruteStrength(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := effectstest.PushVanillaCreature(g, me.ID, "My Bear", 2, 2)
	effectstest.CastCatalogSpellWithModes(t, g, "Brutal Command", "Instant", f171Brutal, []int{2, 3})
	effectstest.PassPriorityAroundTable(t, g)
	pick := f171Pending(g, game.PendingChoiceChooseCards, me.ID)
	if pick == nil {
		t.Fatalf("no host pick for The Brute: %+v", g.PendingChoices)
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{bear}); err != nil {
		t.Fatal(err)
	}
	brutes := f171Named(g.BattlefieldCardsForEffect(), "The Brute")
	if len(brutes) != 1 || !brutes[0].IsToken() || brutes[0].AttachedTo.ID != bear {
		t.Fatalf("The Brute tokens %+v, want one attached to my creature", brutes)
	}
	offer := effectstest.ResolutionCastOfferFor(g, me.ID)
	if offer == nil || len(offer.DiscardOptions) != 1 {
		t.Fatalf("no Brute Strength copy offered: %+v", g.PendingChoices)
	}
	if err := g.ResolvePendingChoice(offer.ID, me.ID, nil); err == nil {
		t.Error("declining a cast the card requires was accepted")
	}
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, offer.DiscardOptions[0], game.CastSpellParams{
		FromZone: string(game.ZoneOutside), Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
	}); err != nil {
		t.Fatalf("cast the copy: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := g.LookupCardForEffect(bear)
	if p := c.CurrentPower(); p != 2+1+3 || !game.HasKeyword(&c, "trample") {
		t.Errorf("bear power %d trample %v; want 6 (The Brute +1, Brute Strength +3) with trample", p, game.HasKeyword(&c, "trample"))
	}
}

func TestF171MayTheManaMakesTheChosenShockland(t *testing.T) {
	f171Registered(t, f171MayTheMana, "May the Mana Be with You")
	g, me, _ := effectstest.EoTable(t)
	effectstest.CastCatalogSpell(t, g, "May the Mana Be with You", "Sorcery", f171MayTheMana, nil)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false) // demonstrate: no copies
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.BlbSTPickOption(t, g, me.ID, "Island and Swamp")
	// The token is the shockland, so it asks its own entry question.
	life := me.Life
	effectstest.AnswerEntryPayLife(t, g, me.ID, true)
	graves := f171Named(g.BattlefieldCardsForEffect(), "Watery Grave")
	if len(graves) != 1 {
		t.Fatalf("%d Watery Graves, want 1", len(graves))
	}
	w := graves[0]
	if !w.IsToken() || w.Controller != me.ID || !w.IsLand() || !w.HasSubtype("Island") || !w.HasSubtype("Swamp") {
		t.Errorf("Watery Grave %+v: want a land token of mine that is an Island Swamp", w)
	}
	if w.Tapped || me.Life != life-2 {
		t.Errorf("tapped %v, life %d; want untapped for 2 life (%d)", w.Tapped, me.Life, life-2)
	}
}

func TestF171IncubobIncubatesADarkConfidant(t *testing.T) {
	f171Registered(t, f171Incubob, "Incubob")
	g, me, _ := effectstest.EoTable(t)
	effectstest.CastCatalogSpell(t, g, "Incubob", "Sorcery", f171Incubob, nil)
	effectstest.PassPriorityAroundTable(t, g)
	incs := f171Named(g.BattlefieldCardsForEffect(), "Incubator")
	if len(incs) != 1 || incs[0].Counters["+1/+1"] != 1 || !incs[0].IsToken() || incs[0].IsCreature() {
		t.Fatalf("Incubators %+v, want one noncreature token with a +1/+1 counter", incs)
	}
	id := incs[0].InstanceID
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("transform: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := g.LookupCardForEffect(id)
	if c.Effective().Name != "Dark Confidant" || !c.IsCreature() || !c.IsToken() || !c.HasSubtype("Phyrexian") || !c.HasSubtype("Wizard") {
		t.Fatalf("turned over: %q creature %v token %v; want a Phyrexian Dark Confidant token", c.Effective().Name, c.IsCreature(), c.IsToken())
	}
	if p, tt := c.CurrentPower(), c.CurrentToughness(); p != 3 || tt != 2 {
		t.Errorf("P/T %d/%d, want 3/2", p, tt)
	}
	if len(game.TriggersForCard(c)) == 0 {
		t.Error("the Dark Confidant face has no upkeep trigger")
	}
}

func f171SidewalkCard() game.Card {
	return game.Card{Name: "Time Sidewalk", TypeLine: "Sorcery", ManaCost: "{4}{U}{U}{U}{U}", OracleID: f171Sidewalk}
}

func TestF171TimeSidewalkExiledFromTheOpeningHand(t *testing.T) {
	f171Registered(t, f171Sidewalk, "Time Sidewalk")
	g := effectstest.OpeningTable(t)
	starter := g.Seats[g.StartingSeat]
	ids := effectstest.HandWith(g, g.StartingSeat, f171SidewalkCard(), effectstest.FillerCard("Spare"))
	lib := starter.Library.Size()
	effectstest.KeepAll(t, g)
	offer := f171Pending(g, game.PendingChoiceConfirm, starter.ID)
	if offer == nil {
		t.Fatal("no opening-hand offer")
	}
	if err := g.ResolveConfirm(offer.ID, starter.ID, true); err != nil {
		t.Fatal(err)
	}
	if !effectstest.InExile(g, ids[0]) {
		t.Fatal("Time Sidewalk was not exiled")
	}
	if n := f171TokenCardsIn(starter.Library.Cards, "Time Walk"); n != 4 || starter.Library.Size() != lib+4 {
		t.Errorf("%d Time Walk token cards, library %d; want 4 and %d", n, starter.Library.Size(), lib+4)
	}
}

func TestF171TimeSidewalkKeptInHand(t *testing.T) {
	g := effectstest.OpeningTable(t)
	starter := g.Seats[g.StartingSeat]
	ids := effectstest.HandWith(g, g.StartingSeat, f171SidewalkCard())
	effectstest.KeepAll(t, g)
	offer := f171Pending(g, game.PendingChoiceConfirm, starter.ID)
	if offer == nil {
		t.Fatal("no opening-hand offer")
	}
	if err := g.ResolveConfirm(offer.ID, starter.ID, false); err != nil {
		t.Fatal(err)
	}
	if !starter.Hand.Contains(ids[0]) || f171TokenCardsIn(starter.Library.Cards, "Time Walk") != 0 {
		t.Error("declining moved the card or made Time Walks")
	}
}
