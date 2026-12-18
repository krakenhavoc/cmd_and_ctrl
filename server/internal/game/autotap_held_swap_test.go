package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_held_swap_test.go — #6995 and #6996: the held-card check's swap
// step. Leaving one permanent out lets the planner split the cost afresh,
// and it may keep the wrong lands; swapping one planned permanent for one
// named unplanned one reaches the payment a player would make by hand.

// heldSwapHand puts nonland cards with these costs into p's hand.
func heldSwapHand(p *Player, costs ...string) {
	for _, c := range costs {
		pushHandSpell(p, "Held "+c, "Sorcery", c)
	}
}

func swapTappedOf(g *Game, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if c := findBattlefieldCard(g, id); c != nil && c.Tapped {
			n++
		}
	}
	return n
}

func landsOf(t *testing.T, g *Game, p *Player, n int, name, typeLine string) []uuid.UUID {
	t.Helper()
	var out []uuid.UUID
	for i := 0; i < n; i++ {
		out = append(out, pushBattlefieldForTest(g, p.ID, name, typeLine, ""))
	}
	return out
}

// Seed 36613, r11 (#6996): Hakbal of the Surging Soul with commander
// tax, {6}{G}{U}, from Arch of Orazca, six Forests and five Islands (the
// Islands first on the battlefield, as in the game). The engine tapped
// Arch, four Forests and three Islands; with Arch left out the planner
// tapped four of each, which leaves one Island and strands Alandra's
// {U}{U}, so the climb did not move. Five Forests and three Islands leave
// Arch, a Forest and two Islands: every held card the first plan kept
// payable is still payable, and the utility land is untapped.
func TestAutoTapSwapsAUtilityLandForAForestThatKeepsTheHand(t *testing.T) {
	g := newActiveGame(t)
	toMainPhase(t, g)
	withKeepCatalog(t)
	me := g.Seats[0]
	arch := pushBattlefieldForTest(g, me.ID, "Arch of Orazca", "Land", testKeepStripMine)
	islands := landsOf(t, g, me, 5, "Island", "Basic Land — Island")
	landsOf(t, g, me, 6, "Forest", "Basic Land — Forest")
	pushHandSpell(me, "Ruinous Intrusion", "Instant", "{3}{G}")
	pushHandSpell(me, "Alandra, Sky Dreamer", "Legendary Creature — Merfolk Wizard", "{2}{U}{U}")
	pushHandSpell(me, "Mind Stone", "Artifact", "{2}")
	pushHandSpell(me, "Tishana, Voice of Thunder", "Legendary Creature — Merfolk Shaman", "{5}{G}{U}")
	pushHandSpell(me, "Cold-Eyed Selkie", "Creature — Merfolk Rogue", "{1}{G/U}{G/U}")
	hakbal := pushHandSpell(me, "Hakbal of the Surging Soul", "Legendary Creature — Merfolk Scout", "{6}{G}{U}")

	if err := g.CastSpell(me.ID, hakbal, CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped {6}{G}{U}: %v", err)
	}
	if c := findBattlefieldCard(g, arch); c == nil || c.Tapped {
		t.Error("Arch of Orazca was tapped where five Forests and three Islands pay and keep the hand")
	}
	if got := swapTappedOf(g, islands); got > 3 {
		t.Errorf("%d Islands tapped, want at most 3: the held {2}{U}{U} needs two left", got)
	}
}

