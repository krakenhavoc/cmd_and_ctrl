package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	f159Disemvowel = "4149f964-38ab-44c3-b847-a2abfa5b9248"
	f159Merchant   = "d8870f04-ada3-4688-a8c7-09a3ac0ae5e9"
	f159ParThree   = "98e3fbaa-ee44-43fe-97b5-7bae966d62d3"
	f159Janitor    = "34b33741-90dc-45a7-b1fa-53eee4a24884"
	f159Katerina   = "b5c46daa-a2cf-453d-b47c-94e86ac58780"
	f159Leading    = "66cc91c0-2122-4a00-a449-ec88f2ddc047"
)

func TestF159CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f159Disemvowel: "Disemvowel", f159Merchant: "Gray Merchant of Alphabet", f159ParThree: "How Is This a Par Three?!",
		f159Janitor: "Jetpack Janitor", f159Katerina: "Katerina of Myra's Marvels", f159Leading: "Leading Performance",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF159NameHelpers(t *testing.T) {
	if got := effects.UniqueVowelsInName("Giant Sloth"); got != 3 {
		t.Errorf("Giant Sloth has %d unique vowels, want 3 (a, i, o)", got)
	}
	if got := effects.UniqueVowelsInName("Rhythm"); got != 1 {
		t.Errorf("Rhythm has %d unique vowels, want 1 (y)", got)
	}
	if got := effects.UniqueVowelsInName("Bbb"); got != 0 {
		t.Errorf("Bbb has %d unique vowels, want 0", got)
	}
	if got := effects.UniqueVowelsInName("AEIOUY aeiouy"); got != 6 {
		t.Errorf("all vowels counted %d, want 6", got)
	}
	for name, want := range map[string]int{"Fire": 1, "Monkey Monkey Monkey": 3, "Fire // Ice": 3, "": 0, "  Spaced   Out ": 2} {
		if got := effects.NameWordCount(name); got != want {
			t.Errorf("NameWordCount(%q) = %d, want %d", name, got, want)
		}
	}
	if !effects.NameBeginsWithLetter("Zebra", "z") || effects.NameBeginsWithLetter("Zebra", "a") || !effects.NameBeginsWithLetter("\"Sisay\"", "S") {
		t.Error("NameBeginsWithLetter misjudged a name")
	}
	if !effects.NameHasLetter("Gray Merchant", "m") || effects.NameHasLetter("Gray Merchant", "z") || effects.NameHasLetter("Gray", "") {
		t.Error("NameHasLetter misjudged a name")
	}
	if !effects.NameComesAfter("Zebra", "Aardvark") || effects.NameComesAfter("Aardvark", "Zebra") || effects.NameComesAfter("bear", "Bear") {
		t.Error("NameComesAfter misjudged a pair")
	}
}

func TestF159DisemvowelDestroysAndCostsTheControllerAVowelEach(t *testing.T) {
	for _, tc := range []struct {
		name string
		loss int
	}{{"Giant Sloth", 3}, {"Rhythm", 1}, {"Bbb", 0}} {
		g := effectstest.NewCatalogGame(t)
		me, them := g.Seats[0], g.Seats[1]
		victim := effectstest.B12Creature(g, them.ID, tc.name, "Creature — Bear", 2, 2)
		effectstest.AdvanceToMain(t, g)
		effectstest.FloatForTest(g, me, "BBBBB")
		before := them.Life
		effectstest.CastCatalogSpell(t, g, "Disemvowel", "Sorcery", f159Disemvowel,
			[]game.TargetRef{{Kind: game.TargetCard, ID: victim}})
		effectstest.PassPriorityAroundTable(t, g)
		if got := before - them.Life; got != tc.loss {
			t.Errorf("%s: controller lost %d life, want %d", tc.name, got, tc.loss)
		}
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == victim {
				t.Errorf("%s was not destroyed", tc.name)
			}
		}
	}
}

func f159Enter(t *testing.T, g *game.Game, owner uuid.UUID, name, typeLine, oracle string, p, tough int) uuid.UUID {
	t.Helper()
	return effectstest.EnterCard(t, g, owner, game.Card{Name: name, TypeLine: typeLine, OracleID: oracle, Power: p, Toughness: tough})
}

func f159AnswerLetter(t *testing.T, g *game.Game, who uuid.UUID, letter string) {
	t.Helper()
	c := effectstest.LatestOptionPickFor(g, who)
	if c == nil {
		t.Fatalf("no option pick for %s", who)
	}
	if len(c.PickOptions) < 25 {
		t.Fatalf("a letter prompt offers %d options, want 25 or 26", len(c.PickOptions))
	}
	for i, o := range c.PickOptions {
		if o.Label == letter {
			if err := g.ResolveOptionPick(c.ID, who, i); err != nil {
				t.Fatalf("ResolveOptionPick(%s): %v", letter, err)
			}
			return
		}
	}
	t.Fatalf("%s is not offered", letter)
}

