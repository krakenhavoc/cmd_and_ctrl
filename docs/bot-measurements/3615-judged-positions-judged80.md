# Judged positions, judged80 (#3615, S75)

judged77's method on develop `7ee3a663d` (roll-up 92, #8257, #8262 and
#8276). 24 all-heuristic four-seat games on 3 new lineups of four precons,
each from four different Commander sets, at seeds judged77–79 did not use.
Table *t* (1–3) played 8 games at seeds 8080000 + 100·*t* + *g*, *g* = 0–7
(`--rotate --lockstep --block-grace 0 --decision-log --decision-log-mode all
--oracle-text`, turn budget 40, `GOMAXPROCS=1`). Decks come from the
`work/s82-cards` dump, with its 35 `reversible_card` printings flattened to
their front face and its 2,411 art-series rows dropped. Develop refuses every
deck that declares a Room or a split card by its whole name (#8271), so the
binary for T1 and T2 carried `feat/bot-r11-bot127-2`'s one commit
(`381118d7c`, deck loading only). There were 0 stalls and 0 draws. Several
games hit the decision log's 256 MiB cap, so their last windows were not in
the pool.

| table | decks |
|---|---|
| T1 | dsc-endless-punishment, otc-desert-bloom, lcc-ahoy-mateys, mkc-blame-game |
| T2 | m3c-creative-energy, dsc-miracle-worker, blc-squirreled-away, otc-grand-larceny |
| T3 | lcc-veloci-ramp-tor, mkc-revenant-recon, m3c-eldrazi-incursion, blc-family-matters |

**The sample.** judged46's weights and quota, drawn with
`random.Random(8080022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). A window qualifies
with two or more distinct non-mana moves. The weights are ×4 for a seat
that lost, ×3 for rounds 4–10 and ×1.5 for three or more non-mana moves,
with at most one window per game and kind. Mulligans, trigger orders and
commander-zone returns are left out.

**The judging.** Three blind passes, one per table. Each sheet held the
board, the seat's hand, the graveyards, commander damage, the stack, the
last 30 log lines, the moves without mana taps, and the Oracle text of every
card in view. It did not show the bot's pick. Each disagreement was then
reviewed against the rest of the game's log.

- **Result:** 21 clear windows, 23 arguable and 4 trivial. **2 misses:
  4.2% of all windows (Wilson 1.2–14.0). The bot agreed on 19 of 21 clear
  windows (90.5%, 71.1–97.3).**
- **The review** changed five blind calls:
  - `T1-01` (seed 8080104, round 10) → arguable. The judge wanted Ayara
    back from the graveyard over Professional Face-Breaker. A wipe had
    just cleared every board, so the Face-Breaker's menace and Treasures
    connect next turn as surely as Ayara's drains.
  - `T2-01` (seed 8080200, round 6) → agreement. The judge wanted the
    storm copy on the Saproling unless the original Grapeshot already
    targeted it, and it did, so the copy at a face was right.
  - `T2-10` (seed 8080203, round 9) → arguable. The judge wanted Phyrexian
    Metamorph from exile, but after its 2 life it still costs {3}, and the
    seat had two Islands open.
  - `T2-12` (seed 8080207, round 6) → arguable. The judge wanted no blocks
    at 37 life. The double block of Void Attendant and Thieving Skydiver
    kills the 8/4 Overclocked Electromancer, which grows every turn.
  - `T3-14` (seed 8080304, round 5) → arguable. Pantlaza attacked the seat
    with an untapped Summon: Yojimbo (5/5, 1 damage marked), which could
    trade with it, under the attack focus. The other two seats' blockers
    could not kill it. No block came.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-3237fc59-1264-s1` (`T3-08`) | cast | 8080303, T3, round 7 (m3c-eldrazi-incursion) | #8288 (new, fixed on `-1`) |
| `T2-07` | cast | 8080207, T2, round 6 (otc-grand-larceny) | #8253 (filed by data93, fix queued on `feat/bot-r11-data93-1`) |

- **#8288:** eight mana and a land drop, with Ugin, the Ineffable, Thran
  Dynamo and Deepfathom Skulker in hand. The plan cast Dynamo, then Ugin,
  and the land after, leaving 2 mana with Skulker uncast. Ugin first
  makes Dynamo {2} and Skulker {3}, so all three fit. Ugin's discount was
  undeclared because `game.SpellDiscount` could not say "colorless".
- **#8253:** Fallen Shinobi's hit exiled an opponent's Swords to
  Plowshares, free to cast until end of turn. The bot held it "for an
  opponent's turn" (+8.71, at a 9/11 Hazel with 9 commander damage dealt)
  through four windows and lost it. data93's branch is queued for it.

**Off the sample.** The scan covered every card offered 10 or more times
and never used.
- **Multani, Yavimaya's Avatar** (16 offers in 3 games, 0 casts, every one
  priced +2.31 as a 0/0): #8292 (new, fixed on `-2`).
