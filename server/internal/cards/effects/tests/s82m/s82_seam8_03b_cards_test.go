package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_03b_cards_test.go — S82 GAP8 batches g011 and g012 (#6479) on
// seam S8-03: copies of catalog cards chosen by a quality. Each test plays
// the real catalog entry with a small pool installed (s803Install).

const (
	s803bBarge = "e110cb22-e984-4975-bba0-3882f7e32850"
	s803bQueen = "690ea8d5-679e-4367-92ed-2a331cf1ce02"
	s803bVess  = "85b2dcd3-a364-4da2-a46d-f2c6c268b48f"
	s803bUrza  = "d66ccf1d-6442-465d-82e7-cc4890cc79d6"
	s803bDogro = "0631a529-4af6-47a4-b913-efbe6b2aadfd"

	s803bJoiner = "c6b6e42c-dfd4-43c1-a301-78b07918c686"

	s803bInspector = "73d4f654-ecb3-4c8a-abcf-376fc8526cb1"

	s803bRekindling = "85923c82-16c8-4291-b7c0-b8a4b9355804"

	s803bOko = "f34f2d6f-2843-4f13-9e7b-63a934a5e66e"

	s803bRunner = "d4199531-b8b2-4c3d-b0a2-534f38d7f3bb"

	s803bThraben = "caa02547-66e3-4e27-a2d3-5e94f3e7a069"
	s803bLurrus  = "3bc757c1-3adb-4321-8832-8e1cc9e687f7"
	s803bCloak   = "15397a59-70a8-441f-abf7-230405a1602b"
)

func s803bRegistered() map[string]string {
	return map[string]string{
		s803bBarge:      "The Wizardly Barge",
		s803bQueen:      "The Queen of Wolves",
		s803bVess:       "The Disciple of Vess",
		s803bUrza:       "The Urza Finder",
		s803bDogro:      "The Dogronmaster",
		s803bJoiner:     "The Joiner of Cats",
		s803bInspector:  "The Inspector Inspector",
		s803bRekindling: "Limitless Rekindling",
		s803bOko:        "Oko, Lord of the Fae",
		s803bRunner:     "The Wheeling Runner",
	}
}

func TestS803bCardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range s803bRegistered() {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// s803bLegal is a pool card legal in the named formats.
type s803bFactsPool struct {
	s803Pool
	legal map[string][]string
	sets  map[string][]string
}

func (p s803bFactsPool) CatalogCardFacts() []game.CatalogCardFacts {
	out := p.s803Pool.CatalogCardFacts()
	for i := range out {
		out[i].Legal = p.legal[out[i].OracleID]
		out[i].Sets = p.sets[out[i].OracleID]
	}
	return out
}

// s803bInstallLegal installs a pool whose cards carry legalities.
func s803bInstallLegal(t *testing.T, legal map[string][]string, cards ...game.Card) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = s803bFactsPool{s803Pool: s803Pool{cards: cards}, legal: legal}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

// --- The Wizardly Barge -----------------------------------------------------

func TestS803bWizardlyBargeCopiesATournamentLegalWizardAsItAttacks(t *testing.T) {
	s803bInstallLegal(t, map[string][]string{
		"pool-wizard": {"vintage", "commander"},
		"pool-banned": {"commander"},
	},
		s803Card("pool-wizard", "Pool Wizard", "Creature — Human Wizard", "{1}{U}", 1, 3),
		s803Card("pool-banned", "Banned Wizard", "Creature — Human Wizard", "{1}{U}", 5, 5),
		s803Card("pool-rogue", "Pool Rogue", "Creature — Human Rogue", "{1}{U}", 2, 2))
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	barge := effectstest.B12Push(g, me.ID, "The Wizardly Barge", "Legendary Kindred Artifact — Wizard Vehicle", s803bBarge, 3, 5)
	crew := effectstest.B12Creature(g, me.ID, "Crewer", "Creature — Human", 1, 1)
	wiz := effectstest.B12Creature(g, me.ID, "Some Wizard", "Creature — Human Wizard", 1, 1)
	if p, _ := effectstest.EffectivePTOf(t, g, wiz); p != 2 {
		t.Errorf("another Wizard has power %d, want 2", p)
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.CrewBy(t, g, me.ID, barge, crew)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, barge)
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	toks := s803Tokens(g, me.ID)
	if len(toks) != 1 || toks[0].Name != "Pool Wizard" {
		t.Fatalf("tokens %v; want one Pool Wizard (the only tournament-legal Wizard creature)", toks)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, toks[0].InstanceID); p != 2 {
		t.Errorf("the Wizard token has power %d, want 2 (1 and the Barge's +1)", p)
	}
}

// --- The Queen of Wolves ----------------------------------------------------

func TestS803bQueenOfWolvesMakesATappedAttackingWolfCopy(t *testing.T) {
	s803Install(t,
		s803Card("pool-wolf", "Pool Wolf", "Creature — Wolf", "{1}{G}", 2, 2),
		s803Card("pool-bear", "Pool Bear", "Creature — Bear", "{1}{G}", 2, 2))
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	queen := effectstest.B12Push(g, me.ID, "The Queen of Wolves", "Legendary Creature — Wolf Noble", s803bQueen, 5, 5)
	were := effectstest.B12Creature(g, me.ID, "A Werewolf", "Creature — Human Werewolf", 1, 1)
	if p, _ := effectstest.EffectivePTOf(t, g, were); p != 2 {
		t.Errorf("a Werewolf has power %d, want 2", p)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, queen); p != 5 {
		t.Errorf("the Queen pumps herself: power %d", p)
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, queen)
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	s803bAnswerAttackPick(t, g, me.ID, opp.Name)
	toks := s803Tokens(g, me.ID)
	if len(toks) != 1 || toks[0].Name != "Pool Wolf" {
		t.Fatalf("tokens %v; want one Pool Wolf", toks)
	}
	if !toks[0].Tapped {
		t.Error("the Wolf token is not tapped")
	}
	if d := toks[0].AttackingTarget; d != opp.ID {
		t.Errorf("the Wolf token attacks %v, want %v", d, opp.ID)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, toks[0].InstanceID); p != 3 {
		t.Errorf("the Wolf token has power %d, want 3", p)
	}
}

// s803bAnswerAttackPick answers an open "choose what it is attacking" pick
// with the defender labelled `label`, when one is open (a single choice is
// not asked).
func s803bAnswerAttackPick(t *testing.T, g *game.Game, who uuid.UUID, label string) {
	t.Helper()
	open := false
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceOptionPick && c.Chooser == who {
				open = true
			}
		}
	})
	if open {
		var labels []string
		g.ReadSnapshot(func() {
			for _, c := range g.PendingChoices {
				if c != nil && c.Kind == game.PendingChoiceOptionPick && c.Chooser == who {
					for _, o := range c.PickOptions {
						labels = append(labels, o.Label)
					}
				}
			}
		})
		if slices.Contains(labels, "Attack "+label) {
			label = "Attack " + label
		}
		s803PickOptionLabelled(t, g, who, label)
		effectstest.FrSettle(t, g)
	}
}

