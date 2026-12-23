# Pending-choice answers in four-player games (#3615, S75)

A sixth baseline-and-diagnose pass on the curated decks, aimed at every
prompt the engine asks a seat besides casting and combat: modes, scry
and surveil, discards, sacrifices, searches, "you may", trigger order,
pay-or-else taxes, piles. The dump and the three tables are the second
pass's. All runs: develop `7f9090ce8`, four seats, `--rotate
--lockstep`, turn budget 60, 2026-12-13 UTC. No game stalled, drew or
hit the turn budget. The baseline is the fourth pass's final run game
for game.

**The audit.** Decision logs of 12 baseline games (seeds 1000–1003 on
each table) hold 376 choice windows with two or more answers. Each was
re-decided offline under today's heuristic and with each new switch
off, so a count below is the answers that switch changes in those
windows, not a guess:

| Kind | Windows | How the bot answered | Changed by this pass |
|---|---:|---|---|
| trigger_order, replacement_order | 77 | the declared order, by design | — |
| search_library | 70 | take the best (`searchValue`) | — |
| pay_unless | 34 | pay, or tax.go's plan weighing | 4 Smothering Tithes in the draw step |
| commander_return | 32 | send it home | — |
| pick_target | 22 | target pricing (another pass's area) | — |
| choose_cards: edict | 18 | least board value | 7 |
| choose_cards: loot, connive, discard | 14 | keep the best (`handKeepValue`) | — |
| choose_cards: untap | 2 | **flat, first offer: untap nothing** | 2 |
| scry | 11 | `cardValue` against `ScryKeep` | 3 |
| option_pick: Fact or Fiction's pile | 2 | **unrecognised, first offer: the empty pile** | 2 |
| option_pick: Fact or Fiction's "choose an opponent to split" | 2 | unrecognised, first offer (any seat will do) | — |
| reveal_pick: the split | 2 | **unrecognised, first offer: nothing in pile 1** | 2 |
| surveil | 2 | **unrecognised, first offer: keep all** | 1 |
| everything else (shocklands, "you may", cleanup discards, confirms, mana and colour picks, …) | 88 | a rule of its own | — |

**Mistakes found and fixed.** Each is a `Config` switch with its own
arena name ([bot.md](../bot.md#pending-choice-answers-3615-s75)).

1. **Fact or Fiction drew nothing.** Both casts in the logs went the
   same way: the splitting opponent put none of the five cards in pile
   1 and the caster took pile 1. `PricePiles` (`piles.go`).
2. **Peregrine Drake and Frantic Search untapped nothing.** The untap
   pick had no rule. `PriceUntapPicks` (`untap_pick.go`), the `untap`
   destination, and the controller's own lands listed first: with 26
   tapped lands at the table the enumerator's budgeted answers had all
   begun with opponents' lands.
3. **A surveil kept every card on top**, the twelfth land as much as the
   card the hand needed. `PriceSurveil` (`surveil.go`).
4. **Edicts gave up the wrong creature.** Board value discounts a tapped
   or summoning-sick creature and prices a token like a card, so the bot
   sacrificed the Sai it had just cast to keep its Thopter token, and
   Veyran and Grumgully, its commanders, to keep a 3/3 and an Ivy Lane
   Denizen. `PriceSacrificeLoss` (`sacrifice_loss.go`).
5. **A scry after tapping out bottomed Infernal Grasp and Rhystic
   Study**, and kept two lands on top at eight sources. `cardValue`
   discounts by untapped mana. `ScryBySources` (`scry_value.go`).
6. **Smothering Tithe was paid in the bot's own draw step every time**,
   11 times in one game, out of the mana the main phase was about to
   spend. `PriceTaxBeforeMain` (`tax_before_main.go`).
7. **A cleanup discard kept a 25th land over Swan Song**, tapped out at
   the end of its turn: the land was wanted by untapped mana, as the
   scry's was. Found by the strength suite (#6575's two `discard-dead`
   known misses) after the rebase. `DiscardBySources` (`card_choices.go`).

**Head to head**, the change against the same build with it off, two
seats each, both seat orders (`on,off,on,off` and `off,on,off,on`) on
each table, seeds 2000–2023:

| Change | Games | Wins on / off (of seat-games) | Direct measure |
|---|---:|---|---|
| fixes 1–5 together (`heuristic-nochoicepicks`) | 144 | 72 / 72 of 288: 25.0% (20.4–30.3) each | in the 12 logged games: Fact or Fiction took 0 cards in both casts before, 2 and 3 after; untap picks named 0 lands before, and in replays of those two games on the final build Peregrine Drake untaps the bot's 4 tapped lands and Frantic Search its 3; 7 of 18 edicts, 3 of 11 scries and 1 of 2 surveils answered differently |
| `PriceTaxBeforeMain` | 144 | 73 / 71 of 288: 25.3% (20.7–30.7) vs 24.7% (20.0–29.9) | 4 of the 11 logged Tithe payments declined, each with a cast it would have cost |
| `DiscardBySources` | 144 | 73 / 71 of 288: 25.3% (20.7–30.7) vs 24.7% (20.0–29.9) | 2 of the 13 logged cleanup discards changed, each now giving up a land; the suite's two `discard-dead` positions pass |

None moves the win rate beyond noise. All seven are kept on the bar the
earlier passes used: each removes a clearly wrong answer at no
measurable cost. The bundle was measured on the build before the
lands-first ordering of fix 2, and the Tithe run's tables A and B too.

**Baseline and the branch**, all four seats `heuristic`, seeds 1000–1047
on each table (144 games, 48 seat-games per deck). With every seat on
one policy the deck win rates move only against each other, so the table
measures the decks, not the policy. The branch run is the build with all
six fixes and the lands-first untap order, before the commander's recast
was charged per cast made (a later change that fixes one strength-suite
edict).

| Deck | Wins before | Wins after |
|---|---|---|
| mono-red-aggro | 19, 39.6% (27.0–53.7) | 16, 33.3% (21.7–47.5) |
| simic-ramp | 8, 16.7% (8.7–29.6) | 11, 22.9% (13.3–36.5) |
| esper-control | 11, 22.9% (13.3–36.5) | 12, 25.0% (14.9–38.8) |
| mono-black-aristocrats | 10, 20.8% (11.7–34.3) | 9, 18.8% (10.2–31.9) |
| mono-green-stompy | 6, 12.5% (5.9–24.7) | 5, 10.4% (4.5–22.2) |
| mono-white-weenie | 17, 35.4% (23.4–49.6) | 19, 39.6% (27.0–53.7) |
| boros-voltron | 18, 37.5% (25.2–51.6) | 17, 35.4% (23.4–49.6) |
| wubrg-dragons | 7, 14.6% (7.2–27.2) | 7, 14.6% (7.2–27.2) |
| mono-blue-artifacts | 3, 6.2% (2.1–16.8) | 3, 6.2% (2.1–16.8) |
| izzet-spellslinger | 15, 31.2% (19.9–45.3) | 16, 33.3% (21.7–47.5) |
| orzhov-aristocrats | 25, 52.1% (38.3–65.5) | 21, 43.8% (30.7–57.7) |
| gruul-counters | 5, 10.4% (4.5–22.2) | 8, 16.7% (8.7–29.6) |
| all | 144 of 576 | 144 of 576 |

Mean turns 11.17 and 11.06. The branch run predates `DiscardBySources`.

**Strength against the pinned heuristic** (`boteval strength --seeds
24`, 144 games, the branch rebased on develop `00eb6f075`, so it holds
#6564 and #6565 as well as this pass, before `DiscardBySources`): 77 of
144 decided games, 53.5% (45.3–61.4), Elo +24 (−32 to +81), no
difference detectable. The strength suite: 164 of 169 against the pin's
154, the choice area 43 of 43 against 33; after the rebase onto
#6575's 67 new positions and with `DiscardBySources`, 214 of 236 against
202, the choice area 65 of 65 against 53.

Leads not fixed: an opponent's "choose an opponent to separate the
piles" still takes the first seat offered (any seat is as good);
fabricate always takes the counters, though Angel of Invention's anthem
makes the Servos worth more; the bot's own Mentor of the Meek "pay {1}
to draw" is paid in its main phase even when the turn plan needs the
mana; and a dies trigger (Solemn Simulacrum's draw) is not on the wire
as one, so an edict still prices Solemn as a 2/2 card. Reports and
decision logs stayed on the cloud machine.
