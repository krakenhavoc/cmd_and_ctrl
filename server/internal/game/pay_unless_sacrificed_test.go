package game

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

// pay_unless_sacrificed_test.go — #5634: the pay branch of a sacrifice
// pay-unless is handed the permanents the payment gave
// (PayUnlessAnswer.Sacrificed), each as the battlefield object it was, so
// it reads them as they last existed there (CR 608.2h: "if it's no longer
// in that zone ... the effect uses the object's last known information").
// Gargantuan Gorilla's "If you sacrifice a snow Forest this way". The
// payment is a cost paid as the ability resolves (CR 118.12).

var payUnlessSacrificedSeen struct {
	paid, declined int
	refs           []ObjectRef
	infos          []PermanentInfo
	declineRefs    []ObjectRef
}

var payUnlessSacrificedBranches = RegisterPayUnlessBranches(testEffectKeyPrefix+"pay-unless-sacrificed",
	func(g *Game, r PayUnlessAnswer) error {
		payUnlessSacrificedSeen.paid++
		payUnlessSacrificedSeen.refs = r.Sacrificed
		for _, ref := range r.Sacrificed {
			if info, ok := g.PermanentForEffect(ref); ok {
				payUnlessSacrificedSeen.infos = append(payUnlessSacrificedSeen.infos, info)
			}
		}
		return nil
	},
	func(_ *Game, r PayUnlessAnswer) error {
		payUnlessSacrificedSeen.declined++
		payUnlessSacrificedSeen.declineRefs = r.Sacrificed
		return nil
	})

func queuePayUnlessSacrificed(t *testing.T, g *Game, payer uuid.UUID, a PayAction) *PendingChoice {
	t.Helper()
	payUnlessSacrificedSeen = struct {
		paid, declined int
		refs           []ObjectRef
		infos          []PermanentInfo
		declineRefs    []ObjectRef
	}{}
	var err error
	resolvingTestRow(g, func() {
		err = g.QueuePayUnlessPromptKeyedForEffect(PayUnlessKeyedPrompt{
			Chooser: payer, Cost: PayActionPhrase(a), Question: "sacrifice?", Then: payUnlessSacrificedBranches, Action: &a,
		})
	})
	if err != nil {
		t.Fatalf("queue: %v", err)
	}
	c := lastChoice(g)
	if c == nil || c.Kind != PendingChoicePayUnless {
		t.Fatalf("no pay-unless prompt queued: %+v", c)
	}
	return c
}

func landForSacrificeTest(g *Game, p *Player, name, typeLine string) uuid.UUID {
	c := NewCard(name, p.ID)
	c.TypeLine, c.Controller = typeLine, p.ID
	g.Battlefield.PushTop(c)
	return c.InstanceID
}

// CR 118.12, CR 608.2h: paying hands the pay branch the sacrificed
// permanent as the object it was, and its last-known information shows
// it as it was on the battlefield (a snow Forest), though it is now in
// the graveyard.
func TestPayUnlessSacrificePaymentNamesTheSacrificedObject(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	a := g.Seats[0]
	snow := landForSacrificeTest(g, a, "Snow-Covered Forest", "Basic Snow Land — Forest")
	plain := landForSacrificeTest(g, a, "Forest", "Basic Land — Forest")
	epoch := findBattlefieldCard(g, snow).ObjectEpoch
	pay := PayAction{Kind: PayActionSacrifice, Count: 1, Of: PermanentQuery{Subtypes: []string{"Forest"}}}
	c := queuePayUnlessSacrificed(t, g, a.ID, pay)
	if err := g.ResolvePayUnlessWithCards(c.ID, a.ID, true, []uuid.UUID{snow}); err != nil {
		t.Fatalf("pay: %v", err)
	}
	seen := payUnlessSacrificedSeen
	if seen.paid != 1 || seen.declined != 0 {
		t.Fatalf("paid=%d declined=%d, want the pay branch", seen.paid, seen.declined)
	}
	if len(seen.refs) != 1 || seen.refs[0] != (ObjectRef{ID: snow, Epoch: epoch}) {
		t.Fatalf("Sacrificed = %+v, want the snow Forest's object", seen.refs)
	}
	if g.Battlefield.Contains(snow) || !g.Battlefield.Contains(plain) {
		t.Fatal("the wrong Forest left")
	}
	if len(seen.infos) != 1 || !seen.infos[0].Left || !typeListHas(seen.infos[0].Characteristic.Supertypes, "snow") || !typeListHas(seen.infos[0].Characteristic.Subtypes, "Forest") {
		t.Errorf("last-known info %+v, want a departed snow Forest", seen.infos)
	}
}

// The decline gave nothing, and is handed nothing; an unpayable "yes" is
// the decline too (CR 118.3).
func TestPayUnlessDeclineIsHandedNoSacrifice(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	a := g.Seats[0]
	forest := landForSacrificeTest(g, a, "Forest", "Basic Land — Forest")
	pay := PayAction{Kind: PayActionSacrifice, Count: 1, Of: PermanentQuery{Subtypes: []string{"Forest"}}}
	c := queuePayUnlessSacrificed(t, g, a.ID, pay)
	if err := g.ResolvePayUnlessWithCards(c.ID, a.ID, false, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	if payUnlessSacrificedSeen.declined != 1 || len(payUnlessSacrificedSeen.declineRefs) != 0 {
		t.Errorf("declined=%d refs=%v, want the decline with nothing sacrificed", payUnlessSacrificedSeen.declined, payUnlessSacrificedSeen.declineRefs)
	}
	if !g.Battlefield.Contains(forest) {
		t.Error("a decline sacrificed the Forest")
	}
	// A pick that is not a Forest is refused and the prompt stays.
	c = queuePayUnlessSacrificed(t, g, a.ID, pay)
	bear := battlefieldCreatureForTest(g, a, "Bear", 2, 2)
	if err := g.ResolvePayUnlessWithCards(c.ID, a.ID, true, []uuid.UUID{bear}); err == nil {
		t.Error("a Bear paid a Forest sacrifice")
	}
	if payUnlessSacrificedSeen.paid != 0 || !g.Battlefield.Contains(bear) {
		t.Error("a refused pick ran the pay branch or sacrificed the Bear")
	}
}

// The field rides the paid tail's snapshot additively (#522) and is
// copied, not shared.
func TestPayUnlessPaidSacrificedRoundTrips(t *testing.T) {
	ref := ObjectRef{ID: uuid.New(), Epoch: 3}
	p := &payUnlessPaid{Cost: "Sacrifice a Forest", Sacrificed: []ObjectRef{ref}}
	cp := copyPayUnlessPaid(p)
	cp.Sacrificed[0].Epoch = 9
	if p.Sacrificed[0].Epoch != 3 {
		t.Fatal("the copy shares the Sacrificed slice")
	}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var back payUnlessPaid
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if len(back.Sacrificed) != 1 || back.Sacrificed[0] != ref {
		t.Errorf("round trip %+v, want %+v", back.Sacrificed, ref)
	}
	var old payUnlessPaid
	if err := json.Unmarshal([]byte(`{"cost":"x","guards":"00000000-0000-0000-0000-000000000000","causeController":"00000000-0000-0000-0000-000000000000","causeItem":"00000000-0000-0000-0000-000000000000"}`), &old); err != nil || old.Sacrificed != nil {
		t.Errorf("an older tail decoded to %+v, %v", old.Sacrificed, err)
	}
}
