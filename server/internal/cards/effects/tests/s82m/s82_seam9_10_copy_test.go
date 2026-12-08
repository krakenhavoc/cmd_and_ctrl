package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_10_copy_test.go — S9-10 (#6479): copy effects II. Every copy
// is made through the engine's own paths, on the real catalog rows.

const (
	s910Thunderbond = "5728bbea-74ae-4f55-9d59-43ce8d11c895"
	s910Misty       = "e875898b-a6cf-437b-970b-457fc8620c6a"
	s910EnsoulRing  = "e0e9eaae-ecb0-4f2f-8f61-6a15319ebd36"
	s910Zone        = "4761bc3e-ded5-45c9-be05-8a143c30eb39"
	s910Cosplayzer  = "6a82d247-749f-48ff-acad-414553f02fcd"
	s910Pyromancer  = "29b3cb3e-aeb1-43eb-8095-9f7881aa34bd"
	s910Mini        = "68f61e52-a00e-493a-b2b4-fc87bc85b3e7"
)

func TestS910CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s910Thunderbond: "Thunderbond Vanguard",
		s910Misty:       "The Misty Stepper",
		s910EnsoulRing:  "Ensoul Ring",
		s910Zone:        "Higher Level Zone Monster",
		s910Cosplayzer:  "The Cosplayzer",
		s910Mini:        "The Miniaturizer",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// s910Tokens creates n 1/1 Soldier tokens (or a noncreature Clue when
// `clue`) for `controller` through the engine's token path.
func s910Tokens(t *testing.T, g *game.Game, controller uuid.UUID, n int, clue bool) []uuid.UUID {
	t.Helper()
	tmpl := game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1, PrintedPTKnown: true}
	if clue {
		tmpl = game.Card{Name: "Clue", TypeLine: "Token Artifact — Clue"}
	}
	var made []uuid.UUID
	g.WithWriteLock(func() {
		var err error
		made, err = g.CreateTokensForEffect(controller, tmpl, n, game.TokenEntryOptions{})
		if err != nil {
			t.Fatalf("CreateTokensForEffect: %v", err)
		}
	})
	return made
}

// --- Thunderbond Vanguard ----------------------------------------------

func TestThunderbondVanguardMakesCreatureTokensEnterAsCopies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	van := effectstest.B12Push(g, me.ID, "Thunderbond Vanguard", "Creature — Human Warrior", s910Thunderbond, 0, 0)
	bear := effectstest.SeedBear(g, me.ID)

	if c := effectstest.DcCard(t, g, van); c.Effective().Power != 2 || c.Effective().Toughness != 2 {
		t.Fatalf("Vanguard is %d/%d with two creatures, want 2/2", c.Effective().Power, c.Effective().Toughness)
	}
	toks := s910Tokens(t, g, me.ID, 2, false)
	for _, id := range toks {
		tc := effectstest.DcCard(t, g, id)
		if tc.Name != "Thunderbond Vanguard" || !tc.IsToken() || tc.OracleID != s910Thunderbond {
			t.Fatalf("a Soldier token entered as %q (token %v, oracle %q), want a token Thunderbond Vanguard", tc.Name, tc.IsToken(), tc.OracleID)
		}
		// Four creatures now: both copies have the CDA too.
		if tc.Effective().Power != 4 || tc.Effective().Toughness != 4 {
			t.Errorf("token copy is %d/%d, want 4/4 (four creatures)", tc.Effective().Power, tc.Effective().Toughness)
		}
	}
	// A nontoken creature is not a token: the bear stays a Bear, and so
	// does a card entering later.
	if c := effectstest.DcCard(t, g, bear); c.Name != "Bear" {
		t.Errorf("the nontoken Bear became %q", c.Name)
	}
	// A noncreature token enters as itself.
	for _, id := range s910Tokens(t, g, me.ID, 1, true) {
		if c := effectstest.DcCard(t, g, id); c.Name != "Clue" {
			t.Errorf("a Clue token entered as %q, want itself: the clause says creature token", c.Name)
		}
	}
	// "You control": an opponent's token enters as itself.
	for _, id := range s910Tokens(t, g, opp.ID, 1, false) {
		if c := effectstest.DcCard(t, g, id); c.Name != "Soldier" {
			t.Errorf("an opponent's token entered as %q, want itself", c.Name)
		}
	}
}

