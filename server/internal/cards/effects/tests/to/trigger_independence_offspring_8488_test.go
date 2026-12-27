package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_offspring_8488_test.go — #8488: the offspring
// Zinnia, Valley's Voice gives a creature spell ("create a token that's a
// copy of it, except it's 1/1", CR 702.175a) declares a footprint
// (game.FootprintCreateTokenCopyOfSource). A Hanged Executioner cast with
// it makes two triggers, its own Spirit and the copy, the same in either
// order, and the copy's own "When this enters" Spirit resolves right
// after the copy is made. Before, the batch asked "The game can't yet
// compare Hanged Executioner's trigger with the others".

const (
	o8488Zinnia            = "d8c16a3a-dd9d-410c-a5d5-06339a89970f"
	o8488HangedExecutioner = "6ff4ff67-ad08-447f-a112-1a071c1474a4"
	o8488BladeSplicer      = "194166ad-0179-42a3-86b9-ba7f322ec576"
	o8488JackedRabbit      = "5a343a5f-3f9b-43c3-8532-8391de7a5443"
)

// The keyed footprint names the body effects registers, by its on-disk
// name.
func TestGrantedOffspringFootprintKeyNamesItsBody(t *testing.T) {
	fp := game.KeyedBodyFootprint(effects.GrantedOffspringTokenBodyKey)
	if len(fp) != 1 || fp[0].Kind != game.FootprintCreateTokenCopyOfSource {
		t.Fatalf("granted offspring's body declares %+v, want one token copy of its source", fp)
	}
	if effects.GrantedOffspringTokenBodyKey != "offspring/granted-token" {
		t.Fatalf("granted offspring's body is %q, which keyedBodyFootprints does not name", effects.GrantedOffspringTokenBodyKey)
	}
}

// o8488Cast puts a catalog creature card in me's hand, floats its cost
// and offspring's {2}, and casts it with offspring paid, x its X. It
// passes priority until the spell has resolved and its enters triggers
// wait to be put on the stack or ordered.
func o8488Cast(t *testing.T, g *game.Game, me *game.Player, name, typeLine, cost, oracle string, p, tough, x int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle,
			Power: p, Toughness: tough, Colors: []string{"W"}, Owner: me.ID, Controller: me.ID})
	})
	mana := "{W}{W}{W}{W}{W}"
	for i := 0; i < x; i++ {
		mana += "{W}"
	}
	effectstest.FloatMana(t, g, me, mana)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{OptionalCosts: []int{0}, XValue: x, Strict: true}); err != nil {
		t.Fatalf("cast %s with offspring: %v", name, err)
	}
	for i := 0; i < 8 && !g.Battlefield.Contains(id); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !g.Battlefield.Contains(id) {
		t.Fatalf("%s did not resolve", name)
	}
	return id
}

func TestGrantedOffspringBesideItsCreaturesOwnTokenDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", o8488Zinnia, false)
	o8488Cast(t, g, me, "Hanged Executioner", "Creature — Spirit", "{2}{W}", o8488HangedExecutioner, 1, 1, 0)
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	tokens, cards := effectstest.CopiesOnBattlefield(g, "Hanged Executioner")
	if len(tokens) != 1 || len(cards) != 1 {
		t.Fatalf("%d token and %d card Executioners, want 1 and 1", len(tokens), len(cards))
	}
	spirits := 0
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.IsToken() && c.HasSubtype("Spirit") && c.Name != "Hanged Executioner" {
				spirits++
			}
		}
	})
	if spirits != 2 {
		t.Errorf("%d Spirit tokens, want 2: one from the card and one from its copy", spirits)
	}
}

