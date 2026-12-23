package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// The trig21 audit's #7415 batches (lockstep heuristic games on
// feat/trig21-1, typal cube table Y3, seed 820306, turns 6 and 7).
// Labels are the engine's, ability texts the printed lines.

var (
	trig22Kolaghan = [2]string{"Kolaghan — creatures you control get +1/+0 until end of turn",
		"Whenever a Dragon you control attacks, creatures you control get +1/+0 until end of turn."}
	trig22Scalestorm = [2]string{"Scalestorm Summoner — create a 3/1 red Dinosaur if you control a creature with power 4 or greater",
		"Whenever this creature attacks, create a 3/1 red Dinosaur creature token if you control a creature with power 4 or greater."}
)

// #7415: Scalestorm Summoner's "if you control a creature with power 4
// or greater" follows the effect, so it is no intervening "if" (CR
// 603.4): it is checked as the trigger resolves (CR 608.2h). Kolaghan's
// +1/+0 first can make it true; the Dinosaur it makes isn't attacking,
// so the +1/+0 on it does nothing this combat.
func TestSuggestTriggerOrderPumpBeforeAControlsPowerCheck(t *testing.T) {
	if tr := traitsOf(trig22Scalestorm); !tr.ReadsPowerAtLeast {
		t.Errorf("Scalestorm: ReadsPowerAtLeast false, traits %+v", tr)
	}
	got, sorted := suggestFor(20, trig22Scalestorm, trig22Kolaghan)
	if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("order %v (sorted %v), want Kolaghan (1) first; traits %+v / %+v",
			got, sorted, traitsOf(trig22Scalestorm), traitsOf(trig22Kolaghan))
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(trig22Kolaghan), traitsOf(trig22Scalestorm)}, 20); !strings.Contains(why, "pumps before what reads power") {
		t.Errorf("why %q", why)
	}
	// Already in that order: kept, and two Kolaghan triggers (turn 7)
	// both go first.
	if got, _ := suggestFor(20, trig22Kolaghan, trig22Scalestorm); !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("Kolaghan first: order %v", got)
	}
	if got, _ := suggestFor(20, trig22Scalestorm, trig22Kolaghan, trig22Kolaghan); got[2] != 0 {
		t.Errorf("two Kolaghans: order %v, want the Summoner last", got)
	}
	// An intervening "if" right after the trigger condition (Ferocious)
	// was already true when the ability triggered (CR 603.4): no power
	// read, no reorder.
	ferocious := [2]string{"Ferocious — draw a card",
		"Ferocious — Whenever this creature attacks, if you control a creature with power 4 or greater, draw a card."}
	if tr := traitsOf(ferocious); tr.ReadsPowerAtLeast {
		t.Errorf("Ferocious intervening if: ReadsPowerAtLeast true")
	}
	if got, sorted := suggestFor(20, ferocious, trig22Kolaghan); sorted {
		t.Errorf("Ferocious and Kolaghan: reordered to %v", got)
	}
	// The same after an ability word and "At the beginning".
	rabbit := [2]string{"Nasty Little Rabbit — put a +1/+1 counter on this creature",
		"Ferocious — At the beginning of combat on your turn, if you control a creature with power 4 or greater, put a +1/+1 counter on this creature."}
	if tr := traitsOf(rabbit); tr.ReadsPowerAtLeast {
		t.Errorf("Nasty Little Rabbit's intervening if: ReadsPowerAtLeast true")
	}
}

