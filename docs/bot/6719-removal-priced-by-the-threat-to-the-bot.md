# Removal priced by the threat to the bot (#6719, #6660, S75)

A removal pick is priced at the permanent it takes, times
`RemovalConfidence`, times `LeaderBoost` (1.5) when the pick's controller
leads. That leader was `Weights.Threat`'s, the seat to point damage at,
which counts the life a seat has lost, so a hurt seat's small board could
outrank the engine of the seat that goes on to win (#6719, 14 decisive
lost games in each of rounds 9 and 11). And #2679's cap priced an opposing
commander at its tax and one turn of its body even when its next hit was
the bot's 21st point of commander damage (#6660). With
`Config.RemovalByThreat` (on, `removal_threat.go`):

- `LeaderBoost` on a removal pick goes to the table threat model's leader
  (`table_threat.go`): the opponent closest to winning, by its board, its
  hand, the power and evasion it swings with and the commander damage it
  has dealt. `Weights.Threat` still picks where damage goes.
- An opposing commander whose next hit kills the bot by commander damage
  (what it has dealt the bot plus its combat power reaching the table's
  limit, 21 by CR 903.10a, checked by CR 704.6c) loses the cap and is
  worth at least `LethalClockFloor` (10, about Sheoldred).

`BaselineConfig()` turns it off; `heuristic-noremovalthreat` seats today's
heuristic without it. The measurement is in
[the measurement](../bot-measurements/6719-removal-priced-by-the-threat-to-the-bot.md).

**The commander that makes its seat's swing lethal (#6660).** With
`Config.CommanderSwingLethal` (on) an opposing commander also loses the
cap, and is worth at least `LethalClockFloor`, when its controller's next
all-in swing at the bot kills it by life with the commander and not
without (`commanderMakesSwingLethal`). The swing is every creature that
seat controls (no defender) against every creature the bot controls as a
blocker, through `crackBackPower`, plus the seat's declared "whenever you
attack" creature tokens as 1/1s (`attackTokensOf`, #6723's seam read from
the other side; the commander's own leave with her). In
`judged-c3ad5edc-1189-s2` the bot, on 32 with three blockers, cast
Verdurous Gearhulk while the last opponent's 19/4 Adeline stood beside
fifteen Humans: 29 goes through without her, 32 with her and her Human,
so Bite Down kills her now. The margin there is the one token, and the
pin also kills her. `BaselineConfig()` turns it off;
`heuristic-noswinglethal` seats today's heuristic without it.

**The commander her seat grows into lethal (#7546).** With
`Config.CommanderReadsTeamGrowth` (on, `team_growth_lethal.go`) the
"next hit is lethal" read adds, to an opposing commander's power, the
best growth its controller's own activated team rows can pay for on its
next turn: a declared `team_counters` (narrowed by `team_subtype`) or a
`team_pump`'s power (narrowed by its subtype and minimum-power fields; a
per-creature pump is left out), times how many times the seat's mana
sources, tapped or not, pay the row's mana. A row that taps or
sacrifices its source counts once, and a row with X or no mana is left
out. Other costs aren't on the wire (Olivia's two Treasures), so the
count errs toward lethal, as `crackBackPower` does. In deal 7605006
Olivia, Opulent Outlaw had dealt heuristic0 10 commander damage as a 7/7
flier beside five Treasures. Three activations made her 13/13 and killed
the bot from 22 life, while its removal went elsewhere.
`BaselineConfig()` turns it off; `heuristic-noteamgrowth` seats today's
heuristic without it.

**A runaway leader (#7213).** `LeaderBoost` was all or nothing: 1.5
for a leader 3% ahead and the same 1.5 for golgari-reanimator at 103
against the other seat's 28 (`882969c9-2515`, 190605 W1 T13), whose
Sheoldred stayed while Generous Gift went at a Nighthawk. With
`Config.GradeLeaderBoost` (on, `gradedLeaderBoost`) the leader's removal
boost follows its Score over the second opponent's: from
`LeaderRunawayRatio` (2) it climbs to `LeaderBoostMax` (2), reached at
twice that ratio; below it the leader keeps 1.5, and a duel keeps 1.5.
`LeaderTieRatio` would also take the boost toward 1 for a near-tied
leader; it ships at 1 (off), because it lost
`judged-7ddfb4db-1436-s1` (Kaervek's 3 at Veyran, whose seat leads by
1%). `BaselineConfig()` turns it off; `heuristic-flatleaderboost` seats
today's heuristic without it. At a Two-Headed Giant table,
`Config.TeamDuelBoost` (#9871) gives both opposing players the duel's 1.5
instead: they share one life ([the teammate](8521-the-teammate.md)).

**A lord's anthem (#7214).** A lord's static anthem was a label, so
removal priced Chief of the Foundry as its 2/3 body and each Thopter it
pumps at 2/2, and Lightning Bolt went at a Thopter. The view now lists
each declared anthem with the creatures it reaches (`CardView.anthems`,
[ADR 0242](../decisions/0242-what-a-lords-anthem-reaches.md)). With
`Config.PriceLordAnthems` (on, `lord_anthem.go`) removal at an opposing
permanent adds what each creature its anthems reach, other than itself,
loses: its value less its value without the pump, or all of it when the
pump keeps it alive, in both the removal price and a declared damage
pick's kill (Lightning Bolt). A creature of the bot's own under the anthem
counts against. `BaselineConfig()` turns it off; `heuristic-nolordanthems` seats
today's heuristic without it.

**The near-tie half, and Kaervek's damage (#7213).** That loss was not
the boost's: Kaervek the Merciless's trigger declared no damage, so its
pick took the generic target price, which prices every creature as
removed. Orzhov Advokist's 3 was worth 3.02 at Selvala (2/4), 2.32 at
Kynaios and Tiro (3/7) and 1.84 at Sai (1/4), none of which it kills,
beside 3.12 at Veyran (2/2), and only the 1.5 kept Veyran first. The
trigger now declares `TargetPurpose.DamageIsCastMV` (wire
`damage_is_cast_mv`), and with `Config.PriceCastMVDamage`
(`cast_mv_damage.go`) its entry is priced as damage of the newest stack
spell's mana value, so only Veyran is worth anything to it. With the
damage read, `judged-c43c79b5-1427-s0` sent the 3 at Bello, whose next
hit would take the bot's last 2 life, though Goblin Matron on the stack
under Purphoros kills the bot first; `Config.EnterDoomSkipsClock` drops
the commander floor (`commanderLethalNext`) while an opponent's creature
spell on the stack sets off creature-enter damage of at least the bot's
life. `LeaderTieRatio` now ships at 1.1: a leader less than 10% ahead of
the second opponent gets a boost between 1 and 1.5 by its lead.
`BaselineConfig()` turns the two switches off; `heuristic-castmvflat`
seats today's heuristic with all three off, `heuristic-notieboost` with
only the tie half off.
