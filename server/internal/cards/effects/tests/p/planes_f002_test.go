package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_f002_test.go — March of the Machine Commander planes, S82 gap7
// batch f002 (#6479). Every test plays the real entry on a Planechase table
// (effectstest.NewPlaneGame).

var (
	f002Ketria    = effectstest.PlaneFixture{Oracle: "f3b27908-ca10-4793-ab8e-6639c73cfadd", Name: "Ketria", TypeLine: "Plane — Ikoria"}
	f002Kharasha  = effectstest.PlaneFixture{Oracle: "256770fe-c17d-45dd-bf05-36eeee240324", Name: "Kharasha Foothills", TypeLine: "Plane — Mongseng"}
	f002Krosa     = effectstest.PlaneFixture{Oracle: "2732b605-7c88-4995-b46e-62dc09e68919", Name: "Krosa", TypeLine: "Plane — Dominaria"}
	f002Littjara  = effectstest.PlaneFixture{Oracle: "0ff2bbed-e435-4108-b02a-564a75abba40", Name: "Littjara", TypeLine: "Plane — Kaldheim"}
	f002Megaflora = effectstest.PlaneFixture{Oracle: "c907333b-eae8-444f-9da3-b193289f19e2", Name: "Megaflora Jungle", TypeLine: "Plane — Gargantikar"}
	f002Naktamun  = effectstest.PlaneFixture{Oracle: "a2048704-0d22-435d-b819-269291f2981e", Name: "Naktamun", TypeLine: "Plane — Amonkhet"}
	f002NewArgive = effectstest.PlaneFixture{Oracle: "08427dab-3874-4a29-bd63-cbd16c1d229d", Name: "New Argive", TypeLine: "Plane — Dominaria"}
	f002Seedcore  = effectstest.PlaneFixture{Oracle: "ab72ff80-738a-4468-aecf-5d806143f791", Name: "Norn's Seedcore", TypeLine: "Plane — New Phyrexia"}
	f002Nyx       = effectstest.PlaneFixture{Oracle: "6552e3dd-ce35-4267-a25e-f5d4dceb8311", Name: "Nyx", TypeLine: "Plane — Theros"}
)

func TestF002PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, f002Ketria, f002Kharasha, f002Krosa, f002Littjara, f002Megaflora,
		f002Naktamun, f002NewArgive, f002Seedcore, f002Nyx)
}

// f002Seats is the active player (the planar controller) and the next seat.
func f002Seats(g *game.Game) (me, opp *game.Player) {
	return g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// f002Push puts a non-catalog permanent with a mana cost on the battlefield.
func f002Push(g *game.Game, owner uuid.UUID, name, typeLine, manaCost string, power, toughness int) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: manaCost,
		Power: power, Toughness: toughness, Owner: owner, Controller: owner,
	})
}

// f002LibraryTop puts a card on top of p's library.
func f002LibraryTop(g *game.Game, p *game.Player, name, typeLine, manaCost string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Library.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: manaCost, Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID})
	})
	return id
}

func f002NoChaosOnBlank(t *testing.T, g *game.Game, plane game.Card, me uuid.UUID) {
	t.Helper()
	rollBlank(t, g, me)
	g.RunStateChecksForTest()
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 0 {
		t.Fatalf("a blank roll triggered %d abilities of %s", n, plane.Name)
	}
}

// --- Krosa -------------------------------------------------------------------

func TestF002KrosaPumpsEveryCreatureWhileFaceUp(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f002Krosa)
	effectstest.AdvanceToMain(t, g)
	me, opp := f002Seats(g)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 1, 3)
	if p, tg := effectstest.EffectivePTOf(t, g, mine); p != 4 || tg != 4 {
		t.Errorf("your creature is %d/%d, want 4/4", p, tg)
	}
	if p, tg := effectstest.EffectivePTOf(t, g, theirs); p != 3 || tg != 5 {
		t.Errorf("an opponent's creature is %d/%d, want 3/5", p, tg)
	}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tg := effectstest.EffectivePTOf(t, g, mine); p != 2 || tg != 2 {
		t.Errorf("after planeswalking away the creature is %d/%d, want 2/2", p, tg)
	}
}