// --- The Disciple of Vess ---------------------------------------------------

func s803bLilianas() []game.Card {
	return []game.Card{
		s803Card("0ba134d8-ee7d-48ec-8dc6-57942b8e9261", "Pool Liliana", "Legendary Planeswalker — Liliana", "{1}{B}{B}", 0, 0),
		s803Card("ac905661-37c4-495a-ac76-96032c23a144", "Pool Nissa", "Legendary Planeswalker — Nissa", "{3}{G}", 0, 0),
	}
}

func s803bVessAttack(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	s803Install(t, s803bLilianas()...)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	vess := effectstest.B12Push(g, me.ID, "The Disciple of Vess", "Legendary Creature — Human Cleric", s803bVess, 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, vess)
	effectstest.LockInAttacks(t, g)
	return g, me
}

func TestS803bDiscipleOfVessWithNoPlaneswalkerInHandMakesALiliana(t *testing.T) {
	g, me := s803bVessAttack(t)
	effectstest.PassPriorityAroundTable(t, g)
	toks := s803Tokens(g, me.ID)
	if len(toks) != 1 || toks[0].Name != "Pool Liliana" {
		t.Fatalf("tokens %v; want one Pool Liliana", toks)
	}
	if n := toks[0].Counters[game.CounterLoyalty]; n != 3 {
		t.Errorf("the Liliana token has %d loyalty, want its printed 3", n)
	}
}

