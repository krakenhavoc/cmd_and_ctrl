package game

import (
	"reflect"
	"testing"
)

// ability_rows_test.go — #2219: the rows an art tile counts in its
// ability chips.

// abilityRowFieldsNotRows is every CardDef field that is NOT a source
// of ability rows, with the reason. Together with the Triggered and
// Activated lists, Static and staticRowSlots, it must name every field
// of CardDef exactly once (TestEveryCardDefSlotIsClassifiedForAbilityRows),
// so a slot added to CardDef is placed rather than silently dropped.
var abilityRowFieldsNotRows = map[string]string{
	"ChooseOneOrMoreModes":       "Far Out's mode-count rule (S10-10), a flag the mode bounds read; the card's own text is the row",
	"GrantedReplacements":        "a grant bundle's replacement effects; the recipient's composite definition merges them into Replacements, which is the row",
	"UntapCounterRemovals":       "an untap-step replacement a grant bundle carries (#6095); the bundle's GrantText is its row on the recipient",
	"Resolve":                    "the spell's effect as it resolves, not an ability of the object",
	"LibraryTopVisibleWhen":      "the designation gating the look-at-the-top-card permission, a condition and not an ability of the object",
	"LibraryTopVisibleIf":        "the top-card test gating the look-at-the-top-card permission, a condition and not an ability of the object",
	"ResumeResolve":              "the rest of that effect after a prompt (#4019), not an ability of the object",
	"DiscardByOpponent":          "a declaration the bot reads about a hand card, not an ability of the object (ADR 0153 §5)",
	"DiscardByOpponentForHand":   "a declaration the bot reads about the hand, not an ability of the object (ADR 0153 §5)",
	"AsEnters":                   "the CR 614.12 choice as it enters; its answer is on the wire as chosen_color and the rest",
	"AsTransformsInto":           "a transform's as-it-transforms clause, run once",
	"AsEntersOthers":             "an as-it-enters clause over other objects, run once as the entry happens (#3862)",
	"AsAnotherEnters":            "an as-it-enters clause over another permanent's entry, run once as that entry happens (S11-14)",
	"AsAttached":                 "an attachment's as-it-becomes-attached choice, run once per attach (#2709)",
	"StartingLoyalty":            "a characteristic (loyalty), shown as the loyalty pip",
	"BattleDefense":              "a characteristic (defense), shown on the card",
	"HiddenAgenda":               "how many names a conspiracy's hidden agenda chooses before the game (ADR 0227), not an ability row",
	"DraftPregameExile":          "a question asked before the game's shuffle (#6102, draft_pregame.go), not an ability row",
	"StartInOpeningHand":         "a question asked before the opening hand is drawn (S7-06, starting_deck.go), not an ability row",
	"VanguardRequirement":        "a vanguard's printed requirement, read as the vanguards are dealt (S7-20, vanguard_requirement.go), not an ability row",
	"BeginInGraveyard":           "a question asked before the game's shuffle (S7-12, un_one_offs.go), not an ability row",
	"HasIntensity":               "a number the card's effects read (S7-14, intensity.go), not an ability row",
	"StartingIntensity":          "a number the card's effects read (S7-14, intensity.go), not an ability row",
	"StartingPlayer":             "Power Play's \"you are the starting player\", read once as the deal begins (starting_player_conspiracy.go), not an ability row",
	"Pregame":                    "a conspiracy's start-of-game rules (starting hand size, extra hands, a number chosen before the deal), read as the deal begins (conspiracy_pregame.go), not an ability row",
	"Rank":                       "a Rank card's start-of-game rules (starting life, who chooses the starting player, starting tokens), read as the game begins (rank.go, S7-21), not an ability row",
	"TargetMode":                 "the spell's target hint",
	"Targets":                    "the spell's target clause",
	"ReturnedAura":               "the enchant clause of the card's Aura form, read by CR 303.4f's host choice and CR 704.5m (#2809)",
	"Modes":                      "the spell's modes",
	"Purpose":                    "the catalog's declared purpose for the bot (ADR 0126 §6), already the card's own purpose field",
	"ManaAbilities":              "mana abilities: ADR 0105's drop pip and the mana menu are their surface",
	"PrintedKeywords":            "keywords: the keyword chips",
	"TeachCost":                  "teach's cost, a keyword the spell carries: the row it gives is the taught creature's granted one (teach.go)",
	"PrintedColorless":           "Ghostfire's \"is colorless\" CDA (CR 604.3), read into the colour baseline: the tile shows the colour, not a row",
	"EntryForms":                 "what an as-enters choice makes the permanent (Primal Clay): its printed size, keywords and subtypes, which the tile shows",
	"GraveyardManaValue":         "Irrefutable Evidence's graveyard mana value (S82 S9-20), read by manaCostForValue off the battlefield: never a permanent's row",
	"ManaTriggers":               "triggered MANA abilities (CR 605.1b): mana, like ManaAbilities",
	"AdditionalCost":             "the spell's own cost",
	"OptionalCosts":              "the spell's own optional costs",
	"AlternativeCosts":           "the spell's own alternative costs",
	"TapCost":                    "the spell's own tap cost (convoke and the like)",
	"Delve":                      "the spell's own delve, a keyword",
	"CantSpendMana":              "the spell's own \"you can't spend mana to cast this spell\" (#6227): a restriction on how its cost is paid, like SpendOnly",
	"Splice":                     "a hand card's splice ability (ADR 0202), offered on the spell it splices onto",
	"SpendOnly":                  "the spell's own spend-only clause on X (#2556): a restriction on how its cost is paid, shown by the cast surface",
	"SpendOnlySources":           "the spell's own spend-only-by-source clause (#2556): the same, for the mana's source",
	"VariableTargetCounts":       "the spell's own {Y}/{Z} target-count rule (S11-08): a cost and targeting fact, no ability",
	"SelfCostModifiers":          "what THIS spell costs, shown by the cast surface",
	"SelfAlternativeCosts":       "a grant bundle's alternative costs for the card that has it perpetually (S8-02), offered by the cast surface",
	"SelfOptionalCosts":          "a grant bundle's optional additional costs for the card that has it perpetually (S8-02), offered by the cast surface",
	"LifePerTarget":              "what THIS spell costs in life for each target it names (#6206), shown by the cast surface and the target picker",
	"CastableZones":              "where the card may be cast from, shown by the cast surface",
	"CastsOnlyFromGraveyard":     "the card may be cast from a graveyard and nowhere else (Haakon, Stromgald Scourge), shown by the cast surface",
	"LandPlayPaysManaCost":       "playing the land costs its mana cost (Glade of the Pump Spells), paid by the land play itself",
	"LandCommander":              "a land commander may be played from the command zone (The Magical City, New; Q24 a), offered by the move list",
	"CantSpendManaToCast":        "the spell cannot be paid for with mana (Hogaak, Arisen Necropolis), shown by the cast surface",
	"BedtimeStory":               "when a Saga's lore counters are put (bedtime story), read by the entry counter and the turn-based actions; the printed text is the row",
	"CantBecomeNight":            "a rule of the game's day/night designation (Angel of Eternal Dawn), read where the designation changes",
	"ForetellOnAnyTurn":          "the foretell special action may be taken on any player's turn (Cosmos Charger), a timing grant read by the special-action table and not an ability row",
	"CastableZonesIf":            "where the card may be cast from while a condition holds (#3105), shown by the cast surface",
	"SpecialActions":             "special actions (CR 116), not abilities: ADR 0105's star pip",
	"OpeningHand":                "an action taken from the opening hand before the game (CR 103.6, ADR 0133), not an ability of the permanent",
	"MulliganExileHand":          "an action taken during the mulligan (Serum Powder, #6126), offered by the opening-hand dock and not an ability of the permanent",
	"MulliganRevealLookTop":      "an action taken during the mulligan (No-Regrets Egret, S9-13), offered by the opening-hand dock and not an ability of the permanent",
	"ReverseMiracleCost":         "a cast offered inside the library search prompt (Sunimret, S9-13), with its own alternative cost row, not an ability of the permanent",
	"ScrycastCost":               "a cast offered inside the scry prompt (Biting Remark, S9-13), with its own alternative cost row, not an ability of the permanent",
	"ChoosesCommanderColor":      "a choice made before the game (CR 903.4b); its colour is the card's colour, shown by the commander_color chip, not an ability row",
	"CastCondition":              "the spell's own cast gate",
	"CastConditionLabel":         "the spell's own cast gate's text",
	"CantBeCountered":            "a property of the spell on the stack, shown there",
	"CantBeCounteredIf":          "a property of the spell on the stack, shown there",
	"CantBeCopied":               "a property of the spell on the stack (\"This spell can't be copied\"), not an ability of a permanent",
	"FlashWithCleanupSacrifice":  "the spell's own cast timing, read by the cast gate (#3156)",
	"FlashIf":                    "the spell's own conditional cast timing, read by the cast gate (#5207)",
	"CastTimeValues":             "a number the spell fixes as it is cast, read by its own resolution (#3781)",
	"ChoosesCreatureTypeAsCast":  "a creature type the spell names as it is cast, read by its own target clauses (#6245)",
	"CastsTogetherWith":          "the card a half is cast together with (B.F.M., S11-15), read by the cast and the entry gate; the combined object shows both cards",
	"CastsTogetherTypeLine":      "the type line two halves print together (B.F.M., S11-15), the combined object's own type line",
	"SpellDamageCantBePrevented": "a property of the spell's damage",
	"Emblem":                     "an emblem's presentation",
	"TokenText":                  "a token's printed text, already token_text",
	"GrantText":                  "a grant bundle's printed text, already granted_abilities",
	"MergedComponent":            "a flag on a mutated permanent's component part (ADR 0223); its rows are the slots it merges",
	"AugmentTrigger":             "an augment card's incomplete trigger (S7-09); it is a row only once combined, through the augment part's Triggered",
	"AugmentText":                "the label half of AugmentTrigger (S7-09)",
	"AugmentActivated":           "an augment card's incomplete activated ability (S8-24); it is a row only once combined, through the augment part's Activated",
	"XMatters":                   "an enumerator hint",
	"MadnessLife":                "the life a madness cost charges, read when pricing the cast",
	"LoyaltyCostAdd":             "a loyalty-cost addition, read when an ability's cost is determined (#6148); its row is the printed static text",
	"CommanderTaxInLife":         "a commander tax paid in life, read when pricing the cast (#6151)",
	"OldCompanion":               "Old Companion's cast from outside the game (S10-03), read by the cast path while the card waits as a companion; not an ability of a permanent",
	"LoyaltyCostAddSubtype":      "narrows LoyaltyCostAdd to one planeswalker subtype (S7-22); its row is LoyaltyCostAdd's printed static text",
	"PromotesCommanderPartner":   "a deck-construction rule applied as the game begins (S7-22, CR 903.3a), not an ability of the permanent",
	"SetInMotionChoosesOpponent": "the as-set-in-motion choice of a scheme (S8-31), run once as it turns face up, like AsEnters",
	"XCeiling":                   "a bound on a spell's announced X, read at cast",
	"DefinedX":                   "the X values a spell may announce (one opponent's count), read at cast",
	"XFloor":                     "a floor on a spell's announced X, read at cast",
	"IgnorableEffect":            "the escape of the CastRestrictions and LandPlayRestrictions that are the tile's rows (#1986, CR 116.2d); a special action on the player's own panel",
	"WantsDistinctColors":        "an auto-tapper hint",
	"ReadsManaSpent":             "a waived payment's question, not an ability (#3855)",
	"WantsManaFrom":              "an auto-tapper hint",
	"WantsColors":                "an auto-tapper hint",
	"WantsColorCount":            "an auto-tapper hint",

	// S10-20: The Good Gamers' commander-damage clause, read as its damage to a
	// player settles (commander_damage_counts_as.go).
	"DamageCountsAsYourCommanderDamage": "its row is the printed static text",

	// S82 GAP12: which rows make up each printed ability (printed_abilities.go).
	"PrintedAbilityRows": "a grouping of the other slots' rows, not a row",
}

