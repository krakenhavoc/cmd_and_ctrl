package game

import (
	"slices"

	"github.com/google/uuid"
)

// TargetRelation binds a clause to the single pick of an earlier clause
// in the same mode occurrence. It is catalog data, re-derived on restore.
// Each pick of the dependent clause is judged against that one anchor on
// its own; only a kind that ManyPicks admits may pick more than one
// object (#4862).
type TargetRelation struct {
	Slot int
	Kind TargetRelationKind
	// RolledType and RolledOpponent are what a TargetRolledTypeRandomOpponent
	// relation rolled for its anchor (S10-09, rolled_target.go). Never set
	// on the catalog's relation: bound onto a copy by bindStepRolls, in the
	// walk and at the re-check.
	RolledType     string
	RolledOpponent uuid.UUID
}

type TargetRelationKind string

const (
	TargetInControllersGraveyard TargetRelationKind = "controllers_graveyard"
	TargetAttachedTo             TargetRelationKind = "attached_to"
	// TargetControlledBySameController is "another target creature that
	// player controls", where that player controls the earlier target
	// (Breaking of the Fellowship), or IS the earlier target when it is a
	// player (Ravager of the Fells). An anchor that has left the
	// battlefield answers with its last-known controller (CR 608.2h).
	TargetControlledBySameController TargetRelationKind = "same_controller"
	// TargetSharesCardType is "that shares a card type with it", where it
	// is the earlier target permanent (Burglar's Plot's "two target nonland
	// permanents that share a card type"): both are on the battlefield and
	// have at least one card type in common after the layers (CR 205.2a).
	TargetSharesCardType TargetRelationKind = "shares_card_type"
	// TargetInTargetPlayersGraveyard is "from their graveyard", where
	// they are the earlier target PLAYER (Quandrix Command's "target
	// player shuffles up to three target cards from their graveyard into
	// their library", #4862). The anchor must be a player pick, and the
	// card must be in that player's graveyard. It is the one kind whose
	// dependent clause may pick several cards, each judged on its own: a
	// card that has left the graveyard is dropped while the rest stay
	// legal (CR 608.2b). An anchor that has become an illegal target still
	// names the graveyard, so its cards stay legal; the card's body then
	// does nothing with them, because an illegal player performs no action
	// (the Memory's Journey ruling).
	TargetInTargetPlayersGraveyard TargetRelationKind = "players_graveyard"
	// TargetSharesCreatureType is "that share a creature type", where the
	// other is the earlier target permanent (Secret Tunnel's "two target
	// creatures you control that share a creature type"): judged on the
	// creature types both have after the layers (SharesCreatureType, so a
	// changeling shares with anything that has a creature type, and land or
	// artifact subtypes never count). An anchor that has left the
	// battlefield answers with the creature types it had as it last existed
	// (CR 608.2h, the Secret Tunnel ruling), so the creature still here is
	// still a legal target as long as it shares one of them.
	TargetSharesCreatureType TargetRelationKind = "shares_creature_type"
	// TargetSharesNoCreatureType is "that share no creature types", where the
	// other is the earlier target permanent (Rivals' Duel's "two target
	// creatures that share no creature types"): the exact complement of
	// TargetSharesCreatureType on the creature types both have after the layers,
	// so a changeling shares a type with every creature that has one and two
	// creatures with no creature type at all share none. An anchor that has left
	// the battlefield answers with the creature types it had as it last existed
	// (CR 608.2h). Judged as the spell is cast (CR 601.2c) and again as it
	// resolves (CR 608.2b).
	TargetSharesNoCreatureType TargetRelationKind = "shares_no_creature_type"
	// TargetCardSharesCreatureType is TargetSharesCreatureType for two
	// CARDS in a graveyard (Unbury's "two target creature cards that share
	// a creature type"). The anchor is read wherever its card is now, so a
	// card that left the graveyard answers with the creature types it has
	// (a card's types outside the battlefield are its own, CR 205.3d), and
	// the other card is still returned as long as it shares one of them
	// (the Unbury ruling). The zone of the candidate is the clause's own.
	TargetCardSharesCreatureType TargetRelationKind = "card_shares_creature_type"
	// TargetControlledByOpponentOfPlayer is "target creatures their
	// opponents control", where they are the earlier target PLAYER (Portal
	// Manipulator's "choose target player and any number of target
	// attacking creatures their opponents control"). The anchor must be a
	// player pick, and the candidate must be a permanent on the battlefield
	// controlled by a player who is an opponent of that player. It may pick
	// several permanents, each judged against the anchor alone.
	TargetControlledByOpponentOfPlayer TargetRelationKind = "controlled_by_opponent_of_player"
	// TargetControlledByTargetPlayer is "target permanents that player
	// controls", where that player is the earlier target PLAYER (Yosei, the
	// Morning Star's "target player skips their next untap step. Tap up to
	// five target permanents that player controls", S82 #5603). The anchor
	// must be a player pick, and the candidate a permanent on the
	// battlefield that player controls. It may pick several permanents,
	// each judged against the anchor alone, at announcement and again at
	// resolution (CR 601.2c, 608.2b).
	TargetControlledByTargetPlayer TargetRelationKind = "controlled_by_target_player"
	// TargetManaValueNoGreater is "with mana value equal to or less than
	// that permanent's", where that permanent is the earlier target
	// (Puca's Mischief's "target nonland permanent an opponent controls
	// with equal or lesser mana value"). The anchor must be a card, read
	// wherever it is now (the mana value it has, CR 202.3), and the
	// candidate a battlefield permanent whose mana value is no greater.
	TargetManaValueNoGreater TargetRelationKind = "mana_value_no_greater"
	// TargetPowerNoGreater is "with power less than or equal to that
	// creature's", where that creature is the earlier target (Spawnbroker's
	// "target creature with power less than or equal to that creature's power
	// an opponent controls"). The anchor must be a card, read wherever it is
	// now (the power it has, CR 208.1), and the candidate a battlefield
	// permanent whose power is no greater.
	TargetPowerNoGreater TargetRelationKind = "power_no_greater"
	// TargetSharesArtifactOrCreatureType is "that shares one of those types
	// with it" over "artifact or creature" (Legerdemain's "another target
	// permanent that shares one of those types with it"): both are on the
	// battlefield and are both artifacts or both creatures after the layers
	// (CR 205.2a). A card type they share that is not artifact or creature
	// does not count.
	TargetSharesArtifactOrCreatureType TargetRelationKind = "shares_artifact_or_creature_type"
	// TargetBlockedThisTurnByTarget is "creature that target <blocker>
	// blocked this turn" (Glyph of Delusion's "target creature that target
	// Wall blocked this turn"): the candidate is a creature on the battlefield
	// that some block made this turn names as the attacker, and the earlier
	// target, the anchor, as the blocker. Both are read as the objects they
	// were when the block was made (CR 400.7): an anchor or a candidate that
	// left and came back is a new object and never made or suffered that block.
	TargetBlockedThisTurnByTarget TargetRelationKind = "blocked_this_turn_by_target"
	// TargetSharesArtifactCreatureOrLandType is "that shares one of those types
	// with it" over "artifact, creature, or land" (Gauntlets of Chaos's "target
	// permanent an opponent controls that shares one of those types with it"):
	// both are on the battlefield and both are artifacts, both are creatures or
	// both are lands after the layers (CR 205.2a). A card type they share that is
	// not artifact, creature or land does not count.
	TargetSharesArtifactCreatureOrLandType TargetRelationKind = "shares_artifact_creature_or_land_type"
	// TargetSharesPermanentType is "that share a permanent type", where the
	// other is the earlier target permanent (Role Reversal's "two target
	// permanents that share a permanent type", #5520): both are on the
	// battlefield and have at least one of the six permanent types in common
	// after the layers (CR 110.4: "There are six permanent types: artifact,
	// battle, creature, enchantment, land, and planeswalker"). Kindred is a
	// card type but not a permanent type, so two Kindred permanents with no
	// other type in common do not share one. Judged as the spell is cast (CR
	// 601.2c) and again as it resolves (CR 608.2b).
	TargetSharesPermanentType TargetRelationKind = "shares_permanent_type"
	// TargetControlledByDefendingPlayerOfTarget is "target creature
	// defending player controls", where the earlier target is the attacking
	// creature and defending player is the player it is attacking (CGI
	// Fight Sequence, S82 gap7 f053): the candidate is a battlefield
	// permanent controlled by the player the anchor attacks. An anchor that
	// is no longer attacking names nobody, so the clause is then illegal.
	// Judged as the ability is put on the stack (CR 601.2c) and again as it
	// resolves (CR 608.2b).
	TargetControlledByDefendingPlayerOfTarget TargetRelationKind = "controlled_by_defending_player_of_target"
	// TargetControlledByPlayerTargetDamagedThisCombat is "target creature
	// that player controls", where the earlier target is a creature that
	// dealt combat damage to a player this combat and that player is the
	// one it dealt it to (Glen Elendra, seam S8-08): the candidate is a
	// battlefield permanent controlled by a player the anchor, as the
	// object it is now (CR 400.7), dealt combat damage to in the combat
	// phase in progress (PlayersDealtCombatDamageThisCombatForEffect).
	// Judged as the ability is put on the stack (CR 603.3d) and again as
	// it resolves (CR 608.2b).
	TargetControlledByPlayerTargetDamagedThisCombat TargetRelationKind = "controlled_by_player_target_damaged_this_combat"
)