func TestF002KrosaChaosMayAddFiveColours(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f002Krosa)
	effectstest.AdvanceToMain(t, g)
	me, _ := f002Seats(g)
	f002NoChaosOnBlank(t, g, plane, me.ID)

	rollChaos(t, g, me.ID)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PoolSize(g, me.ID); n != 0 {
		t.Fatalf("declined, the pool holds %d mana", n)
	}

	rollChaos(t, g, me.ID)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	if n := effectstest.PoolSize(g, me.ID); n != 5 {
		t.Fatalf("accepted, the pool holds %d mana, want 5", n)
	}
	colors := map[string]int{}
	for _, m := range me.ManaPool {
		colors[m.Color]++
	}
	for _, c := range []string{"W", "U", "B", "R", "G"} {
		if colors[c] != 1 {
			t.Errorf("pool has %d %s, want 1 (pool %v)", colors[c], c, colors)
		}
	}
}

// --- Megaflora Jungle --------------------------------------------------------

func TestF002MegafloraJunglePumpsCheapCreatures(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f002Megaflora)
	effectstest.AdvanceToMain(t, g)
	me, opp := f002Seats(g)
	cheap := f002Push(g, opp.ID, "Cheap", "Creature — Elf", "{1}{G}", 1, 1)
	dear := f002Push(g, me.ID, "Dear", "Creature — Giant", "{2}{G}", 3, 3)
	if p, tg := effectstest.EffectivePTOf(t, g, cheap); p != 3 || tg != 3 {
		t.Errorf("a mana value 2 creature is %d/%d, want 3/3", p, tg)
	}
	if p, tg := effectstest.EffectivePTOf(t, g, dear); p != 3 || tg != 3 {
		t.Errorf("a mana value 3 creature is %d/%d, want 3/3 (no bonus)", p, tg)
	}
}

func TestF002MegafloraJungleChaosMakesAButterfly(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f002Megaflora)
	effectstest.AdvanceToMain(t, g)
	me, _ := f002Seats(g)
	f002NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	bf := effectstest.S58Named(g, me.ID, "Butterfly")
	if len(bf) != 1 {
		t.Fatalf("%d Butterflies, want 1", len(bf))
	}
	b := bf[0]
	if !b.IsToken() || !b.HasSubtype("Insect") || !b.HasColor("G") || !effectstest.HasEffectiveKeyword(t, g, b.InstanceID, "flying") {
		t.Errorf("Butterfly is %q colors %v, want a green Insect token with flying", b.TypeLine, b.Colors)
	}
	// A token has mana value 0, so the plane makes it a 3/3.
	if p, tg := effectstest.EffectivePTOf(t, g, b.InstanceID); p != 3 || tg != 3 {
		t.Errorf("Butterfly is %d/%d, want 3/3 under the plane", p, tg)
	}
}

// --- New Argive --------------------------------------------------------------

func TestF002NewArgivePumpsAttackingHistoricCreatures(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f002NewArgive)
	me, opp := f002Seats(g)
	golem := effectstest.B12Creature(g, me.ID, "Golem", "Artifact Creature — Golem", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, golem, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tg := effectstest.EffectivePTOf(t, g, golem); p != 4 || tg != 4 {
		t.Errorf("the attacking artifact creature is %d/%d, want 4/4", p, tg)
	}
	if p, tg := effectstest.EffectivePTOf(t, g, bear); p != 2 || tg != 2 {
		t.Errorf("the attacking nonhistoric creature is %d/%d, want 2/2", p, tg)
	}
}

func TestF002NewArgiveChaosRevealsToAHistoricCard(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f002NewArgive)
	effectstest.AdvanceToMain(t, g)
	me, _ := f002Seats(g)
	relic := f002LibraryTop(g, me, "Relic", "Artifact", "{1}")
	miss := f002LibraryTop(g, me, "Plain Ogre", "Creature — Ogre", "{2}{R}")
	f002NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(relic) {
		t.Fatal("the historic card was not put into the hand")
	}
	if me.Hand.Contains(miss) {
		t.Error("the nonhistoric card was put into the hand")
	}
	if b, err := me.Library.Bottom(); err != nil || b.InstanceID != miss {
		t.Error("the revealed nonhistoric card is not on the bottom of the library")
	}
}

