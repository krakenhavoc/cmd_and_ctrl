# A tutor prices a reanimation spell by the creature it returns (#8528, bot194)

`Config.TutorPricesReanimation` (`tutor_reanimation.go`). Off:
`heuristic-without:TutorPricesReanimation`. Entry:
[`../bot/8528-a-tutor-prices-a-reanimation-spell-by-its-target.md`](../bot/8528-a-tutor-prices-a-reanimation-spell-by-its-target.md).

All runs are on develop `2c55579e7` (roll-up 116), with the flattened
`work/s82-cards` dump (35 `reversible_card` printings flattened), lockstep, and
Go 1.27.5. `probe-karador` is a local Karador reanimator list, not committed:
Entomb, Buried Alive, Survival of the Fittest, Final Parting, Razaketh, Reanimate,
Animate Dead, Exhume, Necromancy, Persist, Victimize, Unburial Rites, Dread Return
and about 20 targets. No checked-in deck holds a tutor to hand beside a targeted
reanimation spell and a graveyard plan, so the windows come from it.

| measure | develop | branch |
|---|---|---|
| the window: seed 19400000 (`probe-karador, golgari-reanimator, m3c-graveyard-overdrive, mkc-revenant-recon`), turn 12, seat 0, Razaketh to hand, six creature cards in the graveyard | Grave Titan 14.49 (Dread Return 4.01, sixth) | **Dread Return 19.01**, Grave Titan 14.49 |
| seed 19400001, turn 9, seat 1, Razaketh to hand, five creature cards in the graveyard | Elesh Norn, Grand Cenobite 14.14 (Dread Return 4.01, seventh) | **Dread Return 19.01** |
| seed 19400002, turn 5, seat 2, Final Parting to hand, no creature card in the graveyard | Sheoldred, the Apocalypse 7.86 | the same |
| head to head, on vs off, both seatings, turn budget 40: `probe-karador, golgari-reanimator, m3c-graveyard-overdrive, mkc-revenant-recon`, seeds 19410000–023 | — | 24 / 48, 50.0% (Wilson 36.4–63.6) |
| the same, `probe-karador, golgari-reanimator, dsc-death-toll, mono-black-aristocrats`, seeds 19410000–023 | — | 25 / 48, 52.1% (Wilson 38.3–65.5) |
| both tables | — | **49 / 96, 51.0% (Wilson 41.2–60.8), Elo +7**. Pairs: on won both seatings 2, off won both 1, split 45, drawn 0. 0 stalls |
| `boteval strength --seeds 8 --seed 19420000` against the pin `7f9090ce8b6f` (curated) | 33 / 48, 68.8% (54.7–80.1), Elo +137; pairs 11 (10 / 1), split 13 | **the same, game by game (48 of 48)** |
| strength suite | 2731 / 2928 | 2731 / 2928, 0 new misses |

**Why it is kept.** A tutor to hand that can see a reanimation spell, with a
graveyard full of targets, is rare: it fires on a few picks a game in a
reanimator deck and never elsewhere. So the games are noise, as expected. The fix
removes a clearly wrong pick, a six-mana creature to hard-cast over a four-mana
spell that returns a better one now. It regresses nothing in the games or the
suite.

**What the games can't show.** Whether the price should read the target's
`returnedPermanentValue` (what it does when it lands, #8158) rather than its
keep value in hand. The first version did, and priced Dread Return at 53.16
against Grave Titan's 14.49, a scale no other tutor candidate is on. The keep
value puts both on one scale, and the reanimation still wins.