// sharePermanentType reports whether a and b have one of the six
// permanent types (permanentTypes, CR 110.4) in common.
func sharePermanentType(a, b *Card) bool {
	for _, ty := range permanentTypes {
		if a.HasCardType(ty) && b.HasCardType(ty) {
			return true
		}
	}
	return false
}

// ManyPicks reports whether a dependent clause of this kind may pick
// more than one object. Such a kind must judge every pick against the
// anchor alone, never against the clause's other picks, because the
// copy and retarget walks refill its picks one at a time
// (relatedTargetsCanFinishLocked).
func (k TargetRelationKind) ManyPicks() bool {
	return k == TargetInTargetPlayersGraveyard || k == TargetControlledByOpponentOfPlayer || k == TargetControlledByTargetPlayer
}

// TargetRelationMatchesForEffect judges the relationship using the current
// objects, at announcement and again at resolution (CR 601.2c, 608.2b).
// A missing anchor supplies no information, except to the same-controller
// relationship, which reads the anchor's last-known controller (CR 608.2h);
// a different mode's pick cannot fill it. Caller holds g.mu.
func (g *Game) TargetRelationMatchesForEffect(clause *TargetClause, ref TargetRef, targets []TargetRef) bool {
	if clause == nil || clause.Relation == nil {
		return true
	}
	r := clause.Relation
	var anchor TargetRef
	n := 0
	for _, t := range targets {
		if t.Mode == ref.Mode && t.Slot == r.Slot && (t.Kind == TargetCard || t.Kind == TargetPlayer) {
			anchor = t
			n++
		}
	}
	if n != 1 || ref.Kind != TargetCard {
		return false
	}
	z := g.findCardZoneLocked(ref.ID)
	if z == nil {
		return false
	}
	c := g.findCardByIDLocked(ref.ID)
	if c == nil {
		return false
	}
	switch r.Kind {
	case TargetRolledTypeRandomOpponent:
		// S10-09: Power Struggle's rolled type and opponent.
		return g.rolledRelationAdmitsLocked(r, anchor, z, c)
	case TargetInControllersGraveyard:
		a := findBattlefieldCard(g, anchor.ID)
		return anchor.Kind == TargetCard && a != nil && z.Kind == ZoneGraveyard && z.Owner == a.Controller
	case TargetAttachedTo:
		return anchor.Kind == TargetCard && findBattlefieldCard(g, anchor.ID) != nil && z.Kind == ZoneBattlefield && c.AttachedTo.ID == anchor.ID
	case TargetControlledBySameController:
		controller, ok := g.relationAnchorControllerLocked(anchor)
		return ok && z.Kind == ZoneBattlefield && c.Controller == controller
	case TargetInTargetPlayersGraveyard:
		return anchor.Kind == TargetPlayer && anchor.ID != uuid.Nil && z.Kind == ZoneGraveyard && z.Owner == anchor.ID
	case TargetControlledByOpponentOfPlayer:
		return anchor.Kind == TargetPlayer && anchor.ID != uuid.Nil && z.Kind == ZoneBattlefield &&
			g.IsOpponent(anchor.ID, c.Controller)
	case TargetControlledByTargetPlayer:
		return anchor.Kind == TargetPlayer && anchor.ID != uuid.Nil && z.Kind == ZoneBattlefield &&
			c.Controller == anchor.ID
	case TargetManaValueNoGreater:
		if anchor.Kind != TargetCard || z.Kind != ZoneBattlefield {
			return false
		}
		a := g.findCardByIDLocked(anchor.ID)
		return a != nil && c.ManaValue() <= a.ManaValue()
	case TargetPowerNoGreater:
		if anchor.Kind != TargetCard || z.Kind != ZoneBattlefield {
			return false
		}
		a := g.findCardByIDLocked(anchor.ID)
		return a != nil && c.Effective().Power <= a.Effective().Power
	case TargetSharesCardType:
		a := findBattlefieldCard(g, anchor.ID)
		return anchor.Kind == TargetCard && a != nil && z.Kind == ZoneBattlefield &&
			len(SharedCardTypes([]Card{*a, *c})) > 0
	case TargetSharesArtifactOrCreatureType:
		a := findBattlefieldCard(g, anchor.ID)
		return anchor.Kind == TargetCard && a != nil && z.Kind == ZoneBattlefield &&
			((a.HasCardType("Artifact") && c.HasCardType("Artifact")) || (a.HasCardType("Creature") && c.HasCardType("Creature")))
	case TargetBlockedThisTurnByTarget:
		if anchor.Kind != TargetCard || z.Kind != ZoneBattlefield {
			return false
		}
		a := findBattlefieldCard(g, anchor.ID)
		if a == nil {
			return false
		}
		for _, b := range g.TurnTally.CombatBlocks {
			if b.Blocker == (ObjectRef{ID: a.InstanceID, Epoch: a.ObjectEpoch}) &&
				b.Attacker == (ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch}) {
				return true
			}
		}
		return false
	case TargetSharesArtifactCreatureOrLandType:
		a := findBattlefieldCard(g, anchor.ID)
		if anchor.Kind != TargetCard || a == nil || z.Kind != ZoneBattlefield {
			return false
		}
		for _, ty := range []string{"Artifact", "Creature", "Land"} {
			if a.HasCardType(ty) && c.HasCardType(ty) {
				return true
			}
		}
		return false
	case TargetControlledByDefendingPlayerOfTarget:
		a := findBattlefieldCard(g, anchor.ID)
		if anchor.Kind != TargetCard || a == nil || z.Kind != ZoneBattlefield {
			return false
		}
		defender := g.DefendingPlayerForAttackerForEffect(a.InstanceID)
		return defender != uuid.Nil && c.Controller == defender
	case TargetControlledByPlayerTargetDamagedThisCombat:
		if anchor.Kind != TargetCard || z.Kind != ZoneBattlefield {
			return false
		}
		return slices.Contains(g.PlayersDealtCombatDamageThisCombatForEffect(anchor.ID), c.Controller)
	case TargetSharesPermanentType:
		a := findBattlefieldCard(g, anchor.ID)
		return anchor.Kind == TargetCard && a != nil && z.Kind == ZoneBattlefield && sharePermanentType(a, c)
	case TargetCardSharesCreatureType:
		if anchor.Kind != TargetCard {
			return false
		}
		a := g.findCardByIDLocked(anchor.ID)
		return a != nil && SharesCreatureType(a, c)
	case TargetSharesCreatureType, TargetSharesNoCreatureType:
		if anchor.Kind != TargetCard || z.Kind != ZoneBattlefield {
			return false
		}
		want := r.Kind == TargetSharesCreatureType
		if a := findBattlefieldCard(g, anchor.ID); a != nil {
			return SharesCreatureType(a, c) == want
		}
		info, ok := g.LastKnownPermanentForEffect(anchor.ID)
		if !ok {
			return false
		}
		last := info.Characteristic
		return SharesCreatureType(&Card{effective: &last}, c) == want
	}
	return false
}