// --- Naktamun ----------------------------------------------------------------

const f002NaktamunEmbalmRef = "grant:naktamun/embalm:0:0"

func TestF002NaktamunGivesYourCreatureCardsEmbalm(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f002Naktamun)
	effectstest.AdvanceToMain(t, g)
	me, opp := f002Seats(g)
	var dead, theirs uuid.UUID
	g.WithWriteLock(func() {
		dead = uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Dead Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		theirs = uuid.New()
		opp.Graveyard.PushTop(game.Card{InstanceID: theirs, Name: "Their Bear", TypeLine: "Creature — Bear", ManaCost: "{G}", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	})
	sorcery := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead Ritual", "Sorcery")
	g.BumpLayerVersionForTest()

	effectstest.FloatMana(t, g, me, "{G}")
	if err := g.ActivateCatalogAbility(me.ID, dead, 0, game.ActivateAbilityParams{Strict: true, Ref: f002NaktamunEmbalmRef}); err == nil {
		t.Fatal("embalmed for less than the card's mana cost")
	}
	if err := g.ActivateCatalogAbility(me.ID, sorcery, 0, game.ActivateAbilityParams{Strict: true, Ref: f002NaktamunEmbalmRef}); err == nil {
		t.Fatal("a noncreature card has embalm")
	}
	if err := g.ActivateCatalogAbility(opp.ID, theirs, 0, game.ActivateAbilityParams{Strict: true, Ref: f002NaktamunEmbalmRef}); err == nil {
		t.Fatal("a player who is not the planar controller has embalm from the plane")
	}
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, dead, 0, game.ActivateAbilityParams{Strict: true, Ref: f002NaktamunEmbalmRef}); err != nil {
		t.Fatalf("embalm for the card's mana cost: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(dead) {
		t.Error("the embalmed card was not exiled")
	}
	toks := effectstest.S58Named(g, me.ID, "Dead Bear")
	if len(toks) != 1 {
		t.Fatalf("%d embalmed tokens, want 1", len(toks))
	}
	tok := effectstest.LayeredCard(t, g, toks[0].InstanceID)
	if !tok.IsToken() || !tok.HasSubtype("Zombie") || !tok.HasSubtype("Bear") || !tok.HasColor("W") || tok.HasColor("G") || tok.ManaCost != "" {
		t.Errorf("the token is %q colours %v cost %q, want a white Zombie Bear with no mana cost", tok.TypeLine, tok.Effective().Colors, tok.ManaCost)
	}
}

func TestF002NaktamunEmbalmIsSorcerySpeedAndEndsWithThePlane(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f002Naktamun)
	me, _ := f002Seats(g)
	var dead uuid.UUID
	g.WithWriteLock(func() {
		dead = uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: dead, Name: "Dead Bear", TypeLine: "Creature — Bear", ManaCost: "{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	})
	g.BumpLayerVersionForTest()
	effectstest.FloatMana(t, g, me, "{G}")
	if err := g.ActivateCatalogAbility(me.ID, dead, 0, game.ActivateAbilityParams{Strict: true, Ref: f002NaktamunEmbalmRef}); err == nil {
		t.Fatal("embalm was activated in the draw step")
	}
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.FloatMana(t, g, me, "{G}")
	if err := g.ActivateCatalogAbility(me.ID, dead, 0, game.ActivateAbilityParams{Strict: true, Ref: f002NaktamunEmbalmRef}); err == nil {
		t.Fatal("embalm granted by a plane that has been planeswalked away from")
	}
}

func TestF002NaktamunChaosRummages(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f002Naktamun)
	effectstest.AdvanceToMain(t, g)
	me, _ := f002Seats(g)
	f002NoChaosOnBlank(t, g, plane, me.ID)
	hand := me.Hand.Size()
	discard := me.Hand.Cards[0].InstanceID
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.DiscardChoiceFor(g, me.ID) == nil {
		t.Fatal("the planar controller was not offered the discard")
	}
	effectstest.AnswerDiscard(t, g, me.ID, discard)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(discard) {
		t.Error("the discarded card is not in the graveyard")
	}
	if me.Hand.Size() != hand {
		t.Errorf("hand is %d cards, want %d (one discarded, one drawn)", me.Hand.Size(), hand)
	}

	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand {
		t.Errorf("declined, hand is %d cards, want %d (no draw)", me.Hand.Size(), hand)
	}
}

// --- Ketria ------------------------------------------------------------------

func TestF002KetriaPutsTheChosenKeywordCounter(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f002Ketria)
	effectstest.AdvanceToMain(t, g)
	me, opp := f002Seats(g)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	planeswalkToPlane(t, g, f002Ketria.Oracle)
	g.RunStateChecksForTest()
	ch := effectstest.PickTargetPrompt(t, g)
	if err := g.ResolvePickTarget(ch.ID, ch.Chooser, effectstest.CardRef(theirs)); err == nil {
		t.Fatal("an opponent's creature was accepted as \"target creature you control\"")
	}
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	// #8336: each option names the keyword it puts on the creature, so a
	// bot can price it (effects.PutChosenCounterOn).
	if c := effectstest.LatestOptionPickFor(g, me.ID); c != nil {
		for i, kind := range []string{game.CounterVigilance, game.CounterMenace, game.CounterTrample} {
			if i >= len(c.PickOptions) || c.PickOptions[i].Grants != kind || !c.PickOptions[i].GrantsStays ||
				len(c.PickOptions[i].GrantsTo) != 1 || c.PickOptions[i].GrantsTo[0] != bear {
				t.Errorf("option %d is %+v, want it to grant %s to the creature", i, c.PickOptions, kind)
			}
		}
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.CounterOn(g, bear, game.CounterMenace) != 1 || !effectstest.HasEffectiveKeyword(t, g, bear, "menace") {
		t.Error("the chosen menace counter is not on the creature")
	}
	if effectstest.CounterOn(g, bear, game.CounterVigilance)+effectstest.CounterOn(g, bear, game.CounterTrample) != 0 {
		t.Error("a counter that was not chosen was put on")
	}
}

func TestF002KetriaChaosExilesToANonlandPermanent(t *testing.T) {
	for _, onto := range []bool{true, false} {
		g, plane := effectstest.NewPlaneGame(t, f002Ketria)
		effectstest.AdvanceToMain(t, g)
		me, _ := f002Seats(g)
		ogre := f002LibraryTop(g, me, "Ogre", "Creature — Ogre", "{2}{R}")
		instant := f002LibraryTop(g, me, "Shock", "Instant", "{R}")
		land := f002LibraryTop(g, me, "Mountain", "Basic Land — Mountain", "")
		f002NoChaosOnBlank(t, g, plane, me.ID)
		rollChaos(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Exile.Contains(land) || !g.Exile.Contains(instant) {
			t.Fatal("the cards above the nonland permanent card were not exiled")
		}
		effectstest.AnswerConfirmFor(t, g, me, onto)
		effectstest.PassPriorityAroundTable(t, g)
		// A card that changes zones is a new object (CR 400.7).
		onBF := len(effectstest.S58Named(g, me.ID, "Ogre")) == 1
		if onto && !onBF {
			t.Error("accepted, the creature card is not on the battlefield")
		}
		if !onto && (onBF || !me.Hand.Contains(ogre)) {
			t.Error("declined, the creature card is not in the hand")
		}
		if !g.Exile.Contains(land) || !g.Exile.Contains(instant) {
			t.Error("the other exiled cards left exile")
		}
	}
}

// --- Littjara ----------------------------------------------------------------

func TestF002LittjaraMakesAShapeshifterWhenYouPlaneswalkToIt(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f002Littjara)
	effectstest.AdvanceToMain(t, g)
	me, _ := f002Seats(g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Shapeshifter"); n != 0 {
		t.Fatal("the starting plane made a Shapeshifter")
	}
	planeswalkToPlane(t, g, f002Littjara.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	ss := effectstest.S58Named(g, me.ID, "Shapeshifter")
	if len(ss) != 1 {
		t.Fatalf("%d Shapeshifters, want 1", len(ss))
	}
	s := ss[0]
	if s.Power != 2 || s.Toughness != 2 || !s.HasColor("U") || !s.HasSubtype("Elf") {
		t.Errorf("Shapeshifter is %d/%d %v, want a 2/2 blue changeling", s.Power, s.Toughness, s.Colors)
	}
}

func TestF002LittjaraChaosCountersTheChosenType(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f002Littjara)
	effectstest.AdvanceToMain(t, g)
	me, opp := f002Seats(g)
	elf := effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf Druid", 1, 1)
	goblin := effectstest.B12Creature(g, me.ID, "Goblin", "Creature — Goblin", 1, 1)
	changeling := effectstest.PushTribalCreature(g, me.ID, "Changeling", "Creature — Shapeshifter", 1, 1, "changeling")
	theirElf := effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf", 1, 1)
	f002NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	effectstest.PassPriorityAroundTable(t, g)
	for id, want := range map[uuid.UUID]int{elf: 1, changeling: 1, goblin: 0, theirElf: 0} {
		if got := effectstest.CounterOn(g, id, game.CounterPlusOne); got != want {
			c, _ := effectstest.BattlefieldCard(g, id)
			t.Errorf("%s has %d +1/+1 counters, want %d", c.Name, got, want)
		}
	}
}

// --- Nyx ---------------------------------------------------------------------

func TestF002NyxMakesNontokenCreaturesEnchantmentsAndGainsLife(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f002Nyx)
	effectstest.AdvanceToMain(t, g)
	me, opp := f002Seats(g)
	life := me.Life
	bear := effectstest.EnterCreature(t, g, me.ID, "My Bear", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.LayeredCard(t, g, bear).IsEnchantment() {
		t.Error("a nontoken creature is not an enchantment")
	}
	if me.Life != life+1 {
		t.Errorf("life %d after a creature entered, want %d (constellation)", me.Life, life+1)
	}
	effectstest.EnterCreature(t, g, opp.ID, "Their Bear", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 {
		t.Errorf("life %d after an opponent's creature entered, want %d", me.Life, life+1)
	}
	tok := effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Token Bear", TypeLine: "Token Creature — Bear", Power: 1, Toughness: 1})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LayeredCard(t, g, tok).IsEnchantment() {
		t.Error("a token creature became an enchantment")
	}
	if me.Life != life+1 {
		t.Errorf("life %d after a token creature entered, want %d", me.Life, life+1)
	}
}

func TestF002NyxChaosAddsDevotionMana(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f002Nyx)
	effectstest.AdvanceToMain(t, g)
	me, _ := f002Seats(g)
	f002Push(g, me.ID, "Green Bear", "Creature — Bear", "{G}{G}", 2, 2)
	f002Push(g, me.ID, "Green Aura", "Enchantment", "{1}{G}", 0, 0)
	f002NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, me.ID, "G")
	if n := effectstest.PoolSize(g, me.ID); n != 3 {
		t.Fatalf("pool holds %d mana, want 3 (devotion to green)", n)
	}
	for _, m := range me.ManaPool {
		if m.Color != "G" {
			t.Errorf("pool holds %s mana, want only green", m.Color)
		}
	}
}