func TestEveryCardDefSlotIsClassifiedForAbilityRows(t *testing.T) {
	placed := map[string]string{"Triggered": "triggered", "Activated": "activated", "Static": "static"}
	for _, s := range staticRowSlots {
		if prev, dup := placed[s.field]; dup {
			t.Errorf("CardDef.%s is placed twice (%s and static slot)", s.field, prev)
		}
		placed[s.field] = "static slot"
	}
	for f := range abilityRowFieldsNotRows {
		if prev, dup := placed[f]; dup {
			t.Errorf("CardDef.%s is both %s and not a row", f, prev)
		}
		placed[f] = "not a row"
	}
	typ := reflect.TypeOf(CardDef{})
	fields := map[string]bool{}
	for i := 0; i < typ.NumField(); i++ {
		name := typ.Field(i).Name
		fields[name] = true
		if _, ok := placed[name]; !ok {
			t.Errorf("CardDef.%s is not classified for the tile's ability rows (#2219): add it to staticRowSlots if it holds a static ability of the object, or to abilityRowFieldsNotRows with the reason it does not", name)
		}
	}
	for f := range placed {
		if !fields[f] {
			t.Errorf("%q is classified for ability rows but is not a CardDef field", f)
		}
	}
}

const (
	arOracle  = "ability-rows-fixture"
	arGated   = "ability-rows-fixture-gated"
	arBundle  = "ability-rows-fixture/bundle"
	arTrigger = "Row Fixture — draw a card"
)