// Jacked Rabbit cast for X = 5 with offspring: ravenous's draw beside the
// copy, which enters with no counters and draws nothing (it was not cast).
func TestGrantedOffspringBesideRavenousDrawDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", o8488Zinnia, false)
	hand := len(me.Hand.Cards)
	o8488Cast(t, g, me, "Jacked Rabbit", "Creature — Rabbit Warrior", "{X}{1}{W}", o8488JackedRabbit, 1, 2, 5)
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Errorf("hand went %d → %d, want one ravenous draw (the copy draws none)", hand, got)
	}
	tokens, _ := effectstest.CopiesOnBattlefield(g, "Jacked Rabbit")
	if len(tokens) != 1 {
		t.Fatalf("%d token Rabbits, want 1", len(tokens))
	}
}

const o8488ThopterEngineer = "4ac53b34-20d2-4a53-bade-4f998fb6ae67"

// Test creatures whose enters trigger makes a Golem and whose static is
// not one a token copy may bring: each of them still asks.
var (
	o8488FlyingLord   = o8488Lord("Flying Lord Probe", effects.TribalKeywordGrant(effects.TribeFilter{YoursOnly: true}, "flying"))
	o8488LifelinkLord = o8488Lord("Lifelink Lord Probe", effects.TribalKeywordGrant(effects.TribeFilter{YoursOnly: true}, "lifelink"))
	o8488Anthem       = o8488Lord("Anthem Lord Probe", effects.TribalAnthem(effects.TribeFilter{YoursOnly: true}, 1, 1))
	o8488OpaqueLord   = o8488Lord("Opaque Lord Probe", effects.KeywordGrant(func(target *game.Card, g *game.Game, source *game.Card) bool {
		return k8089Any(target, g, source) && !game.HasKeyword(target, "menace")
	}, "first strike"))
	o8488PlainLord = o8488Lord("Plain Lord Probe", effects.TribalKeywordGrant(effects.TribeFilter{YoursOnly: true}, "first strike"))

	o8488CoruscationMage = "88bb91b5-2ccd-4ce9-8cd4-e54d63c12abf"

	// Printed offspring beside a described enters trigger and a keyword
	// lord.
	o8488Printed = "test-8488-printed-offspring"
)

func o8488Golem(name string) game.TriggeredAbility {
	return effects.WhenThisEnters(name+" — create a 3/3 Golem", effects.Do(effects.CreateToken{Template: game.Card{
		Name: "Golem", TypeLine: "Token Artifact Creature — Golem", Power: 3, Toughness: 3}, N: 1}))
}

func o8488Lord(name string, st game.StaticAbility) string {
	id := "test-8488-" + name
	effects.Register(effects.Spec{OracleID: id, Name: name, Triggered: []game.TriggeredAbility{o8488Golem(name)}, Static: []game.StaticAbility{st}})
	return id
}

func init() {
	effects.Register(effects.Spec{
		OracleID:      o8488Printed,
		Name:          "Printed Offspring Probe",
		OptionalCosts: []game.AdditionalCost{effects.Offspring("{2}")},
		Triggered:     []game.TriggeredAbility{effects.OffspringToken("Printed Offspring Probe"), o8488Golem("Printed Offspring Probe")},
		Static:        []game.StaticAbility{effects.TribalKeywordGrant(effects.TribeFilter{Tribes: []string{"Golem"}, YoursOnly: true}, "first strike")},
	})
}

// o8488Play casts the creature with offspring paid, its own if it prints
// it and Zinnia's otherwise, on a board with the given permanents of the
// caster's, and settles the table as k8089Play does.
func o8488Play(t *testing.T, name, typeLine, oracle, mode string, board ...string) (asked bool, g *game.Game) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	if oracle != o8488Printed {
		effectstest.PushCatalogPermanent(g, me.ID, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", o8488Zinnia, false)
	}
	for _, o := range board {
		spec, _ := effects.Lookup(o)
		effectstest.PushCatalogPermanent(g, me.ID, spec.Name, "Enchantment", o, false)
	}
	if mode != "" {
		if err := g.SetTriggerOrderPreference(me.ID, game.TriggerOrderAlways); err != nil {
			t.Fatal(err)
		}
	}
	id := o8488Cast(t, g, me, name, typeLine, "{2}{W}", oracle, 1, 1, 0)
	return k8089Settle(t, g, id, mode == "reversed"), g
}