// --- Kharasha Foothills ------------------------------------------------------

func TestF002KharashaFoothillsCopiesAttackTheOtherOpponents(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f002Kharasha)
	me, opp := f002Seats(g)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	others := []uuid.UUID{}
	for _, p := range g.Seats {
		if p.ID != me.ID && p.ID != opp.ID {
			others = append(others, p.ID)
		}
	}
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	if len(effectstest.S58Named(g, me.ID, "My Bear")) != 1 {
		t.Fatal("a copy entered before every opponent was asked")
	}
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	var copies []game.Card
	for _, c := range effectstest.S58Named(g, me.ID, "My Bear") {
		if c.InstanceID != bear {
			copies = append(copies, c)
		}
	}
	if len(copies) != 1 {
		t.Fatalf("%d copies, want 1 (one opponent accepted)", len(copies))
	}
	cp := copies[0]
	if !cp.IsToken() || !cp.Tapped || cp.AttackingTarget != others[0] {
		t.Errorf("copy token=%v tapped=%v attacking %v, want a tapped token attacking %v", cp.IsToken(), cp.Tapped, cp.AttackingTarget, others[0])
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, cp.InstanceID); ok {
		t.Error("the copy was not exiled at the beginning of the end step")
	}
	if _, ok := effectstest.BattlefieldCard(g, bear); !ok {
		t.Error("the original attacker was exiled")
	}
}

