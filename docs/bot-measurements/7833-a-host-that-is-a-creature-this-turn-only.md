# A host that is a creature this turn only (#7833)

`Config.AttachHostsLastTheTurn` (`attach_host.go`, `equip_move.go`; off =
`heuristic-without:AttachHostsLastTheTurn`). The engine names a permanent that
is a creature only until the current turn ends in
`CardView.creature_this_turn_only` (`game.CreatureOnlyThisTurnForEffect`): a
resolved effect that adds the Creature type until end of turn, or a layer-4
static that declares `StaticAbility.OnlyDuringControllersTurn` (Bello, Bard of
the Brambles; Gideon Blackblade; Kaito, Bane of Nightmares). Under
`PriceAttachHosts` such a host is priced by this turn's attack only, and a move
of an Equipment onto it from a creature that keeps the Equipment is idle.

The shape follows `temporary_keywords` (#7243): a bot-data field computed on
every read, battlefield only, cleared for a face-down card. It needed no ADR.

## Windows

judged58's `judged-33aa5414-1133-s3` (seed 8058301, round 7) is not a frozen
suite position, so it is rebuilt as a unit test
(`heuristic/attach_turn_creature_test.go`): Lightning Greaves go on Bello, not
on the Ghirapur Orrery it animates, and with the switch off the Orrery again.

Every logged window that offered an equip in bot61's 24 audit games (602
windows; #7864's and #7865's evidence), re-decided with the switch on and off:
8 change, all of them away from a this-turn-only host.

| game (seed), seat, turn | off | on |
|---|---|---|
| 7862002, seat 2, turn 9 | Blood token's Equip {2} moved off Bello onto Rolling Hamsphere (animated by Bello) | a Blood token's Equip {2} onto Bello |
| 7862001, seat 1, turn 11, postcombat | Basilisk Collar, Skullclamp and Swiftfoot Boots moved off Scion of Calamity onto the tapped token copy of Rolling Hamsphere (three windows) | pass, three times |
| 7862001, seat 1, turn 12 | Basilisk Collar and Swiftfoot Boots moved onto Echoing Assault, animated by Bello (four windows) | Collar on Wickerbough Elder, then on Scion of Calamity; Boots on Scion; Domri's +1 |

## Games

All-heuristic four-seat games, two seats with the switch and two without, then
the same deals with the seats swapped. Lockstep, rotation, `--block-grace 0`,
`GOMAXPROCS=1`, turn budget 40, develop `f3af525c1` (roll-up 66), cards from the
`work/s82-cards` dump. "Same" counts the deals with the same winning deck on
the same turn in both seatings.

| table | seeds | games | switch on won | 95% interval | pairs on / off / split | same |
|---|---|---:|---:|---|---|---:|
| judged58's T3: lcc-veloci-ramp-tor, otc-quick-draw, blc-animated-army, dsc-miracle-worker | 7833000–031 | 64 | 32 (50.0%) | 38.1–61.9% | 1 / 1 / 30 | 27 |
| blc-animated-army, boros-voltron, mkc-blame-game, otc-most-wanted | 7833100–131 | 64 | 32 (50.0%) | 38.1–61.9% | 0 / 0 / 32 | 31 |

0 stalls. Bello's animated permanents carry Equipment in few games, so the
games can't show a difference; the change removes a clearly wrong decision.

## Strength

`boteval strength --seeds 8` against the pin (`7f9090ce8b6f`), on develop
`f3af525c1` and on the branch: identical. Both are 31 / 48, 64.6% (50.4–76.6%),
Elo +104, pairs 11 / 4 / 9, and every game has the same winner on the same
turn. The suite is 2365 / 2754 on both.