// --- The Misty Stepper -------------------------------------------------

func s910SplitSecond(g *game.Game, spell uuid.UUID) bool {
	var out bool
	g.ReadSnapshot(func() { out = g.SpellHasSplitSecondForEffect(spell) })
	return out
}

func TestTheMistyStepperCopiesYourCreatureKeepingItsNameAndOtherAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	giant := effectstest.SeedCopyableCreature(g, me.ID, "Hill Giant", "Creature — Giant", 3, 3)
	effectstest.SeedCopyableCreature(g, opp.ID, "Their Giant", "Creature — Giant", 5, 5)

	var asked []uuid.UUID
	stepper := effectstest.CastCatalogSpell(t, g, "The Misty Stepper", "Legendary Creature — Human Wizard", s910Misty, nil)
	for i := 0; i < 32 && effectstest.CopyPrompt(g) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	if c := effectstest.CopyPrompt(g); c != nil {
		asked = c.CopyOptions
	}
	if len(asked) != 1 || asked[0] != giant {
		t.Fatalf("copy options %v, want only my Hill Giant (a creature you control)", asked)
	}
	effectstest.ResolveWithCopyChoice(t, g, giant)
	c := effectstest.DcCard(t, g, stepper)
	if c.Name != "The Misty Stepper" || c.Effective().Power != 3 || c.Effective().Toughness != 3 || !c.HasCardType("Creature") {
		t.Fatalf("Stepper entered as %q %d/%d, want a 3/3 named The Misty Stepper", c.Name, c.Effective().Power, c.Effective().Toughness)
	}
	if c.HasSupertype("Legendary") {
		t.Error("the copy is legendary: the Hill Giant it copies is not")
	}
	effectstest.AssertRestrictions(t, g, stepper, game.CantBeBlocked)

	// Spells you cast have split second; an opponent's do not.
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	if !s910SplitSecond(g, bolt) || !g.SplitSecondActive {
		t.Fatal("a spell cast by the copy's controller has no split second")
	}
	effectstest.PassPriorityAroundTable(t, g)

	// CR 707.9a: the grant is copiable. A Clone of the Stepper is a Hill
	// Giant named The Misty Stepper that can't be blocked.
	clone := effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	effectstest.ResolveWithCopyChoice(t, g, stepper)
	cc := effectstest.DcCard(t, g, clone)
	if cc.Name != "The Misty Stepper" || cc.Effective().Power != 3 {
		t.Fatalf("Clone of the Stepper is %q %d/%d", cc.Name, cc.Effective().Power, cc.Effective().Toughness)
	}
	effectstest.AssertRestrictions(t, g, clone, game.CantBeBlocked)
}

// Uncopied, the Stepper is itself: a 2/2 that can't be blocked and gives
// its controller's spells split second. Another player's spell gets none.
func TestTheMistyStepperUncopiedGivesOnlyItsControllersSpellsSplitSecond(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	stepper := effectstest.B12Push(g, opp.ID, "The Misty Stepper", "Legendary Creature — Human Wizard", s910Misty, 2, 2)
	effectstest.AssertRestrictions(t, g, stepper, game.CantBeBlocked)

	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	if s910SplitSecond(g, bolt) || g.SplitSecondActive {
		t.Error("my spell has split second from an opponent's Misty Stepper")
	}
	_ = me
}

// --- Ensoul Ring -------------------------------------------------------

// s910Pool is a catalog card pool (CR 707.13's Oracle reference) holding
// exactly `cards`.
type s910Pool struct{ cards []game.Card }

