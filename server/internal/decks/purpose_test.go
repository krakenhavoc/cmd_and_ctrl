package decks

import (
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// purpose_test.go — ADR 0126 §6: the curated decks' cards declare what
// they do.
//
// The heuristic bot reads the view and nothing else (ADR 0033 §3), and
// the view cannot tell Wrath of God from Divination: both are
// untargeted sorceries with a mana value. A card's declared Purpose is
// what tells them apart, so a curated instant or sorcery that declares
// none is priced as a blank. TestCuratedDeckPurposes holds every one of
// them to a declaration, or to a named reason it has none.
//
// The decks package has no type lines offline (the dump is not in the
// repo), so the instants and sorceries are listed by hand below, and
// realdump_purpose_manual_test.go checks the list against Scryfall.

// curatedInstantsAndSorceries is every instant and sorcery in the
// curated decks, by name. A card that is in two decks is listed once,
// under the first deck that carries it.
var curatedInstantsAndSorceries = []string{
	// esper-control
	"Counterspell", "Negate", "An Offer You Can't Refuse", "Mana Drain", "Force of Negation",
	"Fierce Guardianship", "Absorb", "Mystic Confluence", "Swords to Plowshares", "Path to Exile",
	"Murder", "Hero's Downfall", "Go for the Throat", "Infernal Grasp", "Feed the Swarm",
	"Withering Torment", "Anguished Unmaking", "Mortify", "Despark", "Utter End", "Void Rend",
	"Generous Gift", "Stroke of Midnight", "Wrath of God", "Damnation", "Day of Judgment", "Damn",
	"Austere Command", "Farewell", "Cyclonic Rift", "Aetherize", "Read the Bones",
	"Ambition's Cost", "Divination", "Pull from Tomorrow", "Fact or Fiction",
	"Sphinx's Revelation", "Treasure Cruise", "Dig Through Time", "Diabolic Tutor",
	// mono-red-aggro
	"Lightning Bolt", "Shock", "Abrade", "Arc Trail", "Incinerate", "Lightning Strike",
	"Chaos Warp", "Vandalblast", "Hordeling Outburst", "Krenko's Command", "Dragon Fodder",
	"Strike It Rich", "Faithless Looting", "Big Score", "Unexpected Windfall", "Seize the Spoils",
	// mono-black-aristocrats
	"Reanimate", "Zombify", "Dread Return", "Stitch Together", "Living Death",
	"Rise of the Dark Realms", "Dread Summons", "Entomb", "Altar's Reap", "Deadly Dispute",
	"Night's Whisper", "Sign in Blood", "Exsanguinate", "Doom Blade", "Ashes to Ashes",
	"Demonic Tutor",
	// simic-ramp
	"Rampant Growth", "Nature's Lore", "Three Visits", "Farseek", "Cultivate", "Kodama's Reach",
	"Explosive Vegetation", "Harrow", "Hour of Promise", "Circuitous Route", "Titania's Command",
	"Overrun", "Return of the Wildspeaker", "Shamanic Revelation", "Eureka Moment", "Harmonize",
	"Beast Within", "Krosan Grip", "Swan Song", "Preordain", "Frantic Search", "Pongify",
	"Rapid Hybridization",
	// mono-green-stompy
	"Naturalize", "Bite Down",
	// mono-white-weenie
	"Call the Coppercoats", "Secure the Wastes", "Raise the Alarm", "Increasing Devotion",
	"Council's Judgment", "Fateful Absence", "Flawless Maneuver",
	// boros-voltron
	"Akroma's Will", "Boros Charm", "Lightning Helix", "Wild Slash", "Teferi's Protection",
	// mono-blue-artifacts
	"Reverse Engineer",
	// izzet-spellslinger
	"Chain Lightning", "Compulsive Research", "Deep Analysis", "Lórien Revealed", "Enter the Enigma",
	"Mizzium Mortars", "Blasphemous Act",
	// orzhov-aristocrats
	"Lingering Souls", "Vindicate",
	// gruul-counters
	"Primal Might",
}

// valueIsTheirTarget is ADR 0126 §6's short, named list of curated
// spells whose value is what they target: removal, counterspells,
// targeted discard and reanimation. The heuristic prices a target
// already (targetsValue), so a purpose would say nothing it does not
// know. Keyed by name; the value is the class. A counterspell that
// declares its target is only countered (TargetPurpose.Counters, #7787)
// is off it: Counterspell, Negate, Force of Negation.
var valueIsTheirTarget = map[string]string{
	"Absorb": "counterspell",
	// Chaos Warp gives its target's owner a random permanent from the
	// top of their library, which no printed amount says (#2679).
	"Doom Blade":        "removal",
	"Go for the Throat": "removal",
	"Mortify":           "removal",
	"Despark":           "removal",
	"Murder":            "removal",
	"Hero's Downfall":   "removal",
	"Utter End":         "removal",
	"Void Rend":         "removal",
	"Chaos Warp":        "removal",
	"Krosan Grip":       "removal",
	"Stitch Together":   "reanimation of the target, or its return to hand",
	// The first two are stompy and weenie removal. Bite Down declares its
	// biter (#6700), and Council's Judgment, which has no target, its
	// pick (picked_removal, #6921), so both are off this list. Ashes to
	// Ashes declares the 5 it deals its caster (damages_controller,
	// #7056), so it is off it too.
	"Naturalize":      "removal",
	"Fateful Absence": "removal",
	// orzhov-aristocrats
	"Vindicate": "removal",
}

// noPrintedAmount is the curated spells that do something in a priced
// class, or near it, but print no fixed amount a Purpose could hold:
// the amount is X or counted at resolution, the effect is symmetric, or
// it is a class ADR 0126 leaves out (rituals, pumps). Each is priced by
// the generic floors.
var noPrintedAmount = map[string]string{
	"Dread Summons":           "each player mills X; the Zombies are counted at resolution",
	"Rise of the Dark Realms": "mass reanimation from every graveyard",
	"Call the Coppercoats":    "makes one token per creature the chosen opponents control, counted at resolution",
	"Teferi's Protection":     "a protection spell: phases out the controller's permanents, no fixed amount",
}

// curatedTargetPurposes is every curated spell whose value depends on
// what it does to its target (ADR 0126's amendment of 2026-10-08, owner
// answer 5, first half): a gift that is good or bad by whom it is
// aimed at, and burn, which kills or does not by how much it deals.
// Each declares a target entry (Purpose.Targets) on the slot named.
// Removal that hands its target's controller something back declares
// that as the entry's Returns (#2679).
var curatedTargetPurposes = map[string]string{
	"Sign in Blood":        "card",
	"Lightning Bolt":       "card",
	"Shock":                "card",
	"Incinerate":           "card",
	"Lightning Strike":     "card",
	"Abrade":               "modes",
	"Arc Trail":            "card",
	"Swords to Plowshares": "card",
	"Path to Exile":        "card",
	"Generous Gift":        "card",
	"Stroke of Midnight":   "card",
	"Beast Within":         "card",
	"Rapid Hybridization":  "card",
	"Pongify":              "card",
	"Chain Lightning":      "card",
	"Compulsive Research":  "card",
	"Deep Analysis":        "card",
	"Enter the Enigma":     "card",
	"Mizzium Mortars":      "card",
	"Primal Might":         "card",
}

// targetEntriesIn counts the target entries a spell declares in `slot`:
// "card" for the spell's own statement, "modes" for its bullets'.
func targetEntriesIn(s effects.Spec, slot string) int {
	switch slot {
	case "card":
		return len(s.Purpose.Targets.List())
	case "modes":
		n := 0
		if s.Modes != nil {
			for _, o := range s.Modes.Options {
				n += len(o.Purpose.Targets.List())
			}
		}
		return n
	}
	return 0
}

// curatedLandsUntapped is every curated card whose lands enter
// untapped (ADR 0136 §2, owner answer 4), with how many: the card
// declares Purpose.LandsUntapped on the slot that puts them onto the
// battlefield. Every other curated card that declares Lands puts them
// onto the battlefield tapped, and declares none.
// realdump_purpose_manual_test.go checks the list against the oracle
// text.
//
// The fetch lands' activations declare their land since #3146.
var curatedLandsUntapped = map[string]int{
	"Eureka Moment": 1, // a land from hand (#7081)
	"Harrow":        2,
	"Nature's Lore": 1,
	"Three Visits":  1,

	"Bloodstained Mire": 1,
	"Flooded Strand":    1,
	"Marsh Flats":       1,
	"Misty Rainforest":  1,
	"Polluted Delta":    1,
	"Prismatic Vista":   1,
	"Verdant Catacombs": 1,
}

// specPurposes is every purpose a spec declares: on the card, on its
// modes, on its alternative costs and on its ability rows.
func specPurposes(s effects.Spec) []game.Purpose {
	ps := []game.Purpose{s.Purpose}
	if s.Modes != nil {
		for _, o := range s.Modes.Options {
			ps = append(ps, o.Purpose)
		}
	}
	for _, a := range s.AlternativeCosts {
		ps = append(ps, a.Purpose)
	}
	for _, a := range s.Activated {
		ps = append(ps, a.Purpose)
	}
	for _, t := range s.Triggered {
		ps = append(ps, t.Purpose)
	}
	return ps
}

// landsUntappedIn sums the LandsUntapped a spec declares in every slot.
func landsUntappedIn(s effects.Spec) int {
	n := 0
	for _, p := range specPurposes(s) {
		n += p.LandsUntapped
	}
	return n
}

// curatedPermanentPurposes is every curated permanent in a class ADR
// 0126 prices (ramp, draw, loot, tutor, wipe, death payoff, discard
// payoff, landfall payoff) that declares a purpose, with the slot it
// declares it in. Mana rocks and
// dorks are not here: their mana abilities already say what they make.
var curatedPermanentPurposes = map[string]string{
	// enters effects, on the card
	"Baleful Strix":          "card",
	"Mulldrifter":            "card",
	"Solemn Simulacrum":      "card",
	"Bastion of Remembrance": "card",
	"Vile Entomber":          "card",
	"Woe Strider":            "card",
	// activated rows
	"Loran of the Third Path": "activated",
	"Geier Reach Sanitarium":  "activated",
	"Warren Soultrader":       "activated",
	"Sakura-Tribe Elder":      "activated",
	"Burnished Hart":          "activated",
	"Teferi, Master of Time":  "activated",
	// #2480: its Treasure-for-a-card row declares `impulse: 1`.
	"Professional Face-Breaker": "activated",
	// death payoffs, on the triggered row
	"Blood Artist":         "death payoff",
	"Midnight Reaper":      "death payoff",
	"Pitiless Plunderer":   "death payoff",
	"Grave Pact":           "death payoff",
	"Dictate of Erebos":    "death payoff",
	"Butcher of Malakir":   "death payoff",
	"Syr Konrad, the Grim": "death payoff",
	"Mirkwood Bats":        "death payoff",
	"Falkenrath Noble":     "death payoff",
	"Vindictive Vampire":   "death payoff",
	// #4990: Morbid Opportunist's draw row is a death payoff too. The
	// other three came in with Grave Dividends (#5000).
	"Morbid Opportunist":            "death payoff",
	"Cruel Celebrant":               "death payoff",
	"Nadier's Nightblade":           "death payoff",
	"Elas il-Kor, Sadistic Pilgrim": "death payoff",
	// landfall payoffs, on the triggered row (#3072). Avenger of
	// Zendikar's counters are counted at resolution and Field of the
	// Dead's Zombie needs seven differently named lands, so neither
	// declares one; Ancient Greenwarden doubles the others' triggers
	// and pays nothing itself.
	"Tatyova, Benthic Druid": "landfall payoff",
	"Lotus Cobra":            "landfall payoff",
	"Tireless Tracker":       "landfall payoff",
	"Tireless Provisioner":   "landfall payoff",
	"Sporemound":             "landfall payoff",
	"Rampaging Baloths":      "landfall payoff",
	"Courser of Kruphix":     "landfall payoff",
	// an opponent's tax, on the triggered row: what a decline gives
	// (ADR 0136's amendment of 2026-10-09)
	"Rhystic Study":    "tax gift",
	"Smothering Tithe": "tax gift",
	"Mystic Remora":    "tax gift",

	// #554's four decks: the death payoffs, and the activated rows
	// that search for a land or draw.
	"Zulaport Cutthroat": "death payoff",
	"Sifter of Skulls":   "death payoff",
	"Wayfarer's Bauble":  "activated",
	"Hedron Archive":     "activated",
}

// specDeclaresPurpose reports whether a spell declares what it does on
// the card, on a mode or on an alternative cost. What it answers (ADR
// 0142, on a spell since #2877) is not what it does: it is no amount,
// so a spell on noPrintedAmount may declare it and stay there.
func specDeclaresPurpose(s effects.Spec) bool {
	if declaresBeyondAnswers(s.Purpose) {
		return true
	}
	if s.Modes != nil {
		for _, o := range s.Modes.Options {
			if declaresBeyondAnswers(o.Purpose) {
				return true
			}
		}
	}
	for _, a := range s.AlternativeCosts {
		if declaresBeyondAnswers(a.Purpose) {
			return true
		}
	}
	return false
}

// declaresBeyondAnswers reports whether p declares anything but Answers
// and the flags that only qualify them: how a removal removes and when a
// survive holds (#6789), which PurposeView.Priced leaves out too.
// EmptyWhen (#8414, #8689) says only when the spell does nothing, so it
// is no amount either.
func declaresBeyondAnswers(p game.Purpose) bool {
	p.Answers = 0
	p.EmptyWhen = ""
	p.RemovesByExile, p.SurviveNeedsGift, p.RemovesByBounce = false, false, false
	p.SurviveBlinksSelf, p.SurvivePhasesOut = false, false
	return !p.IsZero()
}

// declaresIn reports whether the spec declares a purpose in `slot`. A
// comma-separated list of slots asks for every one of them.
func declaresIn(s effects.Spec, slot string) bool {
	if many := strings.Split(slot, ", "); len(many) > 1 {
		for _, one := range many {
			if !declaresIn(s, one) {
				return false
			}
		}
		return true
	}
	switch slot {
	case "card":
		return !s.Purpose.IsZero()
	case "activated":
		for _, a := range s.Activated {
			if !a.Purpose.IsZero() {
				return true
			}
		}
	case "death payoff":
		for _, t := range s.Triggered {
			if t.Purpose.DeathPayoff {
				return true
			}
		}
	case "discard payoff":
		for _, t := range s.Triggered {
			if t.Purpose.DiscardPayoff != nil {
				return true
			}
		}
	case "landfall payoff":
		for _, t := range s.Triggered {
			if t.Purpose.LandfallPayoff != nil {
				return true
			}
		}
	case "tax gift":
		for _, t := range s.Triggered {
			if t.Purpose.Draws > 0 || t.Purpose.Tokens > 0 {
				return true
			}
		}
	}
	return false
}

func TestCuratedDeckPurposes(t *testing.T) {
	spells := map[string]bool{}
	for _, n := range curatedInstantsAndSorceries {
		if spells[n] {
			t.Errorf("%s is listed twice in curatedInstantsAndSorceries", n)
		}
		spells[n] = true
	}
	for n := range valueIsTheirTarget {
		if _, dup := noPrintedAmount[n]; dup {
			t.Errorf("%s is on both exemption lists", n)
		}
	}

	inDeck := map[string]bool{}
	var missing []string
	for _, d := range All() {
		for _, c := range d.Cards() {
			if c.Basic {
				continue
			}
			inDeck[c.Name] = true
			spec, ok := effects.Lookup(c.OracleID)
			if !ok {
				continue // TestEveryCardResolvesToARegisteredSpec's failure, not this one's
			}
			if spells[c.Name] {
				declared := specDeclaresPurpose(spec)
				_, target := valueIsTheirTarget[c.Name]
				_, noAmount := noPrintedAmount[c.Name]
				switch {
				case declared && (target || noAmount):
					t.Errorf("%s (%s) declares a purpose and is also on an exemption list: take it off the list", c.Name, d.ID)
				case !declared && !target && !noAmount:
					missing = append(missing, c.Name+" ("+d.ID+")")
				}
			}
			if slot, ok := curatedPermanentPurposes[c.Name]; ok && !declaresIn(spec, slot) {
				t.Errorf("%s (%s) declares no purpose on its %s", c.Name, d.ID, slot)
			}
			// #2678: an extra land drop the engine runs is one the bot
			// can read. Register refuses a number that disagrees.
			if spec.AdditionalLandPlays > 0 && spec.Purpose.ExtraLandDrops == 0 {
				t.Errorf("%s (%s) plays %d additional land(s) a turn and declares no Purpose.ExtraLandDrops (#2678)",
					c.Name, d.ID, spec.AdditionalLandPlays)
			}
			if got, want := landsUntappedIn(spec), curatedLandsUntapped[c.Name]; got != want {
				t.Errorf("%s (%s) declares %d land(s) entering untapped, want %d: "+
					"curatedLandsUntapped and the card's Purpose.LandsUntapped must agree (ADR 0136 §2)", c.Name, d.ID, got, want)
			}
			if slot, ok := curatedTargetPurposes[c.Name]; ok && targetEntriesIn(spec, slot) == 0 {
				t.Errorf("%s (%s) declares no target entry on its %s (ADR 0126's amendment of 2026-10-08)", c.Name, d.ID, slot)
			}
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		t.Errorf("%d curated instant(s) or sorcery(ies) declare no Purpose (ADR 0126 §6): declare one on the "+
			"Spec, its modes or its alternative costs, or name why not in valueIsTheirTarget or noPrintedAmount:\n\t%s",
			len(missing), strings.Join(missing, "\n\t"))
	}

	// No stale entries: every listed card is in a curated deck.
	for _, list := range []struct {
		name  string
		names []string
	}{
		{"curatedInstantsAndSorceries", curatedInstantsAndSorceries},
		{"valueIsTheirTarget", sortedKeys(valueIsTheirTarget)},
		{"noPrintedAmount", sortedKeys(noPrintedAmount)},
		{"curatedPermanentPurposes", sortedKeys(curatedPermanentPurposes)},
		{"curatedTargetPurposes", sortedKeys(curatedTargetPurposes)},
		{"curatedLandsUntapped", sortedIntKeys(curatedLandsUntapped)},
	} {
		for _, n := range list.names {
			if !inDeck[n] {
				t.Errorf("%s lists %q, which is in no curated deck", list.name, n)
			}
		}
	}
	for n := range valueIsTheirTarget {
		if !spells[n] {
			t.Errorf("valueIsTheirTarget lists %q, which is not in curatedInstantsAndSorceries", n)
		}
	}
	for n := range curatedTargetPurposes {
		if _, listed := valueIsTheirTarget[n]; listed {
			t.Errorf("%s declares its target entries and is also on valueIsTheirTarget: take it off", n)
		}
	}
	for n := range noPrintedAmount {
		if !spells[n] {
			t.Errorf("noPrintedAmount lists %q, which is not in curatedInstantsAndSorceries", n)
		}
	}
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedIntKeys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// TestCombatFogsDeclarePrevent: every instant whose only effect is
// "prevent all combat damage that would be dealt this turn" declares
// the prevent answer, so the heuristic's shield price sees it. Fog
// declared nothing and was cast at an end step with leftover mana
// (data22 on #3615: wide 53108 A T16, 53110 A T13).
func TestCombatFogsDeclarePrevent(t *testing.T) {
	for _, c := range []struct{ name, oracle string }{
		{"Fog", "27e9db49-7af7-4bef-ad4c-bf5dfb92030d"},
		{"Holy Day", "98423a34-f044-4811-b288-56981d604b6e"},
		{"Moment's Peace", "b6d22228-a45e-4296-9ae2-1649e04b1c53"},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s: not registered", c.name)
			continue
		}
		if spec.Purpose.Answers&game.AnswerPrevent == 0 {
			t.Errorf("%s declares %+v, want the prevent answer", c.name, spec.Purpose)
		}
	}
}

// TestFullShieldsDeclareShieldsController: every instant that keeps
// combat damage from killing its caster but declares something beside
// its defensive answers declares ShieldsController, so the heuristic's
// shield price still sees it (#7169: Take the Bait, held through a
// lethal attack at survive1's seed 154501, round 12).
func TestFullShieldsDeclareShieldsController(t *testing.T) {
	for _, c := range []struct{ name, oracle string }{
		{"Take the Bait", "5d39cce9-afa1-422a-8e6c-8f50c710a681"},
		{"Illusionist's Gambit", "333745d9-e930-439b-94d6-3aeea2877f69"},
		{"Druid's Deliverance", "fde7645a-5f02-4d5f-b38c-8390f325899e"},
		{"Arachnogenesis", "b655bee5-52d3-467e-b16c-cfc2edf2b1a1"},
		{"Galadhrim Ambush", "3b22d21f-e19a-40df-840b-a2b7f11f79c2"},
		{"Inkshield", "da93264e-4e04-401a-9809-e4e1056cf604"},
		{"Comeuppance", "01f29158-2dc9-4b9d-b726-add5d3fd5782"},
		{"Channel Harm", "4b3d1cfb-9f1d-4e4e-a15a-2e248ff5bdfc"},
		{"Judgment of Alexander", "eb226c0d-a71b-4f9c-9fce-47d61dcfa8f8"},
		{"Peel Out", "39b29539-ea4a-4a16-ac83-adf648918366"},
		{"Jaheira's Respite", "1c19b04d-b307-4f70-b89e-af306374b9db"},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s: not registered", c.name)
			continue
		}
		if spec.Purpose.Answers&game.AnswerPrevent == 0 || !spec.Purpose.ShieldsController {
			t.Errorf("%s declares %+v, want prevent and ShieldsController", c.name, spec.Purpose)
		}
	}
}

// TestRitualsDeclareManaOnly pins which spells declare ManaOnly (#7417):
// the ones that do nothing but add mana this turn, so smart auto-pass
// doesn't stop for them where the mana would be lost. A spell that draws
// (Manamorphose), gains life (Spoils of Evil) or does anything else must
// not be here.
func TestRitualsDeclareManaOnly(t *testing.T) {
	want := []string{
		"Battle Hymn", "Brightstone Ritual", "Cabal Ritual", "Dark Ritual", "Desperate Ritual",
		"Divergent Growth", "Guild Pact", "High Tide", "Mana Flair", "Pyretic Ritual",
		"Rain of Filth", "Seething Song", "Seething Song", "Songs of the Damned",
	}
	var got []string
	for _, spec := range effects.All() {
		if spec.Purpose.ManaOnly {
			got = append(got, spec.Name)
		}
	}
	sort.Strings(got)
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("cards declaring ManaOnly:\n got %q\nwant %q", got, want)
	}
}

