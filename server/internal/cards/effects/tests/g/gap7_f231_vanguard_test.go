package testsg

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gap7_f231_vanguard_test.go — the vanguards of GAP7 batch f231 (S82 #6479,
// seam S7-20, ADR 0232), each played from its real catalog entry while it
// sits in its owner's command zone.

const (
	f231Slum       = "7a56659d-51ad-4f01-a4f9-1bd5f76f364c"
	f231Sakashima  = "513a27a0-1fcf-4c39-b2a9-587afd2e6cba"
	f231Serra      = "4d9defdb-0a88-4dbb-ba3b-f5e05966ac62"
	f231Seshiro    = "f516b9cc-3e9f-4ddf-a139-f9fdf4eef722"
	f231Sisters    = "0415bb62-819c-4c42-bc76-b9cfa9f5bb51"
	f231Sliver     = "fa019b10-ccbd-45d5-9dcf-b2cf5cdee928"
	f231Squee      = "78225f7c-c56b-464a-9e91-e1d798e3e678"
	f231Tiger      = "a22d88eb-4d2f-4515-91d4-6195723c57a2"
	f231Stonehewer = "c11d27dc-ce50-450d-8632-6c3665be2577"
	f231Stuffy     = "0560653f-b78e-48b3-b166-9106a0b8e57d"
)

func TestF231VanguardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f231Slum: "Rumbling Slum Avatar", f231Sakashima: "Sakashima the Impostor Avatar",
		f231Serra: "Serra Angel Avatar", f231Seshiro: "Seshiro the Anointed Avatar", f231Sisters: "Sisters of Stone Death Avatar",
		f231Sliver: "Sliver Queen Avatar", f231Squee: "Squee, Goblin Nabob Avatar",
		f231Tiger: "Stalking Tiger Avatar", f231Stonehewer: "Stonehewer Giant Avatar",
		f231Stuffy: "Stuffy Doll Avatar",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// "At the beginning of your upkeep, Rumbling Slum Avatar deals 1 damage to
// each opponent." — every opponent, on my upkeep only.
func TestF231RumblingSlumAvatarPingsEachOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f231Slum, 1, 1)
	before := make([]int, len(g.Seats))
	for i, p := range g.Seats {
		before[i] = p.Life
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	for i, p := range g.Seats {
		if p.Life != before[i] {
			t.Fatalf("seat %d life %d → %d on an opponent's upkeep", i, before[i], p.Life)
		}
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	for i, p := range g.Seats {
		want := before[i] - 1
		if i == 0 {
			want = before[i]
		}
		if p.Life != want {
			t.Errorf("seat %d life %d → %d, want %d", i, before[i], p.Life, want)
		}
	}
}

// "{2}: Choose a creature you control. It becomes a copy of target creature
// except for its name." — the chosen creature is its owner's pick, not a
// target, and keeps its name; the copy has no end.
func TestF231SakashimaTheImpostorAvatarCopiesExceptTheName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f231Sakashima, 0, 1)
	mine := effectstest.B12Creature(g, me.ID, "Lump", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Other", "Creature — Bear", 1, 1)
	wolf := effectstest.B12Creature(g, opp.ID, "Wolf", "Creature — Wolf", 5, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "U")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(wolf)}); err == nil {
		t.Fatal("activated for {1}")
	}
	effectstest.B06AddMana(me, "U")
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(wolf)})
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if p == nil {
		t.Fatal("no pick for the creature that becomes the copy")
	}
	if !effectstest.HasID(p.ChooseCards, mine) || !effectstest.HasID(p.ChooseCards, other) || effectstest.HasID(p.ChooseCards, wolf) {
		t.Errorf("offered %v, want my two creatures and not the opponent's", p.ChooseCards)
	}
	if err := g.ResolveOwnPermanents(p.ID, me.ID, []uuid.UUID{mine}); err != nil {
		t.Fatalf("ResolveOwnPermanents: %v", err)
	}
	if pw, tough := effectstest.EffectivePTOf(t, g, mine); pw != 5 || tough != 4 {
		t.Errorf("the chosen creature is %d/%d, want 5/4", pw, tough)
	}
	c := effectstest.FindBattlefieldCardForTest(g, mine)
	if c.Effective().Name != "Lump" {
		t.Errorf("the copy is named %q, want its own name Lump", c.Effective().Name)
	}
	if !c.HasSubtype("Wolf") {
		t.Error("the copy is not a Wolf")
	}
	if pw, tough := effectstest.EffectivePTOf(t, g, other); pw != 1 || tough != 1 {
		t.Errorf("the other creature is %d/%d, want 1/1", pw, tough)
	}
	// Indefinitely: it survives the turn.
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if pw, _ := effectstest.EffectivePTOf(t, g, mine); pw != 5 {
		t.Errorf("the copy ended with the turn (power %d)", pw)
	}
}