func (p s910Pool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p s910Pool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func s910InstallSolRing(t *testing.T) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = s910Pool{cards: []game.Card{{
		OracleID: effectstest.SolRingOracle, Name: "Sol Ring", TypeLine: "Artifact", ManaCost: "{1}",
	}}}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

func TestEnsoulRingMakesTheEnchantedPermanentASolRingWhileAttached(t *testing.T) {
	s910InstallSolRing(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	giant := effectstest.SeedCopyableCreature(g, opp.ID, "Hill Giant", "Creature — Giant", 3, 3)
	effectstest.AddCountersForTest(g, giant, game.CounterPlusOne, 1)
	pre := effectstest.DcCard(t, g, giant).Effective()

	ring := effectstest.CastCatalogSpell(t, g, "Ensoul Ring", "Enchantment — Aura", s910EnsoulRing,
		[]game.TargetRef{{Kind: game.TargetCard, ID: giant}})
	effectstest.PassPriorityAroundTable(t, g)

	c := effectstest.DcCard(t, g, giant)
	if c.Name != "Sol Ring" || c.IsCreature() || !c.HasCardType("Artifact") || c.OracleID != effectstest.SolRingOracle {
		t.Fatalf("the enchanted Hill Giant is %q (%s, oracle %q), want a Sol Ring and nothing else", c.Name, c.TypeLine, c.OracleID)
	}
	if len(c.Effective().Colors) != 0 {
		t.Errorf("the Sol Ring copy has colours %v, want none", c.Effective().Colors)
	}
	if c.Counters[game.CounterPlusOne] != 1 || c.Controller != opp.ID {
		t.Errorf("counters %v, controller %v: a copy effect changes neither (CR 707.2)", c.Counters, c.Controller)
	}
	// Its controller can tap it for {C}{C}: Sol Ring's own mana ability.
	if err := g.ActivateManaAbility(opp.ID, giant, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap the Sol Ring copy for mana: %v", err)
	}
	var colorless int
	g.ReadSnapshot(func() { colorless = opp.ManaPool.CountColor("C") })
	if colorless != 2 {
		t.Errorf("the Sol Ring copy made %d colorless mana, want 2", colorless)
	}

	// The static ends with the Aura: destroy it and the Giant is back.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(ring); err != nil {
			t.Fatalf("destroy Ensoul Ring: %v", err)
		}
	})
	back := effectstest.DcCard(t, g, giant)
	if back.Name != "Hill Giant" || !back.IsCreature() || back.Effective().Power != pre.Power || back.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("after Ensoul Ring left, the permanent is %q %d/%d (counters %v), want the Hill Giant it was, with its counter",
			back.Name, back.Effective().Power, back.Effective().Toughness, back.Counters)
	}
	_ = me
}

// Ensoul Ring enchants only a nonland permanent.
func TestEnsoulRingCannotEnchantALand(t *testing.T) {
	s910InstallSolRing(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	land := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Island",
		TypeLine: "Basic Land — Island", Owner: me.ID, Controller: me.ID})
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Ensoul Ring", TypeLine: "Enchantment — Aura",
		OracleID: s910EnsoulRing, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: land}}}); err == nil {
		t.Fatal("Ensoul Ring was cast targeting a land")
	}
}

// --- Higher Level Zone Monster -----------------------------------------

func s910ColorPrompt(g *game.Game) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceColor {
			return c
		}
	}
	return nil
}

// s910CastZoneMonster casts the Monster, picks `pick` to copy and answers
// the colour question with `colors`. It returns the Monster's ID.
func s910CastZoneMonster(t *testing.T, g *game.Game, pick uuid.UUID, colors string) uuid.UUID {
	t.Helper()
	id := effectstest.CastCatalogSpell(t, g, "Higher Level Zone Monster", "Creature — Shapeshifter", s910Zone, nil)
	for i := 0; i < 32 && effectstest.CopyPrompt(g) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	c := effectstest.CopyPrompt(g)
	if c == nil {
		t.Fatal("no copy prompt")
	}
	if err := g.ResolveCopyTarget(c.ID, c.Chooser, pick); err != nil {
		t.Fatalf("ResolveCopyTarget: %v", err)
	}
	if pick == uuid.Nil {
		return id
	}
	cp := s910ColorPrompt(g)
	if cp == nil || !cp.ColorMulti {
		t.Fatal("no colour question after the copy pick")
	}
	if effectstest.OnBattlefieldNow(g, id) {
		t.Fatal("the Monster entered before its colours were chosen")
	}
	if err := g.ResolveColorChoice(cp.ID, cp.Chooser, colors); err != nil {
		t.Fatalf("ResolveColorChoice: %v", err)
	}
	return id
}