// relationAnchorControllerLocked is "that player" for a relation whose
// anchor is a permanent: its controller now while it is on the
// battlefield, and otherwise the controller it last had there this turn
// (CR 608.2h). An anchor that is still on the battlefield but illegal
// (it gained hexproof, or changed controller) answers with its current
// controller, since it is still in the zone the effect expects. A card
// that never left the battlefield this turn and is not on it answers
// nothing.
//
// An anchor that is a PLAYER is "that player" itself: Ravager of the
// Fells' "target opponent or planeswalker and up to one target creature
// that player or that planeswalker's controller controls" (#4071).
func (g *Game) relationAnchorControllerLocked(anchor TargetRef) (uuid.UUID, bool) {
	if anchor.Kind == TargetPlayer {
		return anchor.ID, anchor.ID != uuid.Nil
	}
	if anchor.Kind != TargetCard {
		return uuid.Nil, false
	}
	if a := findBattlefieldCard(g, anchor.ID); a != nil {
		return a.Controller, true
	}
	if info, ok := g.LastKnownPermanentForEffect(anchor.ID); ok {
		return info.Controller, true
	}
	return uuid.Nil, false
}

// LegalTargetsForClauseForEffect narrows the ordinary candidate set by the
// picks already made. It is shared by trigger prompts and the bot enumerator.
func (g *Game) LegalTargetsForClauseForEffect(src TargetSource, step AnnouncedClause, targets []TargetRef) LegalTargets {
	lt := g.legalTargetsLocked(src, &step.Clause)
	lt = withoutPicked(lt, targets, step.Clause.Distinct)
	if step.Clause.Relation == nil {
		return lt
	}
	out := LegalTargets{}
	for _, id := range lt.Players {
		ref := TargetRef{Kind: TargetPlayer, ID: id, Mode: step.Mode, Slot: step.Slot}
		if g.TargetRelationMatchesForEffect(&step.Clause, ref, targets) {
			out.Players = append(out.Players, id)
		}
	}
	for _, id := range lt.Cards {
		ref := TargetRef{Kind: TargetCard, ID: id, Mode: step.Mode, Slot: step.Slot}
		if g.TargetRelationMatchesForEffect(&step.Clause, ref, targets) {
			out.Cards = append(out.Cards, id)
		}
	}
	return out
}

