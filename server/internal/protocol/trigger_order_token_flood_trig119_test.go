package protocol

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
)

// trigger_order_token_flood_trig119_test.go — trig119. A batch of many
// tokens entering beside several "whenever a creature enters" permanents
// is hundreds of triggers of a few kinds. The suggestion now prices each
// pair of distinct traits once (precedenceTable). These tests pin it to
// the pairwise forms it replaced, on random batches of real trigger text.

// trig119Pool is trigger text from the order tests: makers, counters,
// power readers, life, draws, discards and deaths.
var trig119Pool = [][3]string{
	{"Soul Warden — gain 1 life", "Whenever another creature enters, you gain 1 life.", "warden"},
	{"Impact Tremors — 1 damage to each opponent", "Whenever a creature you control enters, this enchantment deals 1 damage to each opponent.", "tremors"},
	{"Cathars' Crusade — a +1/+1 counter on each creature you control", "Whenever a creature you control enters, put a +1/+1 counter on each creature you control.", "crusade"},
	{"Marauding Raptor — 2 damage to the creature that entered; +2/+0 if it is a Dinosaur",
		"Whenever another creature you control enters, this creature deals 2 damage to it. If a Dinosaur is dealt damage this way, this creature gets +2/+0 until end of turn.", "raptor"},
	{"Cordial Vampire — a +1/+1 counter on each Vampire you control", "Whenever this creature or another creature dies, put a +1/+1 counter on each Vampire you control.", "cordial"},
	{"Common Crook — create a Treasure token", "When this creature dies, create a Treasure token.", "crook"},
	{"Murderous Rider — put it on the bottom of its owner's library", "When this creature dies, put it on the bottom of its owner's library.", "rider"},
	{"Blood Artist — drain 1", "Whenever this creature or another creature dies, target player loses 1 life and you gain 1 life.", "artist"},
	{"Gleeful Arsonist — damage equal to its power to that player", "Whenever an opponent casts a noncreature spell, this creature deals damage equal to its power to that player.", "arsonist"},
	{"Tesak, Judith's Hellhound — add {R} for each attacking creature", "Whenever Tesak attacks, add {R} for each attacking creature.", "tesak"},
	{"Ainok Strike Leader — a tapped and attacking Goblin for each opponent", "Whenever you attack with this creature and/or your commander, for each opponent, create a 1/1 red Goblin creature token that's tapped and attacking that player.", "ainok"},
	{"Temple of Mystery — scry 1", "When this land enters, scry 1.", "temple"},
	{"Tatyova — gain 1 life and draw a card (landfall)", "Whenever a land you control enters, you gain 1 life and draw a card.", "tatyova"},
	{"Faithless Looting — discard two cards", "Discard two cards.", "looting"},
	{"City of Brass — 1 damage to you", "Whenever this land becomes tapped, it deals 1 damage to you.", "city"},
	{"Valgavoth, Harrower of Souls — put a +1/+1 counter on it and draw a card",
		"Whenever an opponent loses life for the first time during each of their turns, put a +1/+1 counter on Valgavoth and draw a card.", "valgavoth"},
}

func trig119Batch(r *rand.Rand, n, kinds int) []TriggerTraits {
	pick := r.Perm(len(trig119Pool))[:kinds]
	out := make([]TriggerTraits, n)
	for i := range out {
		tr := trig119Pool[pick[r.IntN(kinds)]]
		out[i] = TriggerTraitsOf(&StackItemView{Label: tr[0], AbilityText: tr[1], SourceCardID: tr[2]}, nil)
	}
	return out
}

// The pre-trig119 forms, kept here as the reference.

func naiveTriggerOrderScore(traits []TriggerTraits, life int) float64 {
	var score float64
	for i := range traits {
		for j := i + 1; j < len(traits); j++ {
			score += TriggerPrecedence(traits[i], traits[j], life) - TriggerPrecedence(traits[j], traits[i], life)
		}
	}
	return score
}