func TestHigherLevelZoneMonsterCopiesWithACounterAndAddedColors(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	giant := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Hill Giant", TypeLine: "Creature — Giant", OracleID: "oracle-Hill Giant",
		ManaCost: "{3}{R}", Colors: []string{"R"}, Power: 3, Toughness: 3, PrintedPTKnown: true,
		Owner: opp.ID, Controller: opp.ID,
	})
	id := s910CastZoneMonster(t, g, giant, "wu")
	c := effectstest.DcCard(t, g, id)
	if c.Name != "Hill Giant" || c.Counters[game.CounterPlusOne] != 1 {
		t.Fatalf("Monster entered as %q with counters %v, want a Hill Giant with one +1/+1 counter", c.Name, c.Counters)
	}
	if got := c.Colors; len(got) != 3 || got[0] != "W" || got[1] != "U" || got[2] != "R" {
		t.Errorf("colours %v, want W U R (the copied red plus white and blue)", got)
	}
	// The colours are copiable (CR 707.9b): a Clone of it is white, blue
	// and red, with no counter.
	clone := effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	effectstest.ResolveWithCopyChoice(t, g, id)
	cc := effectstest.DcCard(t, g, clone)
	if len(cc.Colors) != 3 || cc.Counters[game.CounterPlusOne] != 0 {
		t.Errorf("a Clone of the Monster: colours %v counters %v, want W U R and no counter", cc.Colors, cc.Counters)
	}
	// The original Giant is untouched.
	if gc := effectstest.DcCard(t, g, giant); len(gc.Colors) != 1 {
		t.Errorf("the copied Hill Giant's colours changed: %v", gc.Colors)
	}
}

// Declined, the Monster enters as itself: a 0/0 that dies, with no
// colour question.
func TestHigherLevelZoneMonsterDeclinedAsksNoColors(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.SeedCopyableCreature(g, me.ID, "Hill Giant", "Creature — Giant", 3, 3)
	s910CastZoneMonster(t, g, uuid.Nil, "")
	if s910ColorPrompt(g) != nil {
		t.Error("a declined copy asked for colours")
	}
}

// A restore point taken on the colour question resumes the paused entry:
// the frame is the keyed entry frame, written as data.
func TestHigherLevelZoneMonsterColorQuestionSurvivesARestore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	giant := effectstest.SeedCopyableCreature(g, me.ID, "Hill Giant", "Creature — Giant", 3, 3)
	id := effectstest.CastCatalogSpell(t, g, "Higher Level Zone Monster", "Creature — Shapeshifter", s910Zone, nil)
	for i := 0; i < 32 && effectstest.CopyPrompt(g) == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	c := effectstest.CopyPrompt(g)
	if c == nil {
		t.Fatal("no copy prompt")
	}
	if err := g.ResolveCopyTarget(c.ID, c.Chooser, giant); err != nil {
		t.Fatalf("ResolveCopyTarget: %v", err)
	}
	r := effectstest.RestoreThroughJSON(t, g)
	cp := s910ColorPrompt(r)
	if cp == nil {
		t.Fatal("the restored game has no colour question")
	}
	if err := r.ResolveColorChoice(cp.ID, cp.Chooser, "G"); err != nil {
		t.Fatalf("ResolveColorChoice after restore: %v", err)
	}
	mc := effectstest.DcCard(t, r, id)
	if mc.Name != "Hill Giant" || mc.Counters[game.CounterPlusOne] != 1 || len(mc.Colors) != 1 || mc.Colors[0] != "G" {
		t.Errorf("after the restore the Monster is %q, counters %v, colours %v; want a green Hill Giant with a counter",
			mc.Name, mc.Counters, mc.Colors)
	}
}

