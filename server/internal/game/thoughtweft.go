package game

import "github.com/google/uuid"

// thoughtweft.go — thoughtweft (Brigid, Who's Seen Some Stuff, Mystery
// Booster 2 playtest; S82 GAP12, #6479): "A creature with thoughtweft has
// all printed keyword abilities of other creatures you control with
// thoughtweft." Like nimble it has no CR entry; its reminder text is its
// rule.
//
// # The shape
//
// Thoughtweft is a token on the ability list, granted like any keyword
// ("Kithkin you control have thoughtweft"). What it does is a layer-6
// ability-adding effect (CR 613.1f) whose recipients and lenders are both
// read off the finished layer-6 list, so it runs as one step at the END of
// the layer-6 bucket, after the borrows (ADR 0155 Decision 4's reason: an
// effect that reads who has an ability reads it after every other effect
// that changes it). Each creature with thoughtweft gets, from each OTHER
// creature its controller controls with thoughtweft, that creature's
// PRINTED keyword abilities (PrintedKeywordAbilitiesOf): the keyword
// tokens of its layer-0 list and its catalog rows marked as keyword
// abilities, as KeywordPartKey parts (keyword_abilities.go), and the
// keywords with neither by name. A keyword it was granted, lent or put a
// counter for is not printed and is not shared, so thoughtweft never feeds
// on its own output.
//
// The step is engine code over plain data: the parts are strings, and no
// func is reached from Game, so the closure census does not move. A layer-6
// static among the lent rows (a lent "max speed — this creature has
// menace") applies at once, in the same step; a layer-7 one is gathered
// with every other granted static (grantedStaticEffectsLocked).

// KeywordThoughtweft is "thoughtweft" (see the file comment).
const KeywordThoughtweft = "thoughtweft"

// applyThoughtweftLocked is the step. It does nothing on a board with no
// creature with thoughtweft, which is every board but Brigid's.
//
// Caller must hold g.mu in write mode (the layer pass does).
func (g *Game) applyThoughtweftLocked(bucketIndex int, st *layerPassState) {
	var members []*Card
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.effective == nil || !HasKeyword(c, KeywordThoughtweft) || !c.IsCreature() {
			continue
		}
		members = append(members, c)
	}
	if len(members) < 2 {
		return
	}
	printed := make([][]KeywordAbility, len(members))
	for i, c := range members {
		printed[i] = PrintedKeywordAbilitiesOf(c)
	}
	for i, m := range members {
		you := m.effective.Controller
		for j, o := range members {
			if i == j || o.effective.Controller != you {
				continue
			}
			for _, k := range printed[j] {
				g.lendKeywordLocked(m, k, o.InstanceID, you, bucketIndex, st)
			}
		}
	}
}

// lendKeywordLocked gives `m` one keyword ability in the layer-6 step,
// granted by `from` under `you`, and applies the layer-6 statics its part
// brings at once (applyGrantingBucketLocked does the same for a static's
// grant).
func (g *Game) lendKeywordLocked(m *Card, k KeywordAbility, from, you uuid.UUID, bucketIndex int, st *layerPassState) {
	giveKeywordAbility(m.effective, k, from, you)
	if k.Part == "" {
		return
	}
	ts := m.layerTimestamp()
	st.noteGrants(m, []string{k.Part}, from, ts)
	for _, s := range bundleStatics(GrantKey(k.Part)) {
		if s.Layer != Layer6Ability || GrantedStaticProblem(s) != "" {
			continue
		}
		g.applyOneEffectLocked(grantedStaticEffect{
			ability:   s,
			host:      m,
			key:       GrantKey(k.Part),
			grantor:   from,
			timestamp: grantedStaticTimestamp(m, ts),
		}, bucketIndex, st)
	}
}
