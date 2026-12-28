package testsu

import (
	"go/ast"
	"go/token"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// x_matters_guard_test.go is #810's lint, in the style of #806's
// (life_continuation_guard_test.go): a source scan of the catalog for
// a declaration that has to be there and that nothing else can
// derive.
//
// `Spec.XMatters` says "everything this card does scales with the
// announced X, so X=0 does nothing at all". One rule reads it — the
// legal-move enumerator's X rule (internal/legal/x.go) — and it uses
// it to stop offering a bot a move that cannot change the game, which
// is what let a table of bots activate Soothsaying for X=0 until the
// wall clock ran out.
//
// The flag is therefore only as good as its coverage, and coverage is
// exactly the thing a reviewer does not notice is missing: a new
// {X} card whose author forgets the line compiles, plays correctly
// for a human, and re-opens the bug for a bot. So the catalog's own
// source is the check. A Spec whose effects read `ctx.X()` (directly,
// or through a package helper that does) must declare `XMatters:
// true`, and a Spec that declares it must read X.
//
// THE EXEMPTION IS THE POINT OF THE ALLOWLIST. A card with an {X}
// cost and a fixed RIDER — something that happens whatever X is —
// does not scale wholly with X, and X=0 is a real move for it: The
// Goose Mother at X=0 is a 2/2 flier for two mana. Such a card leaves
// XMatters unset and takes an allowlist entry saying what the rider
// is. Eight of the catalog's forty-two X cards are that shape.

// xMattersAllowlist exempts one "<file> <card name>" Register(Spec{…})
// from the scan, with the reason. Keyed by name rather than by line so
// an edit further up the file cannot silently retarget an exemption.
// Keep every entry justified: an unexplained entry is how a lint stops
// meaning anything.
//
// The line between "scales with X" and "has a rider" is mechanical, so
// that an entry is a reading of the card rather than a judgement about
// how good X=0 is: does resolving the spell at X=0 leave ANYTHING
// behind? An instant or sorcery whose every clause counts X leaves
// nothing; a 0/0 creature that enters with X counters leaves nothing
// either, because CR 704.5f puts it straight in the graveyard. A
// permanent that survives at X=0 — a printed toughness of 1 or more,
// or a noncreature permanent — is a rider, and so is a fixed clause
// that happens whatever X is.
var xMattersAllowlist = map[string]string{
	"lantern_flare.go Lantern Flare":                              "X exists only in the cleave cost: hard-cast it has no X (the creatures you control) and must stay on the list, which a declared XMatters floor of 1 would hide from the bot",
	"guardian_angel.go Guardian Angel":                            "a fixed rider whatever X is: at X=0 it still grants the pay-{1} shields on its target until end of turn",
	"kellan_the_kid.go Kellan, the Kid":                           "no X cost of its own: its trigger reads the triggering spell's XValue for that spell's mana value (CR 202.3e), not an X Kellan announced",
	"long_rest.go Long Rest":                                      "X is the target count (CountFromX on its graveyard targets), which the scan cannot see; at X=0 it targets nothing and only exiles itself",
	"meteor_swarm.go Meteor Swarm":                                "X is the target count (CountFromX on its divided targets), which the scan cannot see; at X=0 it has no target to divide the 8 damage among",
	"meteor_blast.go Meteor Blast":                                "X is the target count (CountFromX on its targets), which the scan cannot see; at X=0 it names no target and deals no damage",
	"lost_in_the_maze.go Lost in the Maze":                        "X is the target count of its enters trigger (CountFromX on an XFromCast row), which the scan cannot see; at X=0 the enchantment taps nothing",
	"benevolent_hydra.go Benevolent Hydra":                        "1/1 body: the Hydra survives at X=0 with its counter-boosting replacement and its {T} ability",
	"chandra_chill_of_compliance.go Chandra, Chill of Compliance": "a planeswalker with no X cost of its own: her −X at X=0 still taps the target, and her other abilities never read X",
	"tezzeret_the_seeker.go Tezzeret the Seeker":                  "a planeswalker with no X cost of its own: his −X at X=0 still finds an artifact card with mana value 0",
	"ugin_the_spirit_dragon.go Ugin, the Spirit Dragon":           "a planeswalker with no X cost of its own: his −X at X=0 still exiles every coloured permanent with mana value 0, tokens included",
	"kasmina_enigma_sage.go Kasmina, Enigma Sage":                 "a planeswalker with no X cost of its own: her −X at X=0 still pays no loyalty and makes a 0/0 Fractal that dies, and her +2 and −8 never read X",
	"domesticated_hydra.go Domesticated Hydra":                    "Monstrosity X at X=0 still makes it monstrous, and a monstrous Hydra has trample (#1700)",
	"farmer_cotton.go Farmer Cotton":                              "1/1 legendary body: the creature stays even when it brings no Halflings and no Food",
	"fractalize.go Fractalize":                                    "the creature becomes a 1/1 Fractal at X=0: base power and toughness are X plus 1, so the effect still lands and is a real move",
	"grand_crescendo.go Grand Crescendo":                          "\"Creatures you control gain indestructible until end of turn\" never reads X: at X=0 the spell still protects the team, a real trick",
	"fated_firepower.go Fated Firepower":                          "an enchantment with flash: the permanent stays on the battlefield at X=0, amplifying by the 0 fire counters it entered with",
	"invasion_of_new_phyrexia.go Invasion of New Phyrexia":        "a battle: the Siege survives at X=0 with its defense counters and its transformed cast, only the Knights count X",
	"kessig_wolf_run.go Kessig Wolf Run":                          "the trample half never reads X: at X=0 the target gets +0/+0 and still gains trample until end of turn",
	"lightning_serpent.go Lightning Serpent":                      "2/1 trample haste body: at X=0 it still attacks for 2 before the end-step sacrifice",
	"mawloc.go Mawloc":                                            "2/2 body survives at X=0, and the Terror from the Deep fight is X-independent",
	"mutagen_man_living_ooze.go Mutagen Man, Living Ooze":         "2/3 trample legendary body and the artifact-token discount: the creature stays when it brings no Mutagens",
	"pull_from_tomorrow.go Pull from Tomorrow":                    "\"then discard a card\" is fixed: X=0 draws nothing and still discards, so it is a bad play rather than a no-op",
	"united_front.go United Front":                                "\"then put a +1/+1 counter on each creature you control\" never reads X: at X=0 the spell still counters the team",
	"spiteful_banditry.go Spiteful Banditry":                      "the Treasure-on-death trigger never reads X: at X=0 the enchantment deals no damage and is still an engine",
	"krosan_drover.go Krosan Drover":                              "no {X} of its own: SpellManaValueAtLeast reads the X of the OTHER spell being priced (CR 202.3e), never an X the Drover was cast for",
	"springleaf_parade.go Springleaf Parade":                      "the \"creature tokens you control have {T}: Add one mana of any color\" static never reads X",
	"the_scarlet_witch.go The Scarlet Witch":                      "no {X} of its own: SpellManaValueAtLeast reads the X of the OTHER spell being priced (CR 202.3e), never an X she was cast for",
	"the_goose_mother.go The Goose Mother":                        "2/2 flying body and an attack trigger that never reads X",
	"thryx_the_sudden_storm.go Thryx, the Sudden Storm":           "no {X} of its own: SpellManaValueAtLeast reads the X of the OTHER spell being priced (CR 202.3e), never an X Thryx was cast for",
	"spectacle_mage.go Spectacle Mage":                            "no {X} of its own: SpellManaValueAtLeast reads the X of the OTHER spell being priced (CR 202.3e), never an X the Mage was cast for",
	"triceraton_commander.go Triceraton Commander":                "2/2 flying body and an attack trigger that never reads X",
	"tyvars_stand.go Tyvar's Stand":                               "the hexproof and indestructible half never reads X: at X=0 the target gets +0/+0 and still gains both until end of turn",
	"venarian_glimmer.go Venarian Glimmer":                        "the reveal never reads X: at X=0 the whole hand is still revealed to the table, and a nonland card with mana value 0 can still be chosen",
	"way_of_the_mind_sculptor.go Way of the Mind Sculptor":        "no X of its own: its trigger reads the X ANOTHER loyalty ability announced, to count the counters a −X removed (#1944)",
	"voracious_hydra.go Voracious Hydra":                          "0/1 body survives at X=0, and the enters-the-battlefield fight mode is X-independent",
	"procrastinate.go Procrastinate":                              "\"Tap target creature\" never reads X: at X=0 the spell still taps the creature and puts no stun counters on it, a real (if weak) play",
	"pterafractyl.go Pterafractyl":                                "\"When this creature enters, you gain 2 life\" never reads X: at X=0 the 1/0 dies, but its enters trigger still resolves and gains the 2 life",
	"song_of_totentanz.go Song of Totentanz":                      "\"Creatures you control gain haste until end of turn\" never reads X: at X=0 the spell makes no Rats and still gives the team haste",
	"wild_hypothesis.go Wild Hypothesis":                          "the X counters scale with X but \"Surveil 2\" is a fixed rider: at X=0 the Fractal dies as a 0/0 and the spell still surveils 2, a real play",
	"path_of_the_ghosthunter.go Path of the Ghosthunter":          "Will of the Planeswalkers never reads X: at X=0 the players still vote, and at a Planechase table the caster planeswalks or chaos ensues (#5648)",
	"gorex_the_tombshell.go Gorex, the Tombshell":                 "no X cost of its own: X is the number of creature cards its optional additional cost exiles, read only by its {2}-per-card discount; at X=0 Gorex is still cast for its full cost (#5895)",
	"sylvan_offering.go Sylvan Offering":                          "X is read in the registered choose-an-opponent continuations (ChoosePlayerThen), which the scan cannot see: at X=0 it makes no token that lives",
	"crime_punishment.go Punishment":                              "at X=0 it still destroys every artifact, creature and enchantment with mana value 0 (tokens included): the X picks which permanents die, it is not a quantity that can be zero",
	"monastery_raid.go Monastery Raid":                            "X is read only when the freerunning cost was paid: cast for its mana cost it exiles the top two cards whatever X is, a real play at X=0, and the freerunning cast at X=0 exiles nothing",
	"molder.go Molder":                                            "at X=0 it still destroys an artifact or enchantment with mana value 0 (a Treasure or Food token): the X picks the target, it is not a quantity that can be zero (#5596)",
	"reidane_god_of_the_worthy.go Reidane, God of the Worthy":     "not an X card: its cost tax reads the spell's mana value with {X} counted at the chosen value (SpellManaValueAtLeast), which is a property of the opposing spell, never of Reidane",
	"it_that_heralds_the_end.go It That Heralds the End":          "not an X card: its discount reads the mana value of the spell being cast with {X} at the chosen value (SpellManaValueAtLeast), which is a property of that spell, never of this creature (#9406)",
	"kianne_dean_of_substance.go Imbraham, Dean of Theory":        "at X=0 nothing is exiled but the ability still offers the pick of a card you own in exile with a study counter on it, a real play (Soothsaying-style X reads only the exile count)",

	"festival_of_the_guildpact.go Festival of the Guildpact": "at X=0 it prevents nothing but still draws a card, a real play: the draw happens whatever X is",

	"sanguine_sacrament.go Sanguine Sacrament": "at X=0 it gains no life but still puts itself on the bottom of its owner's library instead of the graveyard, a real play: the fixed rider happens whatever X is",

	"displacement_wave.go Displacement Wave": "at X=0 it still returns every nonland permanent with mana value 0 (a token, a free artifact), a real play: the X picks which permanents go back, it is not a quantity",

	"gridlock.go Gridlock": "X is the target count (CountFromX on S82OldB411XTargetNonlandPermanents' targets), which the scan cannot see; at X=0 it targets nothing and taps nothing",
	"ice_cave.go Ice Cave": "no X cost of its own: its trigger reads the triggering spell's XValue to price that spell's mana cost (CR 107.3b), not an X Ice Cave announced",

	// S82 OLD gap batch c020, roll-up 64 (#5578).
	"swell_of_courage.go Swell of Courage": "X exists only in the reinforce cost of its hand ability (S82OldB37ReinforceX): the spell itself has no X, and +2/+2 to your creatures happens whatever X is",
	// S82 gap batch d003.
	"flaming_gambit.go Flaming Gambit": "reads the announced X through S82OldD003FlamingGambit (a core helper the scan does not follow); at X=0 it deals nothing, so it declares XMatters",
	// S82 GAP5 seams, group A.
	"liquid_fire.go Liquid Fire": "X is the number chosen as an additional cost, 0 through 5, and every choice does something: at X=0 the creature is dealt nothing and its controller all 5",
	// S82 GAP8 seam S8-01, batch g005.
	"plunderers_prize.go Plunderer's Prize": "at X=0 it still seeks a nonland artifact card with mana value 0 and puts it onto the battlefield, as Tezzeret the Seeker's -X does",
}

// xMattersFinding is one disagreement between a Spec's source and its
// declaration.
type xMattersFinding struct {
	where    string
	name     string
	readsX   bool
	declared bool
}

func (f xMattersFinding) String() string {
	if f.readsX {
		return f.where + " " + f.name + " reads the announced X but does not declare XMatters: true"
	}
	return f.where + " " + f.name + " declares XMatters: true but nothing in it reads the announced X"
}

func TestEveryXReadingSpecDeclaresXMatters(t *testing.T) {
	fset := token.NewFileSet()
	files := effectstest.ParseCatalogSources(t, fset)
	if len(files) == 0 {
		t.Fatal("scanned no catalog files — the glob is wrong, and a lint that reads nothing passes everything")
	}

	xReaders := functionsThatReadX(files)
	var findings []string
	specs := 0
	for name, file := range files {
		for _, lit := range effectstest.RegisteredSpecs(file) {
			specs++
			card := specName(lit)
			if _, ok := xMattersAllowlist[name+" "+card]; ok {
				continue
			}
			f := xMattersFinding{
				where:    name + ":" + strconv.Itoa(fset.Position(lit.Pos()).Line),
				name:     card,
				readsX:   subtreeReadsX(lit, xReaders),
				declared: specDeclaresXMatters(lit),
			}
			if f.readsX != f.declared {
				findings = append(findings, f.String())
			}
		}
	}
	if specs == 0 {
		t.Fatal("found no Register(Spec{…}) literals — the scan has rotted")
	}
	if len(findings) == 0 {
		return
	}
	sort.Strings(findings)
	t.Errorf("XMatters and the source disagree for %d of %d specs (#810).\n"+
		"A Spec whose effects read ctx.X() must declare XMatters: true, so the bot's legal "+
		"enumerator knows X=0 does nothing (internal/legal/x.go, CR 732.2a); a card with a fixed "+
		"rider that happens whatever X is should stay undeclared and take an xMattersAllowlist "+
		"entry naming the rider.\n  %s",
		len(findings), specs, strings.Join(findings, "\n  "))
}

// functionsThatReadX names every package-level function whose body
// reaches the announced X, directly or by calling another one that
// does. The closure matters because the batch helper files are where
// half the catalog's X reads actually live: a card file that only
// says `b35DreadSummons(ctx, item)` reads X just as surely as one
// that writes `ctx.X()` itself.
//
// Methods are not indexed — `Context.X` is the accessor the direct
// pattern already recognises, and indexing methods by their bare name
// would let any same-named method stand in for a package function.
func functionsThatReadX(files map[string]*ast.File) map[string]bool {
	bodies := map[string]*ast.FuncDecl{}
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || fn.Recv != nil {
				continue
			}
			bodies[fn.Name.Name] = fn
		}
	}
	readers := map[string]bool{}
	for name, fn := range bodies {
		if readsXDirectly(fn.Body) {
			readers[name] = true
		}
	}
	// Fixed point: a caller of a reader is a reader. The catalog is a
	// few hundred functions, so the naive loop is instant and there is
	// no ordering to get wrong.
	for changed := true; changed; {
		changed = false
		for name, fn := range bodies {
			if readers[name] {
				continue
			}
			if callsAny(fn.Body, readers) {
				readers[name] = true
				changed = true
			}
		}
	}
	return readers
}