// "Whenever you cast a spell, you gain 2 life." — any spell of mine, no one
// else's.
func TestF231SerraAngelAvatarGainsLifePerSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.GiveVanguard(t, g, me, f231Serra, 0, -1)
	effectstest.AdvanceToMainOf(t, g, 0)
	life := me.Life
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{Name: "Shock", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}}, "R", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+2 {
		t.Errorf("life %d → %d, want +2", life, me.Life)
	}
	effectstest.AdvanceToMainOf(t, g, 1)
	life = me.Life
	if err := effectstest.SocB19CastWithPool(g, opp, game.Card{Name: "Shock", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}}, "R", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("an opponent's spell changed my life %d → %d", life, me.Life)
	}
}

// "Each creature you control must be blocked if able." — mine only.
// "{4}: Exile target creature that's blocking a creature you control." — a
// creature blocking one of mine, not one that blocks someone else's or none.
func TestF231SistersOfStoneDeathAvatar(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f231Sisters, 1, -5)
	attacker := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2)
	bystander := effectstest.B12Creature(g, opp.ID, "Bystander", "Creature — Bear", 2, 2)
	blocksMine := func(id uuid.UUID) bool {
		g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
		for _, r := range effectstest.FindBattlefieldCardForTest(g, id).Effective().BlockRequirements {
			if r.Kind == game.BlockRequirementMustBeBlocked {
				return true
			}
		}
		return false
	}
	if !blocksMine(attacker) {
		t.Error("my creature has no must-be-blocked requirement")
	}
	if blocksMine(theirs) {
		t.Error("an opponent's creature must be blocked")
	}
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, blocker).BlockingTarget = attacker
		effectstest.FindBattlefieldCardForTest(g, theirs).AttackingTarget = me.ID
		effectstest.FindBattlefieldCardForTest(g, bystander).BlockingTarget = uuid.New()
	})
	for _, id := range []uuid.UUID{attacker, bystander} {
		effectstest.B06AddMana(me, "W", "W", "W", "W")
		if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(id)}); err == nil {
			t.Fatalf("a creature that is not blocking one of mine was a legal target")
		}
	}
	effectstest.B06AddMana(me, "W", "W", "W")
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.B06AddMana(me, "W", "W", "W")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(blocker)}); err == nil {
		t.Fatal("activated for {3}")
	}
	effectstest.B06AddMana(me, "W")
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(blocker)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(blocker) || !effectstest.InExile(g, blocker) {
		t.Error("the blocking creature was not exiled")
	}
	if !g.Battlefield.Contains(theirs) || !g.Battlefield.Contains(bystander) {
		t.Error("another creature left the battlefield")
	}
}

// the pool of f231Sliver and f231Stonehewer.
type f231Pool struct{ cards []game.Card }