func TestF002KharashaFoothillsIgnoresAttacksOnPlaneswalkers(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f002Kharasha)
	me, opp := f002Seats(g)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	walker := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Walker", TypeLine: "Legendary Planeswalker — Test", Owner: opp.ID, Controller: opp.ID, StartingLoyalty: 5, Counters: map[string]int{game.CounterLoyalty: 5}})
	effectstest.DeclareAttack(t, g, walker, bear)
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 0 {
		t.Fatalf("an attack on a planeswalker triggered the plane %d times", n)
	}
}

func TestF002KharashaFoothillsChaosSacrificesForDamage(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f002Kharasha)
	effectstest.AdvanceToMain(t, g)
	me, opp := f002Seats(g)
	a := effectstest.B12Creature(g, me.ID, "Fodder A", "Creature — Bear", 1, 1)
	b := effectstest.B12Creature(g, me.ID, "Fodder B", "Creature — Bear", 1, 1)
	keep := effectstest.B12Creature(g, me.ID, "Keeper", "Creature — Bear", 1, 1)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Giant", 5, 5)
	f002NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, big)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPermanentPicks(t, g, me.ID, map[uuid.UUID][]uuid.UUID{me.ID: {a, b}})
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if _, ok := effectstest.BattlefieldCard(g, id); ok {
			t.Error("a chosen creature was not sacrificed")
		}
	}
	if _, ok := effectstest.BattlefieldCard(g, keep); !ok {
		t.Error("a creature that was not chosen was sacrificed")
	}
	c, _ := effectstest.BattlefieldCard(g, big)
	if c.DamageMarked != 2 {
		t.Errorf("target has %d damage, want 2", c.DamageMarked)
	}

	// Sacrificing nothing deals nothing.
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, big)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPermanentPicks(t, g, me.ID, map[uuid.UUID][]uuid.UUID{me.ID: nil})
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, big); c.DamageMarked != 2 {
		t.Errorf("target has %d damage after a declined sacrifice, want 2", c.DamageMarked)
	}
}

