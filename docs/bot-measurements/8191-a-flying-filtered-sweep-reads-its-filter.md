# A flying-filtered sweep reads its filter (#8191, bot115)

bot115 (#3615) played 32 all-heuristic four-seat precon games on develop
`7a1829317` (roll-up 88), seeds 11500000 + 100·t + g, an audit of
instant-speed play. **The `otc-desert-bloom` seat cast Heaven (Heaven //
Earth's instant, "X damage to each creature with flying") twice at an end
step with no flier on the battlefield:** seed 11500305, round 8, X=3 at 3
life ("cast wipe, leftover mana (+0.26)"), and seed 11500300, round 10,
X=1 ("cast wipe (+1.73)") at four Eldrazi Scions. Each time it threw away
the card and the mana.

**The cause.** Heaven declared `Sweep{creatures, damage, X, Partial}` and
nothing about flying. #8100 added `Sweep.OnlyKeyword` and declared it on 13
cards, but Heaven wasn't one of them, so `sweepShare` priced it as damage
to every creature with toughness X or less. The "without flying" side had
the same gap: `Sweep.SparesKeyword` exists, but only `attack_sweep.go` read
it, for a `defending_player` sweep (Scalding Salamander, #7499). So
Earthquake read as killing the fliers too.

**The change.**

- Catalog: `OnlyKeyword: "flying"` on 19 rows, Heaven and 18 more "each
  creature with flying" sweeps (Needle Storm, Gale Force, Cloudthresher,
  Thundermaw Hellkite, Tornado Elemental, Arashi's channel, and others).
  `SparesKeyword: "flying"` on 44 rows: Earth, Earthquake, Fault Line,
  Flamebreak, Rolling Temblor, Magmaquake and the rest. Rupture also gets
  the `Partial` it lacked. Firespout and Tropical Storm are left as they
  were, because neither filter describes their whole set.
- Heuristic: `Config.SweepSparesKeyword` (`only_keyword_sweep.go`; off is
  `heuristic-without:SweepSparesKeyword`) reads `SparesKeyword` on any
  sweep in `sweepShare` and `sweepRemoves`. A creature with the keyword is
  spared, and every other creature of the class is in the whole set.

| measurement | result |
|---|---|
| unit tests (`spares_keyword_sweep_test.go`) | Heaven at the end step before the bot's turn with four 1/1 Scions and no flier: pass. With #8100's `SweepOnlyKeyword` off: cast, as in the game. Guard: three 1/1 fliers, Heaven is cast. Earthquake X=2 prices an opposing 2/2 flier as an empty board, below off. A 2/2 without flying is priced whole, above off's Partial share |
| head to head, two `heuristic` vs two `heuristic-without:SweepSparesKeyword+SweepOnlyKeyword` (develop's reading of these decks), `otc-desert-bloom, dsc-miracle-worker, m3c-graveyard-overdrive, lcc-explorers-of-the-deep` (Heaven // Earth) seeds 11510000–015 and the mkc table (`mkc-blame-game` holds Thundermaw Hellkite) seeds 11520000–015, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`, branch catalog on both sides | on 32 / 64, 50.0% (Wilson 38.1–61.9%). Deals the same policy won in both seatings: on 2, off 2, 28 split. 0 stalls. Noise: only two of the affected cards are in any arena deck |
| `boteval strength --seeds 4` (curated, flattened `work/s82-cards` dump) against the pin `7f9090ce8b6f` | identical to develop `7a1829317` game for game (all 24 the same winner on the same turn): 16 / 24, 66.7% (46.7–82.0%), Elo +120, pairs 6 (current 5, pin 1) / 6 split, 0 stalls |
| strength suite | 2630 / 2848 on both (pin 864), 0 new misses |

Kept because it removes a clearly wrong decision, a wipe cast at nothing,
with no regression in games or the suite. The games can't show the
catalog half: only Heaven // Earth and Thundermaw Hellkite of the 63 rows
are in an arena deck.
