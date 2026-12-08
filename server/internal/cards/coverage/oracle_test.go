package coverage

import (
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// oracle_test.go — #1276's gate. See oracle.go for what it checks and
// what it deliberately does not.

// knownOracleMismatches pins every finding the gate tolerates today,
// keyed by OracleFinding.Key, each with a one-line reason. The test
// fails on a set difference in EITHER direction, so the list can only
// shrink: a new finding fails, and a pin that stops matching (the card
// was fixed, renamed or removed) fails too until its row is deleted.
//
// Every MISSING row is on a card that declares CompletenessCaveats and
// whose caveat describes the gap in prose rather than quoting the cost
// (a caveat that quotes the cost, or a loyalty caveat that says "the
// −7", excuses itself and needs no row).
var knownOracleMismatches = map[string]string{
	// The Volvers print "Pay 3 life: Regenerate this creature." only
	// inside a quoted granted ability ("it enters with ... \"Pay 3 life:
	// ...\""), which the line parser deliberately does not read as a
	// cost line. The ability is real and gated on the linked kicker.
	// Learned Learner's {T}: Draw a card. is printed only inside a quoted
	// granted ability ("has \"{T}: Draw a card.\""), usable while the maximum
	// hand size is not 7; the ability is its own, gated by a live condition.
	"Learned Learner | cost not printed | {t}":   "granted ability printed inside quotes in an as-long-as clause",
	"Anavolver | cost not printed | pay 3 life":  "granted ability printed inside quotes in an enters-with clause",
	"Degavolver | cost not printed | pay 3 life": "granted ability printed inside quotes in an enters-with clause",

	// Heart of Kiran prints the alternative crew as prose — "You may
	// remove a loyalty counter from a planeswalker you control rather
	// than pay this Vehicle's crew cost" — not as a cost line, so
	// there is nothing for the label's cost to match. The label is
	// also the string the bot's counter-cost test keys on.
	"Heart of Kiran | cost not printed | crew — remove a loyalty counter from a planeswalker you control": "alternative crew cost; the card prints it as prose, not a cost line",

	// Tidal Control prints one ability with a choice of cost, "Pay 2
	// life or {2}", written as two rows (Heart of Kiran's shape,
	// docs/adding-cards.md "Rather than pay") so the activator picks
	// the cost by picking the row. Each row's label names the cost it
	// charges, so neither is the printed cost line (#1793).
	"Tidal Control | cost not printed | pay 2 life":                      "one choice of cost written as two rows; this is the life row",
	"Tidal Control | cost not printed | {2}":                             "one choice of cost written as two rows; this is the mana row",
	"Tidal Control | printed ability not registered | pay 2 life or {2}": "registered as two rows, one per cost",

	// Jack-in-the-Mox's "{T}: Roll a six-sided die. This ability has the
	// indicated effect." is a mana ability (CR 605.1a: its faces add mana),
	// registered as a ManaAbilities row with a die table (S8-06,
	// game.ManaRandom). Its line never says "Add", so the audit reads it as
	// an activated ability with nothing registered.
	"Jack-in-the-Mox | printed ability not registered | {t}": "a mana ability registered as a ManaAbilities row (S8-06)",

	// Crystal Shard prints one ability with a choice of cost, "{3}, {T}
	// or {U}, {T}", written as two rows for Tidal Control's reason. Each
	// row's label names the cost it charges, so neither is the printed
	// cost line (#5606).
	"Crystal Shard | cost not printed | {3}, {t}": "one choice of cost written as two rows; this is the {3} row",
	"Crystal Shard | cost not printed | {u}, {t}": "one choice of cost written as two rows; this is the {U} row",

	// Granite Shard and Heartwood Shard are Crystal Shard's shape, "{3},
	// {T} or {R}, {T}" and "{3}, {T} or {G}, {T}", written as two rows
	// for the same reason (#5606).
	"Granite Shard | cost not printed | {3}, {t}":   "one choice of cost written as two rows; this is the {3} row",
	"Granite Shard | cost not printed | {r}, {t}":   "one choice of cost written as two rows; this is the {R} row",
	"Heartwood Shard | cost not printed | {3}, {t}": "one choice of cost written as two rows; this is the {3} row",
	"Heartwood Shard | cost not printed | {g}, {t}": "one choice of cost written as two rows; this is the {G} row",

	// Skeleton Shard is the same shape, "{3}, {T} or {B}, {T}" (S82 OLD gap
	// c022, #5606).
	"Skeleton Shard | cost not printed | {3}, {t}": "one choice of cost written as two rows; this is the {3} row",
	"Skeleton Shard | cost not printed | {b}, {t}": "one choice of cost written as two rows; this is the {B} row",

	// Buzzing Whack-a-Doodle prints its three abilities as "•" lines, and the line parser folds a
	// bullet into the cost line above it, so only the first ({T}) reads as a cost line; Buzz's
	// "{2}, {T}: Draw a card." is printed (the third bullet) and the card has it.
	"Buzzing Whack-a-Doodle | cost not printed | {2}, {t}": "a bullet after a cost line is folded into it",

	// Goblin Bookie's and Pippa, Duchess of Dice's "Reflip any coin or reroll any die" and "Reroll
	// any die" ("Activate only any time it makes sense") are used in the dice modify window and the
	// coin door's reflip window, so they are registered as DiceModifiers rows with the printed cost
	// (S82 seam S10-07, game/dice_modifiers.go, game/coin_flip_door.go), not as Activated rows.
	"Goblin Bookie | printed ability not registered | {r}, {t}":             "a DiceModifiers row used in the dice and coin windows (S10-07)",
	"Pippa, Duchess of Dice | printed ability not registered | {2}{u}, {t}": "a DiceModifiers row used in the dice modify window (S10-07)",
}

func loadOracleFixture(t *testing.T) map[string]OracleCard {
	t.Helper()
	fx, err := LoadOracleFixture(OracleFixtureDir)
	if err != nil {
		t.Fatalf("%v\n\nregenerate the fixture (needs the dump):\n\n%s", err, oracleRegenCommand(nil))
	}
	return fx
}

// TestAbilitiesMatchOracleText is the gate: every registered activated
// and loyalty ability against the printed card, and every printed one
// against the registry.
func TestAbilitiesMatchOracleText(t *testing.T) {
	report := CheckAbilitiesAgainstOracle(effects.All(), loadOracleFixture(t))
	live := map[string]OracleFinding{}
	for _, f := range report.Findings {
		live[f.Key()] = f
	}

	for _, f := range report.Findings {
		if _, ok := knownOracleMismatches[f.Key()]; ok {
			continue
		}
		t.Errorf("%s\n\n%s\n  pin key: %q", f.Describe(), oracleAdvice(f), f.Key())
	}

	var stale []string
	for key := range knownOracleMismatches {
		if _, ok := live[key]; !ok {
			stale = append(stale, key)
		}
	}
	sort.Strings(stale)
	for _, key := range stale {
		t.Errorf(`knownOracleMismatches pins %q, which no longer applies.

The card was fixed, renamed or removed. Delete the row: a pin that
matches nothing hides the next real mismatch on the same card.`, key)
	}
	t.Logf("%d abilities, %d effects scored, %d printed cost lines; %d findings, %d pinned",
		report.Abilities, report.EffectsCompared, report.PrintedLines, len(report.Findings), len(knownOracleMismatches))
}

func oracleAdvice(f OracleFinding) string {
	switch f.Kind {
	case OracleNoText:
		base, _ := BaseOracleID(f.OracleID)
		return "The fixture has no file for this card. Generate it (needs the dump):\n\n" +
			oracleRegenCommand([]string{base})
	case OracleAbilityMissing:
		return `The card prints this ability and the Spec registers nothing for it. Register
it, or — if it is deliberately left out — declare CompletenessCaveats with a
caveat that quotes its cost ("The {2}, Discard a card ability isn't
implemented"; for a loyalty ability "The −7 isn't offered"), which excuses
it here. Pin it in knownOracleMismatches only when the caveat can't quote it.`
	default:
		return `Read the card. A label whose cost the card does not print, or whose effect is
not the one printed at that cost, is usually the ability being wrong, not the
label (The Wandering Emperor, #1276). Fix the ability and its Label; pin it in
knownOracleMismatches with a reason only if the label is deliberately not a
printed line.`
	}
}

// TestOracleCheckIsNotVacuous guards the guard. A normaliser or
// splitter that silently stopped matching anything would make the
// gate pass on nothing; these floors are far below today's counts
// (548 / ~450 / ~400) and far above zero.
func TestOracleCheckIsNotVacuous(t *testing.T) {
	r := CheckAbilitiesAgainstOracle(effects.All(), loadOracleFixture(t))
	if r.Abilities < 300 || r.EffectsCompared < 250 || r.PrintedLines < 250 {
		t.Fatalf("the oracle check compared almost nothing: %d abilities, %d effects scored, %d printed cost lines",
			r.Abilities, r.EffectsCompared, r.PrintedLines)
	}
}

// TestOracleCheckCatchesTheWanderingEmperor is the back-out proof,
// kept: the three labels S27 shipped (git show 21f8afd9^, PR #1274)
// run against the real card must fail the EFFECT check three times.
// All three costs are printed on the card, so a cost-only check — the
// one the issue first sketched — would pass them.
func TestOracleCheckCatchesTheWanderingEmperor(t *testing.T) {
	const emperor = "0c7f18d5-36cb-4bc6-a358-443b97666215"
	fx := loadOracleFixture(t)
	if _, ok := fx[emperor]; !ok {
		t.Fatal("fixture has no Wandering Emperor")
	}
	wrong := effects.Spec{
		OracleID: emperor,
		Name:     "The Wandering Emperor",
		Activated: []effects.ActivatedAbility{
			{Label: "+1: Create a 2/2 white Samurai creature token with vigilance.", Cost: effects.LoyaltyCost(1)},
			{Label: "−1: Exile target tapped creature.", Cost: effects.LoyaltyCost(-1)},
			{Label: "−2: Up to one target creature gets +2/+1 and gains lifelink until end of turn.", Cost: effects.LoyaltyCost(-2)},
		},
	}
	got := CheckAbilitiesAgainstOracle([]effects.Spec{wrong}, fx).Findings
	var mismatched []string
	for _, f := range got {
		if f.Kind == OracleEffectMismatch {
			mismatched = append(mismatched, f.Cost)
		}
	}
	sort.Strings(mismatched)
	if strings.Join(mismatched, " ") != "+1 -1 -2" {
		t.Fatalf("want effect mismatches at +1, -1 and -2, got %v\nall findings: %+v", mismatched, got)
	}

	// And the corrected card, as registered today, is clean.
	fixed, ok := effects.Lookup(emperor)
	if !ok {
		t.Fatal("The Wandering Emperor is not registered")
	}
	if f := CheckAbilitiesAgainstOracle([]effects.Spec{fixed}, fx).Findings; len(f) != 0 {
		t.Fatalf("the registered Emperor should be clean, got %+v", f)
	}
}

// TestOracleCheckReadsLevelBandSelfGrants: a leveler's band ability is a
// bundle the card grants itself (effects.LevelBandSelfGrants), and the
// check compares it with the printed band line as it would one of the
// Spec's own Activated rows — so a correct leveler is clean with no pin,
// and one whose band ability is not the printed one still fails (#6032).
func TestOracleCheckReadsLevelBandSelfGrants(t *testing.T) {
	const id = "81dcb85e-d61f-430b-9540-5a3bb1378d5a"
	fx := map[string]OracleCard{id: {Name: "Brimstone Mage", Text: "Level up {3}{R} ({3}{R}: Put a level counter on this. Level up only as a sorcery.)\n" +
		"LEVEL 1-2\n2/3\n{T}: This creature deals 1 damage to any target.\nLEVEL 3+\n2/4\n{T}: This creature deals 3 damage to any target."}}
	leveler := func(one, three string, selfGrant bool) effects.Spec {
		grant := func(key string) game.StaticAbility {
			return effects.Labelled(effects.GrantAbilities(effects.SelfOnly, key), "This creature has an ability.")
		}
		var low, high []game.StaticAbility
		if selfGrant {
			low, high = []game.StaticAbility{grant("test/one")}, []game.StaticAbility{grant("test/three")}
		}
		return effects.Spec{
			OracleID: id,
			Name:     "Brimstone Mage",
			Grants: []effects.AbilityGrant{
				{Key: "test/one", Activated: []effects.ActivatedAbility{{Label: one}}},
				{Key: "test/three", Activated: []effects.ActivatedAbility{{Label: three}}},
			},
			Activated: []effects.ActivatedAbility{effects.LevelUpKeyword("{3}{R}")},
			Static: effects.LevelBands(
				effects.LevelBand{From: 1, To: 2, Power: 2, Toughness: 3, Statics: low},
				effects.LevelBand{From: 3, Power: 2, Toughness: 4, Statics: high},
			),
		}
	}
	kinds := func(s effects.Spec) string {
		var ks []string
		for _, f := range CheckAbilitiesAgainstOracle([]effects.Spec{s}, fx).Findings {
			ks = append(ks, string(f.Kind))
		}
		return strings.Join(ks, ", ")
	}
	const (
		ping1 = "{T}: This creature deals 1 damage to any target."
		ping3 = "{T}: This creature deals 3 damage to any target."
	)

	r := CheckAbilitiesAgainstOracle([]effects.Spec{leveler(ping1, ping3, true)}, fx)
	if len(r.Findings) != 0 {
		t.Fatalf("a leveler whose band abilities are the printed ones should be clean, got %+v", r.Findings)
	}
	if r.Abilities != 3 || r.EffectsCompared != 2 {
		t.Fatalf("want the level up and both band abilities compared, got %d abilities, %d effects", r.Abilities, r.EffectsCompared)
	}

	// A band ability whose effect is not the printed one.
	if got := kinds(leveler(ping1, "{T}: Draw a card.", true)); got != string(OracleEffectMismatch) {
		t.Fatalf("a band ability with the wrong effect: want one %q, got %q", OracleEffectMismatch, got)
	}
	// A band ability at a cost the card does not print.
	if got := kinds(leveler(ping1, "{R}, {T}: This creature deals 3 damage to any target.", true)); got != string(OracleCostNotPrinted) {
		t.Fatalf("a band ability at an unprinted cost: want one %q, got %q", OracleCostNotPrinted, got)
	}
	// Bundles the card never grants itself are not its abilities: the
	// printed band lines are missing.
	if got := kinds(leveler(ping1, ping3, false)); got != string(OracleAbilityMissing)+", "+string(OracleAbilityMissing) {
		t.Fatalf("band abilities that are never granted: want two %q, got %q", OracleAbilityMissing, got)
	}

	// And the registered card is clean.
	mage, ok := effects.Lookup(id)
	if !ok {
		t.Fatal("Brimstone Mage is not registered")
	}
	if f := CheckAbilitiesAgainstOracle([]effects.Spec{mage}, fx).Findings; len(f) != 0 {
		t.Fatalf("the registered Brimstone Mage should be clean, got %+v", f)
	}
}

// oracleCase runs one synthetic Spec against one synthetic card.
func oracleCase(t *testing.T, text string, caveats []string, labels ...string) []OracleFinding {
	t.Helper()
	s := effects.Spec{OracleID: "x", Name: "Grimgrin, Corpse-Born", Caveats: caveats}
	for _, l := range labels {
		s.Activated = append(s.Activated, effects.ActivatedAbility{Label: l})
	}
	fx := map[string]OracleCard{"x": {Name: "Grimgrin, Corpse-Born", Text: text}}
	return CheckAbilitiesAgainstOracle([]effects.Spec{s}, fx).Findings
}

func findingKinds(fs []OracleFinding) string {
	var ks []string
	for _, f := range fs {
		ks = append(ks, string(f.Kind)+" @ "+f.Cost)
	}
	return strings.Join(ks, "; ")
}

// TestOracleNormalisation pins each normalisation the issue named: the
// Unicode minus, reminder text, the card's own name (full and short)
// against "this creature", loyalty brackets, and a station threshold.
func TestOracleNormalisation(t *testing.T) {
	cases := []struct {
		name, text string
		labels     []string
		want       string // findingKinds, "" for clean
	}{
		{"unicode minus vs hyphen", "−2: Destroy target creature.", []string{"-2: Destroy target creature."}, ""},
		{"bracketed loyalty", "0: Draw a card.", []string{"[0]: Draw a card."}, ""},
		{"reminder text on both sides", "Ninjutsu {1}{B} ({1}{B}, Return an unblocked attacker you control to hand: Put this card onto the battlefield.)",
			[]string{"Ninjutsu {1}{B} (reminder)"}, ""},
		{"full name vs this creature", "Sacrifice another creature: Untap this creature and put a +1/+1 counter on it.",
			[]string{"Sacrifice another creature: Untap Grimgrin, Corpse-Born and put a +1/+1 counter on it."}, ""},
		{"short name vs this creature", "{2}, Sacrifice this creature: Draw a card.",
			[]string{"{2}, Sacrifice Grimgrin: Draw a card."}, ""},
		{"station threshold", "Station\n12+ | {3}{W}, {T}: Create a 1/1 white Soldier creature token.",
			[]string{"{3}{W}, {T}: Create a 1/1 white Soldier creature token.", "Station"}, ""},
		{"ability word", "Threshold — {R}, {T}: It deals 2 damage to any target.",
			[]string{"{R}, {T}: It deals 2 damage to any target."}, ""},
		{"keyword boundary: crew 1 is not crew 10", "Crew 10", []string{"Crew 1"}, "cost not printed @ crew 1"},
		{"cost not printed", "{T}: Draw a card.", []string{"{1}, {T}: Draw a card."}, "cost not printed @ {1}, {t}; printed ability not registered @ {t}"},
		{"modal line absorbs its bullets", "{2}, Sacrifice this creature: Choose one —\n• Destroy target artifact.\n• Destroy target enchantment.",
			[]string{"{2}, Sacrifice Grimgrin: Destroy target artifact", "{2}, Sacrifice Grimgrin: Destroy target enchantment"}, ""},
		{"mana ability lines are out of scope", "{T}: Add {G}.\n{2}, {T}: Double the amount of each type of unspent mana you have.", nil, ""},
		{"a colon inside a granted ability is not a line", `Equipped creature has "{T}: Draw a card."`, nil, ""},
		{"missing loyalty ability", "+1: Draw a card.\n−7: You win the game.", []string{"+1: Draw a card."}, "printed ability not registered @ -7"},
		{"effect mismatch at a printed cost", "+1: Draw a card.\n−1: Create a 1/1 white Soldier creature token.",
			[]string{"+1: Create a 1/1 white Soldier creature token.", "−1: Draw a card."}, "effect does not match @ +1; effect does not match @ -1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := findingKinds(oracleCase(t, tc.text, nil, tc.labels...)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// TestOracleCaveatExcusesOnlyWhatItNames: a caveat quoting the cost,
// or naming the loyalty number as its own token, excuses a missing
// line; one that merely contains the digits does not.
func TestOracleCaveatExcusesOnlyWhatItNames(t *testing.T) {
	text := "+1: Draw a card.\n−7: Target creature gets -7/-7 until end of turn.\n{2}, Discard a card: Create a Treasure token."
	label := "+1: Draw a card."
	for _, tc := range []struct {
		caveat, want string
	}{
		{"The −7 isn't offered. The {2}, Discard a card ability isn't implemented.", ""},
		{"The ultimate isn't offered.", "printed ability not registered @ -7; printed ability not registered @ {2}, discard a card"},
		{"Creatures get -7/-7 only once.", "printed ability not registered @ -7; printed ability not registered @ {2}, discard a card"},
	} {
		if got := findingKinds(oracleCase(t, text, []string{tc.caveat}, label)); got != tc.want {
			t.Errorf("caveat %q: got %q, want %q", tc.caveat, got, tc.want)
		}
	}
}
