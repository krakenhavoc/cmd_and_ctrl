package game

// host_trigger.go — #7669: which of the equipped creature's combat events
// an Equipment's triggered row waits for. The row's Key says what the
// trigger does ("Sword of the Animist — search your library for a basic
// land"), never when, so the bot could not tell a trigger that needs its
// host to attack from one that needs it to connect.
//
// It is read off TriggeredAbility.Watches, as SacrificeOutlet is read off
// a cost, so no card declares it: a row of an Equipment that watches
// attacks alone, or damage alone, is the equipped creature's. The few that
// watch something else say so with NotHostTrigger, and
// TestEquipmentHostTriggersMatchThePrintedCard holds every mark to the
// printed text.

// HostTrigger is the event of the equipped creature an Equipment's
// triggered row waits for. The zero value is any other row.
type HostTrigger string

const (
	// HostAttacks: "whenever equipped creature attacks", with or without a
	// further condition ("attacks alone").
	HostAttacks HostTrigger = "attacks"
	// HostCombatDamage: "whenever equipped creature deals combat damage",
	// to a player on all but a few.
	HostCombatDamage HostTrigger = "combat_damage"
)

// hostTriggerOf is c's row t's HostTrigger.
func hostTriggerOf(c *Card, t *TriggeredAbility) HostTrigger {
	if t.NotHostTrigger || len(t.Watches) != 1 {
		return ""
	}
	var h HostTrigger
	switch t.Watches[0] {
	case EventAttack:
		h = HostAttacks
	case EventDealDamage:
		h = HostCombatDamage
	default:
		return ""
	}
	if !hasSubtype(c, "Equipment") {
		return ""
	}
	return h
}