func (p f231Pool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p f231Pool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func f231WithPool(t *testing.T, cards ...game.Card) {
	t.Helper()
	for i := range cards {
		cards[i].OracleID = "f231-pool-" + cards[i].Name
	}
	prev := game.CatalogCardPool
	game.CatalogCardPool = f231Pool{cards: cards}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

func f231PoolCard(name, typeLine, cost string, p, tough int) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost, Power: p, Toughness: tough}
}

// "Whenever you cast a non-Sliver creature spell, exile that spell. If you
// do, create a token that's a copy of a random non-Shapeshifter Sliver
// creature card with the same mana value as that spell."
func TestF231SliverQueenAvatarTradesASpellForASliverToken(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	f231WithPool(t,
		f231PoolCard("Two Sliver", "Creature — Sliver", "{1}{G}", 2, 2),
		f231PoolCard("Shifting Sliver", "Creature — Shapeshifter Sliver", "{1}{G}", 2, 2),
		f231PoolCard("Three Sliver", "Creature — Sliver", "{2}{G}", 3, 3),
		f231PoolCard("Two Bear", "Creature — Bear", "{1}{G}", 2, 2),
	)
	effectstest.GiveVanguard(t, g, me, f231Sliver, 0, 7)
	effectstest.AdvanceToMainOf(t, g, 0)
	// A noncreature spell, and a Sliver spell, do nothing.
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{Name: "Shock", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}}, "R", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	sl := uuid.New()
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{InstanceID: sl, Name: "Real Sliver", TypeLine: "Creature — Sliver", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 1, Toughness: 1}, "G", 2, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(sl) {
		t.Fatal("a Sliver spell was exiled")
	}
	// A non-Sliver creature spell of mana value 2 becomes a copy of the only
	// eligible Sliver, never the Shapeshifter.
	bear := uuid.New()
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{InstanceID: bear, Name: "Cast Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2}, "G", 2, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) || !effectstest.InExile(g, bear) {
		t.Error("the non-Sliver spell was not exiled")
	}
	var made []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() {
			made = append(made, c)
		}
	}
	if len(made) != 1 || made[0].Name != "Two Sliver" {
		t.Errorf("tokens %v, want one copy of Two Sliver", made)
	}
	// A mana value no Sliver has makes no token, and the spell is still exiled.
	big := uuid.New()
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{InstanceID: big, Name: "Big Bear", TypeLine: "Creature — Bear", ManaCost: "{4}{G}", Colors: []string{"G"}, Power: 4, Toughness: 4}, "G", 5, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, big) {
		t.Error("the mana value 5 spell was not exiled")
	}
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d tokens, want still 1", n)
	}
}

// "{1}: Prevent the next 1 damage that would be dealt to target creature you
// control this turn." — one point, once.
func TestF231SqueeGoblinNabobAvatarPreventsOneDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	v := effectstest.GiveVanguard(t, g, me, f231Squee, 3, -4)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 5)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 5)
	src := effectstest.B12Creature(g, opp.ID, "Source", "Creature — Bear", 2, 5)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "W")
	if err := g.ActivateCatalogAbility(me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(theirs)}); err == nil {
		t.Fatal("an opponent's creature was a legal target")
	}
	effectstest.B16Activate(t, g, me.ID, v, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(mine)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Damage(t, g, src, mine, 3)
	if got := effectstest.DamageMarkedOn(g, mine); got != 2 {
		t.Errorf("%d damage marked, want 2 (one prevented)", got)
	}
}

// "Whenever you cast a creature spell, you may pay {1}. If you do, draw a
// card."
func TestF231StalkingTigerAvatarDrawsForOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f231Tiger, 0, 2)
	effectstest.AdvanceToMainOf(t, g, 0)
	elf := func() game.Card {
		return game.Card{Name: "Elf", TypeLine: "Creature — Elf", ManaCost: "{G}", Colors: []string{"G"}, Power: 1, Toughness: 1}
	}
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{Name: "Shock", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}}, "R", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, me.ID) {
		t.Fatal("a noncreature spell offered a card")
	}
	hand := me.Hand.Size()
	if err := effectstest.SocB19CastWithPool(g, me, elf(), "G", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.B06AddMana(me, "G")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand {
		t.Fatalf("declining drew a card (hand %d → %d)", hand, me.Hand.Size())
	}
	if err := effectstest.SocB19CastWithPool(g, me, elf(), "G", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.B06AddMana(me, "G")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d → %d, want +1 for the payment", hand, me.Hand.Size())
	}
}

