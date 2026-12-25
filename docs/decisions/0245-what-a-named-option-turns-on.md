# ADR 0245 — What a named option turns on

**Status:** Accepted · 2026-12-24 · S75 — Agents at the table: a current seat, quieter turns, sharper bots (#7952).
**Numbering:** checked on 2026-12-24 after fetching every remote branch (2,871 refs) and listing `docs/decisions/` on each, as [README.md](README.md#picking-a-number) says. The highest number on any branch was 0244, so this is **0245**.
**Builds on:** ADR 0071 (an ability gated on a designation), ADR 0126 §6 (a declared `Purpose`, catalog data the engine never reads), ADR 0241 (how often a trigger fires), ADR 0033 §3 (a policy reads the view).

## Context

"As this creature enters, choose Believe or Doubt" reached a bot as two bare words. The heuristic bot took the first one listed on every such card, 15 times out of 15 for Phenomenon Investigators in two judged batches, whatever the board.

About thirty catalog cards and helpers gate an ability on a chosen word: the Sieges, Struggle for Project Purity, Mirrodin Besieged, Primal Clay and others. Each gated ability already carries its word, `ActiveWhen: ChosenOptionIs(word)`, in whichever slot it sits (a trigger, a static, a doubler, a cost change).

## Decisions

1. **The prompt carries what each word turns on, read off the gate.** `pick_options[i].ability_rows` is the ability rows the permanent lists with that word chosen and does not list with none chosen (`Game.AsEntersOptionRows`). They are the same rows, with the same declared purposes, that `CardView.ability_rows` shows once the word is chosen. No card declares anything for it, and a new card with a gate is served when it is registered.
2. **Worked out when the view is built.** Nothing is stored on the prompt or the card, so no snapshot field and no closure is added.
3. **Only the as-enters prompt.** Every other option prompt has none: the prompt is recognised by its continuation. So "choose two abilities" and a noted choice, which use other prompts, are not served. A word that gates only keywords has none, because keywords are chips and not rows.
4. **It reveals nothing.** The permanent is face up on the battlefield and prints both lines. The rows name no card and no player, and every seat that sees the prompt sees the same ones.
5. **Two declarations for Phenomenon Investigators.** `your_nontoken_creature_dies` is a new `fires` value for Believe. It is not a flag on `death_payoff`, because every reader of a death payoff counts a token's death, and one that missed the flag would price the card above what it prints; a reader that doesn't know a frequency ignores the row. `own_return_draws` (Doubt 1) is a return of one's own permanent that draws only if it is made. It is not `draws`, which is a card for nothing.
6. **Purposes only where the fields are true.** Palace Siege declares both lines with existing fields. The other cards keep silent lines, and a bot that can't price every option keeps the first.

## Consequences

- A bot can price a word when each of its rows declares what one firing does. The heuristic does (`Config.PriceNamedOptions`, [bot.md](../bot.md)).
- Serving another card is a declaration on its gated triggers, and a case in `namedRowYield` if its frequency is new there.
- The client may show the abilities under each word later. Today it shows the word.
