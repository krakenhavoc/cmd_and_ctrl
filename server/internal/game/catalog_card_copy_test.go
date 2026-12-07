package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// catalog_card_copy_test.go — S82 GAP8 seam S8-03 (#6479): the catalog pool
// filters read name, colours, legality, first set and the game-changer flag;
// a random draw of several catalog cards draws different ones; and a copy of
// a catalog card is made outside the game and offered, one permission over a
// set when only some may be cast.

func TestCatalogCardFilterReadsTheS803Facts(t *testing.T) {
	urza := CatalogCardFacts{OracleID: "u", Name: "Urza's Tower", TypeLine: "Land — Urza's Tower", Legal: []string{"legacy", "vintage"}, OriginalSet: "atq"}
	grixis := CatalogCardFacts{OracleID: "g", Name: "Sedris, the Traitor King", TypeLine: "Legendary Creature — Zombie Warrior", Colors: []string{"B", "R", "U"}, GameChanger: true}
	mono := CatalogCardFacts{OracleID: "m", Name: "Mono Blue", TypeLine: "Instant", Colors: []string{"U"}}
	cases := []struct {
		name string
		f    CatalogCardFilter
		c    CatalogCardFacts
		want bool
	}{
		{"name has Urza", CatalogCardFilter{NameContains: "urza"}, urza, true},
		{"name lacks Urza", CatalogCardFilter{NameContains: "Urza"}, grixis, false},
		{"exactly UBR", CatalogCardFilter{Colors: []string{"U", "B", "R"}, HasColors: true}, grixis, true},
		{"UBR is not mono blue", CatalogCardFilter{Colors: []string{"U", "B", "R"}, HasColors: true}, mono, false},
		{"colourless asks for no colours", CatalogCardFilter{HasColors: true}, urza, true},
		{"colourless is not mono blue", CatalogCardFilter{HasColors: true}, mono, false},
		{"vintage-legal", CatalogCardFilter{LegalIn: []string{"vintage"}}, urza, true},
		{"not legal anywhere named", CatalogCardFilter{LegalIn: []string{"vintage"}}, grixis, false},
		{"from Antiquities", CatalogCardFilter{OriginalSet: "ATQ"}, urza, true},
		{"not from Legends", CatalogCardFilter{OriginalSet: "leg"}, urza, false},
		{"a game changer", CatalogCardFilter{GameChanger: true}, grixis, true},
		{"not a game changer", CatalogCardFilter{GameChanger: true}, mono, false},
	}
	for _, tc := range cases {
		if got := tc.f.Matches(tc.c); got != tc.want {
			t.Errorf("%s: Matches = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestCatalogTemplateForEffectReadsThePool(t *testing.T) {
	prev := CatalogCardPool
	CatalogCardPool = nil
	if _, ok := CatalogTemplateForEffect("x"); ok {
		t.Error("a template with no pool installed")
	}
	CatalogCardPool = prev
	bolt := poolCard("Pool Bolt", "Instant", "{R}")
	withCatalogPool(t, bolt)
	got, ok := CatalogTemplateForEffect(bolt.OracleID)
	if !ok || got.Name != "Pool Bolt" {
		t.Errorf("template = %+v, %v", got, ok)
	}
	if _, ok := CatalogTemplateForEffect("not-in-the-pool"); ok {
		t.Error("a template for a card the pool lacks")
	}
}

func TestRandomCatalogCardsDrawsDifferentCards(t *testing.T) {
	withCatalogPool(t,
		poolCard("Instant A", "Instant", "{U}"), poolCard("Instant B", "Instant", "{U}"),
		poolCard("Instant C", "Instant", "{1}{U}"), poolCard("Instant D", "Instant", "{2}{U}"),
		poolCard("A Creature", "Creature — Bear", "{1}{G}"))
	g := newFourPlayerActiveGame(t)
	d := RandomDraw{Player: g.Seats[0].ID, Source: uuid.New()}
	for i := 0; i < 8; i++ {
		var got []Card
		g.WithWriteLock(func() { got = g.RandomCatalogCardsForEffect(d, CatalogCardFilter{CardType: "instant"}, 3) })
		if len(got) != 3 {
			t.Fatalf("drew %d cards, want 3", len(got))
		}
		seen := map[string]bool{}
		for _, c := range got {
			if !c.IsInstant() {
				t.Errorf("drew %s, not an instant", c.Name)
			}
			if seen[c.Name] {
				t.Errorf("drew %s twice", c.Name)
			}
			seen[c.Name] = true
		}
	}
	var all []Card
	g.WithWriteLock(func() { all = g.RandomCatalogCardsForEffect(d, CatalogCardFilter{CardType: "instant"}, 10) })
	if len(all) != 4 {
		t.Errorf("asked for ten of four instants, drew %d", len(all))
	}
}

func TestCopyCatalogCardsOffersOneCastOverTheSet(t *testing.T) {
	a, b, c := poolCard("Copy A", "Instant", "{U}"), poolCard("Copy B", "Instant", "{1}{U}"), poolCard("Copy C", "Sorcery", "{2}{U}")
	g := newFourPlayerActiveGame(t)
	me := g.Seats[0]
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		ids = g.CopyCatalogCardsAndOfferCastForEffect(CardCopyOffer{Player: me.ID, SourceName: "Test", Cost: "{0}", MaxCasts: 1}, []Card{a, b, c})
	})
	if len(ids) != 3 {
		t.Fatalf("made %d copies, want 3", len(ids))
	}
	side := me.SideboardCards()
	if len(side) != 3 {
		t.Fatalf("the outside container holds %d cards, want 3", len(side))
	}
	for _, cp := range side {
		if !cp.CardCopy || cp.Owner != me.ID {
			t.Errorf("%s: CardCopy %v, owner %v", cp.Name, cp.CardCopy, cp.Owner)
		}
	}
	var perms []CastPermission
	for _, p := range me.CastPermissions {
		if p.Scope == ScopeCards && p.Zone == ZoneOutside {
			perms = append(perms, p)
		}
	}
	if len(perms) != 1 || perms[0].CastsLeft != 1 || !perms[0].AnyNumber || perms[0].Cost != "{0}" || len(perms[0].Cards) != 3 {
		t.Fatalf("permissions = %+v; want one over the three copies, one cast, free", perms)
	}
	g.WithWriteLock(func() {
		g.withdrawCardCopyOffersLocked(me.ID, ids, nil)
		g.cardCopySweepSBALocked()
	})
	if n := len(me.SideboardCards()); n != 0 {
		t.Errorf("%d copies nobody may cast are still outside the game", n)
	}
}

func TestCopyCatalogCardsOffersEachCopyWithoutALimit(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		g.CopyCatalogCardsAndOfferCastForEffect(CardCopyOffer{Player: me.ID, SourceName: "Test"}, []Card{poolCard("One", "Instant", "{U}"), poolCard("Two", "Instant", "{U}")})
	})
	n := 0
	for _, p := range me.CastPermissions {
		if p.Scope == ScopeCards && p.Zone == ZoneOutside {
			n++
			if len(p.Cards) != 1 || p.CastsLeft != 0 || p.Cost != "" {
				t.Errorf("permission %+v; want one copy each at its own cost", p)
			}
		}
	}
	if n != 2 {
		t.Errorf("%d permissions, want 2", n)
	}
	g.WithWriteLock(func() {
		if got := g.CopyCatalogCardsAndOfferCastForEffect(CardCopyOffer{Player: uuid.New()}, []Card{poolCard("X", "Instant", "{U}")}); got != nil {
			t.Errorf("a player not in the game got copies %v", got)
		}
	})
}

