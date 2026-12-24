# A put land's own subtype, and a land drawn before an uncastable card (#6764, S75)

`Config.PutSeesLandSubtype` (`put_landfall.go`) and
`Config.LandOnTopOfUncastable` (`top_order.go`) are described in
[bot.md](../bot.md). `judged-ea93e63b-810-s3` (Brainstorm's Ugin, the Spirit
Dragon over the only land in hand) passes with the second and leaves
`known-misses.txt`.

Ten more of #6764's windows were misses only because their frozen views were
older than what the wire now declares. The refresh below brings them up to
date. `judged-a747fe19-2654-s1` (Kynaios and Tiro's offer beside Hazezon,
Shaper of Sand) also needs the first switch.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-putlandshare`: otc-desert-bloom, group-hug, m3c-tricky-terrain, mono-red-aggro; and dsc-jump-scare, otc-desert-bloom, lcc-explorers-of-the-deep, group-hug | 7640000–7640007 | 32 | 16 / 16, 50.0% (33.6–66.4), all 16 pairs split |
| head to head against `heuristic-topuncastable`: atraxa-superfriends, dimir-ninjas, otc-quick-draw, azorius-counters; and m3c-creative-energy, otc-grand-larceny, atraxa-superfriends, mono-red-aggro | 7641000–7641007 | 32 | 16 / 16, 50.0% (33.6–66.4), all 16 pairs split |
| strength suite | | 2502 positions | 2050 (pin 750), one more than develop, no new miss |

The games show no measurable difference. The switches are kept for the
decisions they correct. Hazezon's declaration was on for both sides, so the
games do not measure it.

**The #6764 re-capture.** The frozen views now carry what a live view sends
for four declarations (additive, no other field touched, as the Alexios
refresh above was), in 28 positions:

- `decline_draws: 1` on six land-or-draw offers: Hakbal of the Surging Soul's,
  and Kynaios and Tiro of Meletis's to an opponent of its controller.
- `choose_destination: "graveyard_for_token"` on two Currency Converter picks.
- `choose_destination: "battlefield"` on one Oblivion Sower pick.
- Hazezon, Shaper of Sand's `landfall_payoff` (two tokens, `land_subtype`
  Desert) on its Desert row in 19 positions: on the battlefield, in a hand or
  in a graveyard. Five graveyard or exile Hazezons captured without ability
  rows are left alone, and so are the `final_board` summaries.

The ten windows above pass and leave `known-misses.txt`, and no position that
passed now misses. The suite is 2064 of 2502, ten more than without the
refresh. The pin is at 751.
