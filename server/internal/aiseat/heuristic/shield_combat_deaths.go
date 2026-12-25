package heuristic

// shield_combat_deaths.go — #8204: a side-wide indestructible shield saves
// the bot's creatures that combat damage would kill.
//
// shieldSave (#6596) priced a shield spell by the creatures a stack item
// would remove and, for a `prevent` shield, by the combat damage coming at
// the bot. After blockers are declared the stack is empty, so Flawless
// Maneuver and Heroic Intervention were worth nothing there, and in
// bot119's 32 audit games the bot passed with a free Flawless Maneuver
// while Adeline and four Humans died blocking (seed 11900107 round 8), and
// with Heroic Intervention while Goreclaw died attacking into three Humans
// and Linvala (11900305 round 7).
//
// With Config.ShieldSavesCombatDeaths, once blockers are declared (the
// declare blockers and first-strike damage steps, the stack empty, on
// either player's turn), a shield that declares `survive` (indestructible,
// CR 702.12b) is worth, beside what shieldSave already counts, the value
// of each of the bot's creatures in combat that the combat damage there
// kills: combatDeath's reading, the one #6637's combatGrantSave prices a
// targeted grant's save with. shieldCastValue still charges the card.
// Left as they were: a shield that only declares `protect` (hexproof stops
// no combat damage), and one that also declares `prevent`, such as
// Teferi's Protection, whose combat price is already the damage at the bot
// (combatDamageSave) and which is the broader card to keep for the threat
// only it answers (#8047's breadth tie-break): holdup_test.go's 2/2 Bear
// blocking an Ogre is not worth it.

// shieldCombatDeaths is the value of the bot's creatures that the combat
// damage after blocks would kill, under Config.ShieldSavesCombatDeaths.
func (p *Policy) shieldCombatDeaths(st *state) float64 {
	if !p.cfg.ShieldSavesCombatDeaths || len(st.view.StackItems) > 0 {
		return 0
	}
	switch st.step {
	case "declare_blockers", "first_strike_damage":
	default:
		return 0
	}
	saved := 0.0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		if _, _, dies := combatDeath(st, c); dies {
			saved += st.permanentValue(c)
		}
	}
	return saved
}