func TestCatalogCardFilterReadsSupertypeAndIdenticalManaCost(t *testing.T) {
	legend := FactsOfCatalogCard(poolCard("Pool Legend", "Legendary Creature — Elf", "{1}{G}{G}"))
	elf := FactsOfCatalogCard(poolCard("Pool Elf", "Creature — Elf", "{G}{1}{G}"))
	other := FactsOfCatalogCard(poolCard("Pool Other", "Creature — Elf", "{2}{G}"))
	free := FactsOfCatalogCard(poolCard("Pool Free", "Creature — Construct", ""))
	cases := []struct {
		name string
		f    CatalogCardFilter
		c    CatalogCardFacts
		want bool
	}{
		{"legendary", CatalogCardFilter{Supertype: "legendary"}, legend, true},
		{"not legendary", CatalogCardFilter{Supertype: "legendary"}, elf, false},
		{"same cost in another order", CatalogCardFilter{ManaCost: "{1}{G}{G}", HasManaCost: true}, elf, true},
		{"same mana value, another cost", CatalogCardFilter{ManaCost: "{1}{G}{G}", HasManaCost: true}, other, false},
		{"no mana cost asks for none", CatalogCardFilter{HasManaCost: true}, free, true},
		{"no mana cost is not {2}{G}", CatalogCardFilter{HasManaCost: true}, other, false},
	}
	for _, tc := range cases {
		if got := tc.f.Matches(tc.c); got != tc.want {
			t.Errorf("%s: Matches = %v, want %v", tc.name, got, tc.want)
		}
	}
	if SameManaCost("{2}{G}", "{1}{1}{G}") {
		t.Error("{2}{G} read as {1}{1}{G}")
	}
}