// Seed 36718, r7 and r8 (#6995): Mentor of the Meek {2}{W} and Midnight
// Reaper {2}{B} from Orzhov Signet, a Plains and two Swamps, with Doomed
// Traveler {W} in hand. Lands alone pay and strand the Signet, so the
// costed plan is taken (#6931), and it funded the Signet from the Plains.
// The Signet funded from a Swamp pays as much and leaves the Plains.
func TestAutoTapFundsAStrandedSignetFromTheLandAHeldCardDoesNotNeed(t *testing.T) {
	for _, cost := range []string{"{2}{W}", "{2}{B}"} {
		t.Run(cost, func(t *testing.T) {
			g, p, ids := costedTable(t, "zz-orzhov", "zz-plains", "zz-swamp", "zz-swamp")
			pushHandSpell(p, "Elspeth, Sun's Champion", "Legendary Planeswalker — Elspeth", "{4}{W}{W}")
			pushHandSpell(p, "Nadier's Nightblade", "Creature — Elf Warrior", "{2}{B}")
			pushHandSpell(p, "Butcher of Malakir", "Creature — Vampire Warrior", "{5}{B}{B}")
			pushHandSpell(p, "Doomed Traveler", "Creature — Human Soldier", "{W}")
			pushHandSpell(p, "Skullclamp", "Artifact — Equipment", "{1}")
			pushHandSpell(p, "Pitiless Plunderer", "Creature — Human Pirate", "{3}{B}")

			if err := castAutoTapped(g, p, cost); err != nil {
				t.Fatalf("auto-tapped %s: %v", cost, err)
			}
			if c := findBattlefieldCard(g, ids["zz-plains"][0]); c == nil || c.Tapped {
				t.Errorf("the Plains was tapped; a Swamp funds the Signet and Doomed Traveler keeps its {W}")
			}
			if c := findBattlefieldCard(g, ids["zz-orzhov"][0]); c == nil || !c.Tapped {
				t.Error("the Orzhov Signet was not tapped")
			}
		})
	}
}

const testCyclingDual = "test-6996-sheltered-thicket"

// Seed 36718, r6 (#6996): Agonasaur Rex {3}{G}{G} from Sheltered Thicket,
// a Forest, a Mountain, Arcane Signet, Gruul Signet and Elvish Mystic.
// Thicket's cycling works only from the hand (CR 113.6), but it ranked
// the land as a utility land, so the retry that leaves every Keep source
// out (#6834) could not pay and Elvish Mystic was tapped. On the
// battlefield Thicket is a plain dual: the Mountain funds Gruul Signet
// and the Elf stays untapped.
func TestAutoTapCountsACyclingLandAsPlain(t *testing.T) {
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testCyclingDual:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R|G}", Label: "Add {R} or {G}"}}
		case "zz-gruul":
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{R}{G}", Label: "{1}, {T}: Add {R}{G}"}}
		case "zz-arcane":
			return []ManaAbilityShape{{TapCost: true, Produced: "{R|G}", Label: "Add one mana of any color in your commander's color identity"}}
		case testKeepElf:
			return keepManaHook(oracleID)
		}
		return nil
	})
	stubActivatedFor(t, testCyclingDual, ActivatedAbilityShape{
		Label:  "Cycling {2}",
		Cost:   AbilityCost{Mana: "{2}"},
		Zones:  []ZoneKind{ZoneHand},
		Effect: func(*Game, *StackItem) error { return nil },
	})
	g := newActiveGame(t)
	toMainPhase(t, g)
	p := g.Seats[0]
	elf := pushBattlefieldForTest(g, p.ID, "Elvish Mystic", "Creature — Elf Druid", testKeepElf)
	thicket := pushBattlefieldForTest(g, p.ID, "Sheltered Thicket", "Land — Mountain Forest", testCyclingDual)
	pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
	pushBattlefieldForTest(g, p.ID, "Mountain", "Basic Land — Mountain", "")
	pushBattlefieldForTest(g, p.ID, "Arcane Signet", "Artifact", "zz-arcane")
	gruul := pushBattlefieldForTest(g, p.ID, "Gruul Signet", "Artifact", "zz-gruul")

	g.ReadSnapshot(func() {
		if got := autoTapKeepRank(findBattlefieldCard(g, thicket)); got != keepPlain {
			t.Errorf("Sheltered Thicket keep rank %d, want plain: cycling does not work on the battlefield", got)
		}
	})
	if err := castAutoTapped(g, p, "{3}{G}{G}"); err != nil {
		t.Fatalf("auto-tapped {3}{G}{G}: %v", err)
	}
	if c := findBattlefieldCard(g, elf); c == nil || c.Tapped {
		t.Error("Elvish Mystic was tapped where the Mountain funds Gruul Signet")
	}
	if c := findBattlefieldCard(g, gruul); c == nil || !c.Tapped {
		t.Error("Gruul Signet was not tapped")
	}
}

const (
	testSwapSummit   = "test-6995-dragonskull-summit"
	testSwapFortress = "test-6995-glacial-fortress"
	testSwapMine     = "test-6995-urzas-mine"
)

