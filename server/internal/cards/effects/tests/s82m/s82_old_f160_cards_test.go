package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	f160Trapezist = "8db4b43d-aabd-45fd-a5f8-6f2a49eec7cf"
	f160PlotArmor = "01518906-8435-4be1-9ff5-ca4994e21046"
	f160Lila      = "a3a68f59-f716-4f5e-80f1-e7a80b77dd77"
)

func TestF160CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f160ArtfulLooter: "Artful Looter", f160Trapezist: "Treacherous Trapezist", f160PlotArmor: "Plot Armor", f160Lila: "Lila, Hospitality Hostess",
		"712fadd9-9805-4b08-9167-eeffd7229d7a": "Well Done",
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

func TestF160NameIsAlliterative(t *testing.T) {
	for name, want := range map[string]bool{
		"Treacherous Trapezist": true, "Monkey Monkey Monkey": true, "Dragon Dance": true,
		"Giant Growth": true, "Gray Merchant of Alphabet": false, "Sword of the Sky": true, "Sword of Fire": false,
		"Lightning Bolt": false, "Bonny Pall, Clearwater": false, "Fire // Ice": false, "": false,
		"Tarmogoyf Terror": true, "tiny tina": false,
	} {
		if got := effects.NameIsAlliterative(name); got != want {
			t.Errorf("NameIsAlliterative(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestF160TrapezistGrantsFlyingToOtherAlliterativeCreaturesYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	trap := effectstest.B7Put(g, me.ID, "Treacherous Trapezist", "Creature — Porcupine Performer", f160Trapezist, 2, 3)
	mine := effectstest.B12Creature(g, me.ID, "Dragon Dancer Doll", "Creature — Doll", 1, 1)
	plain := effectstest.B12Creature(g, me.ID, "Plain Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, them.ID, "Rowdy Raccoon Rascal", "Creature — Raccoon", 1, 1)
	if !effectstest.HasKeywordOf(g, mine, "flying") {
		t.Error("an alliterative creature you control has no flying")
	}
	if effectstest.HasKeywordOf(g, plain, "flying") || effectstest.HasKeywordOf(g, theirs, "flying") {
		t.Error("a non-alliterative or opposing creature has flying")
	}
	if !effectstest.HasKeywordOf(g, trap, "flying") {
		t.Error("the Trapezist lost its printed flying")
	}
}

func TestF160TrapezistScriesWhenYouCastAnAlliterativeSpellOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B7Put(g, me.ID, "Treacherous Trapezist", "Creature — Porcupine Performer", f160Trapezist, 2, 3)
	effectstest.FloatForTest(g, me, "U")
	effectstest.CastFromHandForTest(t, g, me, "Plain Spell", "Instant", "{U}", "", effectstest.Strict)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ScryChoiceFor(g, me.ID) != nil {
		t.Fatal("a non-alliterative spell scried")
	}
	effectstest.FloatForTest(g, me, "U")
	effectstest.CastFromHandForTest(t, g, me, "Silly Sorcery Spell", "Instant", "{U}", "", effectstest.Strict)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ScryChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("an alliterative spell did not scry")
	}
	if len(c.ScryCards) != 2 {
		t.Errorf("scry looked at %d cards, want 2", len(c.ScryCards))
	}
	effectstest.AnswerScryKeepAll(t, g, me.ID)
}

func f160Creature(g *game.Game, owner uuid.UUID, name string, facts *game.PrintedFacts) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
		Owner: owner, Controller: owner, Printed: facts,
	})
}

func TestF160PlotArmorPumpsAndRestrictsBlockersToFlavorText(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	attacker := f160Creature(g, me.ID, "Bear", nil)
	effectstest.AuraCast(t, g, "Plot Armor", f160PlotArmor, attacker)
	if p, tough := effectstest.PtOf(t, g, attacker); p != 4 || tough != 4 {
		t.Fatalf("the enchanted Bear is %d/%d, want 4/4", p, tough)
	}
	wordy := f160Creature(g, them.ID, "Wordy", &game.PrintedFacts{FlavorText: "\"Words.\""})
	blank := f160Creature(g, them.ID, "Blank", &game.PrintedFacts{SetCode: "x"})
	bare := f160Creature(g, them.ID, "Token-ish", nil)
	effectstest.AttackIntoBlocks(t, g, them.ID, attacker)
	if got := effectstest.BlockRefusal(t, g, wordy, attacker); got != "" {
		t.Errorf("a creature with flavor text was refused: %q", got)
	}
	if effectstest.BlockRefusal(t, g, blank, attacker) == "" {
		t.Error("a creature with no flavor text blocked the enchanted creature")
	}
	if effectstest.BlockRefusal(t, g, bare, attacker) == "" {
		t.Error("a creature with no printing blocked the enchanted creature")
	}
}