// "Whenever a creature you control enters, create a token that's a copy of a
// random Equipment card with mana value less than that creature's mana
// value. Attach that Equipment to that creature."
func TestF231StonehewerGiantAvatarEquipsEntrants(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	f231WithPool(t,
		f231PoolCard("Cheap Blade", "Artifact — Equipment", "{1}", 0, 0),
		f231PoolCard("Dear Blade", "Artifact — Equipment", "{5}", 0, 0),
		f231PoolCard("Cheap Rock", "Artifact", "{1}", 0, 0),
	)
	effectstest.GiveVanguard(t, g, me, f231Stonehewer, 1, -5)
	effectstest.AdvanceToMainOf(t, g, 0)
	body := uuid.New()
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{InstanceID: body, Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{2}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2}, "G", 3, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var tok *game.Card
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.IsToken() && c.Controller == me.ID {
			tok = c
		}
	}
	if tok == nil || tok.Name != "Cheap Blade" {
		t.Fatalf("token %v, want a Cheap Blade (the only Equipment cheaper than 3)", tok)
	}
	if !effectstest.AttachedToNow(t, g, tok.InstanceID, body) {
		t.Error("the Equipment is not attached to the creature that entered")
	}
	// A mana value 1 creature has no cheaper Equipment.
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() {
			n++
		}
	}
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{Name: "Imp", TypeLine: "Creature — Imp", ManaCost: "{G}", Colors: []string{"G"}, Power: 1, Toughness: 1}, "G", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	m := 0
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() {
			m++
		}
	}
	if m != n {
		t.Errorf("a mana value 1 creature made %d tokens", m-n)
	}
}

// "{0}: If damage would be dealt to you this turn by a source of your choice,
// prevent that damage. Stuffy Doll Avatar deals damage to you and target
// opponent or planeswalker equal to half the damage prevented this way,
// rounded up. Activate only once each turn."
func TestF231StuffyDollAvatarReflectsHalfTheDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	v := effectstest.GiveVanguard(t, g, me, f231Stuffy, 0, -6)
	src := effectstest.Pr7Creature(g, opp.ID, "Dragon", 5, "R")
	bystander := effectstest.Pr7Creature(g, other.ID, "Bystander", 5, "R")
	effectstest.AdvanceToMain(t, g)
	params := game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}
	if err := g.ActivateCatalogAbility(opp.ID, v, 0, params); err == nil {
		t.Fatal("an opponent activated my vanguard")
	}
	effectstest.Pr7Activate(t, g, me.ID, v, 0, params)
	effectstest.Pr7Choose(t, g, me.ID, src)
	if err := g.ActivateCatalogAbility(me.ID, v, 0, params); err == nil {
		t.Fatal("activated a second time in one turn")
	}
	mine, theirs, others := me.Life, opp.Life, other.Life
	effectstest.Pr7Hit(t, g, bystander, me.ID, 4)
	if me.Life != mine-4 {
		t.Fatalf("damage from a source I did not choose: life %d → %d, want -4", mine, me.Life)
	}
	mine = me.Life
	effectstest.Pr7Hit(t, g, src, me.ID, 5)
	// 5 prevented: half rounded up is 3, to me and to the target.
	if me.Life != mine-3 || opp.Life != theirs-3 || other.Life != others {
		t.Errorf("life me %d→%d (want -3), target %d→%d (want -3), other %d→%d (want 0)", mine, me.Life, theirs, opp.Life, others, other.Life)
	}
	mine, theirs = me.Life, opp.Life
	effectstest.Pr7Hit(t, g, src, me.ID, 2)
	if me.Life != mine-1 || opp.Life != theirs-1 {
		t.Errorf("a second hit: me %d→%d, target %d→%d, want -1 each", mine, me.Life, theirs, opp.Life)
	}
	// The next turn the ability is available again.
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	if err := g.ActivateCatalogAbility(me.ID, v, 0, params); err != nil {
		t.Errorf("not available the next turn: %v", err)
	}
}