// TestCountersDeclarationsAnswerNothingElse guards TargetPurpose.Counters
// (#7787, #7806): smart auto-pass passes a declared counter where the
// counter does nothing, so nothing else the card does may answer that
// window. A declared card is not modal, answers only remove and value, and
// declares no life for its caster, creature token, dungeon or free cast.
// The named cards do one of those, or make an opponent draw, and must stay
// undeclared whether or not their purpose says so.
func TestCountersDeclarationsAnswerNothingElse(t *testing.T) {
	never := map[string]string{
		"Absorb": "life", "Fall of the Gavel": "life", "Offering to Asha": "life", "Overrule": "life", "Punish Ignorance": "life",
		"Access Denied": "creature tokens", "Geist Snatch": "a creature token", "Launch Mishap": "a creature token",
		"Summoner's Bane": "a creature token", "Repel Intruders": "creature tokens", "Mystic Genesis": "a creature token",
		"Reinterpret": "a free cast", "Hurl into History": "a free cast", "Counterlash": "a free cast",
		"Bar the Gate": "a dungeon room", "Glorious Gale": "the Ring",
		"Dream Fracture": "a forced draw", "Long River's Pull": "a gifted draw",
		"Flusterstorm": "storm copies", "Lose Focus": "replicate copies", "Quash": "a search",
		"Ionize": "damage", "Undermine": "life loss", "Mindbreak Trap": "an exile", "Unsubstantiate": "a return",
	}
	declared := 0
	for _, spec := range effects.All() {
		p := spec.Purpose
		counters := false
		for _, e := range p.Targets.List() {
			counters = counters || e.Counters
		}
		if !counters {
			continue
		}
		declared++
		if why, ok := never[spec.Name]; ok {
			t.Errorf("%s declares Counters, but it also gives %s", spec.Name, why)
		}
		if spec.Modes != nil {
			t.Errorf("%s declares Counters and is modal", spec.Name)
		}
		if counterDoesMore(p) {
			t.Errorf("%s declares Counters beside something that can answer the window by itself: %+v", spec.Name, p)
		}
	}
	if declared < 200 {
		t.Errorf("%d cards declare Counters, want the catalog's plain counterspells (200 or more)", declared)
	}
}