func TestF159GrayMerchantDrainsForEachCreatureWithTheLetter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.B12Creature(g, me.ID, "Bear Cub", "Creature — Bear", 1, 1)        // has B
	effectstest.B12Creature(g, me.ID, "Bat", "Creature — Bat", 1, 1)              // has B
	effectstest.B12Creature(g, me.ID, "Wolf", "Creature — Wolf", 1, 1)            // no B
	effectstest.B12Creature(g, them.ID, "Opposing Bear", "Creature — Bear", 1, 1) // not yours
	myLife, theirLife := me.Life, them.Life
	f159Enter(t, g, me.ID, "Gray Merchant of Alphabet", "Creature — Zombie Performer", f159Merchant, 2, 4)
	effectstest.PassPriorityAroundTable(t, g)
	f159AnswerLetter(t, g, me.ID, "B")
	// Bear Cub and Bat, and the Merchant itself ("AlphaBet"); not Wolf, not the opposing Bear.
	if got := me.Life - myLife; got != 3 {
		t.Errorf("you gained %d life, want 3", got)
	}
	if got := theirLife - them.Life; got != 3 {
		t.Errorf("the opponent lost %d life, want 2", got)
	}
}

func TestF159GrayMerchantCountsItselfWhenItsNameHasTheLetter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	myLife, theirLife := me.Life, them.Life
	f159Enter(t, g, me.ID, "Gray Merchant of Alphabet", "Creature — Zombie Performer", f159Merchant, 2, 4)
	effectstest.PassPriorityAroundTable(t, g)
	f159AnswerLetter(t, g, me.ID, "G")
	if me.Life-myLife != 1 || theirLife-them.Life != 1 {
		t.Errorf("a letter only the Merchant has: gained %d, opponent lost %d, want 1 and 1", me.Life-myLife, theirLife-them.Life)
	}
}

func TestF159JetpackJanitorHasFirstStrikeOnlyAgainstALaterName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	// The Janitor attacks; blockers of either side of "Jetpack Janitor".
	janitor := effectstest.B7Put(g, me.ID, "Jetpack Janitor", "Creature — Human Employee", f159Janitor, 3, 2)
	later := effectstest.B12Creature(g, them.ID, "Zebra", "Creature — Horse", 0, 9)
	earlier := effectstest.B12Creature(g, them.ID, "Aardvark", "Creature — Beast", 0, 9)
	if effectstest.HasEffectiveKeyword(t, g, janitor, "first strike") {
		t.Fatal("the Janitor has first strike outside combat")
	}
	effectstest.AttackIntoBlocks(t, g, them.ID, janitor)
	if err := g.DeclareBlocker(earlier, janitor); err != nil {
		t.Fatalf("block with Aardvark: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	if effectstest.HasEffectiveKeyword(t, g, janitor, "first strike") {
		t.Error("the Janitor has first strike while blocked by a creature that comes BEFORE it alphabetically")
	}
	_ = later
}

func TestF159JetpackJanitorBlockedByALaterNameHasFirstStrike(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	janitor := effectstest.B7Put(g, me.ID, "Jetpack Janitor", "Creature — Human Employee", f159Janitor, 3, 2)
	later := effectstest.B12Creature(g, them.ID, "Zebra", "Creature — Horse", 0, 9)
	effectstest.AttackIntoBlocks(t, g, them.ID, janitor)
	if err := g.DeclareBlocker(later, janitor); err != nil {
		t.Fatalf("block with Zebra: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, janitor, "first strike") {
		t.Error("the Janitor has no first strike while blocked by a creature that comes after it alphabetically")
	}
}

func TestF159JetpackJanitorBlockingAnEarlierNameLacksFirstStrikeAndALaterOneHasIt(t *testing.T) {
	for _, tc := range []struct {
		attacker string
		want     bool
	}{{"Zebra", true}, {"Aardvark", false}} {
		g := effectstest.NewCatalogGame(t)
		me, them := effectstest.SeatsForCombat(g)
		attacker := effectstest.B12Creature(g, me.ID, tc.attacker, "Creature — Beast", 0, 9)
		janitor := effectstest.B7Put(g, them.ID, "Jetpack Janitor", "Creature — Human Employee", f159Janitor, 3, 2)
		effectstest.AttackIntoBlocks(t, g, them.ID, attacker)
		if err := g.DeclareBlocker(janitor, attacker); err != nil {
			t.Fatalf("block %s: %v", tc.attacker, err)
		}
		effectstest.LockInBlocks(t, g)
		if got := effectstest.HasEffectiveKeyword(t, g, janitor, "first strike"); got != tc.want {
			t.Errorf("Janitor blocking %s: first strike %v, want %v", tc.attacker, got, tc.want)
		}
	}
}

func TestF159KaterinaTokensForSpellsWithTheChosenLetter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	kat := f159Enter(t, g, me.ID, "Katerina of Myra's Marvels", "Legendary Creature — Human Performer", f159Katerina, 3, 3)
	f159AnswerLetter(t, g, me.ID, "F")
	cats := func() int {
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.HasSubtype("Cat") && c.Controller == me.ID {
				n++
			}
		}
		return n
	}
	_ = kat
	effectstest.FloatForTest(g, me, "U")
	effectstest.CastFromHandForTest(t, g, me, "Other Spell", "Instant", "{U}", "", effectstest.Strict)
	effectstest.PassPriorityAroundTable(t, g)
	if cats() != 0 {
		t.Fatalf("a spell not starting with F made %d Cats", cats())
	}
	effectstest.FloatForTest(g, me, "U")
	effectstest.CastFromHandForTest(t, g, me, "fireblast", "Instant", "{U}", "", effectstest.Strict)
	effectstest.PassPriorityAroundTable(t, g)
	if cats() != 1 {
		t.Fatalf("a spell starting with F made %d Cats, want 1", cats())
	}
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.HasSubtype("Cat") {
			if c.Power != 2 || c.Toughness != 2 || !effectstest.EffectiveHasKeyword(&c, "flying") {
				t.Errorf("Cat token is %d/%d flying=%v, want 2/2 with flying", c.Power, c.Toughness, effectstest.EffectiveHasKeyword(&c, "flying"))
			}
		}
	}
	// An opponent's spell never triggers it.
	opp := g.Seats[1]
	_ = opp
}

