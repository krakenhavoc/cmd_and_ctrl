# A spell mode's team pump (#7155, rows3)

`Config.PriceModeTeamPumps` (`mode_team_pump.go`, `heuristic-modepumpflat`
without it). Return of the Wildspeaker's second mode now declares
`team_pump` +3/+3 with `team_pump_except_subtype` `Human`, and a cast of
that mode alone is priced as an activated team pump is, in place of the
mana-value proxy (1.80). The position is `judged-f4529dcd-1597-s2`: the
issue's game `4797f0f7`, seat 2, seq 1597, replayed on develop `5a79ba555`
(game ids are random per run): its own main phase, Kodama's Reach on the
stack, no creature, and the bot cast the pump. Develop and the pin miss
it. The frozen view carries the new declaration on the card's pump mode,
added as the server now sends it.

Measured 2026-12-22 UTC on develop `5a79ba555` plus the change, curated
table A (mono-red-aggro, simic-ramp, esper-control,
mono-black-aristocrats) unless noted, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened, lockstep, rotation,
turn budget 60, `--block-grace 0`, Wilson 95% intervals, no stalls:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-modepumpflat`, both seatings | 151000–151047 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 | 4 / 3, 41 split |
| `boteval strength --seeds 8` against the pin, curated tables | 152000–152007 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 | 13 / 3, 8 mirror |
| the same, develop's binary | 152000–152007 | 48 | 34 / 14: every game the same winner, five a turn or more apart | 13 / 3, 8 mirror |
| strength suite | | 1,234 positions | 1081 (develop 1080 of the other 1,233); the new position passes, no new miss; pin 489 | |

All-heuristic self-play on table A, seeds 150000–150023 (24 games,
decision logs): develop cast the pump mode in 4 windows, the four of the
issue's table (no creature; an opponent's main over a tapped Wurmcoil;
a lone Hydroid Krasis; 16 creatures before a wide attack). With the
change the first three pass (two hold Pull from Tomorrow for the end
step, X=9 and X=5), and the pump was cast twice, both on a 16-creature
board: once after blocks (+43.29) and once before combat for the kill
(+23.80). The head to head is noise, as a card in one deck of four
makes it; the switch is kept for the wrong casts it removes, with no
regression in games or the suite.

## Goblin Surprise's pump mode (#7188, duel1)

Goblin Surprise's first mode ("Creatures you control get +2/+0 until end
of turn") declares `team_pump` +2/+0, so `PriceModeTeamPumps` prices it
as above; the tokens mode is unchanged. Tests:
`TestGoblinSurprisePumpModeDeclaresItsTeamPump` (the catalog) and
`TestGoblinSurpriseMakesGoblinsOnAnEmptyBoard` (the pump with no creature
is not cast; with the switch off the proxy casts it). The card is in the
`standard-goblin-rush` deck only, so the games are Standard 1v1 through
`botarena.Play` with `Lists` and `StartingLife: 20`, the curated Standard
decks from the `work/s82-cards` dump, lockstep, `BlockGrace` off, turn
budget 40, both seatings, on `feat/bot-r11-rows3-1` plus the change,
2026-12-22 UTC, no stalls:

| run | seeds | games | today's seat wins | deal pairs won both ways (today's / `heuristic-modepumpflat`) |
|---|---|---:|---|---|
| Goblin Rush mirror | 202000–202039 | 80 | 42 / 80, 52.5% (41.7–63.1) | 4 / 2, 34 split |
| today's Goblin Rush against the flat Overgrowth | 202000–202039 | 80 | 21 / 80, 26.2% (17.9–36.8) | |
| today's Overgrowth against the flat Goblin Rush | 202000–202039 | 80 | 62 / 80, 77.5% (67.2–85.3) | |
| the three together | | 240 | 125 / 240, 52.1% (45.8–58.3), Elo +14 | |
| `boteval strength --seeds 8` against the pin, curated tables | 1000–1007 | 48 | 30 / 48, 62.5% (48.4–74.8), Elo +89: every game the winner develop `a27a19a08` had, four a turn or more apart (rows3-1's) | 8 / 2, 14 split |
| strength suite | | 1,234 positions | 1086 (develop 1085 of the other 1,233), the pin 489, no new miss | |

Before, all 66 casts in 120 self-play games were the pump in the bot's
own first main phase with nothing attacking, nine with no creature. With
the change, 40 decision-logged mirror games (seeds 200100–200119) cast it
54 times: the two Goblins at an opponent's end step 40 times (8 of them
with no creature of the bot's), the pump after blocks 10 times, and the
pump before combat 4 times, each a lethal line. The games are noise, as
one card in one deck makes them; the declaration is kept for the wrong
casts it removes, with no regression against the pin or in the suite.

## A tapped rock's sacrifice, and the clamp's host (#7149, #7146)

`Config.SacrificedRockUntaps` (`sacrificed_rock.go`,
`heuristic-tappedrocksac` without it). A mana rock that its own row
sacrifices was charged its board value, and a tapped permanent's board
value is discounted for being tapped. That discount is for this turn
only. A tapped Commander's Sphere cost 0.55, so "Sacrifice this
artifact: Draw a card" netted +0.65 over the bar. Now a tapped rock that
untaps as usual costs its untapped value (1.00), and the draw nets +0.20,
under it. A spare rock (`spare_mana.go`) still costs
`SpareManaSourceCost`, so a Sphere the hand no longer needs is cashed in.
`judged-0cd3667a-561-s0` (the only green source on turn 4) and
`judged-c996218c-1466-s2` (the seventh mana for Broodmate Tyrant) now
pass.

`Config.ClampKillsFirst` (`clamp_draws.go`, `heuristic-clampanyhost`
without it). An equip of a clamp onto a creature it does not kill kept
the flat activation price (+0.90), over the equip onto a 1/1 elf that
draws two (+0.45). While an equip of the same clamp onto another of the
bot's creatures kills it for a price over the bar, the surviving host's
equip is now priced 0.05 under that. In `judged-d4e01848-821-s1` the
clamp no longer goes on Turntimber Sower, but the window still misses:
Thrill of Possibility (+0.60) now outranks the elf's equip, which pays
the elf's whole board value (1.95) for two cards (2.40).

| measurement | games | result |
|---|---:|---|
| head to head against `heuristic-tappedrocksac`: the six precon tables (every deck holds Commander's Sphere), both seatings of each deal, seeds 153000–153007 | 96 | 46 / 96, 47.9% (38.2–57.8), Elo −14; pairs 0 / 2 / 46 split |
| head to head against `heuristic-clampanyhost`: the six precon tables, seeds 155000–155003 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; every pair split |
| `boteval strength --tables precon` against the pin, with both changes and #7148's (`feat/bot-r11-picks2-2`), seeds 156000–156003 | 48 | 33 / 15, 68.8% (54.7–80.1), Elo +137; pairs 11 / 2 / 11 split |
| the same deals without them (`feat/bot-r11-judged19-1` on develop `5a79ba555`) | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120; 47 of 48 games the same winner, one flipped to today's |
| strength suite | 1,301 positions | 1,123 → 1,125 (judged 758 → 760), the pin 498, no new miss |

Neither switch can be told from noise in games: Sphere's draw and a
clamp's host are small edges. Both are kept because they remove a
clearly wrong decision with no regression in games or the suite.

## A clamped creature's Equipment stays (#7243)

`Config.ClampKeepsEquipment` (`clamp_equipment.go`,
`heuristic-clampequipped` without it). `Config.PriceClampDraws` charged
the creature a clamp kills its whole board value, keywords and pump from
its own Equipment included. But an Equipment does not die with its
creature: it stays on the battlefield and takes its grant to the next
host. Swiftfoot Boots' hexproof and haste added 2.10 to the loss of a
Birds of Paradise (data26, wide 53111 A, turn 11: the equip priced
−2.15). Lightning Greaves' haste and shroud added 1.10, enough to pass
on two cards for a 1/1 elf. The creature is now priced without the
power, toughness and keywords its attached Equipment's static rows grant
("Attached creature gets +N/+M and has …", "… has …"). An Aura's grant
is still charged, because the Aura goes with the creature. A keyword
granted until end of turn (Localized Destruction's indestructible, 56603
A) is still charged too, because the view does not mark it as
temporary. Unit tests: `TestClampTakesTheCardsFromACreatureWearingEquipment`,
`TestClampPricesBootedBirdsAsTheBareBirds` and
`TestClampTakesOffAnEquipmentPump`, each failing with the switch off.

Measured 2026-12-22 UTC on develop `01fb93709` (roll-up 30) plus the
change. Decks come from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. Lockstep, rotation, turn budget
60, Wilson 95% intervals, no stalls.

| run | games | result |
|---|---:|---|
| head to head against `heuristic-clampequipped`, `--tables all`, seeds 260000–260015 | 160 | 80 / 80, 50.0% (42.3–57.7), Elo +0; every pair split |
| against the pin, `--seeds 8` (curated, 1000–1007), branch and develop | 48 | 30 / 18 on both, 62.5% (48.4–74.8), Elo +89; all 48 games identical |
| data26's 33 flipped deals (develop against `26468e061`), branch against develop | 33 | all 33 identical |
| strength suite | 1,311 | 1,148 on both (judged 783), the pin 501, no new miss |

The games can't tell the switch apart. In 53111 A the bare Birds still
prices at −0.05 against two cards (its flying is 1.50 of a 1.95 body), so
the game does not change. It is kept for the price it fixes.

## Player picks by who gains (#7148)

`Config.PricePlayerPickGains` (`player_picks.go`,
`heuristic-playerpickharm` without it). A "target player" or "target
opponent" pick was priced as harm to the opponent the bot fears most,
whoever gains from the choice.

- Oblivion Sower takes every land card the target owns in exile. The pick
  is now worth 1.00 plus a land (`ManaSource`) for each one already
  there, with the usual price only as a tie-break.
  `judged-a56e3e03-1049-s2` (two lands in exile at heuristic0) passes.
- "Target player mills N cards" (Hedron Crab) goes to the bot itself
  when a row on its own permanents or commander reads "from / in your
  graveyard" (Lazav, Mirko, Unshakable Tail) and its library keeps 30
  cards past the mill, priced `SelfMillWeight` × `Hand` a card. Milling
  an opponent is then worth 0.05 a card. `judged-e2348c1f-1374-s3` and
  judged18's `judged-cdd808dc-685-s2` pass.

Gifts to a chosen opponent (Ms. Bumbleflower's draw) came later:
[Gifts to a chosen opponent](#gifts-to-a-chosen-opponent-7148).

| measurement | games | result |
|---|---:|---|
| head to head against `heuristic-playerpickharm`: precon M3C and precon MKC (Oblivion Sower in two decks, Hedron Crab in one), seeds 154000–154011 | 48 | 23 / 48, 47.9% (34.5–61.7), Elo −14; pairs 0 / 1 / 23 split |
| `boteval strength --tables precon` against the pin | 48 | see #7149's table above (both branches together) |
| strength suite | 1,301 positions | 1,125 → 1,128 (judged 760 → 763), no new miss |

## Gifts to a chosen opponent (#7148)

`Config.PriceOpponentGifts` (`opponent_gifts.go`,
`heuristic-giftatthreat` without it). A "target opponent" pick that gives
the opponent a card, a token or life was priced as harm, so the gift went
to the seat the bot fears most. It is now read from the trigger's label
and priced by `giftsValue`. A card given to the player whose turn it is
costs half a card more, and one drawn outside its drawer's turn is worth
a token beside Tataru Taru. Generous Plunderer's reflexive prompt names no
row, so its gift is known by the source's two rows.

`judged-e0205111-1501-s0`, `judged-c2908436-1131-s2` (Ms. Bumbleflower),
`judged-c0709acc-1450-s3` (Generous Plunderer) and
`judged-75853e3d-1318-s3` (a forced draw) pass.

| measurement | games | result |
|---|---:|---|
| head to head against `heuristic-giftatthreat`: the first curated table (Generous Plunderer) and precon BLC (Ms. Bumbleflower), seeds 157400–157411 | 48 | 28 / 48, 58.3% (44.3–71.2), Elo +58; pairs 5 / 1 / 18 split; no difference detectable |
| strength suite, on develop `47c6ad6ab` | 1,514 positions | 1,302 → 1,306, no new miss |