func TestS803bDiscipleOfVessPuttingAPlaneswalkerMakesNoToken(t *testing.T) {
	g, me := s803bVessAttack(t)
	walker := effectstest.B13HandCard(me, "Jace Beleren", "Legendary Planeswalker — Jace", "cc2b6e58-2d6f-495e-95f3-9496105c4cba")
	for i := range me.Hand.Cards {
		if me.Hand.Cards[i].InstanceID == walker {
			me.Hand.Cards[i].StartingLoyalty = 3
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, walker)
	effectstest.FrSettle(t, g)
	if n := len(s803Tokens(g, me.ID)); n != 0 {
		t.Fatalf("%d tokens after putting a planeswalker, want none", n)
	}
	if effectstest.FindBattlefieldCardForTest(g, walker) == nil {
		t.Error("the planeswalker card was not put onto the battlefield")
	}
}

func TestS803bDiscipleOfVessDecliningMakesALiliana(t *testing.T) {
	g, me := s803bVessAttack(t)
	effectstest.B13HandCard(me, "Jace Beleren", "Legendary Planeswalker — Jace", "cc2b6e58-2d6f-495e-95f3-9496105c4cba")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID)
	effectstest.FrSettle(t, g)
	if toks := s803Tokens(g, me.ID); len(toks) != 1 || toks[0].Name != "Pool Liliana" {
		t.Fatalf("tokens %v after declining; want one Pool Liliana", toks)
	}
}

// --- The Urza Finder --------------------------------------------------------

func TestS803bUrzaFinderOffersAFreeCopyOfAnEternalLegalNonlandUrzaCard(t *testing.T) {
	s803bInstallLegal(t, map[string][]string{
		"pool-bauble": {"legacy", "vintage"},
		"pool-tower":  {"legacy", "vintage"},
		"pool-unset":  {"commander"},
		"pool-other":  {"legacy", "vintage"},
	},
		s803Card("pool-bauble", "Urza's Bauble", "Artifact", "{0}", 0, 0),
		s803Card("pool-tower", "Urza's Tower", "Land — Urza's Tower", "", 0, 0),
		s803Card("pool-unset", "Urza, Not Eternal", "Legendary Creature — Human", "{3}", 1, 1),
		s803Card("pool-other", "Mishra's Bauble", "Artifact", "{0}", 0, 0))
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.EnterFromHand(t, g, me.ID, "The Urza Finder", "Legendary Creature — Human Scotsman Artificer", s803bUrza)
	effectstest.PassPriorityAroundTable(t, g)
	cp := s803FreeOfferOfOne(t, g, me, map[string]string{"pool-bauble": "Urza's Bauble"})
	if cp.Name != "Urza's Bauble" {
		t.Errorf("offered %q", cp.Name)
	}
	effectstest.DeclineResolutionCast(t, g, me.ID)
}

func TestS803bUrzaFinderCountsDifferentUrzaNames(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = nil
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	finder := effectstest.B12Push(g, me.ID, "The Urza Finder", "Legendary Creature — Human Scotsman Artificer", s803bUrza, 0, 0)
	if p, tough := effectstest.EffectivePTOf(t, g, finder); p != 1 || tough != 1 {
		t.Fatalf("alone the Finder is %d/%d, want 1/1 (its own name has Urza)", p, tough)
	}
	effectstest.B12Push(g, me.ID, "Urza's Mine", "Land — Urza's Mine", "", 0, 0)
	effectstest.B12Push(g, me.ID, "Urza's Mine", "Land — Urza's Mine", "", 0, 0)
	effectstest.B12Push(g, me.ID, "Urza's Tower", "Land — Urza's Tower", "", 0, 0)
	effectstest.B12Push(g, me.ID, "Plains", "Basic Land — Plains", "", 0, 0)
	effectstest.B12Push(g, opp.ID, "Urza's Power Plant", "Land — Urza's Power-Plant", "", 0, 0)
	if p, tough := effectstest.EffectivePTOf(t, g, finder); p != 3 || tough != 3 {
		t.Errorf("the Finder is %d/%d, want 3/3 (itself, Urza's Mine, Urza's Tower)", p, tough)
	}
}

// --- The Dogronmaster -------------------------------------------------------

func s803bCloakPool(t *testing.T) {
	t.Helper()
	s803Install(t, s803Card(s803bCloak, "Armadillo Cloak", "Enchantment — Aura", "{1}{G}{W}", 0, 0))
}