// "At the beginning of the game, choose a creature type. Creatures you control,
// creature spells you control, and creature cards you own in any zone other than
// the battlefield or the stack have the chosen type in addition to their other
// types." — the choice itself is made before the deal (game's
// TestAVanguardsStartOfGameTypeChoiceHoldsTheDealAndIsStored); here the type is
// the vanguard's, and it reaches my creatures, my creature spells and my creature
// cards off the battlefield, and nothing else.
func TestF231SeshiroTheAnointedAvatarAddsTheChosenType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.GiveVanguardForTest(me.ID, game.Card{Name: "Seshiro the Anointed Avatar", TypeLine: "Vanguard", OracleID: f231Seshiro, LifeModifier: -1, NamedTribe: "Goblin"})
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	rock := effectstest.PushPermanentForTest(g, me.ID, "Rock", "", "Artifact")
	inHand := effectstest.HandCardForTest(me, "Hand Bear", "Creature — Bear", "")
	spellInHand := effectstest.HandCardForTest(me, "Hand Shock", "Instant", "")
	theirHand := effectstest.HandCardForTest(opp, "Their Hand Bear", "Creature — Bear", "")
	inLibrary := effectstest.SeedLibraryTop(me, "Library Bear", "Creature — Bear", "{1}{G}")
	g.WithWriteLock(func() { me.Library.Cards[0].TypeLine = "Creature — Bear"; g.RecomputeLayersIfStaleLocked() })
	g.BumpLayerVersionForTest()
	has := func(id uuid.UUID) (got bool) {
		g.WithWriteLock(func() {
			g.RecomputeLayersIfStaleLocked()
			if c, ok := g.LookupCardForEffect(id); ok {
				got = slices.Contains(c.Effective().Subtypes, "Goblin")
			}
			for _, c := range g.Stack.Cards {
				if c.InstanceID == id {
					got = slices.Contains(c.Effective().Subtypes, "Goblin")
				}
			}
		})
		return got
	}
	for name, id := range map[string]uuid.UUID{"my creature": mine, "my creature card in hand": inHand, "my creature card in my library": inLibrary} {
		if !has(id) {
			t.Errorf("%s lacks the chosen type", name)
		}
	}
	for name, id := range map[string]uuid.UUID{"an opponent's creature": theirs, "an opponent's creature card in hand": theirHand, "an artifact": rock, "a noncreature card in hand": spellInHand} {
		if has(id) {
			t.Errorf("%s has the chosen type", name)
		}
	}
	// A creature spell I cast is a Goblin on the stack.
	effectstest.AdvanceToMainOf(t, g, 0)
	spell := uuid.New()
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{InstanceID: spell, Name: "Cast Bear", TypeLine: "Creature — Bear", ManaCost: "{G}", Colors: []string{"G"}, Power: 2, Toughness: 2}, "G", 1, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if !has(spell) {
		t.Error("my creature spell lacks the chosen type on the stack")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !has(spell) || !g.Battlefield.Contains(spell) {
		t.Error("the creature lacks the chosen type on the battlefield")
	}
}

// With no type chosen yet the statics add nothing.
func TestF231SeshiroTheAnointedAvatarAddsNothingBeforeAType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, f231Seshiro, 0, -1)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if c := effectstest.FindBattlefieldCardForTest(g, mine); len(c.Effective().Subtypes) != 1 {
		t.Errorf("subtypes %v, want just Bear", c.Effective().Subtypes)
	}
}