func naiveTriggerOrderSuggestedWhy(traits []TriggerTraits, life int) string {
	var whys []string
	for _, r := range triggerOrderRules {
		used := false
		for i := range traits {
			for j := i + 1; j < len(traits) && !used; j++ {
				used = r.weight(traits[i], traits[j], life) > r.weight(traits[j], traits[i], life)
			}
		}
		if used {
			whys = append(whys, r.why)
		}
	}
	return strings.Join(whys, "; ")
}

func naiveMoveToImprove(traits []TriggerTraits, order []int, life int) []int {
	n := len(order)
	w := make([][]float64, n)
	for a := range w {
		w[a] = make([]float64, n)
		for b := range w[a] {
			if a != b {
				w[a][b] = TriggerPrecedence(traits[a], traits[b], life) - TriggerPrecedence(traits[b], traits[a], life)
			}
		}
	}
	for pass := 0; pass < n*n; pass++ {
		improved := false
		for i := 0; i < n; i++ {
			x := order[i]
			bestJ, bestGain := i, 1e-9
			gain := 0.0
			for j := i - 1; j >= 0; j-- {
				gain += w[x][order[j]]
				if gain > bestGain {
					bestJ, bestGain = j, gain
				}
			}
			gain = 0
			for j := i + 1; j < n; j++ {
				gain += w[order[j]][x]
				if gain > bestGain {
					bestJ, bestGain = j, gain
				}
			}
			if bestJ == i {
				continue
			}
			if bestJ < i {
				copy(order[bestJ+1:i+1], order[bestJ:i])
			} else {
				copy(order[i:bestJ], order[i+1:bestJ+1])
			}
			order[bestJ] = x
			improved = true
		}
		if !improved {
			break
		}
	}
	for swapped := true; swapped; {
		swapped = false
		for i := 0; i+1 < n; i++ {
			if a, b := order[i], order[i+1]; a > b && w[a][b] == 0 {
				order[i], order[i+1] = b, a
				swapped = true
			}
		}
	}
	return order
}

// Score, reason line and the large-batch order match the pairwise forms
// exactly, at every life total the rules read.
func TestPrecedenceTableMatchesThePairwiseForms(t *testing.T) {
	r := rand.New(rand.NewPCG(119, 3))
	for trial := range 300 {
		n := 2 + r.IntN(40)
		kinds := 1 + r.IntN(min(6, len(trig119Pool)))
		traits := trig119Batch(r, n, kinds)
		life := []int{1, 2, 5, 40}[r.IntN(4)]
		if got, want := TriggerOrderScore(traits, life), naiveTriggerOrderScore(traits, life); got != want {
			t.Fatalf("trial %d: score %v, want %v", trial, got, want)
		}
		if got, want := TriggerOrderSuggestedWhy(traits, life), naiveTriggerOrderSuggestedWhy(traits, life); got != want {
			t.Fatalf("trial %d: why %q, want %q", trial, got, want)
		}
		base := make([]int, n)
		for i := range base {
			base[i] = i
		}
		got := moveToImprove(traits, append([]int(nil), base...), life)
		want := naiveMoveToImprove(traits, append([]int(nil), base...), life)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("trial %d: order %v, want %v", trial, got, want)
		}
	}
}

// BenchmarkSuggestTriggerOrderTokenFlood is the prompt's suggestion for
// n tokens beside Soul Warden, Impact Tremors, Cathars' Crusade and
// Marauding Raptor (4n triggers). Before trig119
// 320 triggers took about 207 ms a view.
func BenchmarkSuggestTriggerOrderTokenFlood(b *testing.B) {
	kinds := []TriggerTraits{}
	for _, tr := range trig119Pool[:4] {
		kinds = append(kinds, TriggerTraitsOf(&StackItemView{Label: tr[0], AbilityText: tr[1], SourceCardID: tr[2]}, nil))
	}
	for _, n := range []int{10, 40, 80} {
		var traits []TriggerTraits
		for range n {
			traits = append(traits, kinds...)
		}
		b.Run(fmt.Sprintf("triggers=%d", len(traits)), func(b *testing.B) {
			for range b.N {
				order, _ := SuggestTriggerOrder(traits, 40)
				ordered := make([]TriggerTraits, len(order))
				for i, x := range order {
					ordered[i] = traits[x]
				}
				_ = TriggerOrderSuggestedWhy(ordered, 40)
			}
		})
	}
}
