package game

import "testing"

// S9-15 (#6479): a choice mark ("enters with your choice of a +1/+1, a
// flying or a lifelink counter") seeds nothing before the entry and asks its
// controller as the permanent enters; the answer puts that kind on.
func TestChoiceMarkAsksTheKindAsThePermanentEnters(t *testing.T) {
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	me := g.Seats[0]
	c := NewCard("Test Bear", me.ID)
	c.TypeLine = "Creature — Bear"
	c.Power, c.Toughness = 2, 2
	c.Controller = me.ID
	me.Hand.PushTop(c)
	if err := g.CastSpell(me.ID, c.InstanceID, CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	mark := PromisedCounter{Count: 1, Choose: CounterPlusOne + "|" + CounterFlying + "|" + CounterLifelink, SourceName: "Test"}
	var ok bool
	g.WithWriteLock(func() {
		ok = g.MarkSpellEntersWithCountersForEffect(ObjectRef{ID: c.InstanceID, Epoch: g.cardObjectEpochLocked(c.InstanceID)}, mark)
	})
	if !ok {
		t.Fatal("the choice mark was refused")
	}
	resolveTop(t, g)
	perm := findBattlefieldCard(g, c.InstanceID)
	if perm == nil {
		t.Fatal("the creature did not enter")
	}
	if len(perm.Counters) != 0 {
		t.Fatalf("counters before the choice: %v", perm.Counters)
	}
	var pick *PendingChoice
	for _, pc := range g.PendingChoices {
		if pc != nil && pc.Chooser == me.ID && len(pc.PickOptions) == 3 {
			pick = pc
		}
	}
	if pick == nil {
		t.Fatal("no three-way counter choice as the creature entered")
	}
	if err := g.ResolveOptionPick(pick.ID, me.ID, 1); err != nil {
		t.Fatalf("answer: %v", err)
	}
	perm = findBattlefieldCard(g, c.InstanceID)
	if perm.Counters[CounterFlying] != 1 || perm.Counters[CounterPlusOne] != 0 || perm.Counters[CounterLifelink] != 0 {
		t.Fatalf("counters %v, want one flying counter", perm.Counters)
	}
}