func s803bAttachedCloaks(g *game.Game, host uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Armadillo Cloak" && c.AttachedTo.ID == host {
			out = append(out, c)
		}
	}
	return out
}

func TestS803bDogronmasterCloaksItselfAndAnotherDog(t *testing.T) {
	s803bCloakPool(t)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	dogro := effectstest.EnterFromHand(t, g, me.ID, "The Dogronmaster", "Legendary Creature — Dragon Dog", s803bDogro)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s803bAttachedCloaks(g, dogro)); n != 1 {
		t.Fatalf("%d Armadillo Cloak tokens on the Dogronmaster, want 1", n)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, dogro); p != 4 {
		t.Errorf("the cloaked Dogronmaster has power %d, want 4 (2 and the Cloak's +2)", p)
	}
	dog := effectstest.EnterFromHand(t, g, me.ID, "A Dog", "Creature — Dog", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(s803bAttachedCloaks(g, dog)); n != 1 {
		t.Fatalf("%d Cloaks on the Dog, want 1", n)
	}
	bear := effectstest.EnterFromHand(t, g, me.ID, "A Bear", "Creature — Bear", "")
	theirs := effectstest.EnterFromHand(t, g, opp.ID, "Their Dragon", "Creature — Dragon", "")
	effectstest.PassPriorityAroundTable(t, g)
	if len(s803bAttachedCloaks(g, bear))+len(s803bAttachedCloaks(g, theirs)) != 0 {
		t.Error("a Bear, or an opponent's Dragon, got a Cloak")
	}
	if !slices.ContainsFunc(g.Battlefield.Cards, func(c game.Card) bool { return c.InstanceID == bear }) {
		t.Fatal("the Bear is missing")
	}
}

// --- The Joiner of Cats -----------------------------------------------------

func s803bJoinerAttack(t *testing.T, cat bool) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	s803Install(t, s803Card(s803bLurrus, "Lurrus of the Dream-Den", "Legendary Creature — Cat Nightmare", "{1}{W/B}{W/B}", 3, 2))
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for i := 0; i < 6; i++ {
		effectstest.B10LibraryTop(me, "Filler", "Sorcery", "{1}", 0, 0)
	}
	var catID uuid.UUID
	if cat {
		catID = effectstest.B10LibraryTop(me, "Library Cat", "Creature — Cat", "{1}{W}", 2, 2)
	}
	joiner := effectstest.B12Push(g, me.ID, "The Joiner of Cats", "Legendary Creature — Human Warrior", s803bJoiner, 3, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, joiner)
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, catID
}

func TestS803bJoinerOfCatsPutsACatAttackingAndMakesNoLurrus(t *testing.T) {
	g, me, cat := s803bJoinerAttack(t, true)
	effectstest.AnswerChooseCards(t, g, me.ID, cat)
	s803bAnswerAttackPick(t, g, me.ID, g.Seats[1].Name)
	c := effectstest.FindBattlefieldCardForTest(g, cat)
	if c == nil {
		t.Fatal("the Cat is not on the battlefield")
	}
	if !c.Tapped || c.AttackingTarget != g.Seats[1].ID {
		t.Errorf("the Cat entered tapped=%v attacking %v", c.Tapped, c.AttackingTarget)
	}
	if n := len(s803Tokens(g, me.ID)); n != 0 {
		t.Errorf("%d tokens after putting a Cat, want none", n)
	}
}

func TestS803bJoinerOfCatsDecliningMakesATappedAttackingLurrus(t *testing.T) {
	g, me, _ := s803bJoinerAttack(t, true)
	before := me.Library.Size()
	effectstest.AnswerChooseCards(t, g, me.ID)
	s803bAnswerAttackPick(t, g, me.ID, g.Seats[1].Name)
	toks := s803Tokens(g, me.ID)
	if len(toks) != 1 || toks[0].Name != "Lurrus of the Dream-Den" {
		t.Fatalf("tokens %v; want one Lurrus", toks)
	}
	if !toks[0].Tapped || toks[0].AttackingTarget != g.Seats[1].ID {
		t.Errorf("Lurrus entered tapped=%v attacking %v", toks[0].Tapped, toks[0].AttackingTarget)
	}
	if n := me.Library.Size(); n != before {
		t.Errorf("library has %d cards, want all %d back", n, before)
	}
}

