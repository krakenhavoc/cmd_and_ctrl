package protocol

import (
	"strings"
	"testing"
)

// The trigaudit10 audit (216 lockstep games on develop e42b4ef5c with
// feat/trigaudit9-1, seeds 470000 + 100 × table + game). Each batch is
// given as the view carries it: the engine label, no printed text.

// whyOf is the reason line of traits in the order given.
func whyOf(traits []TriggerTraits, order []int, life int) string {
	ordered := make([]TriggerTraits, len(order))
	for i, x := range order {
		ordered[i] = traits[x]
	}
	return TriggerOrderSuggestedWhy(ordered, life)
}

// #7335: Slimy Dualleech's "target creature you control with power 2 or
// less gets +1/+0" was read as Goreclaw's "with power N or greater"
// pump, so "counters before what reads power" cancelled "a count of
// creatures with power N or less before what raises power" and Training
// Regimen's counter stayed first (seed 471708, turn 7, table C9). The
// counter first can make the target a 3-power creature and the Dualleech
// do nothing as it resolves (CR 608.2b).
func TestSuggestTriggerOrderPowerCeilingTargetBeforeACounter(t *testing.T) {
	regimen := [3]string{"Training Regimen — put a +1/+1 counter on target creature you control", "", "regimen"}
	leech := [3]string{"Slimy Dualleech — target creature you control with power 2 or less gets +1/+0 and gains deathtouch until end of turn", "", "leech"}
	crawler := [3]string{"Chitinous Crawler — conjure a duplicate of target creature card in your graveyard into your graveyard", "", "crawler"}
	printedLeech := [3]string{leech[0],
		"At the beginning of combat on your turn, target creature you control with power 2 or less gets +1/+0 and gains deathtouch until end of turn.", "leech"}

	for _, l := range [][3]string{leech, printedLeech} {
		tr := TriggerTraitsOf(&StackItemView{Label: l[0], AbilityText: l[1], SourceCardID: l[2]}, nil)
		if tr.ReadsPowerAtLeast || !tr.CountsPowerAtMost {
			t.Errorf("Slimy Dualleech (printed %v) read as %+v: want a power-2-or-less read, not power N or greater", l[1] != "", tr)
		}
	}
	goreclaw := TriggerTraitsOf(&StackItemView{Label: "Goreclaw, Terror of Qal Sisma — each creature you control with power 4 or greater gets +1/+1 and gains trample until end of turn"}, nil)
	if !goreclaw.ReadsPowerAtLeast {
		t.Error("Goreclaw's \"with power 4 or greater\" is no longer read (#7044)")
	}

	for _, tc := range []struct {
		name  string
		batch [][3]string
		leech int
	}{
		{"as triggered", [][3]string{regimen, leech, crawler}, 1},
		{"the other way", [][3]string{leech, regimen, crawler}, 0},
		{"printed", [][3]string{regimen, printedLeech, crawler}, 1},
	} {
		got, _, traits := suggestForSources(12, tc.batch...)
		regimenAt := 0
		if tc.leech == 0 {
			regimenAt = 1
		}
		if position(got, tc.leech) > position(got, regimenAt) {
			t.Errorf("%s: order %v, want Slimy Dualleech before Training Regimen's counter", tc.name, got)
			continue
		}
		if why := whyOf(traits, got, 12); tc.leech == 1 && !strings.Contains(why, "a count of creatures with power N or less before what raises power") {
			t.Errorf("%s: why %q does not name the rule", tc.name, why)
		}
	}
}

