# Judged positions, judged81 (#3615, S75)

judged79's method on develop `f7b774095` (roll-up 94 and #8296); the
measurements below were played there, and both branches are rebased on
`d527200c3` (roll-up 95 and #8322), where their tests pass. 24
all-heuristic four-seat games on 3 new lineups of four precons, each from
four different Commander sets, with no deck on two tables. Table *t* (1–3)
played 8 games at seeds 8181000 + 100·*t* + *g*, *g* = 0–7 (`--rotate
--lockstep --block-grace 0 --decision-log --decision-log-mode all
--oracle-text`, turn budget 40, `GOMAXPROCS=1`), seeds no judged73–80
round used. Decks come from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face and its 2,411
art-series rows dropped. There were 0 stalls and 0 draws; games ran 8 to
20 rounds, median 12.

| table | decks |
|---|---|
| T1 | dsc-endless-punishment, otc-quick-draw, m3c-eldrazi-incursion, lcc-blood-rites |
| T2 | blc-squirreled-away, mkc-deep-clue-sea, otc-desert-bloom, lcc-veloci-ramp-tor |
| T3 | m3c-creative-energy, blc-peace-offering, dsc-death-toll, mkc-blame-game |

`dsc-endless-punishment`, `otc-desert-bloom` and `dsc-death-toll` didn't
load on `f7b774095` (#8261, #8271). They were dealt with
`feat/bot-r11-bot127-2`'s fix (`381118d7c`, since merged in roll-up 95)
applied locally. It changes only the deck check.

**The sample.** judged46's weights and quota, drawn with
`random.Random(8181022 + t)`: 48 windows, 16 per table (3 target, 3
activate, 4 cast, 2 block, 2 attack, 1 pass, 1 choice). T2 had only 2
target windows, so its 16th window is a second cast. A window qualifies
with two or more distinct non-mana moves that are not all passes (4000,
5225 and 5695 candidates). The weights are ×4 for a seat that lost, ×3
for rounds 4–10 and ×1.5 for three or more non-mana moves, with at most
one window per game and kind. Mulligans and trigger orders are left out.

**The judging.** There were three blind passes, one per table. Each sheet
held the board (tapped, P/T, counters, summoning sickness), the seat's
hand, the graveyards and exile, commander damage, the stack, the last 30
log lines, the moves without mana taps, and the Oracle text of every card
in view. It did not show the bot's pick. Each disagreement was then
reviewed against the rest of the game's log.

- **Result:** 17 clear windows, 23 arguable and 8 trivial. **2 misses:
  4.2% of all windows (Wilson 1.2–14.0). The bot agreed on 15 of 17 clear
  windows (88.2%, 65.7–96.7).** The blind passes had 23 clear windows and
  9 clear disagreements.
- **The review** changed seven blind calls:
  - `T1-11` is an agreement. Clavileño and Mavren Fein, two 2/2s,
    double-block Ayara (2/3), an opponent's commander. That kills it for
    one of them, at 43 life.
  - `T3-01` and `T3-03` are arguable. Blaster Hulk's 8 divided damage
    went at a creature (Gisela, an Imperial Hellkite) where it could have
    killed a player (11 and 5 life). In both games the combat after it
    killed that player in the same turn, and the Hellkite was a flying
    blocker.
  - `T1-04` is arguable: Bloodtracker's counter, which draws a card when
    it leaves, over keeping 2 mana for Strionic Resonator.
  - `T1-16` is arguable: Charismatic Conqueror's tap offer on a fresh
    Everflowing Chalice. Its mana could still pay Skullclamp's equip, and
    the token is a 1/1.
  - `T2-06` is arguable: Austere Command's artifact and enchantment
    modes. They took Sol Ring, Killer Service, three Foods and a Sphere,
    over Chimil.
  - `T2-16` is arguable: Ugin's Mastery → Ozolith (+2.90), against
    Ozolith and two Clues. The turn plan's prices are close.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-fbb15987-2479-s0` (`T2-04`) | activate | 8181207, T2, round 11 (mkc-deep-clue-sea) | #8312 (new, fixed on `-1`) |
| `judged-94ab2900-1205-s1` (`T1-09`) | cast | 8181100, T1, round 7 (otc-quick-draw) | #8315 (new, fixed on `-2`) |

- **#8312:** an empty hand, three Clues, Morska, a fresh Tireless Tracker
  and four open mana in the bot's own precombat main. It activated
  Tocasia's Dig Site's surveil 1 (+0.50). Each Clue's draw prices −0.40
  there and +1.20 in the leftover windows, where #6759 cracks it free.
  With one mana left, no Clue was cracked before the seat untapped.
  Nothing kept the mana for a crack waiting for the leftover window.
- **#8315:** five mana, Nevinyrral's Disk in hand (+1.70) and Commander's
  Sphere in exile under a grant that ends this turn (+1.00). The bot cast
  the Disk, and the Sphere left with the turn. The Disk was still in hand
  next turn. The Sphere's mana would also have paid for Embrace the
  Unknown's retrace.

**Off the sample.** The scan covered every card offered 10 or more times
and never used.
- **Situational:** Temple Bell (566 offers), Enhanced Surveillance (436),
  Loran of the Third Path's draw, Sakura-Tribe Elder (held as a blocker),
  Woe Strider's scry, Professional Face-Breaker's exile, Hostile Desert
  and Cactus Preserve (creature lands), Eldritch Immunity, Kozilek's
  Return, Austere Command and Walking Ballista's {4} counter.
- **Already filed:**
  - Thrill of Possibility's discards (#8232, #7242).
  - Polluted Cistern's door (#8251, 68 offers).
  - Transcendent Dragon's and Imperial Hellkite's turn face up (#8172).
  - Aethersphere Harvester's lifelink energy (598, never needed).

**In the suite.** judged81 adds 5 `judged` positions on `-1`:
- The #8312 miss `judged-fbb15987-2479-s0`, now passing
  (`suite/issue8312_test.go`).
- Three agreements:
  - `judged-44294f89-1299-s2` (T1-12): at 7 life, chump the 7/7 Wakening
    Sun's Avatar.
  - `judged-00fe58ab-1180-s1` (T2-03): Tezzeret's +1 for Morska's second
    draw, over a −2.
  - `judged-322a3ea8-997-s3` (T3-13): attack the tapped-out seat, not
    the one with Nelly Borca untapped.

`-2` adds the #8315 position `judged-94ab2900-1205-s1`, now passing
(`suite/issue8315_test.go`).

## The fix on `-1`: #8312

`Config.TakeKeepsCrackMana` (`crack_mana.go`, one call in `heuristic.go`'s
`decideGeneral` after #6770's `takeSpendsWaiting`; the field is in
`config_mana.go` after `IdleRockPaysKicker`; off is
`heuristic-without:TakeKeepsCrackMana`). In the bot's own turn, outside a
leftover window, an activation priced below the best waiting one-shot
crack's leftover price waits when paying it leaves the crack unpayable.
A cast keeps its price. So do a row with a target or a sacrifice, a
creature's own row and another one-shot crack: an equip or a pump counts
in this turn's combat, which its flat price doesn't show. A first cut
that also held those back made Sword of the Animist's lethal equip
(+0.90) wait (`attach_pick_test.go`).

| measurement | result |
|---|---|
| `judged-fbb15987-2479-s0` | the bot keeps the mana; with the switch off it activates the Dig Site, as in the game (`suite/issue8312_test.go`) |
| head to head, on vs off: mkc-deep-clue-sea, lcc-veloci-ramp-tor, blc-squirreled-away, otc-quick-draw at seeds 8181500–515; mkc-deep-clue-sea, m3c-creative-energy, blc-peace-offering, lcc-blood-rites at 8181600–615; both seatings, rotation, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 33 / 64, 51.6% (Wilson 39.6–63.4). Deals the same policy won in both seatings: on 1, off 0. 31 of 32 deals played the same game in both seatings. 0 draws, 0 stalls. Noise |
| `boteval strength --seeds 4` (curated tables) against the pin | 15 / 24 (62.5%, Wilson 42.7–78.8%), Elo +89; pairs: the same policy won both seatings 5 times (current 4, pin 1), 7 split. 0 stalls. With the switch off: the same, game for game. Develop scored 15 / 24, Elo +89 in judged77–79. Noise: 24 games |
| strength suite | rebased on develop `d527200c3` (roll-up 95 and #8322): 2875 positions on `-1`, 2671 pass, 0 new misses; the pin passes 880. Develop: 2667 / 2871 |

## The fix on `-2`: #8315

`Config.TakeKeepsExpiringCast` (`expiring_cast.go`, one call in
`heuristic.go`'s `decideGeneral` before #7084's held-removal check; the
field is in `config_plan.go` after `PlanEnterTreasures`; off is
`heuristic-without:TakeKeepsExpiringCast`). On the bot's own turn with the
stack empty, a take that would leave a cast whose grant ends this turn
(`exile_play.until == "end_of_turn"`, not closing on pass) unpayable makes
that cast instead. That cast must clear the window's bar and be worth
more than `holdRemovalShare` of the take.

| measurement | result |
|---|---|
| `judged-94ab2900-1205-s1` | the bot casts the Sphere; with the switch off it casts the Disk, as in the game (`suite/issue8315_test.go`) |
| head to head, on vs off: otc-quick-draw, mkc-revenant-recon, lcc-ahoy-mateys, blc-family-matters at seeds 8181700–715; otc-grand-larceny, m3c-eldrazi-incursion, lcc-blood-rites, blc-squirreled-away at 8181800–815; both seatings, rotation, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 33 / 64, 51.6% (Wilson 39.6–63.4). Deals the same policy won in both seatings: on 1, off 0. 31 of 32 deals played the same game in both seatings. 0 draws, 0 stalls. Noise |
| `boteval strength --seeds 4` (curated tables) against the pin | 15 / 24 (62.5%, Wilson 42.7–78.8%), Elo +89; pairs: the same policy won both seatings 5 times (current 4, pin 1), 7 split. 0 stalls. With the switch off: 15 / 24, Elo +89, the same winner in every game, game for game. Noise: 24 games |
| strength suite | rebased on develop `d527200c3`: 2872 positions on `-2`, 2668 pass, 0 new misses; the pin passes 878. Develop: 2667 / 2871 |