func TestS803bJoinerOfCatsWithNoCatMakesALurrus(t *testing.T) {
	g, me, _ := s803bJoinerAttack(t, false)
	s803bAnswerAttackPick(t, g, me.ID, g.Seats[1].Name)
	if toks := s803Tokens(g, me.ID); len(toks) != 1 || toks[0].Name != "Lurrus of the Dream-Den" {
		t.Fatalf("tokens %v; want one Lurrus", toks)
	}
}

// --- The Inspector Inspector ------------------------------------------------

func TestS803bInspectorInspectorMakesOtherCreaturesThrabenInspectors(t *testing.T) {
	s803Install(t, s803Card(s803bThraben, "Thraben Inspector", "Creature — Human Soldier", "{W}", 1, 2))
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	insp := effectstest.EnterFromHand(t, g, me.ID, "The Inspector Inspector", "Legendary Creature — Human Detective", s803bInspector)
	if c := effectstest.FindBattlefieldCardForTest(g, insp); c == nil || c.Name != "The Inspector Inspector" {
		t.Fatal("the Inspector Inspector copied Thraben Inspector itself")
	}
	ogre := s803bCastFreeCreature(t, g, me, "An Ogre", "Creature — Ogre")
	effectstest.PassPriorityAroundTable(t, g)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 2, 2)
	c := effectstest.FindBattlefieldCardForTest(g, ogre)
	if c == nil || c.Name != "Thraben Inspector" || c.OracleID != s803bThraben {
		t.Fatalf("my Ogre entered as %+v, want a Thraben Inspector", c)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, ogre); p != 1 || tough != 2 {
		t.Errorf("the copy is %d/%d, want 1/2", p, tough)
	}
	if o := effectstest.FindBattlefieldCardForTest(g, theirs); o == nil || o.Name != "Their Ogre" {
		t.Error("an opponent's creature entered as a copy")
	}
	clues := 0
	for _, tok := range s803Tokens(g, me.ID) {
		if tok.Name == "Clue" {
			clues++
		}
	}
	if clues != 1 {
		t.Errorf("%d Clues, want 1 (the copy's own enters trigger)", clues)
	}
	land := effectstest.EnterFromHand(t, g, me.ID, "A Land", "Land", "")
	_ = land
	if l := effectstest.FindBattlefieldCardForTest(g, land); l == nil || l.Name != "A Land" {
		t.Error("a noncreature permanent entered as a copy")
	}
}

func TestS803bInspectorInspectorSacrificesToDraw(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = nil
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	insp := effectstest.B12Push(g, me.ID, "The Inspector Inspector", "Legendary Creature — Human Detective", s803bInspector, 1, 2)
	effectstest.B10LibraryTop(me, "Drawn", "Sorcery", "{1}", 0, 0)
	hand := me.Hand.Size()
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "C")
	if err := g.ActivateCatalogAbility(me.ID, insp, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with one mana")
	}
	effectstest.B06AddMana(me, "C")
	effectstest.B16Activate(t, g, me.ID, insp, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand+1)
	}
	if effectstest.FindBattlefieldCardForTest(g, insp) != nil {
		t.Error("the Inspector Inspector was not sacrificed")
	}
}

// s803bCastFreeCreature casts a vanilla creature with no mana cost from
// `p`'s hand and lets it resolve.
func s803bCastFreeCreature(t *testing.T, g *game.Game, p *game.Player, name, typeLine string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Power: 2, Toughness: 2,
			PrintedPTKnown: true, Owner: p.ID, Controller: p.ID})
	})
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

// --- Limitless Rekindling ---------------------------------------------------