- **Situational, no clear miss:** Temple Bell, Enhanced Surveillance,
  Tocasia's Dig Site, Professional Face-Breaker's impulse (priced at
  nothing without two open mana or a land drop, #7146), Demon of Fate's
  Design's and Sai's sacrifices, Chatterfang's, Cactus Preserve, Wingmantle
  Chaplain (a 0/3 defender and one Bird, +1.68, always behind a better
  cast), Insatiable Frugivore's pump, Boros Reckoner, Glass-Cast Heart.
- **Already filed:** Rolling Hamsphere's crew (#8240, queued on
  `feat/bot-r11-judged77-1`), Polluted Cistern // Dim Oubliette (#8251),
  Mimic Vat (#8194).

**In the suite.** judged80 adds 4 `judged` positions on `-1`:
- The #8288 position `judged-3237fc59-1264-s1`, now passing. It comes from
  seed 8080303 replayed with Ugin's discount declared. The replay is the
  same game move for move up to that window, and seeds 8080300–302 replay
  identically.
- Three agreements:
  - `judged-74f57dca-1612-s2` (T1-12): Otherworldly Escort blocks
    Persistent Constrictor, whose -1/-1 counter stops persist.
  - `judged-9339093d-1999-s1` (T2-05): two Foods Bane of Progress is about
    to destroy go to Savvy Hunter for a card.
  - `judged-ec2ae0ec-1514-s0` (T3-02): Bronzebeak Foragers exiles Twilight
    Prophet, not a mana rock.

## The fix on `-1`: #8288

`game.SpellDiscount` gains an additive `Colorless` part (a spell with no
colour matches, devoid included), on the wire as `discounts.colorless`.
Ugin, the Ineffable declares `{Amount: 2, Colorless: true}` and Herald of
Kozilek `{Amount: 1, Colorless: true}`, so #7614's `PlanCostCuts` can put
them first in a set they make affordable. It That Heralds the End's
"mana value 7 or greater" needs a part the struct lacks, and Eye of Ugin is
a land, which the plan does not read as a reducer, so both stay undeclared.

| measurement | result |
|---|---|
| `judged-3237fc59-1264-s1` | the bot casts Ugin, then Thran Dynamo for {2}, then Deepfathom Skulker for {3}; with `PlanCostCuts` off it casts Dynamo first, as on develop (`suite/issue8288_test.go`). Ugin's row carries `discounts: {amount: 2, colorless: true}` on the wire (`protocol/spell_discount_view_test.go`) |
| replay of seed 8080303 | round 7: "plan: Ugin, the Ineffable → Vile Redeemer (+13.25)", then Thran Dynamo, Deepfathom Skulker and Ugin's −3 at Kykar. Develop cast Dynamo, Ugin and the −3, with Skulker left in hand |
| build against build, develop `7ee3a663d` vs the branch: T3's lineup at seeds 8288000–015; m3c-eldrazi-incursion, otc-most-wanted, blc-squirreled-away, lcc-explorers-of-the-deep at 8288100–115; `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1` | all 32 deals played the same game on both builds (m3c-eldrazi-incursion 6 / 32 on each, 18.8%, Wilson 8.9–35.3). 0 stalls. The fix never fired there |
| `boteval strength --seeds 4` (curated) against the pin `7f9090ce8b6f` | develop and the branch both 15 / 24 (62.5%, 42.7–78.8%), Elo +89, identical table by table and pair by pair. 0 stalls |
| strength suite | develop 2647 / 2856, 0 new misses, pin 871. The branch 2650 / 2860, pin 874: the 4 new positions pass. The report's one other miss, `judged-a227a22f-655-s1` (Arcane Bombardment), came while four other games ran on the box. It passes on both builds run alone and in `TestStrengthSuite`, and it has no colorless card |

## The fix on `-2`: #8292

A new `Purpose.SizeCounts` kind, `"land_and_graveyard_land"`: its
controller's lands plus the land cards in its graveyard, read by
`sizeCount` for #7653's `countedBody` (a cast) and #6699's returned cards.
Multani, Yavimaya's Avatar declares it. No other catalog card counts that
sum. There's no new `Config` switch: `PriceCountedBodies` already gates
the read, so it was measured build against build.

| measurement | result |
|---|---|
| `cast_size_graveyard_lands_test.go` | on four lands with two land cards in the graveyard, Multani is priced above a 5/5 for the same mana. With none it is a 4/4, below the 5/5. With `PriceCountedBodies` off it is a 0/0 |
| build against build, develop `7ee3a663d` (with `381118d7c`) vs the branch (with it too): T1's lineup at seeds 8292000–015; otc-desert-bloom, m3c-graveyard-overdrive, blc-peace-offering, lcc-blood-rites at 8292100–115; `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1` | otc-desert-bloom won 4 / 32 with it (12.5%, Wilson 5.0–28.1) and 2 / 32 without (6.3%, 1.7–20.1). 30 of 32 deals played the same game, and the branch's Desert Bloom won both deals that changed (8292002, 8292102). 0 stalls. Noise at this size |
| `boteval strength --seeds 4` against the pin | 15 / 24, Elo +89, identical to develop table by table and pair by pair (no curated deck holds Multani). 0 stalls |
| strength suite | 2647 / 2856, 0 new misses, pin 871: the same as develop |