// Seed 36308, r9 (#6995): Ulalek, Fused Atrocity {C/W}{C/U}{C/B}{C/R}{C/G}
// with Pawn of Ulamog {1}{B}{B} in hand. The engine paid the {C/B} with
// the Swamp, which leaves Dragonskull Summit the only black source; an
// Island pays the {C/B}'s {C} half as well (with Sol Ring's second {C}
// spent elsewhere) and leaves the Swamp and the Summit for the Pawn.
func TestAutoTapSwapsTheSwampAHeldCardNeedsOutOfAHybrid(t *testing.T) {
	g := newActiveGame(t)
	toMainPhase(t, g)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testSwapSummit:
			return []ManaAbilityShape{{TapCost: true, Produced: "{B|R}", Label: "Add {B} or {R}"}}
		case testSwapFortress:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U}", Label: "Add {W} or {U}"}}
		case testSwapMine:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}
		}
		return solRingHook(oracleID)
	})
	me := g.Seats[0]
	// The game's battlefield order.
	pushBattlefieldForTest(g, me.ID, "Plains", "Basic Land — Plains", "")
	pushBattlefieldForTest(g, me.ID, "Forest", "Basic Land — Forest", "")
	pushBattlefieldForTest(g, me.ID, "Urza's Mine", "Land — Urza's Mine", testSwapMine)
	pushBattlefieldForTest(g, me.ID, "Mountain", "Basic Land — Mountain", "")
	pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "")
	summit := pushBattlefieldForTest(g, me.ID, "Dragonskull Summit", "Land", testSwapSummit)
	swamp := pushBattlefieldForTest(g, me.ID, "Swamp", "Basic Land — Swamp", "")
	pushBattlefieldForTest(g, me.ID, "Sol Ring", "Artifact", "6ad8011d-3471-4369-9d68-b264cc027487")
	pushBattlefieldForTest(g, me.ID, "Glacial Fortress", "Land", testSwapFortress)
	pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "")
	pushHandSpell(me, "Pawn of Ulamog", "Creature — Vampire Shaman", "{1}{B}{B}")

	if err := castAutoTapped(g, me, "{C/W}{C/U}{C/B}{C/R}{C/G}"); err != nil {
		t.Fatalf("auto-tapped Ulalek: %v", err)
	}
	if c := findBattlefieldCard(g, swamp); c == nil || c.Tapped {
		t.Error("the Swamp was tapped; Pawn of Ulamog's {B}{B} needs it and the Summit")
	}
	if c := findBattlefieldCard(g, summit); c == nil || c.Tapped {
		t.Error("Dragonskull Summit was tapped")
	}
}

const (
	testSwapMarsh   = "test-6995-shipwreck-marsh"
	testSwapGrave   = "test-6995-watery-grave"
	testSwapSanctum = "test-6995-shattered-sanctum"
	testSwapShrine  = "test-6995-godless-shrine"
)

// Seed 36217, r5 (#6995): Feed the Swarm {1}{B} from Shipwreck Marsh,
// Watery Grave, a Plains, Shattered Sanctum and Godless Shrine (in that
// order), with Sphinx's Revelation {X}{W}{U}{U} in hand and the land drop
// spent. The engine tapped the Plains and the Marsh, which leaves one
// blue source; the Plains and Shattered Sanctum leave both.
func TestAutoTapSwapsADualForTheOneAHeldCardDoesNotNeed(t *testing.T) {
	g := newActiveGame(t)
	toMainPhase(t, g)
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testSwapMarsh, testSwapGrave:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U|B}", Label: "Add {U} or {B}"}}
		case testSwapSanctum, testSwapShrine:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|B}", Label: "Add {W} or {B}"}}
		}
		return nil
	})
	me := g.Seats[0]
	marsh := pushBattlefieldForTest(g, me.ID, "Shipwreck Marsh", "Land", testSwapMarsh)
	grave := pushBattlefieldForTest(g, me.ID, "Watery Grave", "Land — Island Swamp", testSwapGrave)
	pushBattlefieldForTest(g, me.ID, "Plains", "Basic Land — Plains", "")
	pushBattlefieldForTest(g, me.ID, "Shattered Sanctum", "Land", testSwapSanctum)
	pushBattlefieldForTest(g, me.ID, "Godless Shrine", "Land — Plains Swamp", testSwapShrine)
	pushHandSpell(me, "Sun Titan", "Creature — Giant", "{4}{W}{W}")
	pushHandSpell(me, "Treasure Cruise", "Sorcery", "{7}{U}")
	pushHandSpell(me, "Divination", "Sorcery", "{2}{U}")
	pushHandSpell(me, "Sphinx's Revelation", "Instant", "{X}{W}{U}{U}")
	pushHandSpell(me, "Generous Gift", "Instant", "{2}{W}")
	pushHandSpell(me, "Negate", "Instant", "{1}{U}")
	g.WithWriteLock(func() {
		if g.LandsPlayedThisTurn == nil {
			g.LandsPlayedThisTurn = map[uuid.UUID]int{}
		}
		g.LandsPlayedThisTurn[me.ID] = 1
	})

	if err := castAutoTapped(g, me, "{1}{B}"); err != nil {
		t.Fatalf("auto-tapped {1}{B}: %v", err)
	}
	for _, id := range []uuid.UUID{marsh, grave} {
		if c := findBattlefieldCard(g, id); c == nil || c.Tapped {
			t.Errorf("%s was tapped; Sphinx's Revelation needs both blue sources", c.Name)
		}
	}
}

