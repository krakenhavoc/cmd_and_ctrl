package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_spare_keep_test.go — #6858. The generic recruit's colour hold
// (#3604, #6777) ranks above #6690's Keep, so a utility land, a rock or a
// mana creature paid to keep a coloured source untapped even when the
// sources left after the payment, with the land the player can still
// play, cover the held cards' need for that colour without it. The
// payment is now weighed whole against the held cards (autotap_held.go):
// between plans that leave the same cards payable, the one that taps
// fewer utility sources wins.

const (
	testSpareOranRief = "test-6858-oran-rief"
	testSpareGruul    = "test-6858-gruul-signet"
	testSparePath     = "test-6858-path-of-ancestry"
)

func withSpareKeepCatalog(t *testing.T) {
	t.Helper()
	withKeepCatalog(t)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testSpareOranRief:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testSparePath:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B}", Label: "Add one mana of any color in your commander's color identity"}}
		case testSpareGruul:
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{R}{G}", Label: "{1}, {T}: Add {R}{G}"}}
		}
		return keepCostedHook(oracleID)
	})
	stubActivatedFor(t, testSpareOranRief, ActivatedAbilityShape{
		Label:  "{T}: Put a +1/+1 counter on each green creature that entered this turn.",
		Cost:   AbilityCost{Tap: true},
		Effect: func(*Game, *StackItem) error { return nil },
	})
}

// castHeld casts the hand card `spell`, strict and auto-tapped.
func castHeld(t *testing.T, g *Game, p *Player, spell uuid.UUID) {
	t.Helper()
	if err := g.CastSpell(p.ID, spell, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped cast refused: %v", err)
	}
}

// Seed 21223, gruul-counters: Mossborn Hydra's {4}{G} beside a {1}{G}
// card. Forest, Forest, Mountain ×2, Sheltered Thicket, Oran-Rief and
// Gruul Signet: whatever pays, the two sources left make {G}, so Oran-Rief
// stays untapped for its ability.
func TestAutoTapKeepsAUtilityLandWhenTheRestCoversTheColor(t *testing.T) {
	withSpareKeepCatalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	oran := pushBattlefieldForTest(g, p.ID, "Oran-Rief, the Vastwood", "Land", testSpareOranRief)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testKeepCostedForest)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testKeepCostedForest)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testKeepCostedMountain)
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", testKeepCostedMountain)
	pushBattlefieldForTest(g, p.ID, "Sheltered Thicket", "Land — Mountain Forest", "")
	pushBattlefieldForTest(g, p.ID, "Gruul Signet", "Artifact", testSpareGruul)
	pushHandSpell(p, "Shamanic Revelation", "Sorcery", "{3}{G}{G}")
	pushHandSpell(p, "Return of the Wildspeaker", "Instant", "{4}{G}")
	pushHandSpell(p, "Ranger's Guile", "Instant", "{G}")
	hydra := pushHandSpell(p, "Mossborn Hydra", "Creature — Elemental Hydra", "{4}{G}")

	castHeld(t, g, p, hydra)
	if tappedForTest(g, oran) {
		t.Error("Oran-Rief was tapped; the sources left make {G} without it")
	}
}

// Seed 21115, mono-white-weenie: Generous Gift's {2}{W} beside four
// Plains and Mind Stone, with a {1}{W} card in hand. Three Plains pay;
// Mind Stone stays untapped to be cracked.
func TestAutoTapKeepsAUtilityRockBesideFourPlains(t *testing.T) {
	for _, held := range []string{"{1}{W}", "{W}", "{W}{W}{W}", "{2}{W}{W}"} {
		t.Run(held, func(t *testing.T) {
			withSpareKeepCatalog(t)
			g := newActiveGame(t)
			advanceTo(t, g, StepPrecombatMain)
			p := g.Seats[0]
			mind := pushBattlefieldForTest(g, p.ID, "Mind Stone", "Artifact", testKeepMindStone)
			for range 4 {
				pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "")
			}
			pushHandSpell(p, "Held", "Creature — Human", held)
			gift := pushHandSpell(p, "Generous Gift", "Instant", "{2}{W}")

			castHeld(t, g, p, gift)
			if tappedForTest(g, mind) {
				t.Error("Mind Stone was tapped beside four Plains")
			}
		})
	}
}

// mindStoneTable is four Plains and Mind Stone (on the battlefield
// first, so board order alone picks it), with `held` in hand and,
// when `land`, a Plains the player can still play.
func mindStoneTable(t *testing.T, held string, land bool) (*Game, *Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	withSpareKeepCatalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	mind := pushBattlefieldForTest(g, p.ID, "Mind Stone", "Artifact", testKeepMindStone)
	for range 4 {
		pushBattlefieldForTest(g, p.ID, "Plains", "Basic Land — Plains", "")
	}
	pushHandSpell(p, "Held", "Creature — Human", held)
	if land {
		pushTypedCardToHandWithCost(p, "Plains", "Basic Land — Plains", "")
	}
	gift := pushHandSpell(p, "Generous Gift", "Instant", "{2}{W}")
	return g, p, mind, gift
}