func stubAbilityRowCatalog(t *testing.T) {
	t.Helper()
	defs := map[string]*CardDef{
		arOracle: {
			Triggered: []TriggeredAbility{
				{Key: arTrigger},
				// A keyword implemented as a trigger: on the keyword chips.
				{Key: "Row Fixture — prowess", Keyword: KeywordProwess},
			},
			Static: []StaticAbility{
				{Layer: Layer7PT},
				{Layer: Layer6Ability, Label: "Attacks each combat if able."},
				// A keyword line (a station card's "{N+} | Flying"):
				// on the keyword chips.
				{Layer: Layer6Ability, Keywords: []string{"flying"}},
				// The later-layer half of the first row's ability.
				{Layer: Layer7PT, ContinuesAfterRemoval: true},
			},
			CostModifiers: []CostModifier{{Label: "Row Fixture — creature spells you cast cost {1} less to cast."}},
			Replacements:  []ReplacementEffect{{}},
			Activated: []ActivatedAbilityShape{
				{Label: "{T}: Draw a card."},
				{Label: "Exhaust — {4}: Earthbend 4."},
				{Label: "Equip {2}", Equip: true},
				{Label: "Crew 3"},
				{Label: "Basic landcycling {1}{G}", Cycling: true},
				{Label: "Station (Tap another untapped creature you control: …)"},
			},
			ManaAbilities: []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}},
		},
		arGated: {
			Static:    []StaticAbility{{Layer: Layer7PT, ActiveWhen: ClassLevel(2), Label: "Level 2 anthem."}},
			Triggered: []TriggeredAbility{{Key: "Gated — solved", ActiveWhen: CaseSolved()}},
		},
		GrantKey(arBundle): {
			Triggered: []TriggeredAbility{{Key: "Granted Rite — when this creature dies, draw a card"}},
			GrantText: "When this creature dies, draw a card.",
		},
	}
	prev := CatalogLookup
	CatalogLookup = func(key string) *CardDef {
		if d, ok := defs[key]; ok {
			return d
		}
		return nil
	}
	t.Cleanup(func() { CatalogLookup = prev })
}