const (
	testSwapChamber = "test-6996-simic-growth-chamber"
	testSwapMyriad  = "test-6996-myriad-landscape"
	testSwapCity    = "test-6996-city-of-brass"
)

// Seed 36014, r7 (#6996): Krosan Grip {2}{G} from Simic Growth Chamber, a
// Forest, an Island, Myriad Landscape, Strip Mine and City of Brass (in
// that order), with Counterspell {U}{U} in hand. The engine tapped Myriad
// Landscape and the Chamber; with both utility lands left out the planner
// took the Island Counterspell needs, and the Forest plan was a swap
// away. The Forest and the Chamber pay and keep both utility lands.
func TestAutoTapSwapsAUtilityLandForTheForestBesideABounceLand(t *testing.T) {
	g := newActiveGame(t)
	toMainPhase(t, g)
	withKeepCatalog(t)
	rider := func(*Game, uuid.UUID, uuid.UUID) error { return nil }
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testSwapChamber:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}{U}", Label: "Add {G}{U}"}}
		case testSwapMyriad:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}
		case testSwapCity:
			return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "Add one mana of any color. 1 damage to you", Rider: rider, RiderSelfDamage: 1}}
		}
		return nil
	})
	stubActivatedFor(t, testSwapMyriad, ActivatedAbilityShape{
		Label:  "{2}, {T}, Sacrifice this land: Search your library for up to two basic lands.",
		Cost:   AbilityCost{Tap: true},
		Effect: func(*Game, *StackItem) error { return nil },
	})
	me := g.Seats[0]
	pushBattlefieldForTest(g, me.ID, "Simic Growth Chamber", "Land", testSwapChamber)
	pushBattlefieldForTest(g, me.ID, "Forest", "Basic Land — Forest", "")
	island := pushBattlefieldForTest(g, me.ID, "Island", "Basic Land — Island", "")
	myriad := pushBattlefieldForTest(g, me.ID, "Myriad Landscape", "Land", testSwapMyriad)
	strip := pushBattlefieldForTest(g, me.ID, "Strip Mine", "Land", testKeepStripMine)
	pushBattlefieldForTest(g, me.ID, "City of Brass", "Land", testSwapCity)
	pushHandSpell(me, "Rapid Hybridization", "Instant", "{U}")
	pushHandSpell(me, "Sakura-Tribe Elder", "Creature — Snake Shaman", "{1}{G}")
	pushHandSpell(me, "Counterspell", "Instant", "{U}{U}")
	pushHandSpell(me, "Rhystic Study", "Enchantment", "{2}{U}")
	pushHandSpell(me, "Lotus Cobra", "Creature — Snake", "{1}{G}")
	pushHandSpell(me, "Explosive Vegetation", "Sorcery", "{3}{G}")
	me.Life = 20

	if err := castAutoTapped(g, me, "{2}{G}"); err != nil {
		t.Fatalf("auto-tapped {2}{G}: %v", err)
	}
	for _, id := range []uuid.UUID{myriad, strip, island} {
		if c := findBattlefieldCard(g, id); c == nil || c.Tapped {
			t.Errorf("%s was tapped; the Forest and the Chamber pay", c.Name)
		}
	}
	if me.Life != 20 {
		t.Errorf("life = %d, want 20", me.Life)
	}
}
