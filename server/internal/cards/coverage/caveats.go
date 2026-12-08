package coverage

import (
	"fmt"
	"sort"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// caveats.go — the second drift guard: a Spec.Caveats entry that has
// stopped being true.
//
// # The failure being hunted
//
// Spec.Caveats (ADR 0042) is published verbatim on the public catalog
// page, so a caveat is a promise to a player about what the engine
// will not do. #412's author measured 24 of 87 declared
// simplifications already describing gaps that had since closed. The
// mechanism is structural, not sloppiness: a card file's caveat is
// written in one PR and the mechanic it names is implemented in
// another, weeks later, by someone who never opens that file. Four
// more turned up in a single session in September — faithless_looting
// ("Flashback isn't implemented", flashback shipped in #411),
// weftstalker_ardent ("Warp isn't implemented", #413),
// fierce_guardianship ("the free cast is not offered", #428) and the
// surveil lands ("the surveil 1 on entry never happens", #405).
//
// # Scope, stated honestly
//
// Free text cannot be verified in general. There is no check that
// reads "the sacrifice is an additional cost to cast, not a
// resolution-time action" and decides whether it is still true, and
// pretending otherwise would produce a guard that passes on
// everything it cannot see — worse than a small guard that says what
// it covers.
//
// So this is a CURATED TABLE, not an analysis. Each entry pairs a
// mechanic's name (as a caveat would spell it) with a probe that asks
// the registry a question it can actually answer. A caveat that names
// a mechanic the card demonstrably implements is a contradiction, and
// the build says so. A caveat about anything not in the table is
// invisible to this file, on purpose, and the table is the honest
// statement of coverage. Widening it is one struct literal.
//
// Two probe strengths, and the difference is stated on every failure:
//
//   - Exact: the spec LITERALLY DECLARES the thing — an
//     AlternativeCost under a known key, a zone in CastableZones.
//     There is no judgement in it and no false positive is possible.
//   - Heuristic: the spec grew the hook the caveat says it lacks. The
//     surveil lands are the case that needs it: nothing in the engine
//     is named "surveil" today, so the only observable signal is that
//     a land whose caveat says its entry trigger never happens has
//     acquired an entry trigger. A land that grows an ETB hook for
//     some OTHER reason would trip it — that is the known false
//     positive, and the fix when it happens is to tighten the probe
//     here (once surveil is a primitive, probe for the primitive),
//     not to delete the entry.

// Confidence records how much a probe's answer is worth, and is
// quoted in every failure so the reader knows whether they are
// looking at a fact or an inference.
type Confidence int

const (
	// Exact: the probe reads a declaration off the Spec. If it says
	// the card implements the mechanic, the card implements it.
	Exact Confidence = iota

	// Heuristic: the probe reads a proxy. A true answer is strong
	// evidence and not proof; the failure message says so and names
	// this file as the place to tighten it.
	Heuristic
)

func (c Confidence) String() string {
	if c == Exact {
		return "exact"
	}
	return "heuristic"
}

// Mechanic is one row of the curated table: a thing a caveat can
// claim the engine does not do, and a way to ask the registry whether
// this card now does it.
type Mechanic struct {
	// Name is the canonical spelling, used in failure text.
	Name string

	// Phrases are the ways a caveat might name the mechanic. Matched
	// case-insensitively on word boundaries, so "flashback" does not
	// match "flashbacks" only by accident of substring — it matches
	// because \b lets it, and "warp" does not match "warpath".
	Phrases []string

	// Implements reports whether THIS spec demonstrably implements
	// the mechanic.
	Implements func(effects.Spec) bool

	// Evidence says in one clause what Implements looked at. It is
	// printed in the failure so the reader can check the probe's
	// reasoning without opening this file.
	Evidence string

	// Confidence grades Implements. See the constants.
	Confidence Confidence

	// Adopt is the one-line instruction for a card that could now
	// carry the mechanic but does not. Printed by the adoptable-gap
	// report, where the whole point is that the change is small.
	Adopt string
}

// altCost builds the exact probe shared by every keyword that rides
// Spec.AlternativeCosts: ask the live engine, through the same
// exported lookup the cast path uses, whether this card offers a cost
// under that key.
//
// Routing through game.AlternativeCostByKey rather than ranging over
// spec.AlternativeCosts is deliberate. It goes through the
// CatalogAlternativeCosts hook that effects installs at init, so if
// that wiring ever breaks, these probes go quiet — and
// TestEveryExactMechanicHasAnImplementor notices the silence.
func altCost(key string) func(effects.Spec) bool {
	return func(s effects.Spec) bool {
		return game.AlternativeCostByKey(s.OracleID, key) != nil
	}
}

// livingMetalDeclared reports whether a Spec declares effects.LivingMetal(),
// read off its label (a StaticAbility is closures and a label, and the
// label is the constructor's own).
func livingMetalDeclared(s effects.Spec) bool {
	label := effects.LivingMetal().Label
	for _, st := range s.Static {
		if st.Label == label {
			return true
		}
	}
	return false
}

// mechanics is the table. Order is the order failures are reported
// in.
var mechanics = []Mechanic{
	{
		Name:    "trigger doubling",
		Phrases: []string{"trigger doubling", "trigger-doubling", "trigger an additional time", "triggers an additional time"},
		Implements: func(s effects.Spec) bool {
			return game.CatalogTriggerDoublers != nil && len(game.CatalogTriggerDoublers(s.OracleID)) > 0
		},
		Evidence:   "game.CatalogTriggerDoublers(oracleID) declares a doubler",
		Confidence: Exact,
		Adopt:      "Declare Spec.TriggerDoublers using the cause helpers in trigger_doubling.go",
	},
	{
		// #1735: the doubler's sibling, "[an event] doesn't cause
		// abilities to trigger" (Torpor Orb, Hushbringer, Elesh Norn).
		Name:    "trigger suppression",
		Phrases: []string{"trigger suppression", "trigger suppressor", "cause abilities to trigger"},
		Implements: func(s effects.Spec) bool {
			return game.CatalogTriggerSuppressors != nil && len(game.CatalogTriggerSuppressors(s.OracleID)) > 0
		},
		Evidence:   "game.CatalogTriggerSuppressors(oracleID) declares a suppressor",
		Confidence: Exact,
		Adopt:      "Declare Spec.TriggerSuppressors using SuppressesEntering / SuppressesDying in trigger_suppression.go",
	},
	{
		// #1600: a permanent's "you may spend mana as though it were
		// mana of any color" (Chromatic Orrery, Mycosynth Lattice).
		// Phrased as SPENDING, so a caveat about a mana ability that
		// "adds one mana of any color" is not read as this.
		Name: "spending mana as though it were any color",
		Phrases: []string{
			"spend mana as though", "spending mana as though",
			"spend mana as any color", "spend mana as any colour",
		},
		Implements: func(s effects.Spec) bool { return len(s.AnyColorSpend) > 0 },
		Evidence:   "Spec.AnyColorSpend declares a spend static",
		Confidence: Exact,
		Adopt:      "AnyColorSpend: YouMaySpendManaAsAnyColor() / PlayersMaySpendManaAsAnyColor() — see any_color_spend.go",
	},
	{
		// ADR 0131 (#2531): a permanent's "for each {B} in a cost, you
		// may pay 2 life rather than pay that mana" (K'rrik, Son of
		// Yawgmoth). Phrased as paying 2 life INSTEAD of a mana symbol, so
		// a caveat about a printed life cost, or about a card that pays
		// "life instead of mana" for something else (Bolass's Citadel),
		// is not read as this.
		Name: "paying 2 life instead of black mana",
		Phrases: []string{
			"2 life instead of", "2 life rather than pay that mana", "pay 2 life for each",
		},
		Implements: func(s effects.Spec) bool { return len(s.LifeForMana) > 0 },
		Evidence:   "Spec.LifeForMana declares a life-for-mana static",
		Confidence: Exact,
		Adopt:      "LifeForMana: YouMayPayLifeForMana(\"B\") — see life_for_mana.go",
	},
	{
		Name:       "flashback",
		Phrases:    []string{"flashback"},
		Implements: altCost("flashback"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "flashback") resolves`,
		Confidence: Exact,
		Adopt:      `CastableZones: []game.ZoneKind{game.ZoneGraveyard} plus Flashback("{cost}") — see alternative_cost.go`,
	},
	{
		// #3931, CR 702.180: a graveyard offer that taps up to one
		// creature and is reduced by its power.
		Name:       "harmonize",
		Phrases:    []string{"harmonize"},
		Implements: altCost("harmonize"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "harmonize") resolves`,
		Confidence: Exact,
		Adopt:      `CastableZones: []game.ZoneKind{game.ZoneGraveyard} plus Harmonize("{cost}") — see harmonize_keyword.go`,
	},
	{
		// #4628, CR 702.187: a graveyard offer claimable only for a card
		// its owner discarded this turn.
		Name:       "mayhem",
		Phrases:    []string{"mayhem"},
		Implements: altCost("mayhem"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "mayhem") resolves`,
		Confidence: Exact,
		Adopt:      `CastableZonesIf: []game.ConditionalCastZone{MayhemCastableZone()} plus Mayhem("{cost}") — see mayhem_keyword.go`,
	},
	{
		// ADR 0100 sub-PR 1: CR 702.66, a way of paying rather than a
		// cost, declared with one bit. Sub-PR 2 added the second bit, a
		// permanent's "Spells you cast have delve" (Teval).
		Name:       "delve",
		Phrases:    []string{"delve"},
		Implements: func(s effects.Spec) bool { return s.Delve || s.SpellsYouCastHaveDelve },
		Evidence:   "Spec.Delve or Spec.SpellsYouCastHaveDelve is set",
		Confidence: Exact,
		Adopt:      "Delve: true on the Spec — see ADR 0100",
	},
	{
		// ADR 0100 sub-PR 3: one mandatory additional cost with
		// branches, declared as AdditionalCost.Either.
		Name:       "either/or additional cost",
		Phrases:    []string{"either/or additional cost", "either/or cost"},
		Implements: func(s effects.Spec) bool { return s.AdditionalCost.Branched() },
		Evidence:   "Spec.AdditionalCost has Either branches",
		Confidence: Exact,
		Adopt:      "AdditionalCost: EitherCost(…Keyed(\"…\"), …) — see ADR 0100",
	},
	{
		// ADR 0100 sub-PR 4: "sacrifice X …" and "(you may) sacrifice
		// any number of …" as a cast's mandatory additional cost.
		Name:    "variable sacrifice cost",
		Phrases: []string{"variable sacrifice cost", "sacrifice any number", "variable sacrifice"},
		Implements: func(s effects.Spec) bool {
			return s.AdditionalCost != nil && game.SacrificeCostVariable(s.AdditionalCost.Sacrifice)
		},
		Evidence:   "Spec.AdditionalCost.Sacrifice is a variable clause",
		Confidence: Exact,
		Adopt:      "AdditionalCost: SacrificeAnyNumberCost(…) or SacrificeXCost(…) — see ADR 0100",
	},
	{
		Name:       "escape",
		Phrases:    []string{"escape"},
		Implements: altCost("escape"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "escape") resolves`,
		Confidence: Exact,
		Adopt:      `CastableZones: []game.ZoneKind{game.ZoneGraveyard} plus Escape("{cost}", n) — EscapeWithCounters when the creature escapes with counters`,
	},
	{
		// #2528, CR 702.81: printed on the card (Retrace("{cost}")) or granted
		// to the cards in a graveyard by a standing permission (Six).
		Name:    "retrace",
		Phrases: []string{"retrace"},
		Implements: func(s effects.Spec) bool {
			if game.AlternativeCostByKey(s.OracleID, game.AltCostKeyRetrace) != nil {
				return true
			}
			for _, p := range s.CastPermissions {
				if p.AltCostKey == game.AltCostKeyRetrace {
					return true
				}
			}
			for _, p := range s.GatedCastPermissions {
				if p.Permission.AltCostKey == game.AltCostKeyRetrace {
					return true
				}
			}
			return false
		},
		Evidence:   `a printed Retrace("{cost}") offer, or a CastPermission whose AltCostKey is "retrace"`,
		Confidence: Exact,
		Adopt:      `CastableZones: []game.ZoneKind{game.ZoneGraveyard} plus Retrace("{printed cost}"); a granting permanent declares a CastPermission with AltCostKey game.AltCostKeyRetrace and DiscardLandCard`,
	},
	{
		Name:       "warp",
		Phrases:    []string{"warp"},
		Implements: altCost("warp"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "warp") resolves`,
		Confidence: Exact,
		Adopt:      `AlternativeCosts: []game.AlternativeCost{Warp("{cost}")} — the exile clause rides the constructor`,
	},
	{
		Name:       "dash",
		Phrases:    []string{"dash"},
		Implements: altCost("dash"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "dash") resolves`,
		Confidence: Exact,
		Adopt:      `AlternativeCosts: []game.AlternativeCost{Dash("{cost}")} — the haste and the return-to-hand ride the constructor (#3172)`,
	},
	{
		Name:       "blitz",
		Phrases:    []string{"blitz"},
		Implements: altCost("blitz"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "blitz") resolves`,
		Confidence: Exact,
		Adopt:      `AlternativeCosts: []game.AlternativeCost{Blitz("{cost}")} — the haste, the draw and the end-step sacrifice ride the constructor (#3772)`,
	},
	{
		Name:       "sneak",
		Phrases:    []string{"sneak"},
		Implements: altCost("sneak"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "sneak") resolves`,
		Confidence: Exact,
		Adopt:      `AlternativeCosts: []game.AlternativeCost{Sneak("{cost}")} — the declare-blockers window, the unblocked-attacker return and the tapped-and-attacking entry ride the constructor (#4586)`,
	},
	{
		Name:       "freerunning",
		Phrases:    []string{"freerunning"},
		Implements: altCost("freerunning"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "freerunning") resolves`,
		Confidence: Exact,
		Adopt:      `AlternativeCosts: []game.AlternativeCost{Freerunning("{cost}", "Assassin")} — the Assassin-or-commander gate rides the constructor (#3172)`,
	},
	{
		Name:       "prowl",
		Phrases:    []string{"prowl"},
		Implements: altCost("prowl"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "prowl") resolves`,
		Confidence: Exact,
		Adopt:      `AlternativeCosts: []game.AlternativeCost{Prowl("{cost}")} — the spell's creature types gate rides the constructor (#5509)`,
	},
	{
		// ADR 0107 §4 (#1855): CR 702.146, an alternative cost bound to
		// the graveyard that casts the card's back face.
		Name:       "disturb",
		Phrases:    []string{"disturb"},
		Implements: altCost("disturb"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "disturb") resolves`,
		Confidence: Exact,
		Adopt:      `CastableZones: []game.ZoneKind{game.ZoneGraveyard} plus Disturb("{cost}") on the front face, and DisturbedExile(name) on the back face's "<oracle_id>#1" entry`,
	},
	{
		// ADR 0152 §1 (#1856): CR 702.162, disturb's back-face offer with
		// no zone binding.
		Name:       "more than meets the eye",
		Phrases:    []string{"more than meets the eye", "cast converted", "cast it converted"},
		Implements: altCost("more_than_meets_the_eye"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "more_than_meets_the_eye") resolves`,
		Confidence: Exact,
		Adopt:      `AlternativeCosts: []game.AlternativeCost{MoreThanMeetsTheEye("{cost}")} on the front face`,
	},
	{
		// ADR 0152 §4 (#1856): CR 702.161, a layer-4 static the card
		// file declares on the back face's "<oracle_id>#1" entry.
		Name:    "living metal",
		Phrases: []string{"living metal"},
		Implements: func(s effects.Spec) bool {
			if livingMetalDeclared(s) {
				return true
			}
			back, ok := effects.Lookup(s.OracleID + "#1")
			return ok && livingMetalDeclared(back)
		},
		Evidence:   "the Spec or its back face's entry declares effects.LivingMetal()",
		Confidence: Exact,
		Adopt:      `Static: []game.StaticAbility{LivingMetal()} on the back face's "<oracle_id>#1" entry`,
	},
	{
		Name:       "miracle",
		Phrases:    []string{"miracle"},
		Implements: altCost("miracle"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "miracle") resolves`,
		Confidence: Exact,
		Adopt:      `AlternativeCosts: []game.AlternativeCost{Miracle("{cost}")} — the reveal-on-draw trigger is grown from it (#1665)`,
	},
	{
		Name: "free cast",
		Phrases: []string{
			"free cast", "free spell", "cast it for free",
			"without paying its mana cost",
		},
		Implements: altCost("free"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "free") resolves`,
		Confidence: Exact,
		Adopt:      `AlternativeCosts: []game.AlternativeCost{FreeIfYouControlCommander("…")} — the Commander Legends cycle is two lines per card`,
	},
	{
		Name:       "evoke",
		Phrases:    []string{"evoke"},
		Implements: altCost("evoke"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "evoke") resolves`,
		Confidence: Exact,
		Adopt:      `Evoke("{cost}") or EvokePitch(…) — both bundle SacrificeOnEntry`,
	},
	{
		Name:       "bestow",
		Phrases:    []string{"bestow"},
		Implements: altCost(game.BestowKey),
		Evidence:   `game.AlternativeCostByKey(oracleID, "bestow") resolves`,
		Confidence: Exact,
		Adopt:      `Bestow("{cost}") — it bundles the enchant creature target and the Aura spell (ADR 0141)`,
	},
	{
		Name:       "mutate",
		Phrases:    []string{"mutate", "mutates"},
		Implements: altCost(game.MutateKey),
		Evidence:   `game.AlternativeCostByKey(oracleID, "mutate") resolves`,
		Confidence: Exact,
		Adopt:      `Mutate("{cost}"), and On(game.EventMutate, ThisCreatureMutates, …) for "whenever this creature mutates" (ADR 0223)`,
	},
	{
		// ADR 0154 (#1780): an Aura whose enchant clause is a card in a
		// graveyard (Animate Dead, Dance of the Dead).
		Name:    "graveyard aura",
		Phrases: []string{"enchant creature card in a graveyard", "enchants a card in a graveyard"},
		Implements: func(s effects.Spec) bool {
			if s.Targets == nil || !strings.HasPrefix(s.Targets.Label, "enchant ") {
				return false
			}
			for _, z := range s.Targets.Zones {
				if z == game.ZoneGraveyard {
					return true
				}
			}
			return false
		},
		Evidence:   "the spec's enchant clause (Targets) lists game.ZoneGraveyard",
		Confidence: Exact,
		Adopt:      `Targets: EnchantCardInGraveyard("creature", Creature()) — the Aura resolves attached to the card (ADR 0154)`,
	},
	{
		Name:       "overload",
		Phrases:    []string{"overload"},
		Implements: altCost("overload"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "overload") resolves`,
		Confidence: Exact,
		Adopt:      `Overload("{cost}") — it also clears the target clause`,
	},
	{
		Name:       "cleave",
		Phrases:    []string{"cleave"},
		Implements: altCost("cleave"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "cleave") resolves`,
		Confidence: Exact,
		Adopt:      `Cleave("{cost}", widerTargets)`,
	},
	{
		Name:       "pitch cost",
		Phrases:    []string{"pitch", "force of will"},
		Implements: altCost("pitch"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "pitch") resolves`,
		Confidence: Exact,
		Adopt:      `Pitch(label, life, from, payLabel)`,
	},
	{
		Name:       "pay life instead",
		Phrases:    []string{"pay life instead", "pay 4 life rather", "life rather than"},
		Implements: altCost("pay_life"),
		Evidence:   `game.AlternativeCostByKey(oracleID, "pay_life") resolves`,
		Confidence: Exact,
		Adopt:      `PayLifeInstead(label, life, condition)`,
	},
	{
		// #1594: War Room shipped caveated because its life cost is
		// computed ("that life cost scales per deck"). The phrases are
		// the caveat's words for an ability-cost count; the probe reads
		// the declaration, so it cannot misfire on a card that merely
		// mentions life.
		Name:    "computed life cost",
		Phrases: []string{"life cost scales", "pay life equal to", "pay half your life"},
		Implements: func(s effects.Spec) bool {
			for _, a := range s.Activated {
				if !a.Cost.LifeFrom.IsZero() {
					return true
				}
			}
			return false
		},
		Evidence:   "an Activated ability's Cost.LifeFrom names a registered count",
		Confidence: Exact,
		Adopt:      `PayLifeCount(LifeEqualToCommanderColors)`,
	},
	{
		// Phrases here are deliberately CAST-shaped. "from your
		// graveyard" on its own is far too common in caveat prose —
		// City of Traitors talks about a land returning from the
		// graveyard and Impulsive Pilferer about encore — and a probe
		// that fired on those would be reporting the wrong mechanic
		// with total confidence, which is the failure mode this file
		// is supposed to be immune to.
		Name: "casting from the graveyard",
		Phrases: []string{
			"cast from the graveyard", "cast from your graveyard",
			"cast it from the graveyard", "cast it from your graveyard",
		},
		Implements: func(s effects.Spec) bool {
			for _, z := range s.CastableZones {
				if z == game.ZoneGraveyard {
					return true
				}
			}
			for _, z := range s.CastableZonesIf {
				if z.Zone == game.ZoneGraveyard {
					return true
				}
			}
			return false
		},
		Evidence:   "the spec lists game.ZoneGraveyard in CastableZones or CastableZonesIf",
		Confidence: Exact,
		Adopt:      `CastableZones: []game.ZoneKind{game.ZoneGraveyard}`,
	},
	{
		// S24: "loses all abilities" was a declared machinery gap on
		// #76 until the layer-6 removal reached the Catalog* hooks.
		// The probe is exact because the removal is a DECLARATION on
		// the static (game.StaticAbility.RemovesAbilities) rather
		// than something an opaque Apply closure does — which is
		// itself half of why the field exists.
		Name: "loses all abilities",
		Phrases: []string{
			"loses all abilities", "lose all abilities",
			"loses its abilities", "loses all its abilities",
		},
		Implements: func(s effects.Spec) bool {
			for _, ab := range game.CatalogStaticAbilities(s.OracleID) {
				if ab.RemovesAbilities {
					return true
				}
			}
			return false
		},
		Evidence:   "the spec declares a layer-6 static with RemovesAbilities",
		Confidence: Exact,
		Adopt:      `Static: []game.StaticAbility{LoseAllAbilities()} — see effects/attachments.go`,
	},
	{
		// #746: "this spell costs {1} less to cast", affinity, strive.
		// Blasphemous Act shipped for months with "The cost reduction
		// is missing"; the day a card's own cost modifier is declared,
		// that sentence is false. Phrases stay about the SPELL'S OWN
		// cost — "discount" is left out on purpose, because Blossoming
		// Tortoise's caveat is about ability costs, which this slot
		// does not touch.
		Name:    "a spell's own cost modifier",
		Phrases: []string{"cost reduction", "affinity", "strive", "undaunted"},
		Implements: func(s effects.Spec) bool {
			// Through the engine's own reader, so a broken
			// CardDef wiring goes quiet here too (see altCost).
			return len(game.SelfCostModifiersFor(game.Card{OracleID: s.OracleID})) > 0
		},
		Evidence:   "game.SelfCostModifiersFor returns the spec's self cost modifiers",
		Confidence: Exact,
		Adopt:      `SelfCostModifiers: []game.CostModifier{CostsLessEach(…) / AffinityFor(…) / CostsMorePerTargetBeyondFirst(…)} — see effects/self_cost_modifier.go`,
	},
	{
		// The heuristic one, and the reason Confidence exists.
		//
		// Surveil is not in the engine at the time of writing: there
		// is no primitive, no PendingChoice kind and no exported
		// symbol to point a probe at, so "does the engine surveil?"
		// has no honest answer from here. What IS observable is the
		// shape of the three cards that promise it — Meticulous
		// Archive, Shadowy Backstreet, Undercity Sewers are lands
		// whose ONLY printed trigger is the surveil, and whose specs
		// today declare no entry hook at all. The day one of them
		// grows an AsEnters hook or a Triggered ability, the caveat saying
		// its entry trigger "never happens" needs re-reading.
		//
		// When surveil ships as a primitive, replace this probe with
		// one that looks for the primitive and promote it to Exact.
		Name:    "surveil",
		Phrases: []string{"surveil"},
		Implements: func(s effects.Spec) bool {
			return s.AsEnters != nil || len(s.Triggered) > 0
		},
		Evidence:   "the spec declares an entry hook (AsEnters or Triggered), which it did not when the caveat was written",
		Confidence: Heuristic,
		Adopt:      "implement the surveil on entry once the keyword exists, then drop the caveat",
	},
	{
		// #761: a spell that reads the COLOURS of the mana that paid
		// for it. Converge and sunburst are the two, and both
		// declare Spec.WantsDistinctColors — not because the words
		// mean the same thing (converge counts at resolution,
		// sunburst at entry) but because the declaration is the
		// engine-visible fact both depend on: without it the cast
		// gate pays colourless-first and the card converges for less
		// than the board allowed.
		//
		// "Adamant" is deliberately NOT in this row's phrases and has
		// its own below: an adamant card does not want the colours
		// spread, so it never sets the flag, and a shared row would
		// report every adamant card as unimplemented forever.
		Name:    "converge and sunburst",
		Phrases: []string{"converge", "sunburst"},
		Implements: func(s effects.Spec) bool {
			return s.WantsDistinctColors
		},
		Evidence:   "the spec declares WantsDistinctColors, the colour-spreading payment #761 added",
		Confidence: Exact,
		Adopt:      `WantsDistinctColors: true plus ctx.ColorsSpentCount() (converge) or PrintedKeywords: []string{game.KeywordSunburst} (sunburst, a keyword since ADR 0109 §11) — see effects/mana_spent.go`,
	},
	{
		// #761's other reader, and a Heuristic one because there is
		// nothing on the Spec to point at: adamant is an ability word
		// (CR 207.2c), so the whole mechanic lives inside OnResolve,
		// and "does this closure call ManaSpentOfColor?" is not a
		// question a probe can ask. What IS observable is that a card
		// whose caveat says its adamant does nothing has grown a
		// resolution body at all.
		//
		// The false positive is a card that gains an unrelated
		// OnResolve; the fix then is to tighten this probe, not to
		// delete the row. When adamant becomes a declared slot rather
		// than a closure, probe for the slot and promote to Exact.
		Name:    "adamant",
		Phrases: []string{"adamant"},
		Implements: func(s effects.Spec) bool {
			return s.OnResolve != nil
		},
		Evidence:   "the spec declares an OnResolve body, which it did not when the caveat was written",
		Confidence: Heuristic,
		Adopt:      `AdamantSpent(ctx, "R", 3) inside OnResolve — see effects/mana_spent.go`,
	},
	{
		// #625, then #789: removing counters as part of paying an
		// ability's cost, on either ability kind. The probe reads the
		// DECLARATION off the cost — one CounterRemovalCost with two
		// owners — so it is exact and covers a card that puts the
		// component on a mana ability (Vivid Creek, Ramos) as well as
		// on a CR 602 one (Heart of Kiran).
		//
		// Phrases stay about a counter being REMOVED TO PAY. Bare
		// "counter" is far too common in caveat prose (countering
		// spells, +1/+1 counters arriving), and a probe that fired on
		// those would name the wrong mechanic with total confidence.
		Name: "a counter-removal cost",
		Phrases: []string{
			"counter-removal cost", "remove counters", "removing counters",
			"remove a counter", "removing a counter",
		},
		Implements: func(s effects.Spec) bool {
			for _, ab := range s.Activated {
				if ab.Cost.RemoveCounters != nil {
					return true
				}
			}
			for _, ma := range s.ManaAbilities {
				if ma.Cost.RemoveCounters != nil {
					return true
				}
			}
			return false
		},
		Evidence:   "the spec declares RemoveCounters on an activated or mana ability's cost",
		Confidence: Exact,
		Adopt:      `RemoveCountersFromThis / RemoveCountersOfAnyKindsFromThis / RemoveCountersFrom / RemoveCountersXFromThis / RemoveCountersAmong — see effects/activated.go`,
	},
	{
		// ADR 0093: a layer-6 grant of an ability bundle to OTHER
		// permanents — Cryptolith Rite's "creatures you control have
		// '{T}: Add one mana of any color.'" The probe reads the
		// declaration (StaticAbility.GrantAbilities), so it is exact.
		// Before ADR 0093 cards faked the grant on a token template or
		// on the grantor, and said so in a caveat; this row is what
		// makes such a caveat fail the build once the card declares
		// the real grant.
		Name: "an ability granted to another permanent",
		Phrases: []string{
			"granted mana ability", "granted activated ability",
			"granted ability", "granted abilities",
		},
		Implements: func(s effects.Spec) bool {
			for _, st := range s.Static {
				if len(st.GrantAbilities) > 0 {
					return true
				}
			}
			return false
		},
		Evidence:   "the spec declares StaticAbility.GrantAbilities on a static",
		Confidence: Exact,
		Adopt:      `Spec.Grants plus GrantAbilities / TribalAbilityGrant / GrantAbilitiesToAttached — see effects/ability_grant.go`,
	},
	{
		// #1273: exactly the #412 failure mode. Force of Negation's
		// caveat said the countered spell "goes to its owner's
		// graveyard instead of being exiled" for a sprint after #1230
		// closed the gap — `Game.CounterTargetToZoneForEffect` (rode
		// onto the card catalog as `CounterTarget.Dest`) has shipped
		// on Devious Cover-Up, Remand, Memory Lapse and Dissipate
		// since. This row is the durable half: the caveat text was
		// fixed by hand, but the curated table had no entry for the
		// mechanic it names, so nothing would have caught the NEXT
		// card that ships the same stale sentence.
		//
		// Heuristic, and narrower than "adamant"'s bare OnResolve
		// check: CounterTarget.Dest is set inside an opaque OnResolve
		// closure, so there is no declared Spec field an Exact probe
		// could point at the way AlternativeCosts or a Static ability
		// gives one. What IS observable is that the card targets a
		// spell on the stack at all (TargetSpell's "stack_spell"
		// mode) and has grown a resolution body — which at least
		// excludes every card whose caveat happens to share the
		// phrase for an unrelated reason (Whip of Erebos' "graveyard
		// instead of being exiled" is about a returned creature, and
		// declares a graveyard target, not a stack one).
		//
		// The false positive is an ordinary "Counter target spell."
		// card whose caveat is about something else and happens to
		// contain one of these phrases; the fix then is to tighten
		// the phrase list, not delete the row. When counter-to-zone
		// becomes a declared Spec field, probe for the field and
		// promote to Exact.
		Name: "counter to a zone",
		Phrases: []string{
			"graveyard instead of being exiled", "graveyard instead of exile",
			"countered this way",
		},
		Implements: func(s effects.Spec) bool {
			return s.Targets != nil && s.Targets.Mode == "stack_spell" && s.OnResolve != nil
		},
		Evidence:   `the spec targets a spell on the stack (Targets.Mode == "stack_spell") and declares an OnResolve body`,
		Confidence: Heuristic,
		Adopt:      `CounterTarget{StackID: …, Dest: game.ZoneRef{Kind: game.ZoneExile}} (or ZoneHand / ZoneLibrary) inside OnResolve — see effects/force_of_negation.go, effects/devious_cover_up.go`,
	},
	{
		// ADR 0089 (#1267): gift is one declaration, Spec.Gift, and
		// the keyword's cost and gift both grow from it — so the probe
		// is exact. Six catalog cards carried "the gift can't be
		// promised" when it landed; the ones it did not adopt are
		// pinned in caveats_test.go.
		Name:    "gift",
		Phrases: []string{"gift"},
		Implements: func(s effects.Spec) bool {
			return s.Gift != nil
		},
		Evidence:   "the spec declares Spec.Gift",
		Confidence: Exact,
		Adopt:      `Gift: GiftACard() / GiftAFood() / GiftATappedFish() / GiftATreasure(), plus .Instead(clause) when the promise swaps the target — see effects/gift.go`,
	},
	{
		// #1258: a keyword TRIGGER had no machine-readable name, so
		// nothing could ask whether a card has cascade. The
		// constructors now stamp game.TriggeredAbility.Keyword, and
		// this reads it back through the same catalog hook the
		// harvester uses.
		Name:       "cascade",
		Phrases:    []string{"cascade"},
		Implements: keywordTrigger(effects.KeywordCascade),
		Evidence:   `a trigger in game.CatalogTriggers(oracleID) is named "cascade"`,
		Confidence: Exact,
		Adopt:      `Triggered: []game.TriggeredAbility{Cascade()} — or GrantsCascade(label, when) for a permanent that gives it`,
	},
	{
		// ADR 0108 §5 (#1888): effects.Echo and its siblings stamp the
		// trigger with game.KeywordEcho.
		Name:       "echo",
		Phrases:    []string{"echo"},
		Implements: keywordTrigger(game.KeywordEcho),
		Evidence:   `a trigger in game.CatalogTriggers(oracleID) is named "echo"`,
		Confidence: Exact,
		Adopt:      `Triggered: []game.TriggeredAbility{Echo(name, cost)} — or EchoPayment / EchoX for a non-mana or variable cost, see effects/echo.go`,
	},
	{
		Name:       "storm",
		Phrases:    []string{"storm"},
		Implements: keywordTrigger(effects.KeywordStorm),
		Evidence:   `a trigger in game.CatalogTriggers(oracleID) is named "storm"`,
		Confidence: Exact,
		Adopt:      `Triggered: []game.TriggeredAbility{Storm()}`,
	},
	{
		// ADR 0129 §5: effects.Replicate stamps its trigger with the
		// keyword, and Register holds the trigger and the replicate
		// cost together, so the probe is exact.
		Name:       "replicate",
		Phrases:    []string{"replicate"},
		Implements: keywordTrigger(effects.KeywordReplicate),
		Evidence:   `a trigger in game.CatalogTriggers(oracleID) is named "replicate"`,
		Confidence: Exact,
		Adopt:      `OptionalCosts: []game.AdditionalCost{ReplicatePayEnergy(n, max)} with Triggered: []game.TriggeredAbility{Replicate()} — see effects/replicate.go`,
	},
	{
		// #5011: effects.Squad stamps its trigger with the keyword, the
		// replicate shape (CR 702.157a).
		Name:       "squad",
		Phrases:    []string{"squad"},
		Implements: keywordTrigger(effects.KeywordSquad),
		Evidence:   `a trigger in game.CatalogTriggers(oracleID) is named "squad"`,
		Confidence: Exact,
		Adopt:      `OptionalCosts: []game.AdditionalCost{SquadMana(cost, max)} with Triggered: []game.TriggeredAbility{Squad(name)} — see effects/tmc_b4_helpers.go`,
	},
	{
		// ADR 0099: discover is an instruction inside a closure, so the
		// only machine-readable signal is the Spec's own declaration,
		// which effects/discover_guard_test.go holds to the source.
		Name:       "discover",
		Phrases:    []string{"discover"},
		Implements: func(s effects.Spec) bool { return s.Discovers },
		Evidence:   "the spec declares Spec.Discovers",
		Confidence: Exact,
		Adopt:      `Discover{N: n}.Apply(ctx) or DiscoverN(n), and Discovers: true on the Spec — see effects/discover.go`,
	},
	{
		// #706: prowess is a canonicalKeywords token, not a
		// constructor — the engine derives the trigger from the
		// ability list (game/prowess.go). A card that DECLARES it in
		// PrintedKeywords has it; the probe reads that declaration
		// through the hook printedCharacteristic reads. A card that
		// relies on the deck importer alone is invisible here, which
		// is the direction a curated table is allowed to miss in.
		Name:       "prowess",
		Phrases:    []string{"prowess"},
		Implements: printedKeywordProbe(game.KeywordProwess),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "prowess"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{"prowess"} — the engine does the rest`,
	},
	{
		// #1805 (ADR 0106 §3): evolve is prowess's twin — a
		// canonicalKeywords token whose trigger the engine derives from
		// the ability list (game/evolve.go). Same probe, same reason.
		Name:       "evolve",
		Phrases:    []string{"evolve", "evolves"},
		Implements: printedKeywordProbe(game.KeywordEvolve),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "evolve"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{game.KeywordEvolve} — the engine does the rest`,
	},
	{
		// #2073 (ADR 0113 §2): annihilator is a numbered
		// canonicalKeywords token ("annihilator N") whose trigger the
		// engine derives from the ability list (game/annihilator.go),
		// or, for an "annihilator X" read at resolution, the catalog's
		// AnnihilatorCounted row, which carries the keyword's name.
		Name:       "annihilator",
		Phrases:    []string{"annihilator"},
		Implements: annihilatorProbe,
		Evidence:   `game.CatalogPrintedKeywords(oracleID) has an "annihilator N" token, or a catalog trigger is Keyword "annihilator"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{"annihilator N"} — the engine does the rest; "annihilator X" is AnnihilatorCounted`,
	},
	{
		// #2049 (ADR 0071 amendment 2026-10-09): renown is a numbered
		// canonicalKeywords token ("renown N") whose trigger the engine
		// derives from the ability list (game/renown.go), annihilator's
		// shape.
		Name:       "renown",
		Phrases:    []string{"renown"},
		Implements: renownProbe,
		Evidence:   `game.CatalogPrintedKeywords(oracleID) has a "renown N" token`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{"renown N"} — the engine does the rest`,
	},
	{
		// #5769: rampage is a numbered canonicalKeywords token
		// ("rampage N") whose trigger the engine derives from the
		// ability list (game/rampage.go), renown's shape.
		Name:       "rampage",
		Phrases:    []string{"rampage"},
		Implements: rampageProbe,
		Evidence:   `game.CatalogPrintedKeywords(oracleID) has a "rampage N" token`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{"rampage N"} — the engine does the rest`,
	},
	{
		// #1556 (ADR 0109 §10): riot and unleash are canonicalKeywords
		// tokens whose entry replacements the engine derives from the
		// CR 614.12 look-ahead (game/riot.go). Same probe as evolve.
		Name:       "riot",
		Phrases:    []string{"riot"},
		Implements: printedKeywordProbe(game.KeywordRiot),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "riot"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{game.KeywordRiot} — the engine does the rest`,
	},
	{
		Name:       "unleash",
		Phrases:    []string{"unleash"},
		Implements: printedKeywordProbe(game.KeywordUnleash),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "unleash"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{game.KeywordUnleash} — the engine does the rest`,
	},
	{
		// #5675: soulbond is a canonicalKeywords token; its two
		// triggers are catalog rows (effects.Soulbond) that read it off
		// the layered ability list, so a card needs both.
		Name:       "soulbond",
		Phrases:    []string{"soulbond"},
		Implements: printedKeywordProbe(game.KeywordSoulbond),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "soulbond"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{game.KeywordSoulbond} and Triggered: Soulbond(name)`,
	},
	{
		// #5757, #5784: flanking is a canonicalKeywords token whose
		// trigger the engine derives from the ability list
		// (game/flanking.go), exalted's shape. Same probe as exalted.
		Name:       "flanking",
		Phrases:    []string{"flanking"},
		Implements: printedKeywordProbe(game.KeywordFlanking),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "flanking"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{game.KeywordFlanking} — the engine does the rest`,
	},
	{
		// S82 GAP6 (#5465): proliferatelink is a canonicalKeywords token
		// the damage tail reads off the source (game/proliferatelink.go),
		// lifelink's shape. Same probe as flanking.
		Name:       "proliferatelink",
		Phrases:    []string{"proliferatelink"},
		Implements: printedKeywordProbe(game.KeywordProliferatelink),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "proliferatelink"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{game.KeywordProliferatelink} — the engine does the rest`,
	},
	{
		// #5723 (ADR 0224): banding is a canonicalKeywords token the
		// engine runs itself (game/banding.go): the attack declaration's
		// bands, the block lock-in and the damage division. "Bands with
		// other" is a different phrase and stays unrecognised.
		Name:       "banding",
		Phrases:    []string{"banding"},
		Implements: printedKeywordProbe(game.KeywordBanding),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "banding"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{game.KeywordBanding} — the engine does the rest`,
	},
	{
		// #2075 (ADR 0113 §4): undying and persist are canonicalKeywords
		// tokens whose dies triggers the engine derives from the
		// departed permanent's last-known ability list
		// (game/undying_persist.go). Same probe as evolve.
		Name:       "undying",
		Phrases:    []string{"undying"},
		Implements: printedKeywordProbe(game.KeywordUndying),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "undying"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{game.KeywordUndying} — the engine does the rest`,
	},
	{
		Name:       "persist",
		Phrases:    []string{"persist"},
		Implements: printedKeywordProbe(game.KeywordPersist),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "persist"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{game.KeywordPersist} — the engine does the rest`,
	},
	{
		// #2538 (ADR 0101 amendment 2026-10-08): exalted is a
		// canonicalKeywords token whose trigger the engine derives from
		// the ability list (game/exalted.go). Same probe as evolve.
		Name:       "exalted",
		Phrases:    []string{"exalted"},
		Implements: printedKeywordProbe(game.KeywordExalted),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "exalted"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{game.KeywordExalted} — the engine does the rest`,
	},
	{
		// #1519: split second is a canonicalKeywords token read off
		// the spell at announce (game/split_second.go). Same probe as
		// prowess, for the same reason: the declaration is the fact,
		// and a card relying on the importer alone is the direction a
		// curated table may miss in. Krosan Grip carried "Split second
		// is not implemented" for as long as the flag had no writer.
		Name:       "split second",
		Phrases:    []string{"split second"},
		Implements: printedKeywordProbe(game.KeywordSplitSecond),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "split second"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{"split second"} — the engine does the rest`,
	},
	{
		// #1854 (ADR 0107 §3): rebound is a canonicalKeywords token
		// read off the resolving spell by the stack's graveyard route
		// (game/rebound.go). Same probe as split second, for the same
		// reason.
		Name:       "rebound",
		Phrases:    []string{"rebound"},
		Implements: printedKeywordProbe(game.KeywordRebound),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "rebound"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{game.KeywordRebound} — the engine does the rest`,
	},
	{
		// #3867 (ADR 0093's 2026-10-16 amendment): cipher is a
		// canonicalKeywords token read off the resolving spell at the end
		// of its resolution (game/cipher.go). Same probe as rebound.
		Name:       "cipher",
		Phrases:    []string{"cipher"},
		Implements: printedKeywordProbe(game.KeywordCipher),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "cipher"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{game.KeywordCipher} — the engine does the rest`,
	},
	{
		// #1866: paradigm is a canonicalKeywords token read off the
		// resolving spell by the stack's graveyard route
		// (game/paradigm.go). Same probe as rebound.
		Name:       "paradigm",
		Phrases:    []string{"paradigm"},
		Implements: printedKeywordProbe(game.KeywordParadigm),
		Evidence:   `game.CatalogPrintedKeywords(oracleID) contains "paradigm"`,
		Confidence: Exact,
		Adopt:      `PrintedKeywords: []string{game.KeywordParadigm} — the engine does the rest`,
	},
}

// printedKeywordProbe is the exact probe for a canonical keyword token
// whose consumer is the engine, not a constructor (#706 prowess, #1519
// split second): does the card's catalog declaration print it? Read
// through game.CatalogPrintedKeywords, the hook the engine itself
// reads, so a broken wiring silences the probe and
// TestEveryExactMechanicHasAnImplementor notices.
func printedKeywordProbe(token string) func(effects.Spec) bool {
	return func(s effects.Spec) bool {
		if game.CatalogPrintedKeywords == nil {
			return false
		}
		for _, kw := range game.CatalogPrintedKeywords(s.OracleID) {
			if kw == token {
				return true
			}
		}
		return false
	}
}

// renownProbe is the exact probe for renown: a printed "renown N"
// token.
func renownProbe(s effects.Spec) bool {
	if game.CatalogPrintedKeywords == nil {
		return false
	}
	for _, kw := range game.CatalogPrintedKeywords(s.OracleID) {
		if _, ok := game.RenownValue(kw); ok {
			return true
		}
	}
	return false
}

// rampageProbe is the exact probe for rampage: a printed "rampage N"
// token.
func rampageProbe(s effects.Spec) bool {
	if game.CatalogPrintedKeywords == nil {
		return false
	}
	for _, kw := range game.CatalogPrintedKeywords(s.OracleID) {
		if _, ok := game.RampageValue(kw); ok {
			return true
		}
	}
	return false
}

// annihilatorProbe is the exact probe for annihilator: a printed
// "annihilator N" token, or a triggered row named "annihilator".
func annihilatorProbe(s effects.Spec) bool {
	if game.CatalogPrintedKeywords != nil {
		for _, kw := range game.CatalogPrintedKeywords(s.OracleID) {
			if _, ok := game.AnnihilatorValue(kw); ok {
				return true
			}
		}
	}
	return keywordTrigger(game.KeywordAnnihilator)(s)
}

// keywordTrigger builds the exact probe for a keyword that ships as a
// triggered-ability constructor (#1258): does any of this card's
// catalog triggers carry that keyword's name? Routed through the
// game.CatalogTriggers hook, not spec.Triggered, for the reason altCost
// gives — if the wiring breaks, the probe goes quiet and
// TestEveryExactMechanicHasAnImplementor notices.
func keywordTrigger(name string) func(effects.Spec) bool {
	return func(s effects.Spec) bool {
		if game.CatalogTriggers == nil {
			return false
		}
		for _, t := range game.CatalogTriggers(s.OracleID) {
			if t.Keyword == name {
				return true
			}
		}
		return false
	}
}

// Mechanics returns the curated table. Exported so a card author can
// read the coverage without reading the tests.
func Mechanics() []Mechanic { return mechanics }

// matchers caches the compiled word-boundary patterns for each
// mechanic's phrases (see PhraseMatcher).
var matchers = func() map[string]func(string) bool {
	out := map[string]func(string) bool{}
	for _, m := range mechanics {
		out[m.Name] = PhraseMatcher(m.Phrases)
	}
	return out
}()

// names reports whether a caveat names this mechanic.
func (m Mechanic) names(caveat string) bool {
	match, ok := matchers[m.Name]
	return ok && match(caveat)
}

// Names is names, exported: whether a caveat names this mechanic,
// under the same word-boundary rule the guards apply.
func (m Mechanic) Names(caveat string) bool { return m.names(caveat) }

// Finding is one (card, mechanic, caveat) triple the guards object
// to.
type Finding struct {
	Card       string
	OracleID   string
	Mechanic   Mechanic
	Caveat     string
	ExampleFor string // for adoptable gaps: a card that already has it
}

// Contradictions is the hard guard: caveats that name a mechanic the
// SAME CARD demonstrably implements. The caveat is not merely stale
// in its reasoning — it is false about the card it is printed on, and
// the catalog page is showing that falsehood to a player.
//
// There is no allowlist. A finding here is always a bug in the card
// file (or, for a Heuristic mechanic, in the probe) and the fix is to
// delete the caveat and declare CompletenessFull, which Register will
// then hold you to.
func Contradictions() []Finding {
	var out []Finding
	for _, s := range effects.All() {
		if s.CaveatIsReading {
			continue // a reading, not a claim that a clause is missing
		}
		for _, cv := range s.Caveats {
			for _, m := range mechanics {
				if m.names(cv) && m.Implements(s) {
					out = append(out, Finding{Card: s.Name, OracleID: s.OracleID, Mechanic: m, Caveat: cv})
				}
			}
		}
	}
	sortFindings(out)
	return out
}

// EngineImplements reports whether ANY registered card demonstrably
// implements the mechanic — which is this package's definition of
// "the engine can do this now". It is a registry question, not a
// source-code question, and that is the right one: a mechanic nothing
// uses is a mechanic no card file can copy.
//
// Only Exact mechanics are eligible. Answering "the engine has
// surveil" off a heuristic proxy would be a guess dressed as a fact,
// and the adoptable-gap report exists to be believed.
func EngineImplements(m Mechanic) (string, bool) {
	if m.Confidence != Exact {
		return "", false
	}
	best := ""
	for _, s := range effects.All() {
		if m.Implements(s) && (best == "" || s.Name < best) {
			best = s.Name
		}
	}
	return best, best != ""
}

// AdoptableGaps is the softer guard: caveats that name a mechanic the
// ENGINE has, on a card that has not taken it up. The caveat is
// honest about the card — the clause really does not happen — but its
// reason has expired: the machinery exists, some other card is
// already using it, and this one is a small edit away.
//
// This is the fierce_guardianship shape. Its caveat said the free
// cast "is not offered", which was true of the card and false about
// the engine from the moment #428 landed the conditional
// AlternativeCost.
//
// Unlike Contradictions this list is PINNED rather than required to
// be empty, because adopting a mechanic is card work with its own
// tests and cannot be demanded of the PR that happens to land the
// mechanic. The test's job is to make the set visible and to fail on
// any change to it in either direction.
func AdoptableGaps() []Finding {
	var out []Finding
	for _, s := range effects.All() {
		if s.CaveatIsReading {
			continue // a reading, not a claim that a clause is missing
		}
		for _, cv := range s.Caveats {
			for _, m := range mechanics {
				if !m.names(cv) || m.Implements(s) {
					continue
				}
				if example, ok := EngineImplements(m); ok {
					out = append(out, Finding{
						Card: s.Name, OracleID: s.OracleID, Mechanic: m,
						Caveat: cv, ExampleFor: example,
					})
				}
			}
		}
	}
	sortFindings(out)
	return out
}

// Key is the stable identity of a finding, used as the pin in the
// test's table.
func (f Finding) Key() string { return f.Card + " / " + f.Mechanic.Name }

func sortFindings(f []Finding) {
	sort.Slice(f, func(i, j int) bool { return f[i].Key() < f[j].Key() })
}

// Describe renders a finding as the block of a failure message that
// says what was seen. Shared by both guards so the two failures read
// the same way.
func (f Finding) Describe() string {
	var b strings.Builder
	fmt.Fprintf(&b, "  card:     %s (%s)\n", f.Card, f.OracleID)
	fmt.Fprintf(&b, "  caveat:   %q\n", f.Caveat)
	fmt.Fprintf(&b, "  mechanic: %s (probe: %s, %s)\n", f.Mechanic.Name, f.Mechanic.Evidence, f.Mechanic.Confidence)
	return b.String()
}