// counterDoesMore reports whether a purpose that declares Counters also
// declares something that can answer a window by itself.
func counterDoesMore(p game.Purpose) bool {
	return p.Answers&^(game.AnswerRemove|game.AnswerValue) != 0 || p.LifeGain != 0 || p.GainLifeX || p.CreatureTokens != 0 ||
		p.Ventures != 0 || p.FreeCastTop != "" || p.FreeCastFromHandMaxMV != 0 || p.Storm != 0
}

// plainCounterRow is a row's rules text with its cost cut off when all it
// does is counter its target. A sentence that only restricts activating it
// may follow.
var plainCounterRow = regexp.MustCompile(`^Counter target [^.]*\.( Any player may activate this ability\.| Activate [^.]*\.)?$`)

// TestActivatedCountersDeclareCounters is the same guard for activated
// rows, granted ones included (#7787), and it holds both ways: a row that
// only counters its target declares Counters, and one that does more, or
// whose declared answers already give it a verdict, is named here and
// doesn't.
func TestActivatedCountersDeclareCounters(t *testing.T) {
	never := map[string]string{
		"Goblin Artisans":       "a coin flip that can draw a card instead",
		"Ouphe Vandals":         "it also destroys the artifact",
		"Glen Elendra Guardian": "its target's controller must draw a card",
		"Ertai, the Corrupted":  "it declares sac_outlet, which gives it a verdict already",
		"Voidmage Prodigy":      "it declares sac_outlet, which gives it a verdict already",
		"Vodalian Mage":         "it declares restrict, which gives it a verdict already",
	}
	// The plain rows whose own text is longer than plainCounterRow.
	longer := map[string]string{
		"Brine Seer": "it reveals cards to set the price",
	}
	seen := map[string]bool{}
	declared := 0
	for _, spec := range effects.All() {
		rows := slices.Clone(spec.Activated)
		for _, grant := range spec.Grants {
			rows = append(rows, grant.Activated...)
		}
		for _, row := range rows {
			counters := slices.ContainsFunc(row.Purpose.Targets.List(), func(e game.TargetPurpose) bool { return e.Counters })
			says := row.Modes == nil && strings.Contains(strings.ToLower(row.Label), "counter target ") &&
				row.Targets != nil && (row.Targets.Abilities || slices.Contains(row.Targets.Zones, game.ZoneStack))
			if !counters && !says {
				continue
			}
			seen[spec.Name] = true
			why, left := never[spec.Name]
			switch {
			case !counters && !left:
				t.Errorf("%s: %q counters its target and doesn't declare Counters: declare effects.CountersTarget, or name here what else it does", spec.Name, row.Label)
				continue
			case !counters:
				continue
			case left:
				t.Errorf("%s: %q declares Counters, but %s", spec.Name, row.Label, why)
			}
			declared++
			if row.Modes != nil {
				t.Errorf("%s: %q declares Counters and is modal", spec.Name, row.Label)
			}
			if counterDoesMore(row.Purpose) {
				t.Errorf("%s: %q declares Counters beside something that can answer the window by itself: %+v", spec.Name, row.Label, row.Purpose)
			}
			text := row.Label[strings.LastIndex(row.Label, ": ")+1:]
			if _, ok := longer[spec.Name]; !ok && !plainCounterRow.MatchString(strings.TrimSpace(text)) {
				t.Errorf("%s: %q declares Counters, but its text does more than counter its target", spec.Name, row.Label)
			}
		}
	}
	for _, list := range []map[string]string{never, longer} {
		for name := range list {
			if !seen[name] {
				t.Errorf("%s is named here and has no activated counter", name)
			}
		}
	}
	if declared < 60 {
		t.Errorf("%d activated rows declare Counters, want the catalog's plain ones (60 or more)", declared)
	}
}

