package game

import (
	"testing"

	"github.com/google/uuid"
)

// staysOnBattlefieldLocked (#8572): the one question behind setting aside a
// "When this dies" row and CR 122.1h's finality-counter replacement. Each
// refusal is a way a permanent no item names can still leave.
func TestStaysOnBattlefieldRefusesEveryUnnamedDeparture8572(t *testing.T) {
	pt := func(s StaticAbility) StaticAbility {
		s.Layer, s.SubLayer = Layer7PT, SubLayer7C_Modify
		s.AppliesTo = func(*Card, *Game, *Card) bool { return false }
		s.Apply = func(*Characteristic, *Card, *Game, *Card) {}
		return s
	}
	// pump is a fixed +p/+t on what its source is attached to (#10123).
	pump := func(p, tough int) StaticAbility {
		s := pt(StaticAbility{FixedPT: true})
		s.AppliesTo = func(c *Card, _ *Game, src *Card) bool { return src.IsAttachedTo(c.InstanceID) }
		s.Apply = func(ch *Characteristic, _ *Card, _ *Game, _ *Card) { ch.Power += p; ch.Toughness += tough }
		return s
	}
	defs := map[string]*CardDef{
		"anthem":    {Static: []StaticAbility{pt(StaticAbility{})}},
		"itself":    {Static: []StaticAbility{pt(StaticAbility{SelfOnly: true})}},
		"equipment": {Static: []StaticAbility{pump(2, 2)}},
		"clamp":     {Static: []StaticAbility{pump(1, -1)}},
		"types":     {Static: []StaticAbility{{Layer: Layer4Type}}},
	}
	prev := CatalogLookup
	CatalogLookup = func(key string) *CardDef { return defs[key] }
	t.Cleanup(func() { CatalogLookup = prev })

	type setup struct {
		g *Game
		c *Card
		e *batchEntries
	}
	add := func(s setup, c Card) uuid.UUID {
		c.InstanceID = uuid.New()
		s.g.Battlefield.Cards = append(s.g.Battlefield.Cards, c)
		return c.InstanceID
	}
	for _, c := range []struct {
		name string
		edit func(s setup)
		want bool
	}{
		{"a creature nothing touches", func(setup) {}, true},
		{"written", func(s setup) { s.e.written = map[uuid.UUID]bool{s.c.InstanceID: true} }, false},
		{"a batch that can change more than it writes", func(s setup) { s.e.sparesUntouched = false }, false},
		{"another permanent enters", func(s setup) { s.e.entries = []footprintEntry{{}} }, true},
		{"beside a static that sizes creatures", func(s setup) { add(s, Card{Name: "Anthem", OracleID: "anthem"}) }, false},
		{"beside one that sizes only itself", func(s setup) { add(s, Card{Name: "Self", OracleID: "itself"}) }, true},
		{"its own static sizes it", func(s setup) { s.c.OracleID = "itself" }, false},
		{"beside a static that changes types", func(s setup) { add(s, Card{Name: "Types", OracleID: "types"}) }, false},
		{"its own static changes its types", func(s setup) { s.c.OracleID = "types" }, false},
		{"an Equipment on another creature", func(s setup) {
			host := add(s, Card{Name: "Host", TypeLine: "Creature — Bear"})
			add(s, Card{Name: "Sword", OracleID: "equipment", AttachedTo: TargetRef{Kind: TargetCard, ID: host}})
		}, true},
		// A fixed bonus on it is bounded: it would survive losing the +2 (#10123).
		{"an Equipment on it", func(s setup) {
			add(s, Card{Name: "Sword", OracleID: "equipment", AttachedTo: TargetRef{Kind: TargetCard, ID: s.c.InstanceID}})
		}, true},
		{"an Equipment on it, with damage only its bonus survives", func(s setup) {
			s.c.DamageMarked = 4
			add(s, Card{Name: "Sword", OracleID: "equipment", AttachedTo: TargetRef{Kind: TargetCard, ID: s.c.InstanceID}})
		}, false},
		{"two Equipment on it, with damage only one bonus survives", func(s setup) {
			s.c.DamageMarked = 2
			add(s, Card{Name: "Sword", OracleID: "equipment", AttachedTo: TargetRef{Kind: TargetCard, ID: s.c.InstanceID}})
			add(s, Card{Name: "Sword", OracleID: "equipment", AttachedTo: TargetRef{Kind: TargetCard, ID: s.c.InstanceID}})
		}, false},
		{"an Equipment that lowers its toughness, with damage", func(s setup) {
			s.c.DamageMarked = 5
			add(s, Card{Name: "Skullclamp", OracleID: "clamp", AttachedTo: TargetRef{Kind: TargetCard, ID: s.c.InstanceID}})
		}, true},
		{"attached", func(s setup) { s.c.AttachedTo = TargetRef{Kind: TargetCard, ID: uuid.New()} }, false},
		{"an Aura", func(s setup) { s.c.TypeLine = "Enchantment — Aura" }, false},
		{"a Saga", func(s setup) { s.c.TypeLine = "Enchantment — Saga" }, false},
		{"a battle", func(s setup) { s.c.TypeLine = "Battle — Siege" }, false},
		{"a planeswalker with no loyalty", func(s setup) { s.c.TypeLine = "Planeswalker — Jace" }, false},
		{"a planeswalker with loyalty", func(s setup) {
			s.c.TypeLine, s.c.Counters = "Planeswalker — Jace", map[string]int{CounterLoyalty: 3}
		}, true},
		{"a world permanent", func(s setup) { s.c.TypeLine = "World Enchantment" }, false},
		{"damaged, not lethally", func(s setup) { s.c.DamageMarked = 5 }, true},
		{"lethal damage it survives", func(s setup) { s.c.DamageMarked = 6 }, false},
		{"deathtouch damage it survives", func(s setup) { s.c.MarkedLethalByDeathtouch = true }, false},
		{"a legend", func(s setup) { s.c.TypeLine = "Legendary Creature — Wurm" }, true},
		{"a legend while something enters", func(s setup) {
			s.c.TypeLine, s.e.entries = "Legendary Creature — Wurm", []footprintEntry{{}}
		}, false},
		{"a legend while something unknown enters", func(s setup) {
			s.c.TypeLine, s.e.unknown = "Legendary Creature — Wurm", true
		}, false},
		{"a legend beside another of its name", func(s setup) {
			s.c.TypeLine = "Legendary Creature — Wurm"
			add(s, Card{Name: "Wurmcoil Engine", TypeLine: "Creature — Wurm", Controller: uuid.New()})
		}, false},
		{"an effect that ends with a condition sizes something", func(s setup) {
			s.g.ScopedEffects = []ScopedEffect{{Mods: []Mod{{Kind: ModModifyPT, Toughness: 2}}, Duration: Duration{Kind: ForAsLongAs}}}
		}, false},
		{"an effect that ends with the turn sizes something", func(s setup) {
			s.g.ScopedEffects = []ScopedEffect{{Mods: []Mod{{Kind: ModModifyPT, Toughness: 2}}}}
		}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			card := Card{InstanceID: uuid.New(), Name: "Wurmcoil Engine", TypeLine: "Artifact Creature — Phyrexian Wurm", Power: 6, Toughness: 6}
			e := batchEntries{written: map[uuid.UUID]bool{uuid.New(): true}, sparesUntouched: true, props: &boardProps{}}
			g := &Game{Battlefield: &Zone{Kind: ZoneBattlefield}}
			c.edit(setup{g, &card, &e})
			g.Battlefield.Cards = append(g.Battlefield.Cards, card)
			got := &g.Battlefield.Cards[len(g.Battlefield.Cards)-1]
			if stays := g.staysOnBattlefieldLocked(got, e); stays != c.want {
				t.Errorf("stays %v, want %v", stays, c.want)
			}
			// A finality counter asks the same of each permanent that has one.
			if got.Counters == nil {
				got.Counters = map[string]int{}
			}
			got.Counters[CounterFinality] = 1
			e.props = &boardProps{}
			if spared := g.finalityCountersUntouchedLocked(e); spared != c.want {
				t.Errorf("finality counter set aside %v, want %v", spared, c.want)
			}
		})
	}
}