// A copy that brings a keyword grant for the rest of the board commutes
// with a trigger that reads no keyword (#8488): the grant is a static, so
// it covers what enters before it and what enters after.
func TestOffspringOfAKeywordLordDoesNotAsk(t *testing.T) {
	for _, c := range []struct{ name, typeLine, oracle, token, keyword string }{
		{"Blade Splicer", "Creature — Phyrexian Human Artificer", o8488BladeSplicer, "Golem", "first strike"},
		{"Thopter Engineer", "Creature — Human Artificer", o8488ThopterEngineer, "Thopter", "haste"},
		{"Plain Lord Probe", "Creature — Test", o8488PlainLord, "Golem", "first strike"},
		{"Printed Offspring Probe", "Creature — Test", o8488Printed, "Golem", "first strike"},
	} {
		t.Run(c.name, func(t *testing.T) {
			k8089Same(t, func(mode string) (bool, string) {
				asked, g := o8488Play(t, c.name, c.typeLine, c.oracle, mode)
				if tokens, cards := effectstest.CopiesOnBattlefield(g, c.name); len(tokens) != 1 || len(cards) != 1 {
					t.Errorf("%d token and %d card copies, want 1 and 1", len(tokens), len(cards))
				}
				made := 0
				g.ReadSnapshot(func() {
					for i := range g.Battlefield.Cards {
						if p := &g.Battlefield.Cards[i]; p.IsToken() && p.HasSubtype(c.token) {
							made++
							if !game.HasKeyword(p, c.keyword) {
								t.Errorf("a %s has no %s", c.token, c.keyword)
							}
						}
					}
				})
				if made != 2 {
					t.Errorf("%d %s tokens, want 2: one from the card and one from its copy", made, c.token)
				}
				return asked, k8089Final(g)
			})
		})
	}
}

// Where the copy's static is anything else, or something beside it could
// read the keyword, the batch still asks.
func TestOffspringWhoseStaticCouldShowStillAsks(t *testing.T) {
	for name, c := range map[string]struct {
		card, typeLine, oracle string
		board                  []string
	}{
		// A creature with flying as it enters is tallied for the turn.
		"a grant of flying":                    {card: "Flying Lord Probe", typeLine: "Creature — Test", oracle: o8488FlyingLord},
		"a grant of lifelink":                  {card: "Lifelink Lord Probe", typeLine: "Creature — Test", oracle: o8488LifelinkLord},
		"a static that is no keyword grant":    {card: "Anthem Lord Probe", typeLine: "Creature — Test", oracle: o8488Anthem},
		"a grant that reads a keyword":         {card: "Opaque Lord Probe", typeLine: "Creature — Test", oracle: o8488OpaqueLord},
		"a board static that reads a keyword":  {card: "Blade Splicer", typeLine: "Creature — Phyrexian Human Artificer", oracle: o8488BladeSplicer, board: []string{k8089FlierLord}},
		"a board static that declares nothing": {card: "Blade Splicer", typeLine: "Creature — Phyrexian Human Artificer", oracle: o8488BladeSplicer, board: []string{k8089Undeclared}},
		"a legendary source (CR 704.5j)":       {card: "Blade Splicer", typeLine: "Legendary Creature — Phyrexian Human Artificer", oracle: o8488BladeSplicer},
		"a legendary source with no static":    {card: "Hanged Executioner", typeLine: "Legendary Creature — Spirit", oracle: o8488HangedExecutioner},
	} {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.AdvanceToMain(t, g)
			effectstest.PushCatalogPermanent(g, me.ID, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", o8488Zinnia, false)
			for _, o := range c.board {
				spec, _ := effects.Lookup(o)
				effectstest.PushCatalogPermanent(g, me.ID, spec.Name, "Enchantment", o, false)
			}
			o8488Cast(t, g, me, c.card, c.typeLine, "{2}{W}", c.oracle, 1, 1, 0)
			if effectstest.TriggerOrderPrompt(g) == nil {
				t.Error("no trigger-order prompt opened")
			}
		})
	}
}