// xHolders are the receiver names that carry the announced X in the
// catalog's three spellings of the read. `ctx` is effects.Context
// (`ctx.X()`), and `cast` is game.CastCounts, the value a CR 614.1c
// "enters with N counters" clause is handed (`cast.X`, #1002) — the
// declaration that replaced thirteen cards' OnResolve. The third
// spelling, `item.XValue`, needs no name because the FIELD is unique.
//
// Named rather than matched on the bare selector because a field
// called X on a point-like struct would match everything.
var xHolders = map[string]bool{"ctx": true, "cast": true}

// readsXDirectly reports whether the subtree reads the announced X in
// any spelling the catalog uses: `ctx.X()` on an effect Context,
// `cast.X` on a game.CastCounts, or `item.XValue` off the stack item.
//
// #1563 adds a fourth, a DECLARATION rather than a read: a divided
// clause whose amount is the announced X (`game.DivideSpec{FromX:
// true}`, built by DivideX / DivideXDoublingFrom). The engine reads X
// for it at announce, and the card's resolution only honours the
// division — so Shatterskull Smashing reaches X through its target
// clause, and X=0 does nothing at all.
//
// #5682 adds a fifth, a declaration for the same reason: "roll X d6" as
// the permanent enters (`game.EntryCountersFromCast{RollXSides: ...}`,
// built by RollXDiceCounters). The engine reads X to roll the dice, and
// the clause's Count only reads their total.
func readsXDirectly(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		if found {
			return false
		}
		if kv, ok := n.(*ast.KeyValueExpr); ok {
			if key, ok := kv.Key.(*ast.Ident); ok && (key.Name == "FromX" || key.Name == "RollXSides") {
				found = true
				return false
			}
		}
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if sel.Sel.Name == "XValue" {
			found = true
			return false
		}
		if sel.Sel.Name == "X" {
			if ident, ok := sel.X.(*ast.Ident); ok && xHolders[ident.Name] {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

// callsAny reports whether the subtree calls one of `names` by its
// bare package-level name, or hands one to a call as a function value
// (`Instruction(drawXCards)` reaches X as surely as `drawXCards(ctx)`).
func callsAny(n ast.Node, names map[string]bool) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		if found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if ident, ok := call.Fun.(*ast.Ident); ok && names[ident.Name] {
			found = true
			return false
		}
		for _, arg := range call.Args {
			if ident, ok := arg.(*ast.Ident); ok && names[ident.Name] {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

// subtreeReadsX is the per-Spec question: does anything this literal
// hangs off the card reach the announced X?
func subtreeReadsX(lit *ast.CompositeLit, xReaders map[string]bool) bool {
	return readsXDirectly(lit) || callsAny(lit, xReaders)
}

// specDeclaresXMatters reports whether the literal sets XMatters to a
// literal true.
func specDeclaresXMatters(lit *ast.CompositeLit) bool {
	for _, el := range lit.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok || key.Name != "XMatters" {
			continue
		}
		val, ok := kv.Value.(*ast.Ident)
		return ok && val.Name == "true"
	}
	return false
}

// specName pulls the Name field out of a Spec literal for the failure
// message; the file and line alone would make a reader go looking.
func specName(lit *ast.CompositeLit) string {
	for _, el := range lit.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := kv.Key.(*ast.Ident); !ok || key.Name != "Name" {
			continue
		}
		if s, ok := kv.Value.(*ast.BasicLit); ok && s.Kind == token.STRING {
			if unquoted, err := strconv.Unquote(s.Value); err == nil {
				return unquoted
			}
		}
	}
	return "(unnamed Spec)"
}

// TestXMattersGuardCatchesTheShape proves the lint above is a lint and
// not a function that returns nil. The catalog passing it is the
// expected state, which means the scan could rot into a no-op — a
// wrong glob, a renamed accessor — and nothing would say so.
func TestXMattersGuardCatchesTheShape(t *testing.T) {
	const src = `package effects

func helper(ctx *Context) int { return ctx.X() }

func init() {
	Register(Spec{Name: "Undeclared Direct", OnResolve: func(item *game.StackItem, ctx *Context) error {
		return DrawCards{N: ctx.X()}.Apply(ctx)
	}})
	Register(Spec{Name: "Undeclared Through A Helper", OnResolve: func(item *game.StackItem, ctx *Context) error {
		return DrawCards{N: helper(ctx)}.Apply(ctx)
	}})
	Register(Spec{Name: "Declared And True", XMatters: true, OnResolve: func(item *game.StackItem, ctx *Context) error {
		return DrawCards{N: ctx.X()}.Apply(ctx)
	}})
	Register(Spec{Name: "Declared And False", XMatters: true})
	Register(Spec{Name: "Neither"})
}
`
	fset := token.NewFileSet()
	file, err := effectstest.FlatParseFile(fset, "fake.go", src, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	files := map[string]*ast.File{"fake.go": file}
	xReaders := functionsThatReadX(files)
	if !xReaders["helper"] {
		t.Error("the call graph missed a direct ctx.X() reader")
	}
	want := map[string]bool{
		"Undeclared Direct":           true,
		"Undeclared Through A Helper": true,
		"Declared And False":          true,
	}
	got := map[string]bool{}
	for _, lit := range effectstest.RegisteredSpecs(file) {
		if subtreeReadsX(lit, xReaders) != specDeclaresXMatters(lit) {
			got[specName(lit)] = true
		}
	}
	if len(got) != len(want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
	for name := range want {
		if !got[name] {
			t.Errorf("the guard missed %q", name)
		}
	}
}
