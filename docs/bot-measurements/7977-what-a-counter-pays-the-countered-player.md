# What a counter pays the countered player (#7977, S75)

Swan Song, Arcane Denial and An Offer You Can't Refuse now declare what they
hand the countered spell's controller, as their spell target's `returns`:
a 2/2 flying Bird, `draws` 2 and `treasures` 2. `Config.CounterPaysBack`
(`counter_pays_back.go`; off = `heuristic-without:CounterPaysBack`) takes
that payment off the counter's price.

| measurement | result |
|---|---|
| strength suite | 2503 / 2766 on the branch (on develop `c5efa0d51`), 0 new misses, pin 832 |
| head to head, switch on vs off, two seats each, rotated, each deal played in both seatings, turn budget 40, lockstep, `--block-grace 0`, bot74's table `azorius-counters, dimir-ninjas, jund-landfall, boros-voltron`, seeds 7420100–107 | 8 / 16, 50.0% (28.0–72.0), pairs 0 same / 8 split, 0 stalls |
| `boteval strength --seeds 4` vs the pin (curated) | 16 / 24 (66.7%, 46.7–82.0), Elo +120; pairs 5 current / 1 pinned same, 6 split; suite 2503 / 2766, exit 0 |

No game result changed, so no difference is detectable in games. The case
for the switch is the two logged windows, each now a unit test in
`counter_pays_back_test.go`:

- `TestSwanSongKeptOffABoltAtAHealthyFace`: bot74's 7400403 turn 11. Off,
  the bot spent Swan Song on a Lightning Bolt at its own face at 28 life,
  and gave the Bolt's caster a 2/2 flier.
- `TestArcaneDenialKeptOffAnEquipmentForAnEmptyHand`: bot74's 7400402 turn
  14. Off, the bot spent Arcane Denial on Hero's Blade and drew an
  empty-handed opponent two cards.

`TestSwanSongStillCountersAWipeOfTheBotsBoard` checks that a wipe of the
bot's board is still worth the Bird.
