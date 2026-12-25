# Protection is evasion (#6723, S75)

`Config.ProtectionEvasion` (`protection_evasion.go`). A creature with
protection from a colour can't be blocked by creatures of that colour
(CR 702.16f), but `couldBlock`, which the attack and kill checks ask for
the defender's blockers, read protection only as damage prevention. With
the switch on it leaves those blockers out; a grant of protection from
the colour of the bot's choice (Mother of Runes) is priced, against each
seat, with the colour every blocker there shares, in the
declare-attackers step too; a grant that opens an all-in kill there is
activated before the attack is chosen (`protectionOpensKill`), and when
it resolves the colour that opens the kill is named first
(`protectionKillColor`). The kill counts what the attack adds: Adeline,
Resplendent Cathar declares `power_counts_creatures`, so the Humans she
makes as she attacks grow her (`grownByAttackTokens`). In
`judged-8807cd3a-1321-s2` protection from green makes her unblockable at
the all-green seat she has dealt 8 commander damage to, and her 14 power
is lethal. `BaselineConfig()` turns it off;
`heuristic-noprotectionevasion` seats today's heuristic without it.

`Config.ProtectionReadsCombat` (`protection_combat_color.go`, #7641) names
the colour when no colour opens a kill and the protected creature is
attacking or blocking. It reads the opponent being fought: an item on the
stack aimed at that creature or combat damage that would kill it, then the
creatures that could still block it (or that it is in combat with), then
the open mana that could pay for removal, another opponent's at half and
an empty hand's at almost nothing. The colours that seat has shown break a
tie. Before it the biggest opposing permanent anywhere named the colour:
Mother of Runes on Adeline, attacking a mono-green seat with Forests open,
named blue for another player's tapped 6/6 (`judged-e073b258-1246-s1`). A
creature out of combat, and Story Circle, keep that rule.
`heuristic-without:ProtectionReadsCombat` turns it off; `BaselineConfig()`
leaves it off.

Edgar Markov's attack trigger now declares a self-attack `team_pump`
{+1/+1} with `team_pump_subtype` `Vampire` (#6723), which
`attackPumped` reads for the bot's own swing (#6724) and the crack-back
alike: the all-in at the tapped-out seat on 28 in
`judged-2470760f-1356-s2` is lethal with it.