// #7428: an effect-side "if creatures you control have total power N
// or greater" (Finneas, Ace Archer; Cantankerous Captain; Ultra Magnus,
// Armored Carrier's "if those creatures have total power 8 or
// greater") or "then if Cloud has power 7 or greater" is checked as the
// trigger resolves (CR 608.2h), so Kolaghan's +1/+0 first can make it
// true. The same check right after the trigger condition (Formidable,
// Owlbear Shepherd) is an intervening "if" (CR 603.4) and keeps its
// place.
func TestSuggestTriggerOrderPumpBeforeATotalPowerCheck(t *testing.T) {
	for _, tc := range [][2]string{
		{"Finneas, Ace Archer — +1/+1 counter on each other token or Rabbit; then draw if total power 10 or greater",
			"Whenever Finneas attacks, put a +1/+1 counter on each other creature you control that's a token or a Rabbit. Then if creatures you control have total power 10 or greater, draw a card."},
		{"Ultra Magnus — attacking creatures gain indestructible; convert if their total power is 8 or greater",
			"Whenever Ultra Magnus attacks, attacking creatures you control gain indestructible until end of turn. If those creatures have total power 8 or greater, convert Ultra Magnus."},
		{"Cloud, Ex-SOLDIER — draw a card for each equipped attacking creature; then two Treasures if Cloud has power 7 or greater",
			"Whenever Cloud attacks, draw a card for each equipped attacking creature you control. Then if Cloud has power 7 or greater, create two Treasure tokens."},
		{"Viv Vision — draw a card if her power is 4 or greater",
			"Cybernetic Senses — Whenever Viv Vision attacks, draw a card if her power is 4 or greater."},
		{"Jor Kadeen, First Goldwarden — +X/+X for each equipped creature; then draw if its power is 4 or greater",
			"Whenever Jor Kadeen attacks, it gets +X/+X until end of turn, where X is the number of equipped creatures you control. Then if Jor Kadeen's power is 4 or greater, draw a card."},
		{"Cantankerous Captain — target creature you control gets +1/+0, then menace if your creatures have total power 8 or greater",
			"At the beginning of combat on your turn, target creature you control gets +1/+0 until end of turn. Then that creature gains menace until end of turn if creatures you control have total power 8 or greater."},
	} {
		if tr := traitsOf(tc); !tr.ReadsPowerAtLeast {
			t.Errorf("%s: ReadsPowerAtLeast false", tc[0])
		}
		got, sorted := suggestFor(20, tc, trig22Kolaghan)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want Kolaghan (1) first", tc[0], got, sorted)
		}
	}
	for _, tc := range [][2]string{
		{"Owlbear Shepherd — draw a card",
			"At the beginning of your end step, if creatures you control have total power 8 or greater, draw a card."},
		{"Eshki, Temur's Roar — put a +1/+1 counter on Eshki; draw if that spell's power is 4 or greater",
			"Whenever you cast a creature spell, put a +1/+1 counter on Eshki. If that spell's power is 4 or greater, draw a card."},
		{"Tribute to the World Tree — draw if its power is 3 or greater, else two +1/+1 counters",
			"Whenever a creature you control enters, draw a card if its power is 3 or greater. Otherwise, put two +1/+1 counters on it."},
		{"Stampeding Elk Herd — creatures you control gain trample",
			"Formidable — Whenever this creature attacks, if creatures you control have total power 8 or greater, creatures you control gain trample until end of turn."},
	} {
		if tr := traitsOf(tc); tr.ReadsPowerAtLeast {
			t.Errorf("%s: intervening if read as ReadsPowerAtLeast", tc[0])
		}
		if got, sorted := suggestFor(20, tc, trig22Kolaghan); sorted {
			t.Errorf("%s: reordered to %v", tc[0], got)
		}
	}
}

// #7428: Viv Vision's "draw a card if her power is 4 or greater" reads
// her own power, so Cave People's +1/-2 on itself misses it and the
// batch keeps its order (seed 850902, turn 7); Kolaghan's +1/+0 on
// every creature you control still goes first.
func TestSuggestTriggerOrderAPumpOnAnotherSourceMissesHerPowerCheck(t *testing.T) {
	viv := [3]string{"Viv Vision — draw a card if her power is 4 or greater",
		"Cybernetic Senses — Whenever Viv Vision attacks, draw a card if her power is 4 or greater.", "viv"}
	cave := [3]string{"Cave People — +1/-2 until end of turn", "Whenever this creature attacks, it gets +1/-2 until end of turn.", "cave"}
	kol := [3]string{trig22Kolaghan[0], trig22Kolaghan[1], "kolaghan"}
	if got, sorted, traits := suggestForSources(20, viv, cave); sorted {
		t.Errorf("Viv and Cave People: reordered to %v; traits %+v / %+v", got, traits[0], traits[1])
	}
	if got, sorted, _ := suggestForSources(20, viv, kol); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("Viv and Kolaghan: order %v (sorted %v), want Kolaghan first", got, sorted)
	}
}