func TestS803bLimitlessRekindlingConjuresAnEclipsedSpellIntoExileToCastFree(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = s803bFactsPool{
		s803Pool: s803Pool{cards: []game.Card{
			s803Card("pool-reprint", "Old Reprint", "Instant", "{1}{R}", 0, 0),
			s803Card("pool-other-set", "Other Set Sorcery", "Sorcery", "{1}{R}", 0, 0),
			s803Card("pool-creature", "Eclipsed Creature", "Creature — Elf", "{1}{G}", 2, 2),
		}},
		sets: map[string][]string{
			"pool-reprint":   {"lrw", "ecl"},
			"pool-other-set": {"lrw"},
			"pool-creature":  {"ecl"},
		},
	}
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "R", "R", "C", "C", "C")
	effectstest.CastCatalogSpell(t, g, "Limitless Rekindling", "Kindred Sorcery — Elemental", s803bRekindling, nil)
	effectstest.PassPriorityAroundTable(t, g)
	var conjured *game.Card
	for i := range g.Exile.Cards {
		if g.Exile.Cards[i].Conjured {
			conjured = &g.Exile.Cards[i]
		}
	}
	if conjured == nil || conjured.Name != "Old Reprint" || conjured.Owner != me.ID {
		t.Fatalf("conjured %+v, want my Old Reprint (the only instant or sorcery printed in Lorwyn Eclipsed)", conjured)
	}
	free := false
	for _, p := range me.CastPermissions {
		if p.Zone == game.ZoneExile && p.Cost == "{0}" && len(p.Cards) == 1 && p.Cards[0].ID == conjured.InstanceID {
			free = true
		}
	}
	if !free {
		t.Error("the conjured card may not be cast without paying its mana cost")
	}
}

// --- Oko, Lord of the Fae ---------------------------------------------------

func TestS803bOkoTaxesAttacksOnPlaneswalkersOnly(t *testing.T) {
	g, bear, opp := effectstest.TaxTable(t)
	oko := effectstest.PushCatalogWalkerWithLine(g, opp.ID, "Oko, Lord of the Fae", "Legendary Planeswalker — Oko", s803bOko, 3)
	if p := g.PriceAttackDeclaration([]game.AttackDeclaration{{Attacker: bear, Target: opp.ID}}); !p.IsFree() {
		t.Errorf("attacking the player cost %q", p.Cost)
	}
	if p := g.PriceAttackDeclaration([]game.AttackDeclaration{{Attacker: bear, Target: oko}}); p.Total.Generic != 1 {
		t.Errorf("attacking Oko cost %q, want {1}", p.Cost)
	}
}