// The land drop covers the colour: with a Plains in hand, three Plains
// pay Generous Gift and the Plains left, Mind Stone and the Plains played
// still pay a {W}{W} or {1}{W}{W} card, so Mind Stone stays untapped.
// The hold used to count the land as mana but not as a white source.
func TestAutoTapCountsTheLandDropAsASourceOfItsColor(t *testing.T) {
	for _, held := range []string{"{W}{W}", "{1}{W}{W}"} {
		t.Run(held, func(t *testing.T) {
			g, p, mind, gift := mindStoneTable(t, held, true)
			castHeld(t, g, p, gift)
			if tappedForTest(g, mind) {
				t.Error("Mind Stone was tapped; the Plains in hand covers the white the held card needs")
			}
		})
	}
}

// The guard: with no land to play, only Mind Stone and two Plains keep
// {W}{W} payable, so the rock pays and two Plains stay.
func TestAutoTapStillTapsTheRockWhenTheColorIsShort(t *testing.T) {
	g, p, mind, gift := mindStoneTable(t, "{W}{W}", false)
	castHeld(t, g, p, gift)
	if !tappedForTest(g, mind) {
		t.Error("Mind Stone stayed untapped and left {W}{W} unpayable")
	}
}

// Seed 21009, mono-black-aristocrats: Wurmcoil Engine's {6} beside a
// {1}{B} card and a Swamp to play. Five Swamps and Path of Ancestry pay;
// Strip Mine stays untapped. Either source left, with the Swamp played,
// pays the held card.
//
// tap34 (#7880): the seed's hand also held Village Rites and Viscera
// Seer, {B} each, and those two are payable together only from Path of
// Ancestry and the Swamp played, so with both held Strip Mine pays
// (TestAutoTapSpendsAStripMineToKeepTwoHeldBlackCards). Here one of them
// is held, and Strip Mine still stays untapped.
func TestAutoTapKeepsAStripMineWhenTheLandDropCoversTheColor(t *testing.T) {
	g, p, strip, _, wurmcoil := stripMineTable(t)
	pushHandSpell(p, "Village Rites", "Instant", "{B}")
	pushHandSpell(p, "Carrion Feeder", "Creature — Zombie", "{1}{B}")

	castHeld(t, g, p, wurmcoil)
	if tappedForTest(g, strip) {
		t.Error("Strip Mine was tapped; Path of Ancestry and the Swamp in hand pay the held cards")
	}
}

// tap34 (#7880): with Village Rites and Viscera Seer both held, Strip
// Mine and the Swamp played make one {B}, and Path of Ancestry and the
// Swamp make two. Held cards rank above a Keep source (ADR 0136), so
// Strip Mine pays and Path of Ancestry stays for the second {B}.
func TestAutoTapSpendsAStripMineToKeepTwoHeldBlackCards(t *testing.T) {
	g, p, strip, path, wurmcoil := stripMineTable(t)
	pushHandSpell(p, "Village Rites", "Instant", "{B}")
	pushHandSpell(p, "Viscera Seer", "Creature — Vampire Wizard", "{B}")
	pushHandSpell(p, "Carrion Feeder", "Creature — Zombie", "{1}{B}")

	castHeld(t, g, p, wurmcoil)
	if !tappedForTest(g, strip) || tappedForTest(g, path) {
		t.Errorf("Strip Mine tapped %v, Path of Ancestry tapped %v; want Strip Mine to pay and Path to stay for the second {B}",
			tappedForTest(g, strip), tappedForTest(g, path))
	}
}

// stripMineTable is seed 21009's board: Strip Mine, five Swamps and
// Path of Ancestry, a Swamp to play, and Wurmcoil Engine to cast.
func stripMineTable(t *testing.T) (g *Game, p *Player, strip, path, wurmcoil uuid.UUID) {
	t.Helper()
	withSpareKeepCatalog(t)
	g = newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p = g.Seats[0]
	strip = pushBattlefieldForTest(g, p.ID, "Strip Mine", "Land", testKeepStripMine)
	for range 5 {
		pushBattlefieldForTest(g, p.ID, "Swamp", "Basic Land — Swamp", "")
	}
	path = pushBattlefieldForTest(g, p.ID, "Path of Ancestry", "Land", testSparePath)
	pushTypedCardToHandWithCost(p, "Swamp", "Basic Land — Swamp", "")
	wurmcoil = pushHandSpell(p, "Wurmcoil Engine", "Artifact Creature — Phyrexian Wurm", "{6}")
	return g, p, strip, path, wurmcoil
}

// #6777's land-drop case with a Mountain in hand: Person of Interest's
// {3}{R} with four Mountains and a Strip Mine beside Impact Tremors
// {1}{R}. The Mountain played pays the {R}, so four Mountains pay and the
// Strip Mine stays untapped.
func TestAutoTapLeavesTheStripMineWhenTheLandDropMakesTheColor(t *testing.T) {
	withKeepCatalog(t)
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	spell := pushHandSpell(p, "Person of Interest", "Creature — Human Rogue", "{3}{R}")
	pushHandSpell(p, "Impact Tremors", "Enchantment", "{1}{R}")
	pushTypedCardToHandWithCost(p, "Mountain", "Basic Land — Mountain", "")
	strip := pushBattlefieldForTest(g, p.ID, "Strip Mine", "Land", testKeepStripMine)
	for range 4 {
		pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	}

	if got := paidDemandPlan(t, g, p, spell, "{3}{R}"); got[strip] || len(got) != 4 {
		t.Errorf("plan = %v, want the four Mountains and not the Strip Mine (%v)", got, strip)
	}
}