// #7429: an effect-side "if you control N or more <kind>" (Docent of
// Perfection's Wizards, Stormbeacon Blade's attacking creatures, Rabble
// Rousing's creatures) is counted as the trigger resolves (CR 608.2h),
// so a token of that kind made first can only help it. An intervening
// one, right after the trigger condition, keeps its place (CR 603.4).
func TestSuggestTriggerOrderTokensBeforeAThresholdCount(t *testing.T) {
	docent := [2]string{"Docent of Perfection — create a 1/1 Human Wizard; then transform if you control three or more Wizards",
		"Whenever you cast an instant or sorcery spell, create a 1/1 blue Human Wizard creature token. Then if you control three or more Wizards, transform this creature."}
	blade := [2]string{"Stormbeacon Blade — draw a card if you control three or more attacking creatures",
		"Whenever equipped creature attacks, draw a card if you control three or more attacking creatures."}
	rabble := [2]string{"Rabble Rousing — create that many Citizens",
		"Whenever you attack with one or more creatures, create that many 1/1 green and white Citizen creature tokens. Then if you control ten or more creatures, you may play the exiled card without paying its mana cost."}
	wizards := [2]string{"Final Iteration — create a 1/1 blue Human Wizard",
		"Whenever you cast an instant or sorcery spell, create a 1/1 blue Human Wizard creature token."}
	birds := [2]string{"Murmuring Mystic — create a 1/1 Bird Illusion",
		"Whenever you cast an instant or sorcery spell, create a 1/1 blue Bird Illusion creature token with flying."}
	ainok := [2]string{"Ainok Strike Leader — a tapped and attacking Goblin for each opponent",
		"Whenever you attack with this creature and/or your commander, for each opponent, create a 1/1 red Goblin creature token that's tapped and attacking that player."}
	spirit := [2]string{"Muster the Departed — create a 1/1 white Spirit with flying",
		"When this enchantment enters, create a 1/1 white Spirit creature token with flying."}
	for _, tc := range []struct {
		name         string
		count, maker [2]string
		want         bool
	}{
		{"Docent and Wizards", docent, wizards, true},
		{"Docent and Birds", docent, birds, false},
		{"Stormbeacon and attacking Goblins", blade, ainok, true},
		{"Stormbeacon and a Spirit", blade, spirit, false},
		{"Rabble Rousing and Goblins", rabble, ainok, true},
	} {
		got, sorted := suggestFor(20, tc.count, tc.maker)
		if moved := sorted && reflect.DeepEqual(got, []int{1, 0}); moved != tc.want {
			t.Errorf("%s: order %v (sorted %v), want the maker first %v; traits %+v", tc.name, got, sorted, tc.want, traitsOf(tc.count))
		}
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(wizards), traitsOf(docent)}, 20); !strings.Contains(why, "tokens before what counts them") {
		t.Errorf("why %q", why)
	}
	for _, tc := range [][2]string{
		{"Sanctum Seeker — draw", "At the beginning of your end step, if you control five or more creatures, draw a card."},
		{"Leinore, Autumn Sovereign — put a +1/+1 counter on up to one target creature you control",
			"Coven — At the beginning of combat on your turn, put a +1/+1 counter on up to one target creature you control. Then if you control three or more creatures with different powers, draw a card."},
		{"Shuri — draw if three or more artifacts", "Whenever Shuri attacks, draw a card if you control three or more artifacts."},
	} {
		if got, sorted := suggestFor(20, tc, spirit); sorted {
			t.Errorf("%s and a Spirit: reordered to %v", tc[0], got)
		}
	}
	if kind, _, ok := creatureThreshold(&StackItemView{AbilityText: "Whenever this creature attacks, draw a card. Then if you control four or more Elves, untap them."}); !ok || kind != "elf" {
		t.Errorf("Elves: kind %q ok %v", kind, ok)
	}
}

// #7429: Ordeal of Nylea's "then if it has three or more +1/+1 counters
// on it, sacrifice this Aura" reads the counters as it resolves (CR
// 608.2h), so Wilderland Scrounger's counter on each creature you
// control first can bring it to three (seed 850700, turn 7).
func TestSuggestTriggerOrderCountersBeforeACounterThreshold(t *testing.T) {
	scrounger := [2]string{"Wilderland Scrounger — ferocious: a +1/+1 counter on each creature you control",
		"Ferocious — Whenever this creature attacks while you control a creature with power 4 or greater, put a +1/+1 counter on each creature you control."}
	ordeal := [2]string{"Ordeal of Nylea — put a +1/+1 counter on it, then sacrifice this Aura if it has three or more",
		"Whenever enchanted creature attacks, put a +1/+1 counter on it. Then if it has three or more +1/+1 counters on it, sacrifice this Aura."}
	if tr := traitsOf(ordeal); !tr.ReadsCounters {
		t.Errorf("Ordeal: ReadsCounters false")
	}
	got, sorted := suggestFor(20, ordeal, scrounger)
	if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("order %v (sorted %v), want the Scrounger (1) first", got, sorted)
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(scrounger), traitsOf(ordeal)}, 20); !strings.Contains(why, "counters before what reads them") {
		t.Errorf("why %q", why)
	}
	// Another kind of counter keeps its place: Cursed Recording's
	// seventh time counter deals 20 damage to you.
	cursed := [2]string{"Cursed Recording — put a time counter; then 20 damage to you at seven",
		"Whenever you cast an instant or sorcery spell, put a time counter on this artifact. Then if there are seven or more time counters on it, remove those counters and it deals 20 damage to you."}
	if tr := traitsOf(cursed); tr.ReadsCounters {
		t.Errorf("Cursed Recording: ReadsCounters true")
	}
}
