# Attacks into Aurelia's trigger (#6922, S75)

Aurelia, the Law Above's rows now declare `fires: player_attacks` with
`attackers_at_least` 3 and 5 (ADR 0241's amendment of 2026-12-18), and
with `AttackPunishers` the attacker that reaches an opponent's threshold
is priced by the firing (`attack_punisher.go`).
`judged-1db57769-1231-s3` is B-13026-sw R7 replayed: at 2 life with four
attackers declared, the bot now passes instead of sending a fifth into
Aurelia's 3 damage.

Head to head on table B, `heuristic` against `heuristic-noattackpunishers`,
seeds 13000–13047, both seatings: 51 / 45 (53.1%, 43.2–62.8), Elo +22
(−47 to +91); same policy won both seatings in 3 deals, all for the
change.

**The kill under the threshold** (`PunisherKill`, done-when item 2).
`TestKillUnderAureliasThreshold` (`attack_punisher_kill_test.go`) plays
the declarations one at a time: a seat on 9 with a 2/2 blocker and a
tapped Aurelia, the bot with a 1/1 and four 3/3s. The four 3/3s go and
the 1/1 stays home; with the switch off the 1/1 went first, the fifth
attacker set off Aurelia, and her 3 life left the seat alive on 2.
Head to head on table B, `heuristic` against
`heuristic-nopunisherkill`, seeds 13000–13023, both seatings: 24 / 24
(50.0%, 36.4–63.6), every deal split, so the rule did not fire in those
games; it ships for the decision it corrects.