func TestBatchSparesUntouchedRefusesWhatReachesFurther8572(t *testing.T) {
	quiet := newTriggerAccess(uuid.New())
	for _, c := range []struct {
		name string
		edit func(a *triggerAccess)
		out  map[uuid.UUID]bool
		want bool
	}{
		{"a plain batch", func(*triggerAccess) {}, nil, true},
		{"an item that changes the rules", func(a *triggerAccess) { a.rules = true }, nil, false},
		{"a pump of something that shapes the rules", func(a *triggerAccess) { a.pumpRules = true }, nil, false},
		{"an item that removes what a static counts", func(a *triggerAccess) { a.shrinks = true }, nil, false},
		{"a tax", func(a *triggerAccess) { a.manaOf = map[uuid.UUID]bool{uuid.New(): true} }, nil, false},
		{"an optional payment", func(a *triggerAccess) { a.mayPay = uuid.New() }, nil, false},
		{"a player who can lose", func(*triggerAccess) {}, map[uuid.UUID]bool{uuid.New(): true}, false},
	} {
		a := newTriggerAccess(uuid.New())
		c.edit(&a)
		if got := batchSparesUntouched([]triggerAccess{quiet, a}, c.out); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// ownDeathSetAsideLocked: which rows and events the set-aside covers.
func TestOwnDeathSetAsideCoversOnlyItsOwnDeathAndEntry8572(t *testing.T) {
	c := Card{InstanceID: uuid.New(), Name: "Wurmcoil Engine", TypeLine: "Artifact Creature — Phyrexian Wurm", Power: 6, Toughness: 6}
	g := &Game{Battlefield: &Zone{Kind: ZoneBattlefield, Cards: []Card{c}}}
	both := []EventKind{EventETB, EventLTB}
	leaves := map[EventKind]bool{EventLTB: true, EventZoneMove: true}
	enters := map[EventKind]bool{EventLTB: true, EventETB: true}
	for _, r := range []struct {
		name    string
		t       TriggeredAbility
		emits   map[EventKind]bool
		unknown bool
		want    bool
	}{
		{"another permanent leaves", TriggeredAbility{Watches: []EventKind{EventLTB}, Dies: true}, leaves, false, true},
		{"a row that isn't marked Dies", TriggeredAbility{Watches: []EventKind{EventLTB}}, leaves, false, false},
		{"enters or dies, something else enters", TriggeredAbility{Watches: both, Dies: true, OwnEntry: true}, enters, false, true},
		{"enters or dies, an unknown entry", TriggeredAbility{Watches: both, Dies: true, OwnEntry: true}, enters, true, false},
		{"watches entering without its own-entry mark", TriggeredAbility{Watches: both, Dies: true}, enters, false, false},
	} {
		e := batchEntries{sparesUntouched: true, props: &boardProps{}, unknown: r.unknown}
		if got := g.ownDeathSetAsideLocked(r.t, &g.Battlefield.Cards[0], r.emits, e); got != r.want {
			t.Errorf("%s: set aside %v, want %v", r.name, got, r.want)
		}
	}
}