// --- The Cosplayzer ----------------------------------------------------

// s910Settle passes priority until the stack is empty, answering every
// re-target prompt with `keep`.
func s910Settle(t *testing.T, g *game.Game, keep game.TargetRef) {
	t.Helper()
	for i := 0; i < 64; i++ {
		if c := effectstest.PendingOfKind(g, game.PendingChoicePickTarget); c != nil {
			if err := g.ResolvePickTargets(c.ID, c.Chooser, []game.TargetRef{keep}); err != nil {
				t.Fatalf("ResolvePickTargets: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	t.Fatal("the stack never settled")
}

func TestTheCosplayzerCopiesTheFirstAbilityEachTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	pyro := effectstest.B12Push(g, opp.ID, "Prodigal Pyromancer", "Creature — Human Wizard", s910Pyromancer, 1, 1)

	z := effectstest.CastCatalogSpell(t, g, "The Cosplayzer", "Legendary Creature — Shapeshifter", s910Cosplayzer, nil)
	effectstest.ResolveWithCopyChoice(t, g, pyro)
	c := effectstest.DcCard(t, g, z)
	if c.Name != "Zrodigal Pyromancer" || c.OracleID != s910Pyromancer || c.HasSupertype("Legendary") {
		t.Fatalf("the Cosplayzer is %q (oracle %q, %s), want a nonlegendary Zrodigal Pyromancer", c.Name, c.OracleID, c.TypeLine)
	}
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == z {
				g.Battlefield.Cards[i].SummonedThisTurn = false
			}
		}
	})

	life := opp.Life
	ping := func() {
		t.Helper()
		if err := g.ActivateCatalogAbility(me.ID, z, 0, game.ActivateAbilityParams{
			Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
		}); err != nil {
			t.Fatalf("activate the copied ping: %v", err)
		}
		s910Settle(t, g, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
	}
	ping()
	if got := life - opp.Life; got != 2 {
		t.Fatalf("the first activation this turn dealt %d, want 2 (it and its copy)", got)
	}
	// The second activation this turn is not the first: no copy.
	effectstest.UntapForTest(g, z)
	life = opp.Life
	ping()
	if got := life - opp.Life; got != 1 {
		t.Errorf("the second activation this turn dealt %d, want 1", got)
	}
	// The copied Pyromancer itself is untouched.
	if pc := effectstest.DcCard(t, g, pyro); pc.Name != "Prodigal Pyromancer" {
		t.Errorf("the original became %q", pc.Name)
	}
}

func TestFirstLetterZ(t *testing.T) {
	for in, want := range map[string]string{
		"Hill Giant": "Zill Giant", "Zombie": "Zombie", "\"Ach! Hans, Run!\"": "\"Zch! Hans, Run!\"", "": "",
	} {
		if got := effects.FirstLetterZ(in); got != want {
			t.Errorf("FirstLetterZ(%q) = %q, want %q", in, got, want)
		}
	}
}

// --- The Miniaturizer --------------------------------------------------

func TestTheMiniaturizerSoospectsUpToOneCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.SeedBear(g, opp.ID)
	effectstest.CastCatalogSpell(t, g, "The Miniaturizer", "Legendary Creature — Human Artificer", s910Mini, nil)
	for i := 0; i < 32; i++ {
		if c := effectstest.PendingOfKind(g, game.PendingChoicePickTarget); c != nil {
			if err := g.ResolvePickTargets(c.ID, c.Chooser, []game.TargetRef{{Kind: game.TargetCard, ID: bear}}); err != nil {
				t.Fatalf("pick: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	effectstest.AssertKeywords(t, g, bear, "first strike")
	effectstest.AssertRestrictions(t, g, bear, game.CantBlock)
	// Indefinite: it is still soospected next turn.
	effectstest.AdvanceToEndStepOf(t, g, g.Turn.ActiveSeat)
	effectstest.AssertRestrictions(t, g, bear, game.CantBlock)
}

func TestTheMiniaturizerMakesAnEquipmentTokenCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	mini := effectstest.B12Push(g, me.ID, "The Miniaturizer", "Legendary Creature — Human Artificer", s910Mini, 5, 5)
	host := effectstest.SeedBear(g, me.ID)
	ogre := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: ogre, Name: "Gray Ogre", TypeLine: "Creature — Ogre", OracleID: "oracle-Gray Ogre",
			ManaCost: "{2}{R}", Colors: []string{"R"}, Power: 2, Toughness: 2, PrintedPTKnown: true, Owner: me.ID, Controller: me.ID})
	})
	row := -1
	for i, ab := range game.ActivatedAbilitiesForCard(game.Card{OracleID: s910Mini}) {
		if ab.Label != "" && ab.Label[0] == '{' {
			row = i
		}
	}
	if row < 0 {
		t.Fatal("no {4}{W} row")
	}
	if err := g.ActivateCatalogAbility(me.ID, mini, row, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with an empty pool")
	}
	effectstest.B06AddMana(me, "W", "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, mini, row, game.ActivateAbilityParams{Strict: true, ExileIDs: []uuid.UUID{ogre}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var tok game.Card
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.IsToken() && c.Name == "Gray Ogre" {
			tok = c
		}
	}
	if tok.InstanceID == uuid.Nil {
		t.Fatal("no Gray Ogre token")
	}
	tc := effectstest.DcCard(t, g, tok.InstanceID)
	if tc.IsCreature() || !tc.HasCardType("Artifact") || !tc.HasSubtype("Equipment") || tc.HasSubtype("Ogre") {
		t.Fatalf("the token is %q, want an Equipment artifact token and no creature", tc.TypeLine)
	}
	// Equip {2}{R}: its mana cost.
	equip := -1
	for i, ab := range game.ActivatedAbilitiesForCard(tc) {
		if ab.Label == "Equip — pay a cost equal to its mana cost" {
			equip = i
		}
	}
	if equip < 0 {
		t.Fatal("the token has no equip ability")
	}
	params := game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: host}}}
	effectstest.B06AddMana(me, "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, tok.InstanceID, equip, params); err == nil {
		t.Fatal("equipped paying {3} with no red: the cost is {2}{R}")
	}
	effectstest.B06AddMana(me, "R")
	if err := g.ActivateCatalogAbility(me.ID, tok.InstanceID, equip, params); err != nil {
		t.Fatalf("equip paying {2}{R}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if hc := effectstest.DcCard(t, g, host); hc.Effective().Power != 4 || hc.Effective().Toughness != 4 {
		t.Errorf("the equipped Bear is %d/%d, want 4/4 (+2/+2, the Ogre's power)", hc.Effective().Power, hc.Effective().Toughness)
	}
}

// A triggered ability is copied too: the Cosplayzer entering as a copy of
// Elvish Visionary has the Visionary's enters trigger, the first ability
// of it this turn, so it draws twice; its own copy trigger's placement is
// not the first and copies nothing.
func TestTheCosplayzerCopiesTheFirstTriggeredAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	visionary := effectstest.B12Push(g, me.ID, "Elvish Visionary", "Creature — Elf Shaman", "c6a3a882-a127-4590-93d7-679ef4313efe", 1, 1)
	g.WithWriteLock(func() {
		for i := 0; i < 5; i++ {
			me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
		}
	})
	z := effectstest.CastCatalogSpell(t, g, "The Cosplayzer", "Legendary Creature — Shapeshifter", s910Cosplayzer, nil)
	hand := len(me.Hand.Cards)
	effectstest.ResolveWithCopyChoice(t, g, visionary)
	if c := effectstest.DcCard(t, g, z); c.Name != "Zlvish Visionary" {
		t.Fatalf("the Cosplayzer is %q, want Zlvish Visionary", c.Name)
	}
	if got := len(me.Hand.Cards) - hand; got != 2 {
		t.Errorf("drew %d, want 2 (the enters trigger and its copy)", got)
	}
}