// TestFightCountersDeclareCountsFightCreatures pins the value instants whose
// amount a fight can shrink (#7816), so smart auto-pass still stops for them
// in their controller's own combat.
func TestFightCountersDeclareCountsFightCreatures(t *testing.T) {
	want := []string{
		"Crash the Party", "Folk Medicine", "Harmonized Crescendo", "Keep Watch",
		"Lifestream's Blessing", "Return of the Wildspeaker", "War Report", "Winged Portent",
	}
	var got []string
	for _, spec := range effects.All() {
		declares := spec.Purpose.CountsFightCreatures
		if spec.Modes != nil {
			for _, o := range spec.Modes.Options {
				declares = declares || o.Purpose.CountsFightCreatures
			}
		}
		if declares {
			got = append(got, spec.Name)
		}
	}
	sort.Strings(got)
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("cards declaring CountsFightCreatures:\n got %q\nwant %q", got, want)
	}
}

// TestYouOnlyShieldsDeclarePreventsOnlyDamageToYou pins which cards
// declare PreventsOnlyDamageToYou (#7313): every prevention they declare
// is of damage to their controller, so smart auto-pass matches their
// `prevent` only where a threat could damage the player. A shield that
// also covers a creature or planeswalker (Safe Passage, Comeuppance) must
// not be here.
func TestYouOnlyShieldsDeclarePreventsOnlyDamageToYou(t *testing.T) {
	want := []string{
		"Al-abara's Carpet", "Auriok Replica", "Bone Mask", "Cho-Arrim Alchemist",
		"Circle of Protection: Art", "Circle of Protection: Artifacts",
		"Circle of Protection: Black", "Circle of Protection: Blue",
		"Circle of Protection: Green", "Circle of Protection: Red",
		"Circle of Protection: Shadow", "Circle of Protection: White",
		"Circle of Solace", "Conservator", "Consulate Surveillance", "Dark Sphere",
		"Decorated Griffin", "Deep Wood", "Deflecting Palm", "Druid's Deliverance",
		"Esper Battlemage", "Festival of the Guildpact", "Forcefield",
		"Greater Realm of Preservation", "Haazda Shield Mate", "Heavy Fog",
		"Inkshield", "Intervention Pact", "Invulnerability", "Judgment of Alexander",
		"Mercenaries", "New Way Forward", "Palliation Accord", "Pentagram of the Ages",
		"Prismatic Circle", "Protective Sphere", "Reinforced Bulwark",
		"Reverse Damage", "Rhystic Circle", "Righteous Aura", "Riot Control",
		"Rune of Protection: Artifacts", "Rune of Protection: Black",
		"Rune of Protection: Blue", "Rune of Protection: Green",
		"Rune of Protection: Lands", "Rune of Protection: Red",
		"Rune of Protection: White", "Samite Ministration", "Scarecrow",
		"Seasoned Tactician", "Security Blockade", "Selfless Squire",
		"Shield of the Ages", "Story Circle", "Stuffy Doll Avatar", "Thought Lash",
		"Ultimate Magic: Holy",
	}
	var got []string
	for _, spec := range effects.All() {
		declares := spec.Purpose.PreventsOnlyDamageToYou
		for _, ab := range spec.Activated {
			declares = declares || ab.Purpose.PreventsOnlyDamageToYou
		}
		for _, grant := range spec.Grants {
			for _, ab := range grant.Activated {
				declares = declares || ab.Purpose.PreventsOnlyDamageToYou
			}
		}
		if declares {
			got = append(got, spec.Name)
		}
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("cards declaring PreventsOnlyDamageToYou:\n got %q\nwant %q", got, want)
	}
}