// LegalTargetsForAnnouncedClauseForEffect also omits an earlier pick
// that cannot fill a required dependent clause. This prevents a picker
// from offering the first half of an impossible announcement.
func (g *Game) LegalTargetsForAnnouncedClauseForEffect(src TargetSource, steps []AnnouncedClause, index int, targets []TargetRef) LegalTargets {
	step := steps[index]
	lt := g.legalTargetsLocked(src, &step.Clause)
	hasDependent := false
	for _, later := range steps[index+1:] {
		if r := later.Clause.Relation; r != nil && later.Mode == step.Mode && r.Slot == step.Slot && later.Clause.Min > 0 {
			hasDependent = true
			break
		}
	}
	if step.Clause.Relation != nil && targets != nil {
		lt = g.LegalTargetsForClauseForEffect(src, step, targets)
	}
	if !hasDependent {
		return lt
	}
	fits := func(id uuid.UUID, kind TargetRefKind) bool {
		picks := append(append([]TargetRef(nil), targets...), TargetRef{Kind: kind, ID: id, Mode: step.Mode, Slot: step.Slot})
		for _, later := range steps[index+1:] {
			if r := later.Clause.Relation; r != nil && later.Mode == step.Mode && r.Slot == step.Slot && later.Clause.Min > 0 {
				candidates := g.LegalTargetsForClauseForEffect(src, later, picks)
				if g.fillableCountLocked(&later.Clause, candidates) < later.Clause.Min {
					return false
				}
			}
		}
		return true
	}
	out := LegalTargets{}
	for _, id := range lt.Players {
		if fits(id, TargetPlayer) {
			out.Players = append(out.Players, id)
		}
	}
	for _, id := range lt.Cards {
		if fits(id, TargetCard) {
			out.Cards = append(out.Cards, id)
		}
	}
	return out
}

// TargetRelationPairsForEffect projects the relationship without teaching
// clients Magic rules: anchor id -> compatible candidate ids. Public zones
// only; the target clause still decides which objects may be offered.
func (g *Game) TargetRelationPairsForEffect(src TargetSource, spec *TargetSpec, slot int) map[uuid.UUID][]uuid.UUID {
	c := spec.Clause(slot)
	if c == nil || c.Relation == nil {
		return nil
	}
	a := spec.Clause(c.Relation.Slot)
	if a == nil {
		return nil
	}
	anchors := g.legalTargetsLocked(src, a)
	out := make(map[uuid.UUID][]uuid.UUID)
	add := func(id uuid.UUID, kind TargetRefKind) {
		picks := []TargetRef{{Kind: kind, ID: id, Slot: c.Relation.Slot}}
		lt := g.LegalTargetsForClauseForEffect(src, AnnouncedClause{Slot: slot, Clause: *c}, picks)
		out[id] = append(append([]uuid.UUID{}, lt.Players...), lt.Cards...)
	}
	for _, id := range anchors.Players {
		add(id, TargetPlayer)
	}
	for _, id := range anchors.Cards {
		add(id, TargetCard)
	}
	return out
}