func TestS803bOkoPlusOneStripsAbilitiesUntilItsControllersNextTurn(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = nil
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	oko := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Oko, Lord of the Fae", "Legendary Planeswalker — Oko", s803bOko, 3)
	flyer := effectstest.B12Creature(g, opp.ID, "A Flyer", "Creature — Bird", 1, 1)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, flyer).Keywords = []string{"flying"} })
	effectstest.AdvanceToMain(t, g)
	effectstest.B16Activate(t, g, me.ID, oko, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: flyer}}})
	effectstest.PassPriorityAroundTable(t, g)
	if eff := effectstest.EffectiveCardForTest(t, g, flyer); game.HasKeyword(&eff, "flying") {
		t.Fatal("the target still has flying")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if eff := effectstest.EffectiveCardForTest(t, g, flyer); game.HasKeyword(&eff, "flying") {
		t.Error("the abilities came back before Oko's controller's next turn")
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	if eff := effectstest.EffectiveCardForTest(t, g, flyer); !game.HasKeyword(&eff, "flying") {
		t.Error("the abilities did not come back on Oko's controller's next turn")
	}
}

func TestS803bOkoMinusOneMakesAnOx(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	oko := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Oko, Lord of the Fae", "Legendary Planeswalker — Oko", s803bOko, 3)
	effectstest.AdvanceToMain(t, g)
	effectstest.B16Activate(t, g, me.ID, oko, 1, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	toks := s803Tokens(g, me.ID)
	if len(toks) != 1 || toks[0].Name != "Ox" || toks[0].Power != 2 || toks[0].Toughness != 2 {
		t.Fatalf("tokens %v; want one 2/2 Ox", toks)
	}
}

func TestS803bOkoEmblemConjuresAPlaneswalkerToCastFreeEachUpkeep(t *testing.T) {
	s803Install(t,
		s803Card("0ba134d8-ee7d-48ec-8dc6-57942b8e9261", "Pool Liliana", "Legendary Planeswalker — Liliana", "{1}{B}{B}", 0, 0),
		s803Card("pool-bear", "Pool Bear", "Creature — Bear", "{1}{G}", 2, 2))
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	oko := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Oko, Lord of the Fae", "Legendary Planeswalker — Oko", s803bOko, 7)
	effectstest.AdvanceToMain(t, g)
	effectstest.B16Activate(t, g, me.ID, oko, 2, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(effectstest.EmblemsOf(g, me.ID)); n != 1 {
		t.Fatalf("%d emblems, want 1", n)
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.FrSettle(t, g)
	var conjured *game.Card
	for i := range g.Exile.Cards {
		if g.Exile.Cards[i].Conjured {
			conjured = &g.Exile.Cards[i]
		}
	}
	if conjured == nil || conjured.Name != "Pool Liliana" {
		t.Fatalf("conjured %+v, want the Liliana (the only planeswalker card)", conjured)
	}
	free := false
	for _, p := range me.CastPermissions {
		if p.Zone == game.ZoneExile && p.Cost == "{0}" && len(p.Cards) == 1 && p.Cards[0].ID == conjured.InstanceID {
			free = true
		}
	}
	if !free {
		t.Error("the conjured planeswalker may not be cast without paying its mana cost")
	}
}

// --- The Wheeling Runner ----------------------------------------------------

func s803bRunnerHit(t *testing.T, yes bool, handCards int) (*game.Game, *game.Player) {
	t.Helper()
	legal := map[string][]string{}
	var pool []game.Card
	for _, id := range []string{"v1", "v2", "v3", "v4", "v5"} {
		legal["pool-"+id] = []string{"vintage"}
		pool = append(pool, s803Card("pool-"+id, "Vintage "+id, "Sorcery", "{1}", 0, 0))
	}
	pool = append(pool, s803Card("pool-banned", "Banned Card", "Sorcery", "{1}", 0, 0))
	s803bInstallLegal(t, legal, pool...)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		for len(me.Hand.Cards) > 0 {
			me.Hand.Cards = me.Hand.Cards[:0]
		}
	})
	for i := 0; i < handCards; i++ {
		effectstest.B13HandCard(me, "Old Card", "Sorcery", "")
	}
	runner := effectstest.B12Push(g, me.ID, "The Wheeling Runner", "Legendary Creature — Splinter Gamer", s803bRunner, 3, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, runner)
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.FrSettle(t, g)
	effectstest.AnswerConfirmFor(t, g, me, yes)
	effectstest.FrSettle(t, g)
	return g, me
}

func TestS803bWheelingRunnerSwapsTheHandForFourVintageLegalCards(t *testing.T) {
	g, me := s803bRunnerHit(t, true, 2)
	if me.Hand.Size() != 4 {
		t.Fatalf("hand %d, want 4", me.Hand.Size())
	}
	seen := map[string]bool{}
	for _, c := range me.Hand.Cards {
		if !c.Conjured || c.Name == "Banned Card" || c.Name == "Old Card" {
			t.Errorf("hand card %q (conjured %v)", c.Name, c.Conjured)
		}
		seen[c.Name] = true
	}
	if len(seen) != 4 {
		t.Errorf("the four cards are not different: %v", seen)
	}
	if n := len(me.Graveyard.Cards); n < 2 {
		t.Errorf("%d cards in the graveyard, want the two discarded", n)
	}
	_ = g
}

func TestS803bWheelingRunnerDecliningOrAnEmptyHandAddsNothing(t *testing.T) {
	_, me := s803bRunnerHit(t, false, 2)
	if me.Hand.Size() != 2 {
		t.Errorf("declined: hand %d, want the 2 kept", me.Hand.Size())
	}
	_, me = s803bRunnerHit(t, true, 0)
	if me.Hand.Size() != 0 {
		t.Errorf("an empty hand discarded: hand %d, want 0", me.Hand.Size())
	}
}

func TestS803bWheelingRunnerSpendsAnyTypeOnCardsThatDidntStartInTheDeck(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = nil
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "The Wheeling Runner", "Legendary Creature — Splinter Gamer", s803bRunner, 3, 4)
	effectstest.AdvanceToMain(t, g)
	own := uuid.New()
	conj := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: own, Name: "Own Bear", TypeLine: "Creature — Bear", ManaCost: "{U}{C}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(game.Card{InstanceID: conj, Name: "Conjured Bear", TypeLine: "Creature — Bear", ManaCost: "{U}{C}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID, Conjured: true, NotFromStartingDeck: true})
	})
	effectstest.B06AddMana(me, "R", "G")
	if err := g.CastSpell(me.ID, own, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a card from the starting deck was cast with red and green for {U}{C}")
	}
	if err := g.CastSpell(me.ID, conj, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a conjured card could not be cast with any type of mana: %v", err)
	}
}