// TestCombatOnlyFogsDeclarePreventsCombatDamageOnly pins which rows
// declare PreventsCombatDamageOnly (#7251): the catalog's fogs, whose
// every prevention is of combat damage, so smart auto-pass matches their
// `prevent` only in a combat and never under a wipe, removal, edict or
// burn on the stack. A row that also prevents non-combat damage
// (Selfless Squire, Teferi's Protection) must not be here.
func TestCombatOnlyFogsDeclarePreventsCombatDamageOnly(t *testing.T) {
	want := []string{
		"Angelsong", "Angus Mackenzie", "Arachnogenesis", "Batwing Brume",
		"Blessed Respite", "Blunt the Assault", "Bone Flute", "Clinging Mists", "Constant Mists",
		"Darkness", "Dawn Charm", "Dawnstrider", "Druid's Deliverance", "Fog",
		"Fyndhorn Pollen", "Galadhrim Ambush", "Haze Frog", "Haze of Pollen", "Holy Day", "Inkshield",
		"Jaheira's Respite", "Kami of False Hope", "Knight-Captain of Eos", "Lull",
		"Moment's Peace", "Pause for Reflection", "Peel Out", "Pollen Lullaby",
		"Respite", "Revealing Wind", "Root Snare", "Spike Weaver", "Spore Cloud",
		"Spore Flower", "Spore Frog", "Tangle", "Undergrowth", "Winds of Qal Sisma",
	}
	var got []string
	for _, spec := range effects.All() {
		declares := spec.Purpose.PreventsCombatDamageOnly
		for _, ab := range spec.Activated {
			declares = declares || ab.Purpose.PreventsCombatDamageOnly
		}
		if declares {
			got = append(got, spec.Name)
		}
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("rows declaring PreventsCombatDamageOnly:\n got %q\nwant %q", got, want)
	}
}

// TestCombatTokenMakersDeclareBlockersFromCombat pins which cards declare
// BlockersFromCombat (#8052): the catalog's instant-speed token makers
// whose every creature token is counted by a combat (attacking creatures,
// or combat damage dealt or prevented), so smart auto-pass doesn't stop
// you for them at an opponent's empty end step, where they make none. A
// card whose token comes anyway (Druid's Deliverance's populate, Stone
// Idol Trap's Construct, Raise the Alarm) and every flash creature must
// not be here.
func TestCombatTokenMakersDeclareBlockersFromCombat(t *testing.T) {
	want := []string{
		"Arachnogenesis", "Collective Override", "Desculpting Blast", "Flurry of Wings",
		"Galadhrim Ambush", "Inkshield", "Right of Vengeance",
	}
	var got []string
	for _, spec := range effects.All() {
		if spec.Purpose.BlockersFromCombat {
			got = append(got, spec.Name)
		}
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("cards declaring BlockersFromCombat:\n got %q\nwant %q", got, want)
	}
}
