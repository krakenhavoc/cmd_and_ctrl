package game

// ability_key_stamp.go — the composite ability key, worked out once per
// layer pass (#10098).
//
// catalogAbilityKeyOf is asked once per permanent per gate per view. For
// a permanent with a layered grant (ADR 0093) each ask went to
// composeAbilityKey's process-wide memo (#7231): a map hash, a shared
// RWMutex and a walk of every kept grant list for that own key. On an
// Emperor table whose Bello grants abilities to every noncreature
// permanent that was over 40 s of a 4-minute game. The answer only
// changes when the own key or the grants do, so the layer pass stamps it
// on the permanent beside the Characteristic it builds (Card.abilityKey,
// not a Characteristic field: the snapshot embeds Characteristic by
// value), and the readers, under the read lock, only read it.
//
// The stamp is checked, not trusted: it answers only when the own key
// asked about equals the one it was built from and the grant list is
// the very slice it was built from (same first element, same length).
// Anything that rebuilds the grants (a trial clone, a fold that
// appends) or changes the own key without a new pass misses it and goes
// to composeAbilityKey as before, so every answer is the string
// composeAbilityKey would give, byte for byte.

// abilityKeyStamp is the composite key of one permanent, with what it
// was built from. The zero value answers nothing.
type abilityKeyStamp struct {
	own    string
	grants *GrantedAbility
	n      int
	key    string
}

// answer is the stamped key, if it was built from own and grants.
func (s *abilityKeyStamp) answer(own string, grants []GrantedAbility) (string, bool) {
	if s.grants == nil || len(grants) != s.n || &grants[0] != s.grants || own != s.own {
		return "", false
	}
	return s.key, true
}

// stampAbilityKeysLocked stamps every permanent with a layered grant
// with its composite ability key. It runs last in the layer pass, once
// every grant, removal and fold has been applied.
//
// Caller holds g.mu in write mode (the layer pass).
func (g *Game) stampAbilityKeysLocked() {
	if g.Battlefield == nil {
		return
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		ch := c.effective
		if ch == nil || len(ch.GrantedAbilities) == 0 {
			c.abilityKey = abilityKeyStamp{}
			continue
		}
		grants := ch.GrantedAbilities
		own := withRemovedRows(ownAbilityKey(c), ch.RemovedOwnAbilities)
		c.abilityKey = abilityKeyStamp{
			own:    own,
			grants: &grants[0],
			n:      len(grants),
			key:    composeAbilityKey(own, grants),
		}
	}
}