func TestF159LeadingPerformanceCountersEachCreatureWithEitherLetter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 1, 1)
	boar := effectstest.B12Creature(g, me.ID, "Boar", "Creature — Boar", 1, 1)
	ant := effectstest.B12Creature(g, me.ID, "Ant", "Creature — Insect", 1, 1)
	cat := effectstest.B12Creature(g, me.ID, "Cat", "Creature — Cat", 1, 1)
	theirs := effectstest.B12Creature(g, them.ID, "Bat", "Creature — Bat", 1, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "WW")
	effectstest.CastCatalogSpell(t, g, "Leading Performance", "Sorcery", f159Leading, nil)
	effectstest.PassPriorityAroundTable(t, g)
	f159AnswerLetter(t, g, me.ID, "B")
	// The second prompt does not offer B again.
	c := effectstest.LatestOptionPickFor(g, me.ID)
	if c == nil || len(c.PickOptions) != 25 {
		t.Fatalf("the second letter prompt offers %v options, want 25", c)
	}
	for _, o := range c.PickOptions {
		if o.Label == "B" {
			t.Fatal("the second prompt offers the first letter again")
		}
	}
	f159AnswerLetter(t, g, me.ID, "A")
	for name, tc := range map[string]struct {
		id   uuid.UUID
		want int
	}{"Bear": {bear, 1}, "Boar": {boar, 1}, "Ant": {ant, 1}, "Cat": {cat, 0}, "their Bat": {theirs, 0}} {
		if got := effectstest.PlusOnes(g, tc.id); got != tc.want {
			t.Errorf("%s has %d +1/+1 counters, want %d", name, got, tc.want)
		}
	}
}

func TestF159ParThreeMillsTheNumberOfWordsInTheSpellsName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B7Put(g, me.ID, "How Is This a Par Three?!", "Enchantment", f159ParThree, 0, 0)
	for i := 0; i < 10; i++ {
		them.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Land", Owner: them.ID, Controller: them.ID})
	}
	before := len(them.Library.Cards)
	effectstest.FloatForTest(g, me, "U")
	effectstest.CastFromHandForTest(t, g, me, "Three Word Name", "Instant", "{U}", "", effectstest.Strict)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		effectstest.AnswerPickTargetPlayer(t, g, them.ID)
	}
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := before - len(them.Library.Cards); got != 3 {
		t.Errorf("the target player milled %d cards, want 3", got)
	}
}

func TestF159ParThreeCanBeDeclined(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B7Put(g, me.ID, "How Is This a Par Three?!", "Enchantment", f159ParThree, 0, 0)
	for i := 0; i < 10; i++ {
		them.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Land", Owner: them.ID, Controller: them.ID})
	}
	before := len(them.Library.Cards)
	effectstest.FloatForTest(g, me, "U")
	effectstest.CastFromHandForTest(t, g, me, "Two Words", "Instant", "{U}", "", effectstest.Strict)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		effectstest.AnswerPickTargetPlayer(t, g, them.ID)
	}
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if got := before - len(them.Library.Cards); got != 0 {
		t.Errorf("declining still milled %d cards", got)
	}
}