// Zinnia gives a creature that prints offspring a second instance, and
// both may be paid (CR 702.175b): two copies of a creature whose other row
// watches nothing here are the same in either order (#8488).
func TestPrintedAndGrantedOffspringTogetherDoNotAsk(t *testing.T) {
	k8089Same(t, func(mode string) (bool, string) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		effectstest.PushCatalogPermanent(g, me.ID, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard", o8488Zinnia, false)
		if mode != "" {
			if err := g.SetTriggerOrderPreference(me.ID, game.TriggerOrderAlways); err != nil {
				t.Fatal(err)
			}
		}
		id := uuid.New()
		g.WithWriteLock(func() {
			me.Hand.PushTop(game.Card{InstanceID: id, Name: "Coruscation Mage", TypeLine: "Creature — Otter Wizard", ManaCost: "{1}{R}",
				OracleID: o8488CoruscationMage, Power: 2, Toughness: 2, Colors: []string{"R"}, Owner: me.ID, Controller: me.ID})
		})
		effectstest.FloatMana(t, g, me, "{R}{R}{R}{R}{R}{R}")
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{OptionalCosts: []int{0, 1}, Strict: true}); err != nil {
			t.Fatalf("cast with both offspring costs: %v", err)
		}
		asked := k8089Settle(t, g, id, mode == "reversed")
		if tokens, _ := effectstest.CopiesOnBattlefield(g, "Coruscation Mage"); len(tokens) != 2 {
			t.Errorf("%d token copies, want 2", len(tokens))
		}
		return asked, k8089Final(g)
	})
}

// A token copy carries the printed offspring row and was not cast, so it
// makes no token of its own: the promise FootprintStep.OnlyIfCast makes.
func TestEveryPrintedOffspringRowDeclaresTheCopy(t *testing.T) {
	rows := 0
	for _, spec := range effects.All() {
		d := effects.Defs[spec.OracleID]
		if d == nil {
			continue
		}
		for _, r := range d.Triggered {
			for _, s := range r.Footprint {
				if !s.OnlyIfCast {
					continue
				}
				rows++
				if s.Kind != game.FootprintCreateTokenCopyOfSource || !r.Enters || len(r.Footprint) != 1 || len(spec.OptionalCosts) == 0 {
					t.Errorf("%s: %q declares OnlyIfCast and is no printed offspring row", spec.Name, r.Key)
				}
				token := game.Card{InstanceID: uuid.New(), Name: spec.Name, OracleID: spec.OracleID, TypeLine: "Token Creature — Test"}
				if r.AppliesTo(game.Event{Kind: game.EventETB, CardID: token.InstanceID}, &token, game.Characteristic{}, nil) {
					t.Errorf("%s: %q fires for a token copy", spec.Name, r.Key)
				}
			}
		}
	}
	if rows < 20 {
		t.Errorf("%d printed offspring rows declare the copy, want at least 20", rows)
	}
}

// The step's own reading: it reads its source and enters one nonland
// token under its controller.
func TestTokenCopyOfSourceDeclaresItsEntry(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	src := effectstest.PushBattlefieldCreature(g, me.ID)
	var source game.Card
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == src {
			source = c
		}
	}
	item := game.NewTriggeredItem(&source, "probe")
	item.ID = uuid.New()
	var d game.FootprintDeclaration
	var ok bool
	g.WithWriteLock(func() {
		d, ok = g.FootprintDeclarationForTest(item, game.FootprintStep{Kind: game.FootprintCreateTokenCopyOfSource, N: 1})
	})
	if !ok {
		t.Fatal("the check refuses a copy of a vanilla creature")
	}
	if !d.Reads[src] || !d.Emits[game.EventETB] || !d.Emits[game.EventTokenCreated] || len(d.Entries) != 1 || d.Entries[0].Controller != me.ID {
		t.Errorf("declaration %+v: want the source read and one token entering under %s", d, me.ID)
	}
}