var (
	catalogNameTold     string
	catalogNameTailTest = RegisterTail("test/s803-catalog-name", func(_ *Game, o TailOutcome) error {
		catalogNameTold = o.Tail.Word
		return nil
	})
)

// A "choose a <quality> card name" prompt over the catalog offers only the
// matching catalog names, refuses any other, keeps its vocabulary through a
// snapshot, and hands the vocabulary's spelling to its tail.
func TestCatalogCardNameChoiceIsAClosedVocabulary(t *testing.T) {
	withCatalogPool(t,
		poolCard("Pool Bear", "Creature — Bear", "{1}{G}"),
		poolCard("Pool Ogre", "Creature — Ogre", "{G}{1}"),
		poolCard("Pool Bolt", "Instant", "{1}{G}"),
		poolCard("Pool Giant", "Creature — Giant", "{2}{G}"))
	f := CatalogCardFilter{CardType: "creature", ManaCost: "{1}{G}", HasManaCost: true}
	names := CatalogCardNamesForEffect(f)
	if len(names) != 2 || names[0] != "Pool Bear" || names[1] != "Pool Ogre" {
		t.Fatalf("vocabulary = %v, want [Pool Bear Pool Ogre]", names)
	}
	if tmpl, ok := CatalogTemplateNamedForEffect("pool ogre", f); !ok || tmpl.Name != "Pool Ogre" {
		t.Errorf("template named pool ogre = %+v, %v", tmpl, ok)
	}
	if _, ok := CatalogTemplateNamedForEffect("Pool Giant", f); ok {
		t.Error("a template for a name the filter leaves out")
	}

	g := newActiveGame(t)
	me := g.Seats[0]
	var choice, none uuid.UUID
	g.WithWriteLock(func() {
		choice = g.QueueCatalogCardNameChoiceKeyedForEffect(me.ID, uuid.New(), "Test — choose a creature card name", names,
			KeyedTail{Ref: catalogNameTailTest, Player: me.ID})
		none = g.QueueCatalogCardNameChoiceKeyedForEffect(me.ID, uuid.New(), "Test — nothing", nil,
			KeyedTail{Ref: catalogNameTailTest, Player: me.ID})
	})
	if choice == uuid.Nil || none != uuid.Nil {
		t.Fatalf("queued %v and %v; want one prompt and none for an empty vocabulary", choice, none)
	}
	_, restored := roundTrip(t, g)
	var kept []string
	restored.ReadSnapshot(func() {
		for _, c := range restored.PendingChoices {
			if c != nil && c.ID == choice {
				kept = c.NameVocabulary
			}
		}
	})
	if len(kept) != 2 {
		t.Errorf("restored vocabulary = %v", kept)
	}
	for _, bad := range []string{"Pool Giant", "Pool Bolt", "Grizzly Bears"} {
		if err := g.ResolveCardNameChoice(choice, me.ID, bad); !errors.Is(err, ErrInvalidParam) {
			t.Errorf("%q: err = %v, want ErrInvalidParam", bad, err)
		}
	}
	catalogNameTold = ""
	if err := g.ResolveCardNameChoice(choice, me.ID, "  pool BEAR "); err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if catalogNameTold != "Pool Bear" {
		t.Errorf("tail told %q, want the vocabulary's spelling Pool Bear", catalogNameTold)
	}
}