// --- Norn's Seedcore ---------------------------------------------------------

func TestF002NornsSeedcoreAddsAPlaneWithoutWalkingAway(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f002Seedcore)
	effectstest.AdvanceToMain(t, g)
	planeswalkToPlane(t, g, f002Seedcore.Oracle)
	if n := len(g.PlanarFaceUpCards()); n != 1 {
		t.Fatalf("%d face-up planes right after the planeswalk, want 1", n)
	}
	// The planeswalk trigger makes chaos ensue; the chaos ability then
	// turns up the next plane beside it.
	effectstest.PassPriorityAroundTable(t, g)
	up := g.PlanarFaceUpCards()
	if len(up) != 2 {
		t.Fatalf("%d face-up planes, want 2 (Norn's Seedcore and the revealed plane)", len(up))
	}
	if _, ok := effectstest.FaceUpPlane(g, f002Seedcore.Oracle); !ok {
		t.Error("Norn's Seedcore was planeswalked away from")
	}
}

func TestF002NornsSeedcoreSkipsPhenomenaAndOrdersThem(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f002Seedcore)
	effectstest.AdvanceToMain(t, g)
	me, _ := f002Seats(g)
	f002NoChaosOnBlank(t, g, plane, me.ID)
	var top game.Card
	phen := []uuid.UUID{uuid.New(), uuid.New()}
	g.WithWriteLock(func() {
		top, _ = g.PlanarDeck.Top()
		for i, id := range phen {
			c := game.NewCard([]string{"Phenomenon One", "Phenomenon Two"}[i], uuid.Nil)
			c.InstanceID = id
			c.TypeLine = "Phenomenon"
			c.Layout = "planar"
			g.PlanarDeck.PushTop(c)
		}
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.FaceUpPlane(g, top.OracleID); !ok {
		t.Fatal("the first plane under the phenomena was not turned face up")
	}
	if n := len(g.PlanarFaceUpCards()); n != 2 {
		t.Fatalf("%d face-up cards, want 2", n)
	}
	// Two phenomena were revealed: the player orders them. Phenomenon Two
	// was on top, so it is offered first; pick the second option.
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	n := len(g.PlanarDeck.Cards)
	if n < 2 || g.PlanarDeck.Cards[1].InstanceID != phen[0] || g.PlanarDeck.Cards[0].InstanceID != phen[1] {
		t.Errorf("bottom of the planar deck is not Phenomenon One then Phenomenon Two")
	}
	for _, c := range g.PlanarFaceUpCards() {
		if c.InstanceID == phen[0] || c.InstanceID == phen[1] {
			t.Error("a phenomenon was turned face up")
		}
	}
}

// --- Jund --------------------------------------------------------------------

var f002Jund = effectstest.PlaneFixture{Oracle: "9aa94de8-b114-4479-a771-c7bc0297be58", Name: "Jund", TypeLine: "Plane — Alara"}

// f002CastCreature casts a non-catalog creature card from the active
// player's hand (the mana is waived) and returns its ID.
func f002CastCreature(t *testing.T, g *game.Game, name, manaCost string, colors ...string) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Warrior", ManaCost: manaCost, Colors: colors,
			Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell %s: %v", name, err)
	}
	return id
}