// #7336: Pathbreaker Ibex's "+X/+X …, where X is the greatest power
// among creatures you control" was not read as a power read, and a self
// pump whose label carries no "gets" ("Slimy Piper — +1/+1 until end of
// turn (…)") was not read as a pump, so the Ibex resolved before Slimy
// Piper's pump (seed 471300, turns 7 and 10, table C5). A pump first can
// only raise the greatest power the Ibex reads.
func TestSuggestTriggerOrderLabelPumpsBeforeTheGreatestPowerRead(t *testing.T) {
	ibex := [3]string{"Pathbreaker Ibex — creatures you control gain trample and get +X/+X until end of turn, where X is the greatest power among creatures you control", "", "ibex"}
	piper := [3]string{"Slimy Piper — +1/+1 until end of turn (+2/+2 and indestructible with four or more creatures)", "", "piper"}
	pangolin := [3]string{"Reckless Pangolin — it gets +1/+1 until end of turn", "", "pangolin"}
	eagle := [3]string{"Eagle of the Great Shelf — +1/+1 until end of turn for each other creature you control", "", "eagle"}

	ib := TriggerTraitsOf(&StackItemView{Label: ibex[0], SourceCardID: ibex[2]}, nil)
	if !ib.ReadsPower || !ib.ReadsBoardPower || !ib.Pumps {
		t.Errorf("Pathbreaker Ibex read as %+v: want a pump that reads the board's greatest power", ib)
	}
	for _, p := range [][3]string{
		piper, eagle,
		{"Scythe Leopard — +1/+1 until end of turn (landfall)", "", "leopard"},
		{"Nighthowl Pursuer — ferocious: +2/+2 until end of turn", "", "pursuer"},
	} {
		tr := TriggerTraitsOf(&StackItemView{Label: p[0], SourceCardID: p[2]}, nil)
		if !tr.Pumps || !tr.RaisesPower || !tr.PumpsOwnToughness {
			t.Errorf("%s: read as %+v, want a pump", p[0], tr)
		}
	}
	bird := TriggerTraitsOf(&StackItemView{Label: "Bird — +1/+0 until end of turn (landfall)"}, nil)
	if !bird.Pumps || !bird.RaisesPower || bird.PumpsOwnToughness {
		t.Errorf("a +1/+0 label read as %+v: want a pump that raises power only", bird)
	}
	// Printed text is read as it was: a label with a clause is not
	// re-read from its label.
	if tr := TriggerTraitsOf(&StackItemView{Label: "Foo — +1/+1 until end of turn", AbilityText: "Whenever this creature attacks, target creature an opponent controls gets -1/-0 until end of turn."}, nil); tr.RaisesPower {
		t.Errorf("a label pump with a printed clause that raises nothing read as %+v", tr)
	}

	// Seed 471300 turn 7: the Ibex, then Slimy Piper.
	got, sorted, traits := suggestForSources(19, ibex, piper)
	if !sorted || position(got, 1) > position(got, 0) {
		t.Fatalf("order %v (sorted %v): Slimy Piper's pump must resolve before the Ibex", got, sorted)
	}
	if why := whyOf(traits, got, 19); !strings.Contains(why, "pumps before what reads power") {
		t.Errorf("why %q does not name the rule", why)
	}
	// Seed 471300 turn 10: Pangolin, Eagle, the Ibex, Slimy Piper. Every
	// self pump goes before the Ibex.
	got, _, _ = suggestForSources(12, pangolin, eagle, ibex, piper)
	for _, p := range []int{0, 1, 3} {
		if position(got, p) > position(got, 2) {
			t.Errorf("order %v: trigger %d must resolve before the Ibex", got, p)
		}
	}
}

// #7337: Chitterspitter's "you may sacrifice a token" resolved before
// Mycoloth's Saprolings (seed 470405, turns 7 to 10, table R4). A token
// maker first only widens what the sacrifice can choose, and Mycoloth's
// count of its own counters is not changed by it.
func TestSuggestTriggerOrderTokensBeforeASacrificeOfYourChoice(t *testing.T) {
	spitter := [3]string{"Chitterspitter — sacrifice a token, put an acorn counter on it", "", "spitter"}
	mycoloth := [3]string{"Mycoloth — create a Saproling for each +1/+1 counter on it", "", "mycoloth"}
	for _, tc := range []struct {
		name  string
		batch [][3]string
		maker int
	}{
		{"as triggered", [][3]string{spitter, mycoloth}, 1},
		{"the other way", [][3]string{mycoloth, spitter}, 0},
	} {
		got, _, traits := suggestForSources(15, tc.batch...)
		if got[0] != tc.maker {
			t.Errorf("%s: order %v, want Mycoloth first", tc.name, got)
			continue
		}
		if why := whyOf(traits, got, 15); tc.maker == 1 && !strings.Contains(why, "tokens before a sacrifice of your choice") {
			t.Errorf("%s: why %q does not name the rule", tc.name, why)
		}
	}

	for _, s := range []string{
		"Chitterspitter — sacrifice a token, put an acorn counter on it",
		"Drinker of Sorrow — sacrifice a permanent",
		"Namazu Trader — you may sacrifice another creature or artifact to surveil 2",
		"Promise of Aclazotz — you may sacrifice a non-Demon creature; if you do, populate",
	} {
		if tr := TriggerTraitsOf(&StackItemView{Label: s}, nil); !tr.SacrificesChosen {
			t.Errorf("%s: not read as a sacrifice of its controller's choice", s)
		}
	}
	for _, s := range []string{
		"Encore — sacrifice the tokens",
		"Decayed — sacrifice it at end of combat",
		"Fandaniel — each opponent sacrifices a nontoken creature or loses life",
		"Annihilator 1 — defending player sacrifices a permanent",
	} {
		if tr := TriggerTraitsOf(&StackItemView{Label: s}, nil); tr.SacrificesChosen {
			t.Errorf("%s: read as a sacrifice of its controller's choice", s)
		}
	}

	// A maker that counts deaths or its controller's graveyard keeps its
	// place: the sacrifice first can raise its count.
	redeemer := [3]string{"Vile Redeemer — you may pay {C}; if you do, create an Eldrazi Scion for each nontoken creature that died under your control this turn", "", "redeemer"}
	gourmand := [3]string{"Vampire Gourmand — you may sacrifice another creature to draw a card and be unblockable", "", "gourmand"}
	if got, _, _ := suggestForSources(20, gourmand, redeemer); got[0] != 0 {
		t.Errorf("order %v: a maker that counts deaths must not go before the sacrifice", got)
	}
	// Another player's token keeps its place.
	ox := [3]string{"Ox Drover — target opponent creates a 2/4 white Ox creature token and you draw a card", "", "ox"}
	if got, sorted, _ := suggestForSources(20, gourmand, ox); sorted {
		t.Errorf("order %v: another player's token must not go before the sacrifice", got)
	}
}