func rowsByKind(rows []AbilityRow) map[AbilityRowKind][]string {
	out := map[AbilityRowKind][]string{}
	for _, r := range rows {
		out[r.Kind] = append(out[r.Kind], r.Label)
	}
	return out
}

func TestAbilityRowsListNonKeywordRowsByKind(t *testing.T) {
	stubAbilityRowCatalog(t)
	c := Card{Name: "Row Fixture", OracleID: arOracle}
	got := rowsByKind(AbilityRowsOf(c))
	want := map[AbilityRowKind][]string{
		AbilityRowTriggered: {"Draw a card"},
		AbilityRowStatic: {
			"Power/toughness effect",
			"Attacks each combat if able.",
			"Replacement effect",
			"Creature spells you cast cost {1} less to cast.",
		},
		AbilityRowActivated: {"{T}: Draw a card.", "Exhaust — {4}: Earthbend 4."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rows = %#v\nwant %#v", got, want)
	}
	// The order on the wire is triggered, static, activated.
	rows := AbilityRowsOf(c)
	if rows[0].Kind != AbilityRowTriggered || rows[len(rows)-1].Kind != AbilityRowActivated {
		t.Errorf("rows out of kind order: %+v", rows)
	}
}

func TestAbilityRowsUncataloguedAndVanillaHaveNone(t *testing.T) {
	stubAbilityRowCatalog(t)
	if rows := AbilityRowsOf(Card{Name: "Grizzly Bears", OracleID: "not-in-the-catalog"}); rows != nil {
		t.Errorf("uncatalogued card rows = %+v, want none", rows)
	}
	if rows := AbilityRowsOf(Card{Name: "Nameless"}); rows != nil {
		t.Errorf("card with no key rows = %+v, want none", rows)
	}
}

// A keyword-only catalog card — its one static is a keyword line — has
// no rows: the keyword chips are the whole story.
func TestAbilityRowsKeywordOnlyCardHasNone(t *testing.T) {
	prev := CatalogLookup
	CatalogLookup = func(key string) *CardDef {
		if key == "ability-rows-keyword-only" {
			return &CardDef{
				PrintedKeywords: []string{"flying", "vigilance"},
				Static:          []StaticAbility{{Layer: Layer6Ability, Keywords: []string{"flying", "vigilance"}}},
			}
		}
		return nil
	}
	t.Cleanup(func() { CatalogLookup = prev })
	if rows := AbilityRowsOf(Card{Name: "Serra Angel", OracleID: "ability-rows-keyword-only"}); rows != nil {
		t.Errorf("keyword-only card rows = %+v, want none", rows)
	}
}

// Current abilities: a CR 613.1f removal takes the object's own rows
// and keeps a layered grant; a designation gate decides whether a gated
// row exists; a face-down permanent has none (CR 708.2).
func TestAbilityRowsFollowTheLayersAndTheGates(t *testing.T) {
	stubAbilityRowCatalog(t)

	removed := Card{Name: "Row Fixture", OracleID: arOracle}
	removed.effective = &Characteristic{AbilitiesRemoved: true}
	if rows := AbilityRowsOf(removed); rows != nil {
		t.Errorf("a permanent that lost all abilities lists %+v, want none", rows)
	}

	granted := Card{Name: "Bear", OracleID: "not-in-the-catalog"}
	granted.effective = &Characteristic{GrantedAbilities: []GrantedAbility{{Key: GrantKey(arBundle)}}}
	got := AbilityRowsOf(granted)
	if len(got) != 1 || got[0].Kind != AbilityRowTriggered || got[0].Label != "Granted Rite — when this creature dies, draw a card" {
		t.Errorf("a granted trigger lists %+v, want the bundle's row with its grantor's name kept", got)
	}

	removedThenGranted := Card{Name: "Row Fixture", OracleID: arOracle}
	removedThenGranted.effective = &Characteristic{AbilitiesRemoved: true, GrantedAbilities: []GrantedAbility{{Key: GrantKey(arBundle)}}}
	if got := AbilityRowsOf(removedThenGranted); len(got) != 1 || got[0].Kind != AbilityRowTriggered {
		t.Errorf("removal then a later grant lists %+v, want only the grant", got)
	}

	gated := Card{Name: "Gated", OracleID: arGated, TypeLine: "Enchantment — Class Case"}
	if rows := AbilityRowsOf(gated); rows != nil {
		t.Errorf("ungated rows listed: %+v", rows)
	}
	gated.ClassLevel = 2
	gated.Solved = true
	got = AbilityRowsOf(gated)
	if k := rowsByKind(got); len(k[AbilityRowStatic]) != 1 || len(k[AbilityRowTriggered]) != 1 {
		t.Errorf("level-2 solved rows = %+v, want the gated static and trigger", got)
	}

	faceDown := Card{Name: "Row Fixture", OracleID: arOracle, FaceDown: true, FaceDownKind: FaceDownMorphed}
	if rows := AbilityRowsOf(faceDown); rows != nil {
		t.Errorf("a face-down permanent lists %+v, want none (CR 708.2)", rows)
	}
}

func TestAbilityRowLabelDropsTheObjectsName(t *testing.T) {
	names := []string{"Inferno Titan", "Fire // Ice", "Fire", "Ice"}
	for raw, want := range map[string]string{
		"Inferno Titan — 3 damage divided":    "3 damage divided",
		"Inferno Titan: gain twice that much": "Gain twice that much",
		"Inferno Titan":                       "fallback",
		"":                                    "fallback",
		"Fire — 2 damage":                     "2 damage",
		"Other Card — keeps its grantor":      "Other Card — keeps its grantor",
		"{T}: Add {R}.":                       "{T}: Add {R}.",
		"exhaust — {4}: earthbend 4.":         "Exhaust — {4}: earthbend 4.",
		"Inferno Titanic — not the same name": "Inferno Titanic — not the same name",
	} {
		if got := abilityRowLabel(raw, names, "fallback"); got != want {
			t.Errorf("abilityRowLabel(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestIsKeywordActivatedAbility(t *testing.T) {
	for label, want := range map[string]bool{
		"Equip {2}":                            true,
		"Equip Halfling {1}":                   true,
		"Crew 3":                               true,
		"Mountaincycling {2}":                  true,
		"Station (Tap another untapped …)":     true,
		"Ninjutsu {1}{U}":                      true,
		"Commander ninjutsu {2}{U}{B}":         true,
		"Level up {2}":                         true,
		"Reinforce 2—{2}{W}":                   true,
		"{T}: Draw a card.":                    false,
		"Exhaust — {4}: Earthbend 4.":          false,
		"Channel — {1}{G}, Discard this card:": false,
		"+1: Draw a card.":                     false,
		"Sacrifice a creature: Scry 1.":        false,
		"Crewmate's {T}: nonsense":             false,
	} {
		if got := IsKeywordActivatedAbility(ActivatedAbilityShape{Label: label}); got != want {
			t.Errorf("IsKeywordActivatedAbility(%q) = %v, want %v", label, got, want)
		}
	}
}