func TestF002JundIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, f002Jund)
}

func TestF002JundGivesBlackRedAndGreenCreatureSpellsDevourFive(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f002Jund)
	effectstest.AdvanceToMain(t, g)
	me, _ := f002Seats(g)
	a := effectstest.PushDevourFodder(g, me.ID, "Fodder A")
	b := effectstest.PushDevourFodder(g, me.ID, "Fodder B")
	keep := effectstest.PushDevourFodder(g, me.ID, "Keeper")
	red := f002CastCreature(t, g, "Red Warrior", "{R}", "R")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntrySacrifice, me.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DevourPlusOnes(g, red); got != 10 {
		t.Fatalf("the red creature entered with %d +1/+1 counters, want 10 (devour 5, two devoured)", got)
	}
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) || !g.Battlefield.Contains(keep) {
		t.Error("the wrong creatures were devoured")
	}

	white := f002CastCreature(t, g, "White Warrior", "{W}", "W")
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceEntrySacrifice {
			t.Fatal("a white creature spell was offered devour")
		}
	}
	if got := effectstest.DevourPlusOnes(g, white); got != 0 {
		t.Errorf("the white creature has %d +1/+1 counters, want 0", got)
	}
}

func TestF002JundDevourOutlastsThePlane(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f002Jund)
	effectstest.AdvanceToMain(t, g)
	me, _ := f002Seats(g)
	a := effectstest.PushDevourFodder(g, me.ID, "Fodder A")
	green := f002CastCreature(t, g, "Green Warrior", "{G}", "G")
	// Resolve only Jund's trigger, then planeswalk away with the spell
	// still on the stack: the spell keeps devour 5 (CR 400.7a).
	g.RunStateChecksForTest()
	for i := 0; i < len(g.Seats) && len(g.StackMeta) > 1; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if !g.Stack.Contains(green) {
		t.Fatal("the creature spell left the stack with Jund's trigger")
	}
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntrySacrifice, me.ID, a)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DevourPlusOnes(g, green); got != 5 {
		t.Fatalf("the creature entered with %d +1/+1 counters, want 5", got)
	}
}

func TestF002JundChaosMakesTwoGoblins(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f002Jund)
	effectstest.AdvanceToMain(t, g)
	me, _ := f002Seats(g)
	f002NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	gob := effectstest.S58Named(g, me.ID, "Goblin")
	if len(gob) != 2 {
		t.Fatalf("%d Goblins, want 2", len(gob))
	}
	for _, c := range gob {
		if !c.IsToken() || c.Power != 1 || c.Toughness != 1 || !c.HasColor("R") {
			t.Errorf("Goblin is %d/%d %v, want a 1/1 red token", c.Power, c.Toughness, c.Colors)
		}
	}
}