// #7338: a creature token named by its creature type alone ("create a
// Citizen", "create an Eldrazi Spawn") was not read as a creature, so
// Repurposed Enforcer's count of creatures resolved before Sanctuary
// Warden's Citizen (seed 471701, turn 10, table C9).
func TestSuggestTriggerOrderLabelOnlyCreatureTokens(t *testing.T) {
	for _, s := range []string{
		"Sanctuary Warden — you may remove a counter from a creature or planeswalker you control; if you do, draw a card and create a Citizen",
		"Awakening Zone — create an Eldrazi Spawn",
		"Ogre Slumlord — create a Rat",
		"Hangarback Walker — create a Thopter for each +1/+1 counter it had",
	} {
		if tr := TriggerTraitsOf(&StackItemView{Label: s}, nil); !tr.MakesCreatures || !tr.MakesOwnCreature {
			t.Errorf("%s: not read as its controller's creature maker", s)
		}
	}
	for _, s := range []string{
		"Pitiless Plunderer — create a Treasure",
		"Landlore Navigator — create a Map token",
		"Glass-Cast Heart — create a Blood token",
		"Curse of Opulence — create a Gold token",
		"Lander Rizzi — create X lander tokens",
		"Ashnod — you may sacrifice another creature to create a tapped Powerstone token",
		"Young Hero — create a Sorcerer Role token attached to target creature you control",
	} {
		if tr := TriggerTraitsOf(&StackItemView{Label: s}, nil); tr.MakesCreatures {
			t.Errorf("%s: read as a creature maker", s)
		}
	}

	enforcer := [3]string{"Repurposed Enforcer — empower Jace X, where X is the number of creatures you control", "", "enforcer"}
	warden := [3]string{"Sanctuary Warden — you may remove a counter from a creature or planeswalker you control; if you do, draw a card and create a Citizen", "", "warden"}
	leatherhead := [3]string{"Leatherhead — put two +1/+1 counters on each creature you control", "", "leatherhead"}
	got, sorted, traits := suggestForSources(10, enforcer, warden)
	if !sorted || got[0] != 1 {
		t.Fatalf("order %v (sorted %v): the Citizen must come before the Enforcer's count", got, sorted)
	}
	if why := whyOf(traits, got, 10); !strings.Contains(why, "tokens before what counts them") {
		t.Errorf("why %q does not name the rule", why)
	}
	// Seed 471701 turn 10. The Warden's "remove a counter" may need
	// Leatherhead's counters first, and its Citizen gets two of them
	// when it comes first: neither is always better, so that pair keeps
	// its order, and the Citizen still goes before the Enforcer.
	got, _, _ = suggestForSources(10, leatherhead, enforcer, warden)
	if position(got, 2) > position(got, 1) || position(got, 0) > position(got, 2) {
		t.Errorf("order %v: want Leatherhead, the Citizen, then the Enforcer", got)
	}
}