func TestF160LilaCastsOnlyCommonSpellsFromTheTopAndPumpsGuests(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.ToMain(t, g)
	effectstest.B7Put(g, me.ID, "Lila, Hospitality Hostess", "Legendary Creature — Elf Employee", f160Lila, 3, 3)
	guest := effectstest.B12Creature(g, me.ID, "Visitor", "Creature — Goblin Guest", 1, 1)
	oppGuest := effectstest.B12Creature(g, g.Seats[1].ID, "Their Visitor", "Creature — Goblin Guest", 1, 1)
	if p, _ := effectstest.PtOf(t, g, guest); p != 2 {
		t.Errorf("your Guest has power %d, want 2", p)
	}
	if p, _ := effectstest.PtOf(t, g, oppGuest); p != 1 {
		t.Errorf("an opposing Guest has power %d, want 1", p)
	}

	rare := effectstest.SeedTopOfLibrary(me, game.Card{Name: "Top Rare", TypeLine: "Creature — Elf", ManaCost: "{G}",
		Colors: []string{"G"}, Printed: &game.PrintedFacts{Rarity: "rare"}})
	effectstest.FloatForTest(g, me, "G")
	if err := g.CastSpell(me.ID, rare, game.CastSpellParams{FromZone: "library", Strict: true}); err == nil {
		t.Fatal("a rare spell was cast from the top of the library")
	}
	common := effectstest.SeedTopOfLibrary(me, game.Card{Name: "Top Common", TypeLine: "Creature — Elf", ManaCost: "{G}",
		Colors: []string{"G"}, Printed: &game.PrintedFacts{Rarity: "common"}})
	if err := g.CastSpell(me.ID, common, game.CastSpellParams{FromZone: "library", Strict: true}); err != nil {
		t.Fatalf("a common spell was refused from the top: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)

	bare := effectstest.SeedTopOfLibrary(me, game.Card{Name: "Top Bare", TypeLine: "Creature — Elf", ManaCost: "{G}", Colors: []string{"G"}})
	effectstest.FloatForTest(g, me, "G")
	if err := g.CastSpell(me.ID, bare, game.CastSpellParams{FromZone: "library", Strict: true}); err == nil {
		t.Error("a card with no printing was cast as a common spell")
	}
}

const f160ArtfulLooter = "68097fd5-b2c4-4542-a07e-4e51bcfccdc6"

// f160ArtistCreature moves a creature with the given artist from hand onto the
// battlefield through the real entry path, so the permanent ENTERS and
// triggers. Seed permanents that must not trigger anything use f160SeedCreature.
func f160ArtistCreature(t *testing.T, g *game.Game, owner uuid.UUID, name, artist string) uuid.UUID {
	t.Helper()
	var facts *game.PrintedFacts
	if artist != "" {
		facts = &game.PrintedFacts{Artist: artist}
	}
	id := effectstest.EnterCard(t, g, owner, game.Card{Name: name, TypeLine: "Creature — Bear", Power: 1, Toughness: 1, Printed: facts})
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func f160SeedCreature(g *game.Game, owner uuid.UUID, name, artist string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear", Power: 1, Toughness: 1,
		Owner: owner, Controller: owner, Printed: &game.PrintedFacts{Artist: artist},
	})
}

func f160TappedLooter(g *game.Game, me *game.Player) uuid.UUID {
	id := effectstest.B7Put(g, me.ID, "Artful Looter", "Creature — Human Wizard", f160ArtfulLooter, 1, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	return id
}

func f160IsTapped(g *game.Game, id uuid.UUID) (tapped bool) {
	g.WithWriteLock(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				tapped = c.Tapped
			}
		}
	})
	return tapped
}

func TestF160ArtfulLooterUntapsWhenAPermanentSharesAnArtistWithAnotherYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	f160SeedCreature(g, me.ID, "First", "Rebecca Guay")
	looter := f160TappedLooter(g, me)

	f160ArtistCreature(t, g, me.ID, "Different", "Pete Venters")
	effectstest.PassPriorityAroundTable(t, g)
	if !f160IsTapped(g, looter) {
		t.Error("a permanent with a different artist untapped the Looter")
	}
	f160ArtistCreature(t, g, me.ID, "No Printing", "")
	effectstest.PassPriorityAroundTable(t, g)
	if !f160IsTapped(g, looter) {
		t.Error("a permanent with no printing untapped the Looter")
	}
	f160ArtistCreature(t, g, them.ID, "Opposing Same Artist Alone", "Dave Greco")
	effectstest.PassPriorityAroundTable(t, g)
	if !f160IsTapped(g, looter) {
		t.Error("an opposing permanent sharing an artist only with another opposing permanent untapped the Looter")
	}
	f160ArtistCreature(t, g, me.ID, "Same", "rebecca guay")
	effectstest.PassPriorityAroundTable(t, g)
	if f160IsTapped(g, looter) {
		t.Error("a permanent sharing an artist with another permanent you control did not untap the Looter")
	}
}

func TestF160ArtfulLooterUntapsForAnOpponentsPermanentThatSharesYourArtist(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	f160SeedCreature(g, me.ID, "Mine", "Rebecca Guay")
	looter := f160TappedLooter(g, me)
	f160ArtistCreature(t, g, them.ID, "Theirs", "Rebecca Guay")
	effectstest.PassPriorityAroundTable(t, g)
	if f160IsTapped(g, looter) {
		t.Error("an opposing permanent sharing an artist with one you control did not untap the Looter")
	}
}
