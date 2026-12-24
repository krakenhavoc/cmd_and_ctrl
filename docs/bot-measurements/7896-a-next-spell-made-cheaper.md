# A next spell made cheaper: Kaza unlocks the cast (#7896, S75)

**The cause.** Kaza, Roil Chaser's "{T}: The next instant or sorcery spell you
cast this turn costs {X} less to cast, where X is the number of Wizards you
control" declared only that it answers (`value`), so it kept the flat
`ActivateBase`, less its tapped creature. The move list offers only the spells
the open mana pays for now, so a spell the reduction would make castable was
never on offer, and nothing priced the tap as the step that unlocks it. #6903
and #7614 taught the turn plan a static reduction; a one-shot activated one was
still invisible.

judged60's `judged-53bb5a74-495-s2` (seed 8060107, table T1, round 4, the Stella
Lee seat): two Mountains open, Kaza untapped (it has haste) and Embrace the
Unknown ({2}{R}) in hand. Tapping Kaza makes Embrace {1}{R}, the turn's second
spell. The bot equipped Winged Boots onto Stella Lee (+0.90) and passed.

**The change.**

- Kaza's row declares `NextSpellReducesPer: "Wizard"` and
  `NextSpellReducesInstantSorcery` (`next_spell_reduces_per`,
  `next_spell_reduces_instant_sorcery` on the wire). `NextSpellReduces` is a
  fixed amount for a row that takes off a number. All three are refused off an
  activated row of the controller's own, and the third without one of the first
  two. `legal`'s `outlastsTurn` treats the row as it treats `next_spell_for_life`.
- `Config.PriceNextSpellReductions` (`next_spell_cheaper.go`), modelled on
  #6665's `next_spell_life.go`: the row is worth the best card in hand that the
  bot can cast in this window only with the reduction (generic mana only,
  CR 118.7a; payable with the mana open after the row; an instant or sorcery
  when the row says so; a sorcery only at sorcery speed). The card is counted
  whole (`nextSpellCheaperShare`): without the row it is not cast this turn at
  all, and the tapped creature is charged as any is. With no such card the row
  is below passing, so Kaza is not tapped for nothing.

`BaselineConfig()` turns it off; `heuristic-without:PriceNextSpellReductions`
seats today's heuristic without it. `heuristic/next_spell_cheaper_test.go`: the
tap is taken with Embrace in hand and two Mountains, and not with Shock (already
payable), a four-mana sorcery (past one Wizard's {1}), a three-mana creature, or
a sorcery on an opponent's end step. With the switch off the bot passes.

**In the suite.** The window replays exactly on develop `bb5e82b69` (seed
8060107, T1 of judged60, lockstep, rotation, turn budget 60, the dump with its
`reversible_card` printings flattened and its art-series rows dropped): seat 2,
window 495, the Boots equip at +0.90. It is in the suite as
`judged-72fab4cc-495-s2` (the replay's game id). Its frozen view predates
Kaza's declaration, so as captured it is a known miss
(`known-misses/judged-72fab4cc-495-s2.txt`);
`suite/issue7896_test.go` stamps the row as the server sends it now and the
bot taps Kaza, and with the switch off it equips the Boots again.

## Measured

All games on develop `5bcac2861` and the branch on it, lockstep, rotation,
`--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, cards from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened. Head
to head: two chairs with the switch, two without, both seatings, 16 deals per
table. Kaza is in otc-quick-draw.

| table (decks by chair) | seeds | switch on won | share | Wilson 95% | deal pairs (on both / off both / split) |
|---|---|---:|---:|---|---|
| dsc-miracle-worker, m3c-creative-energy, lcc-ahoy-mateys, otc-quick-draw (judged60's T1) | 7896100–115 | 16 / 32 | 50.0% | 33.6–66.4 | 0 / 0 / 16 |
| blc-animated-army, mkc-deep-clue-sea, otc-quick-draw, dsc-jump-scare (judged60's T4) | 7896400–415 | 17 / 32 | 53.1% | 36.4–69.1 | 1 / 0 / 15 |
| **all** | | **33 / 64** | **51.6%** | **39.6–63.4** | **1 / 0 / 31** |

0 stalls. Kaza was cast in 9 games in each seating (34 offers, 9 casts, the
same on both sides). Its tap was taken 3 times in 769 offers with the switch
and 5 times in 703 without: the switch takes it only for a cast, and no longer
at `ActivateBase` for nothing.

`boteval strength --seeds 4 --parallel 1` (curated) against the pin: develop and
the branch are identical, 15 / 24 decided (62.5%, 42.7–78.8), Elo +89, pairs
7 / 5, 0 stalls. The suite is 2400 / 2752 on the branch (pin 821), the new
position its one known miss more, and 0 new misses.

**Kept** because it removes a clearly wrong decision (the judged window, and
the unit test), with no change in the head to head or the suite. Kaza is one
card in one precon, so 64 games are far too few to see a win-rate change.
