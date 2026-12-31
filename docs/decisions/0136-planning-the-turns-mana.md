# ADR 0136 — Planning the turn's mana: rock first, draw first, two spells over one

**Status:** Accepted (owner answers 2026-10-08) · 2026-10-08 · S67 — Bots round 3: no stalls, sharper sequencing.
**Owner decisions:** the owner answered this ADR's ten questions on 2026-10-08, each with the recommended option. The answers are listed under [Owner answers](#owner-answers-2026-10-08) and are binding. The options not chosen are kept under [Questions for the owner (answered)](#questions-for-the-owner-answered).
**Issues:** [#2458](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2458) (this change: draw before deploying, rock first, two spells over one). It must not conflict with [#2668](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2668) (hold instant-speed ramp for the end step before your turn); §5 says how the two fit. Under owner answer 6, #2668 is delivered by this ADR's PR 5.
**Owner direction:** 2026-10-08, on #2458: a design pass before any implementation.
**Amended:** 2026-10-09, the owner's decisions on PR 4b's questions 1 and 2: [a rock against a spell over two turns](#amendment-2026-10-09-a-rock-against-a-spell-over-two-turns), and an idle late rock, recorded in [ADR 0126 §2](0126-bots-that-play-their-decks.md#amendment-2026-10-09-an-idle-late-rock). 2026-10-09, the owner's decisions on PR 5's questions 1 and 2: [held instants](#amendment-2026-10-09-held-instants). 2026-10-14, [which source pays a generic cost](#amendment-2026-10-14-which-source-pays-a-generic-cost-3604) (#3604). 2026-10-16, [restricted mana counts for the casts it admits](#amendment-2026-10-16-restricted-mana-counts-for-the-casts-it-admits-3976) (#3976). 2026-12-17, [a plain source pays before a utility source or a mana creature](#amendment-2026-12-17-a-plain-source-pays-before-a-utility-source-or-a-mana-creature-6690) (#6690). 2026-12-17, [a colour is kept only when it is short](#amendment-2026-12-17-a-colour-is-kept-only-when-it-is-short-6704) (#6704). 2026-12-17, [a colour is kept only for a card the mana left can pay](#amendment-2026-12-17-a-colour-is-kept-only-for-a-card-the-mana-left-can-pay-6777) (#6777). 2026-12-17, [a Signet pays before a Treasure or a point of life](#amendment-2026-12-17-a-signet-pays-before-a-treasure-or-a-point-of-life-6779) (#6779). 2026-12-18, [the payment is weighed whole against the held cards](#amendment-2026-12-18-the-payment-is-weighed-whole-against-the-held-cards-6857-6858) (#6857, #6858). 2026-12-18, [a payment does not strand a Signet](#amendment-2026-12-18-a-payment-does-not-strand-a-signet-6931) (#6931). 2026-12-18, [a payment uses the mana it makes](#amendment-2026-12-18-a-payment-uses-the-mana-it-makes-6933) (#6933).
**Numbering:** checked with the AGENTS.md §4 sweep on 2026-10-08. I ran `git fetch --all --prune` and listed `docs/decisions/` on every remote head: `origin/develop`, `origin/main`, `origin/cost-ledger`, `origin/docs/issue-audit`, `origin/feat/750-conditional-block-restrictions`, `origin/feat/playmats`, `origin/fix/2545-breeches-flake`, `origin/fix/2611-marwyn-source-left`, `origin/fix/caddy-reload-admin-off`, `origin/wip/836-one-click-default` and `pr/2326`. The highest number on any of them is 0135 (`0135-alternative-costs-that-tap-discard-awaken-and-emerge.md`, on `origin/develop`, `origin/main` and `origin/fix/2545-breeches-flake`). The one open pull request, #2700, adds no ADR. This ADR takes **0136**.
**Builds on:** [ADR 0126](0126-bots-that-play-their-decks.md) (the prices, §2's ramp premium, §5's leftover windows, §6's `purpose`, §8's measurement, and the [exit decision on A2](0126-bots-that-play-their-decks.md#exit-decisions-2026-10-07) that sends rock-first here), [ADR 0033](0033-ai-bot-seat.md) §3 (a policy reads the view and the move list, never the game), [ADR 0052](0052-bot-decision-harness-and-eval.md) (the arena and the position suite).

This ADR was written plan-first. No code changed with it. The changes land in the PRs listed under [Delivery](#delivery).

**Why a new ADR rather than an ADR 0126 amendment.** ADR 0126 prices one move at a time and lists the turn plan under its [Out of scope](0126-bots-that-play-their-decks.md#out-of-scope) ("this mana lets me cast that ... is lookahead"). This ADR adds a new step to the decision, a search over sets of moves with a mana model, and it has its own measurement and its own config switch. None of ADR 0126's prices change. It is also being written while an ADR 0126 amendment for #2689 is in progress, and a separate file avoids two authors editing one.

---

## Owner answers (2026-10-08)

The owner chose (a), the recommended option, on every question. The sections below are written to these answers, and they bind the Delivery PRs.

1. **The enumerator stamps each cast move's total mana cost** as `legal.MoveCost.mana` (Q1, §2).
2. **The bot decides whether a set is payable** with its own mana model over the view (Q2, §2).
3. **A plan holds only casts whose costs are mana and the card**, in the bot's own main phase with an empty stack (Q3, §1).
4. **`PurposeView` gains `lands_untapped`**, declared on simic-ramp's Harrow, Nature's Lore and Three Visits (Q4, §2).
5. **Draw before deploying is an order only**, with no new weight (Q5, §4).
6. **The plan holds instants for the end step before the bot's turn, and replaces #2668's rule** (Q6, §5). #2668 is delivered by this ADR's PR 5: if #2668 has not landed by then, PR 5 is its implementation and closes it; if it has, PR 5 replaces its rule and keeps its two positions gated.
7. **The commander tax is weighed through the mana budget**, and the forward charge stays a flat `CommanderTax × 0.5` per cast (Q7, §6).
8. **The plan is measured against `heuristic-noplan`**, and `heuristic-baseline` stays the frozen pre-S66 policy (Q8, §8).
9. **The acceptance bar is P1–P7 as written** (Q9, §8).
10. **`cantrip-with-leftover-mana` is kept as it is**, and `cantrip-before-the-permanent` is added with Night's Whisper the only accepted move (Q10, §8).

## Context

### The problem

The heuristic decides one move at a time. In its main phase it takes the highest-priced move that clears the bar, then sees the next window after that move resolves. It never asks what the rest of the mana will buy. So it casts the single most valuable spell even when a cheaper spell first, or two spells, would use the same mana for more.

The owner's review game on 2026-10-08 (game `8a9f18d7`, 1v1: the heuristic on simic-ramp against a Claude MCP seat) shows it on five turns in a row. Every value below was re-ranked on `develop` at `a5f7d2639` from the windows in the game's decision log. The prices have not moved since the game.

| seq | Turn | Mana | Today's cast (value) | Then | Better, same mana | Value |
|---|---|---:|---|---|---|---:|
| 133 | T3 | 3 | Ornithopter of Paradise {2} (+1.96) | 1 mana unused | Arcane Signet {2} (+0.80), tap it, then Ornithopter | +2.76 |
| 226 | T5 | 4 | Uro, Titan of Nature's Wrath {1}{G}{U} (+7.71) | 1 unused | Signet, then Uro (5 of 5 mana) | +8.51 |
| 292 | T6 | 6 | Tatyova, Benthic Druid from the command zone, no tax {3}{G}{U} (+3.71) | 1 unused | Signet, then Tatyova (7 of 7) | +4.51 |
| 402 | T8 | 8 | Tatyova with {2} tax, 7 mana (+3.71) | 1 unused | Oracle of Mul Daya {3}{G} (+2.76) + Harmonize {2}{G}{G} (+2.40) (8 of 8) | +5.16 |
| 475 | T9 | 9 | Tatyova with {4} tax, 9 mana (+3.71) | 0 unused | Oracle + Harmonize (8 of 9) | +5.16 |

The result: Arcane Signet and Oracle of Mul Daya sat in hand from turn 1 to turn 10. Tatyova died after the casts at 292 and 402 and was recast each time.

Seq 180 (T4, 4 mana) is in the issue too. The bot cast Explosive Vegetation (+2.80) into open blue mana, where Signet and Rampant Growth (+0.80 each, +1.60) give the same two mana of ramp. A plan does not change that choice, and it should not: Explosive Vegetation is one card for the ramp that the pair spends two cards on. The counterspell risk is the real argument for the pair, and it is out of scope here.

The S66 label review found the same shape in a sorcery-speed hand (#2458's opening post, position `cantrip-with-leftover-mana`). The bot is in its second main phase with five Swamps, Ashnod's Altar, Bastion of Remembrance, Vampiric Tutor, Exquisite Blood and Night's Whisper. The owner wants Night's Whisper first: "More cards hopefully gives a chance to draw into something and ability to double spell with altar or bastion". The position's view was frozen before ADR 0126 PR 6 declared purposes, so Night's Whisper prices at the floor (+0.10) there. With its declared purpose (`draws: 2`) it prices +1.20, against Exquisite Blood's +1.90 and Bastion's +1.50. Night's Whisper and Bastion together are +2.70 in the same five mana.

ADR 0126's exit decision on A2 (2026-10-07) sent rock-first here. In S66's final run, mana rocks and dorks were cast in 68% of the games in which they were offered with an open mana deficit, against a bar of 80%. In every such window the rock lost to a land drop or another spell, never to a pass. Casting the rock first and the spell after it is exactly the plan this ADR adds.

### Why: the code

- **One move at a time.** `decideGeneral` (`aiseat/heuristic/heuristic.go:789`) prices each move with `valueOf` and takes the best one over the bar. Nothing compares a set of moves.
- **Mana is free.** `valueOfCast` (`moves.go:480`) prices what the card does and what it costs in cards, life and sacrifices. The mana it spends is not priced, so a 7-mana cast and a 2-mana cast of the same value tie. That is right for one move and wrong for a turn.
- **The commander tax is never weighed against what else the mana buys.** A cast from the command zone is charged a flat `CommanderTax × 0.5` (`moves.go:603`) for the {2} it adds to the next cast (CR 903.8). The tax paid now is mana, and mana is free, so Tatyova prices +3.71 at no tax, {2} and {4} alike.
- **The ramp premium is per card.** `rampFor` (`moves.go:634`) prices each new source against the deficit on its own. Two sources in one turn would each claim the whole deficit.
- **The bot does not know how much mana it has.** `SeatEval.UntappedMana` (`score.go:306`) counts untapped mana permanents, not mana, and no code asks whether a second spell is still payable after the first.

### What the heuristic may read

ADR 0033 §3 holds. Everything the plan needs is on the view today except two facts, and §2 names those:

- The bot's untapped permanents, their `mana_abilities[]` (`produced`, `tap_cost`, `sacrifice_cost`, `exile_self`, `mana_cost` for a filter or a Signet, `color_options`, `adds_no_mana`, `condition_unmet`), `summoning_sick` and `abilities` (haste).
- `mana_pool` and `commander_casts` on the bot's `PlayerView`, and `mana_cost` and `purpose` on each card in hand.
- The move list: one cast move per payable way to cast each card, with its X, alternative cost and additional-cost choices in `Params`.

Missing: the total mana cost a cast move charges after the tax, cost reductions and increases (CR 601.2f), and whether the lands a ramp spell puts onto the battlefield enter untapped.

### What this ADR does not change

ADR 0126's prices, thresholds and windows. Combat. Every window that is not the bot's own main phase with an empty stack. The model tiers' prompts.

---

## Options considered

1. **A targeted rock-first rule.** If a castable mana rock that can be tapped this turn is in hand, and the top move is still payable after casting it, cast the rock first. Small, and it fixes seq 133, 226 and 292. It does nothing for seq 402 and 475 (two spells over one), the cantrip position, or the tax.
2. **A pairwise lookahead.** Compare the top move with the best feasible pair. It fixes all five windows in the table, but a pair is an arbitrary limit. Three spells in a turn are common in Commander, and seq 475's alternatives include a three-card set.
3. **A turn plan (recommended).** A bounded search over sets of the sorcery-speed casts on offer, with a mana model built from the view. The set worth most is the plan; the bot makes the plan's first move by a fixed order (mana first, then draws, then the rest). It covers every case above, prices the tax paid now by what else the mana would buy, and gives #2668 a natural home (§5). It costs a mana model, which is the bulk of the work.
4. **Ask the engine.** The enumerator stamps on each cast move which other cast moves are still payable after it, using its own `canPayExcluding`. That check is exact for pairs and knows the engine's payment rules, but it cannot see mana that a rock cast first would add, it is pairwise only, and it costs O(n²) payment checks on every enumeration for every seat. It is kept as a fallback in [Q2](#questions-for-the-owner-answered).
5. **Simulate the turn on a cloned game.** Ruled out by ADR 0033 §3 and listed as rejected in ADR 0126.

---

## Decision

### 1. When the plan runs

In the bot's own main phase with an empty stack (`state.sorcerySpeed`), first or second. Nowhere else. The land drop is unchanged: it is priced at `LandValue` (8.00), above any plan, so the bot plays its land first and then plans the rest.

**Members.** A plan's members are cast moves whose only costs are mana and the card itself: `costsOnlyManaAndTaps` (`windows.go`) without the tap part, and no sacrifice, discard or other card cost in `Params`. A move with a non-mana cost still competes, as a plan of one. A card with several cast moves (one per X, per alternative cost, per land Harrow could sacrifice) contributes at most one of them to a plan. Only moves the bot is offered in this window are considered, so a plan never names a cast the engine has not already found legal on its own.

**Size.** The candidates are the `PlanMaxCards` (10) cards whose best single move prices highest. That is at most 1,024 sets. The search prunes any set whose total mana exceeds what the bot can make, and it stops at the context deadline with the best set so far, like `decideGeneral` (ADR 0033 §10).

### 2. The mana model

A small, pure function under `aiseat/heuristic`, reading only the view:

- **What the bot has.** Its mana pool, plus one entry per untapped permanent it controls with a repeatable mana ability it can activate now. "Repeatable" is `repeatableMana`'s test (`score.go:768`): a tap ability with no sacrifice or exile cost. "Now" excludes a creature that is summoning sick and lacks haste (CR 302.6), an ability with `adds_no_mana`, `condition_unmet` or a `cant_activate` reason. Each entry is the set of symbols it can make, from `produced`, or from `color_options` when `produced` is empty (Exotic Orchard). An entry the view cannot size counts as one mana of no colour. A filter ability (a Signet, Flooded Grove) is an entry that consumes one generic mana and makes its output. A mana ability with a life cost or a damage clause (Mana Confluence, City of Brass) counts as a source; the plan does not price that life, just as a single cast does not today.
- **What each move costs.** The total mana cost the move charges (CR 601.2f): printed cost, X, the commander tax and any reduction or increase. This ADR asks the enumerator to stamp it on the move ([Q1](#questions-for-the-owner-answered)), because it is computed there already.
- **What each member adds.** A mana rock or a hasty mana creature, once it has resolved, adds its entry for the members after it. A ramp spell's lands add mana this turn only if they enter untapped, which the view does not say today ([Q4](#questions-for-the-owner-answered)).
- **Feasible.** A set is feasible if, in the plan's order (§4), each member's cost can be paid from what is left, coloured symbols first and then generic. A hybrid symbol may be paid by either colour. A Phyrexian symbol is paid with mana here; its life is already priced by `valueOf`. A set of one is always feasible: the engine offered the move, and its answer outranks the model's.

A filter land's input is paid with the colours its cost names: Flooded Grove's `{G/U}, {T}: Add {G}{G}, {G}{U}, or {U}{U}` is fed by a green or blue mana, and when nothing can feed it the land counts as its plain {C} row. PR 4 counted such a land as its {C} row always, because the two rows net the same mana. PR 4b makes it the filter this section describes, as `Config.PlanFilterLands`, on by default and off in `BaselineConfig()`.

The model is advisory. If it is wrong, the second member is not offered in the next window, and the bot re-plans with what it has. The worst case is the one-spell turn it plays today. PR 2's arena counts these misses (§8).

### 3. What a plan is worth

```
value(S) = Σ valueOf(m) for m in S
         − Σ rampPremium(m)                 (each member's own premium out)
         + RampPerMana × min(Σ amount(m), deficit)   (one shared premium back)
```

`valueOf` is ADR 0126's price, unchanged. The ramp premium is recomputed once for the set, against the deficit measured over the cards **not** in the plan, so two rocks in one turn do not both claim the whole gap, and a rock whose only purpose was to reach a spell the plan already casts closes nothing.

**The plan** is the feasible set with the highest value. Ties go to the smaller set, so the bot keeps cards in hand rather than spending them for nothing, and then to today's order. Taking the best set means every member adds value: a rock priced below zero (Arcane Signet at seq 402, −0.20) is in the plan only when the set is worth more with it than without it.

**The decision.** When the plan holds more than one member and is worth more than the best single move, the bot makes the plan's first move (§4) if the plan's value clears the window's bar (`PassThreshold`, or `LeftoverThreshold` in ADR 0126 §5's windows). Otherwise `decideGeneral` decides exactly as today. A plan of one is today's choice.

The plan is not stored. It is rebuilt in every window from the view, so it adds nothing to the little the policy keeps between decisions (the aggression rotation and the concede counter). After the Signet resolves, the next window plans again with the Signet on the battlefield and finds the Ornithopter. If a draw finds something better, the next plan uses it. The [amendment of 2026-10-09](#amendment-2026-10-09-an-opponents-tax-against-the-plan) keeps one thing: the members of the plan the last window chose, until the phase ends, for an opponent's tax prompt to read. The [held-instants amendment](#amendment-2026-10-09-held-instants) of the same day keeps a second: the cards a plan held for the end step, until the turn ends.

### 4. The order: mana first, then draws, then the rest

The plan says which spells; the order says which one now:

1. **Mana first.** A member that adds mana this turn (a rock, a hasty dork, a ramp spell whose lands enter untapped) goes first, so its mana is there for the rest. This is rock-first.
2. **Then draws.** A member whose purpose draws or tutors goes next, cheapest first. This is draw before deploying: the card it finds is in hand when the next window plans the rest, and may replace part of it. That is the owner's reason for Night's Whisper first.
3. **Then the rest**, highest value first.

The order changes no price. It only picks which member of an already chosen plan is cast first ([Q5](#questions-for-the-owner-answered) offers a draw premium as well).

**Amendment 2026-10-08: extra land drops order as ramp.** The owner's decision on the review game's seq 402 and 475, where the plan is Harmonize and Oracle of Mul Daya: the Oracle is cast first. A permanent that grants extra land drops counts as a mana member in item 1, ahead of the draws, so a land a draw finds can still be played this turn. The bot reads this from the card's declared purpose (`purpose.extra_land_drops`, #2678), never from its name. Oracle of Mul Daya, Exploration, Azusa and Dryad of the Ilysian Grove declare it today. An instant or sorcery that declares it (Explore) is not a permanent and keeps its place. Among the mana members the cheapest still goes first, so a Signet goes before an Oracle. It is `Config.PlanLandDropsAsRamp`, on by default and off in `BaselineConfig()`.

The amendment changes which member goes first, never which sets the bot can afford. §2 checks a set in the plan's order. If the extra-land-drop member cannot go first and still leave the later members payable, the set is checked in the order before the amendment, and the draw goes first. At seq 402 and 475 the Oracle goes first. That needs §2's filter entry for Flooded Grove (`Config.PlanFilterLands`, below): with the Grove counted as its plain {C} row, the bot's three other green sources are exactly the three {G} the two spells need, and the model cannot promise that the auto-tapper leaves a Forest after paying the Oracle's generic mana.

### 5. Instants: cast now, or hold for the end step (#2668)

ADR 0126 §5 already holds an instant-speed move out of the bot's second main phase, because the mana it leaves untapped is still there in the end step before the bot's turn (`leftoverEligible`, `windows.go:144`). #2668 asks for the same thing for instant-speed ramp in any main phase: Harrow belongs in the end step before the bot's turn, where the mana it spends would otherwise go unused, and today it is rarely still castable there because a bigger main-phase cast has tapped the bot out.

In a plan, an instant-speed member is **held** unless one of these holds:

- it adds mana that a later member of the plan uses (§4 item 1), or
- it draws or tutors and the plan has mana left after it, so the card it finds can still be cast this turn.

A held member stays in the plan. Its mana is reserved: no other member may use it, and it counts in the plan's value. It is not cast now. If every remaining member is held, the bot passes, and ADR 0126 §5 casts the held spell in the end step before its turn as it does today. Because the plan is rebuilt in every window and §3 makes a plan of one today's choice, "remaining" needs the turn's plan to be remembered. The [held-instants amendment](#amendment-2026-10-09-held-instants) says how, and which instants are held.

So #2668 becomes one case of the plan, with no second rule beside it. In #2668's main-phase case, Harrow against a bigger spell that taps the bot out, the plan compares {the big spell} with {a smaller spell, Harrow held}, both on the same mana. Whichever of #2668 and this ADR's PR 5 lands first, the other keeps #2668's two gated positions, `harrow-at-the-end-step-before-yours` and `develop-before-harrow`, passing. If #2668 ships first as a standalone rule, PR 5 replaces it with this one and keeps the positions. Under owner answer 6, #2668 is delivered by PR 5.

### 6. The commander tax

The tax paid now is mana, and the plan prices mana as a budget, so it is weighed against what else that mana buys. At seq 402 and 475, Tatyova's 7 and 9 mana lose to Oracle and Harmonize because the same mana buys more, which is the trade a player makes.

The forward-looking half, `CommanderTax × 0.5` per cast from the command zone (`moves.go:603`), stays flat. Each cast adds the same {2} to the next one (CR 903.8), whatever the tax is now, so a flat charge is the faithful one. Whether to recast a commander that keeps dying to the same removal is a threat question, and it is out of scope.

### 7. What the bot reports

`Rank` is unchanged: each move keeps its own price, so the model tiers' prompts and the decision log's candidate list read as today. The decision's reason names the plan, for example `plan: Arcane Signet → Ornithopter of Paradise (+2.76)`. The decision log's trace gains an additive `plan` field listing the members in order, held members marked. Decision log records are JSON lines read by `boteval`, and an added field is ignored by older readers.

### 8. Config, and the bar it must clear

**Config.** `PlanTurnMana bool` and `PlanMaxCards int` on `heuristic.Config`, on in `DefaultConfig()`, off in `BaselineConfig()`. The zero value is today's policy. An arena contestant `heuristic-noplan` is `DefaultConfig()` with `PlanTurnMana` off, so a run can measure the plan alone ([Q8](#questions-for-the-owner-answered)). `heuristic-baseline` stays the frozen pre-S66 policy (ADR 0126 owner decision 5): this ADR changes no price.

**The runs** are ADR 0126 §8's, with `heuristic-noplan` in place of `heuristic-baseline` in run 2:

1. **Run 1, the four-deck rotation** on today's curated decks: `boteval arena --seats heuristic,heuristic,heuristic,heuristic --decks <the four> --games 64 --rotate --seed 1`.
2. **Run 2, plan against no plan:** two `heuristic` and two `heuristic-noplan`, 48 games each way round the decks (96 games).
3. **#2668's run:** simic-ramp ×4, `--rotate --lockstep`, seeds 1–40 and 1000–1119, for Harrow's use.
4. **The suite** and **the nightly gates**, as ADR 0126 §8 items 3 and 4.

**New arena numbers** (PR 2, before any behaviour change), per contestant and deck:

- **Stranded mana:** in each of the bot's own turns, the mana it could still make at its last pass in its last main phase, and whether a cast was on offer then. Reported as the share of turns that ended with 2 or more mana unspent and a cast still on offer.
- **Plan misses:** windows in which the previous window's plan named a next member that is not offered now, though no other seat acted in between.

**Acceptance** ([Q9](#questions-for-the-owner-answered)):

| # | Measure | Bar |
|---|---|---|
| P1 | Rocks and dorks offered with an open deficit (ADR 0126's A2, as PR 9 measured it; 68% at S66's exit) | used in **≥ 80%** of the games in which each was offered (run 1) |
| P2 | Turns ending with ≥ 2 mana unspent and a cast on offer (run 1) | **at most half** of `heuristic-noplan`'s share |
| P3 | Plan against no plan (run 2) | not detectably worse: the `heuristic` interval's upper bound is not below 25%. The PR reports whether its lower bound clears 25% |
| P4 | Harrow (run 3) | use rises against `develop` on the same seeds, with no win-rate regression (#2668's acceptance) |
| P5 | Suite | every gated position passes, including #2668's two and this ADR's new ones; no tag's agreement falls |
| P6 | Health (runs 1–3) | 0 stalls; rejected moves not above `heuristic-noplan`'s; turns p50 within ±3; plan misses under 5% of planned windows |
| P7 | Speed | the heuristic's decision p99 within 5 ms of `heuristic-noplan`'s |

**Positions** (proposals; the owner reviews every label, and none is gated before that):

- `rock-before-the-two-drop` (seq 133): T3, three lands untapped (Island, Field of the Dead, Exotic Orchard), Ornithopter of Paradise and Arcane Signet in hand. Accept "Cast Arcane Signet". Reject "Cast Ornithopter of Paradise".
- `signet-then-uro` (seq 226): T5, four lands including a Forest, Uro and Arcane Signet in hand. Accept "Cast Arcane Signet". Reject "Cast Uro, Titan of Nature's Wrath".
- `signet-then-the-commander` (seq 292): T6, six mana, Tatyova in the command zone with no tax. Accept "Cast Arcane Signet". Reject "Cast Tatyova, Benthic Druid from the command zone".
- `two-spells-over-the-taxed-commander` (seq 402): T8, eight mana, Tatyova with {2} tax, Oracle of Mul Daya and Harmonize in hand. Accept "Cast Oracle of Mul Daya" and "Cast Harmonize". Reject "Cast Tatyova, Benthic Druid from the command zone".
- `cantrip-before-the-permanent`: the `cantrip-with-leftover-mana` board, re-captured from a game on a view that carries the declared purposes. Accept "Cast Night's Whisper" only, as the owner asked on #2458 ([Q10](#questions-for-the-owner-answered)).

### Amendment 2026-10-09: an opponent's tax against the plan

**The owner's decision of 2026-10-09** (#2458, PR 4b's owner question 3, option a).

In PR 4b's run 1, the largest class of plan misses was an opponent's Rhystic Study or Smothering Tithe tax that the bot paid between two of the plan's moves: 28 of 52 misses. In run 3's simic pool it was 49 of 64. The first member's cast or draw raises the "pay {N}?" prompt. The bot paid every tax it could, and the tax spent the mana the next member needed.

**The rule.** The bot may be asked to pay an opponent's optional mana tax: Rhystic Study, Mystic Remora, Esper Sentinel, Smothering Tithe, or any prompt of the same shape. When paying it would leave the turn plan's next member unpayable this turn, and declining would leave that member payable, the bot weighs the two:

- **What the tax prevents.** This is read from the triggered rows of the prompt's source, the opponent's permanent, through their declared purpose (ADR 0126 §6). `draws` is a card for that opponent, and `tokens` a token for them. A Treasure is priced like any token. Both go through the existing gift pricing (`giftsValue`, ADR 0126's amendment of 2026-10-08): `Hand` per card and `TokenWeight` per token, weighed by `OpponentMean` and `OpponentMax`. No new weight. In PR 4d's runs a card for one opponent cost the bot 0.40 to 1.80: more when that opponent is the strongest seat, or one of fewer opponents.
- **What the next member is worth.** This is its price (`valueOf`) in the window that chose the plan.

The bot declines the tax when the member is worth more, and pays it otherwise. When paying still leaves the member payable, the answer is unchanged. It is also unchanged when the source declares no gift, and when no plan was chosen this phase. The mana check is §2's model. The member's mana is counted after the tax is paid, plus the mana that the members still on the stack add once they resolve.

**What the policy now remembers.** (The [held-instants amendment](#amendment-2026-10-09-held-instants) below adds a second memory, the cards a plan held, kept for the turn.) A tax prompt offers only pay and decline (`legal.choiceMoves`), so the window that answers it cannot rebuild the plan. The policy remembers the members of the plan chosen in the last sorcery-speed window of its own turn: each card, its mana, its price and the mana it adds. A later sorcery-speed window that chooses no plan clears this memory. It is read only in the same turn and phase, and only for a member still in hand or in the command zone that is not held for the end step. This is the one exception to §3's "the plan is not stored". Replaying a tax window offline answers it as if no plan was chosen, unless the plan's window is replayed first on the same policy. It is game-independent policy state, like the aggression rotation, and not game state. The snapshot does not change.

**Catalog.** Each tax card declares its gift on its triggered row. Rhystic Study, Mystic Remora's cast trigger and Esper Sentinel declare `draws: 1`. Smothering Tithe and Kazuul, Tyrant of the Cliffs declare `tokens: 1`. `TestCuratedDeckPurposes` requires the declaration on Rhystic Study and Smothering Tithe, the two curated cards. A ward prompt is never weighed this way: its decline counters the bot's own spell. The bot skips any prompt whose source is a target of the bot's own stack item.

**Config.** `Config.PlanWeighTaxes`, on in `DefaultConfig()` and off in `BaselineConfig()`.

**Measurement.** The arena's A2 rows gain the owner's count (#2435), next to today's every-offer count. These are the seat-games in which each rock or dork was offered while the seat's mana deficit was open, and the seat-games among those in which it was used. The deficit is the heuristic's own (`rampFor` under `DefaultConfig`, exported as `heuristic.DeficitOpen`). Before, it could only be read from a decision log.

### Amendment 2026-10-09: a rock against a spell over two turns

The owner's decision on PR 4b's question 1. PR 4b's diagnosis found the largest class of rocks left in hand while the deficit was open to be (d): this turn's mana pays for the rock or for the spell the plan takes, not both, and the spell prices higher. Arcane Signet (+0.80) loses to a two-drop (+1.59) on two lands. Casting the rock now and the spell next turn is a question about two turns, which §3 does not ask.

**When it runs.** In the bot's own main phase with an empty stack (§1), after the plan has chosen the turn's line: the plan's members, or the single move `decideGeneral` takes when no plan is chosen. It looks at each plan candidate (§1) whose price carries ADR 0126 §2's ramp premium, which means the deficit is open: a rock, a dork, or a ramp spell. It runs only when that candidate is not in the line and §2's model cannot pay for the candidate and the line together. A line that holds a move the plan cannot model (an activation, a cast with a non-mana cost) is left alone. `Config.PlanTurnMana` must be on.

**The comparison.** Two orders, each over this turn and the next:

```
A = value(the best set holding the source, this turn)
    + PlanNextTurnDiscount × value(the best set next turn's mana buys, with the source on the battlefield)
B = value(the line, this turn)
    + PlanNextTurnDiscount × value(the best set next turn's mana buys, without it)
```

The bot takes A when it is worth more and A's set clears the window's bar (§3). Otherwise it keeps the line. Each set is valued as §3 values a plan, with the ramp premium shared within it, and a turn with nothing worth casting is worth 0, since the bot can pass. Next turn's set may hold any card in the bot's hand or command zone except the ones the order casts this turn. A card castable now is priced by its best plan-eligible move; a card that is not is priced by a cast from its zone that names no target. A card offered now only with a cost the plan cannot hold is left out. Only the hand, the command zone and the mana model are read. Nothing hidden is used and no opponent is simulated.

Line B may cast the source next turn. So when both orders cast the same cards over the two turns, the comparison reduces to which card is worth more now, and the spell goes first. The source goes first only when its mana lets next turn buy more: the four-drop on curve, or two spells where there would be one.

**Next turn's mana** (`nextTurnMana`):

- every mana permanent the bot controls, tapped or not, since each untaps in the bot's untap step (CR 502.3). A creature counts too, because by then it has been under the bot's control since the turn began (CR 302.6);
- one land, if a land is in hand, for next turn's land drop. A land drop still available this turn is taken first (§1), so a land left in hand is next turn's;
- the mana sources the order's casts this turn leave on the battlefield, and one mana of any colour for each land a ramp spell's purpose puts onto the battlefield;
- not the mana pool, which empties first.

Each source is read the way §2 reads one, filters included.

**The discount: `PlanNextTurnDiscount`, 0.75.** Next turn's casts count three quarters of this turn's. A value is needed, because at 1.0 the comparison would put a rock first whenever the same cards land over two turns, giving up a turn of the spell for nothing. 0.75 is chosen for three reasons. Next turn is a full table round away, and each opponent acts before it comes. A permanent cast now has that round to block, attack or trigger. And what the bot plans for next turn is the least certain part of the comparison: the draw changes the hand, and removal or a counterspell can take the rock or the spell. A quarter off reflects that, and it still lets a source that brings the four-drop down a turn early outbid a two-drop. An offline re-decision of develop's run 1 windows (PR 4c) showed how much the choice matters. Of the 100 (d) windows, the comparison casts the rock in 18 at 0.50, 27 at 0.75, 29 at 0.90 and 31 at 1.00. The choice moves few windows, and 0.75 is near the plateau. It is `Config.PlanNextTurnDiscount`.

**How it sits with §4 and §2.** The comparison chooses which set is cast this turn. §4 still orders that set, so the source, a mana member, goes first, and the next window plans again from what is on the battlefield. §2's ramp premium is unchanged. In A it is counted once, in this turn's set. In B the source is cast next turn, if at all, at its premium discounted. The premium still prices the source's later turns, which the comparison does not look at. §3's shared premium applies within each turn's set.

It is `Config.PlanRockTwoTurns` with `Config.PlanNextTurnDiscount`, on in `DefaultConfig()` and off in `BaselineConfig()`. `heuristic-noplan` has the plan off, so it never runs the comparison. The decision's reason names both orders, for example `two turns: Arcane Signet now, then Siege Wurm (+x.xx) over Grizzly Bears now, then Arcane Signet (+y.yy)`, and the trace's `plan` lists A's set for this turn.

The same day, the owner decided PR 4b's question 2 as an amendment to ADR 0126 §2: [an idle late rock](0126-bots-that-play-their-decks.md#amendment-2026-10-09-an-idle-late-rock). In the turn's last main-phase window, a rock with no open deficit is cast when its mana would otherwise go unused. It is ADR 0126's price, so it applies to `heuristic-noplan` as well.

### Amendment 2026-10-09: held instants

The owner's decisions on PR 5's questions 1 (option b) and 2 (option b), #2668. Both apply under `Config.PlanHoldInstants`, which is on in `DefaultConfig()` and off in `BaselineConfig()`.

**Which instants are held (question 2).** Only an instant-speed cast whose declared purpose is ramp or draw. Ramp means lands, or mana the card adds. Draw means draws or tutors. Removal, burn and flash creatures are never held, and they are cast as members like any other. §5's two exceptions still apply to a ramp or draw instant: it is cast now if a later member needs its mana, or if it draws with mana left after it.

**A plan of one (question 1).** This resolves the conflict between §3 and §5. §3 says a plan of one is today's choice. §5 says "if every remaining member is held, the bot passes", which happens in a later window, after the members cast this turn have resolved. By then the plan has been rebuilt from the view, and the held member is a plan of one.

- A lone instant is held only when it is what remains of a plan chosen earlier in the same turn that held it. The §5 rule is checked again for it, as a plan of one.
- Every other plan of one is today's choice, as §3 says. A Harrow alone in a first main phase, with no plan this turn, is cast. This is the gated position `harrow-sacrifices-the-tapped-land`.

**What the policy now remembers.** This is the second exception to §3's "the plan is not stored", beside the tax memory of the [amendment above](#amendment-2026-10-09-an-opponents-tax-against-the-plan), which keeps a plan's members for the phase.

- The policy keeps the cards that each plan chosen this turn held, by instance, until the turn ends. A new turn forgets them.
- It is game-independent policy state, like the aggression rotation, and the snapshot does not change.
- The trace records it. The window that chose the plan marks its held members (§7). A window that holds a remainder records that card as a held member of a plan of one, with the reason `plan: held for the end step before my turn`.
- So a replay of the turn's windows in order on one policy rebuilds the memory. Replaying the remainder window alone answers it as if no plan was chosen this turn.

**Harrow as a member.** §1's member rule leaves out casts with a sacrifice cost, but §2 and §5 name Harrow as a member. Under this switch, a cast whose only other cost is sacrificing lands that its own purpose more than replaces is a member: #2469's land swap. Its lands are counted net of the land it sacrifices.

### Amendment 2026-10-14: which source pays a generic cost ([#3604](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3604))

**Why.** "Rock first" (§1's order, and the engine's `orderUnusedByGenericPreference` before it) says which kind of source the auto-tapper reaches for. Three agents at the table showed it is not enough: Sol Ring tapped for a lone {1} (Abrade, {1}{R}) floats a {C} nobody asked for; a Forest tapped for Skullclamp's {1} left no green for the second green spell in hand; and a filter land (Rugged Prairie, {R/W}, {T}: Add {R}{R}, {R}{W} or {W}{W}) fed by a Mountain made only one {W} and tapped Sacred Foundry for the other, leaving an {R} floating. This amendment answers the issue's question 1. It does not answer question 2 (a way for a text seat to name its payment sources); that is a separate decision.

**What changes.** Only the order of the engine's payment planner, never what it can pay. Every candidate source is still a candidate and the plan search is as complete as before, so the legal-move list, the strict gate and the bots still agree on what is affordable.

1. **A source the cost uses in full beats one that would overshoot.** When the generic recruit's first choice would make more mana than the cost still needs (Sol Ring's {C}{C} for one {1}), it takes the first candidate that fits instead. The swap stays inside one group: candidates that agree on every tier the order already ranks above colour count (the card's wish, hand, sacrifice, energy, pain and frozen tiers) and on the hand demand of item 2. So a Treasure is never cracked, nor a Spirit Guide exiled, to save a spare {C}. With no source that fits, the overshooting one is used as before. Sol Ring alone still pays a {1}.
2. **A colour the rest of the hand needs is spent last.** Each candidate carries `HandDemand`, the number of distinct colours it can make that a card in the controller's hand or command zone prints in its mana cost (hybrid symbols count for each colour). The generic order ranks lower demand first, below the tiers and above colour count. A Forest pays Skullclamp's {1} only after the Mountain, when a green spell waits. Demand outranks fit, so with a green spell waiting a lone {1} is paid by Sol Ring (one {C} floats) rather than by the Forest. The hint reads printed mana costs only and costs one string scan per card in hand. *Changed 2026-12-17 ([below](#amendment-2026-12-17-a-colour-is-kept-only-when-it-is-short-6704)): it leaves out the spell being cast, and a colour counts only when it is short.*
3. **A filter land fills its own slots first.** In the costed planner (#2455), a source the plan already spends (a chain member, or floating mana) is tried before one it would have to tap. Mountain pays {R/W}, Rugged Prairie makes {W}{W} for Puresteel Paladin, and Sacred Foundry stays untapped. Both passes still try every source, so the same plans exist.

**What it does not do.** It does not choose for a player: a player who wants a different source still locks sources in the mana preview, as before. The generic order inside the costed planner uses item 2 but not item 1, because the number of units still owed there depends on which owner is being paid. The heuristic bot's own mana model (§2) is unchanged; the plan-miss counter in the bounded bot run is what says whether the two drifted.

**Back-outs** are in `autotap_source_choice_test.go`: removing the fit swap fails the Sol Ring and Abrade tests, zeroing the hand demand fails the Omnath and commander tests, and trying unused sources before used ones in the costed planner fails the Puresteel Paladin test.

### Amendment 2026-10-16: restricted mana counts for the casts it admits ([#3976](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3976))

**Why.** §2 left out every mana ability whose mana may be spent only on some spells, because "the model cannot tell which casts it pays for". [ADR 0040's amendment of 2026-10-16](0040-mana-pipeline.md#amendment-2026-10-16--restricted-mana-is-planned-for-a-cast-it-admits-3874) made auto-pay and the enumerator plan such a row for a cast its restriction admits. So the bot's moves already used Cavern of Souls and Delighted Halfling, but its plan did not count them: an Elf deck with Cavern named for Elf and one Forest saw one Elf's worth of green mana where auto-pay would pay for two. The bot then underplanned and cast one Elf in a turn where it could have cast two.

**What changes.** `Config.PlanRestrictedMana` (on by default, off in `BaselineConfig`):

1. **A unit carries its restriction.** A mana in the model is a `manaUnit`. Its low byte is what it was before: the colours and {C} any cost may spend, plus the pain bit. A source with a restricted row also carries the colours that row makes and a restriction class, a small number for the row's restriction list, numbered once per decision (`manaClasses`). A Delighted Halfling is one unit: {C} for any cost, or any colour for a legendary spell. An Ancient Ziggurat, which has no plain row, is one unit that pays nothing except for a creature spell.
2. **One activation, no mixes.** A source's plain and restricted rows are overlaid only where nothing the model could spend is a mix that neither row makes (`restrictedOverlay`). That holds when there is no plain row, when each row makes one mana, or when the restricted row makes at least as much and each of its mana pays what the plain row's does (Eldrazi Temple). In any other case the source is its plain row alone, as before. A restricted row with a mana cost or a life cost is left out.
3. **The cast decides, through the engine's matcher.** A cast's cost admits a class when `protocol.ManaRestrictionsAdmitCast` says the class's restriction list admits the spell. That function builds a cast's spend context from the card's projected type line, colours, changeling keyword and the zone the cast comes from, and asks the same matcher the pool solver uses (`game.CastAdmitsRestrictedMana`). The policy still does not import `internal/game` (ADR 0033 §3), and the tag grammar is not written a second time. A symbol-level tag (`not:generic`, Jegantha) admits nothing, as in auto-pay.
4. **Spend order.** On a cost that admits it, restricted mana is spent before other mana, after the pain tier. This matches auto-pay, which ranks the rider source and the restricted source ahead of mana any cast could spend. On a cost that does not admit it, a unit with no plain row is set aside and kept for the members after. A filter's input never takes restricted mana, because that payment is an activation.
5. **The view says what Cavern says.** Cavern of Souls' restriction is computed from its chosen type (`RestrictionsFunc`), and the projection copied only the declared list, so the row reached the wire with no restriction. The battlefield pass now stamps the computed list (`ManaAbilityRestrictionsLocked`): `["purpose:cast", "type:Creature", "subtype:Elf"]`. Without that, turning this on would count Cavern's colour for every spell.

The floating pool is unchanged: a pool run on the wire has no restriction, so restricted mana already in the pool counts as plain mana, as it did before.

**Measured.** 24 four-seat lockstep games, seed 1, all four chairs on `simic-ramp` (the arena deck with Delighted Halfling; Tatyova and Uro are the legendary spells it admits), `origin/develop` against this branch. The results were identical: the same 24 winners on the same turns, 22 stranded of 865 own turns (2.5%) both times, and 35 plan misses of 708 planned windows (4.9%) both times. In that deck the Halfling's colour is never the mana that decides a plan, because Forests and Islands already cover Tatyova's {G}{U} and Uro's {G}{U}. No arena deck has Cavern of Souls. The unit tests are the evidence for the change: `TestPlanCountsCavernManaForTheElvesItNames` (two Elves are a plan with Cavern and a Forest, an Elf and a Goblin are not, and neither is a plan with the switch off) and `TestRestrictedOnlyManaWaitsForTheCastItAdmits`.

**Back-outs.** Default the config off and `TestManaModelCountsARestrictedRowForTheCastsItAdmits` fails. Drop the class check in `manaUnit.payable` and the Goblin case of `TestPlanCountsCavernManaForTheElvesItNames` fails. Drop the set-aside in `payMana` and "a sorcery's {1} is not paid by it either" fails. Drop the view stamp and `TestCavernsRowCarriesItsChosenTypeRestriction` fails.

### Amendment 2026-12-17: a plain source pays before a utility source or a mana creature ([#6690](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6690))

**Why.** The amendment of 2026-10-14 ranks generic payment by colour count, so colourless comes first. A Strip Mine, a Rogue's Passage or a Mind Stone makes only {C}, so the auto-tapper tapped it ahead of the basic beside it. It also had no key for a creature's own mana ability: Llanowar Elves and a Forest tied, and board order decided. A player who clicks "Auto-tap & cast" lost a land's ability for the turn, or a blocker, when a plain land would have paid. The bot works around this with `locked_sources` ([bot.md](../bot/6677-which-sources-pay-for-a-cast.md)). Players had only the preview's lock.

**What changes.** As before, only the order of the engine's payment planner changes, never what it can pay. Each candidate carries `Keep` (`game/autotap_keep.go`), read off the permanent as it is now:

1. **Plain**, the default: a basic, a dual, a Sol Ring.
2. **Utility:** a noncreature permanent with an activated ability that is not a mana ability (Strip Mine, Kessig Wolf Run, Mind Stone). Once it is tapped for mana, that ability waits until it untaps.
   Since 2026-12-25 ([#8275](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8275)) it is also a permanent with a mana row that has a mana cost and an output computed from the board (Nykthos, Shrine to Nyx; Cabal Stronghold; Crypt of Agadeem). Tapped for its plain row, it gives up the big row for the turn: a {1} paid with Nykthos's {C} beside three Islands at devotion 4 left 3 mana where an Island left 4. A filter land's fixed output is not computed and keeps the plain rank.
3. **Mana creature:** a creature tapped for its own mana ability. It cannot attack, or block until its controller untaps. A creature's granted mana (Cryptolith Rite) is already a last resort.

Both comparators rank lower `Keep` first. In the coloured pass the key sits below the wish, the once-a-turn, hand, sacrifice, energy, pain and frozen tiers, the spell's riders and restricted mana, and above restrictiveness, so a dual land pays a {G} before an Elf. In the generic recruit it sits below the same tiers and below item 2's hand demand, and above colour count. So a Forest pays a {1} before a Mind Stone. A Treasure, a painland's coloured half or a once-a-turn ability is still never spent to keep an Elf untapped, and an Island a held Counterspell needs is kept over the Elf. `sameGenericGroup` includes `Keep`, so item 1's fit swap never crosses it.

**Never weaker.** The candidates are the same. The solver backtracks, so the order can change whether a plan is found only through the shared search and pain budgets. When the new order finds no plan, the ordinary planner tries once more in the old order (`withoutKeep`), and so does the costed planner when its search budget ran out. Every cost that paid before still pays.

**What it does not do.** A player who wants the Elf tapped and the Forest kept still locks the Forest in the preview. The preview (`GET /games/{id}/auto-tap-preview`) reads the same planner, so it shows the new choice before the cast is confirmed, with no client or wire change.

**Back-outs** are in `autotap_keep_test.go`: dropping the key from `sortTapSources` fails the {G} and Kessig Wolf Run tests, and dropping it from `orderUnusedByGenericPreference` fails the Strip Mine and Mind Stone tests.

### Amendment 2026-12-17: a colour is kept only when it is short ([#6704](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6704))

**Why.** Item 2 of the amendment of 2026-10-14 marks a source as needed when any card in hand prints one of its colours. It counted the spell being cast, which is still in hand while the planner runs, and it never asked how many sources of the colour were left. One {B} card in hand made every Swamp "needed", so with the #6690 order every Strip Mine and Mind Stone paid generic ahead of the Swamps. Warren Soultrader ({2}{B}) was paid with Command Tower, Phyrexian Tower and Strip Mine, with three Swamps untapped.

**What changes.** Again, only the order.

1. `handColorDemand` leaves out the card the payment casts (`ManaSpendContext`'s spell). For each colour it counts the most symbols that any **one** card in the hand or command zone prints, rather than the sum over all of them.
2. Before each pick, the ordinary generic recruit re-marks every unused candidate (`stampScarceDemand`). A colour counts for a source only when the permanents still untapped that make it, after what the plan has already taken, are no more than that count. So tapping one more would leave that card unpayable. With five Swamps and a Village Rites in hand, Swamps pay the generic. With three, one pays the {B}, one pays a generic, and the Strip Mine pays the other generic, so the last Swamp stays for the Rites.
3. The costed planner (#2455) keeps the gather's coarser mark: any colour another card prints.

**Back-outs** are in `autotap_paid_demand_test.go`: counting the paid card fails `TestAutoTapDoesNotKeepAColorForTheSpellBeingCast`, and dropping the re-mark fails `TestAutoTapSpendsAPlentifulColorBeforeAUtilityLand` and `TestAutoTapKeepsAsManyOfAColorAsOneCardNeeds`.

### Amendment 2026-12-17: a colour is kept only for a card the mana left can pay ([#6777](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6777))

**Why.** The amendment above keeps a source back when a card in hand would run short of its colour, whatever that card costs. Every source untaps in its controller's next untap step, so keeping a Mountain for a five-drop that one land cannot cast keeps nothing, and the Strip Mine or the Elf beside it pays instead. The mark also read each mana ability on its own. A painland's {C} and an Urborg-ed Hallowed Fountain's {B} looked like they made no colour, or one. Tapping the permanent for them still spends the colours its other abilities make. In an audit of the engine's own plan (all four seats `heuristic-nokeepmana`, seeds from 19000, curated tables A–C and wide table D, 100 games, 4,708 casts), 163 casts tapped a utility land or a mana creature when plain sources would pay. 102 of them kept nothing that any card in hand could use.

**What changes.** Again, only the order.

1. A card in the hand or the command zone counts toward the mark only when its printed mana value (X as zero) is no more than the mana the untapped sources will still make after this payment: the most slots each permanent not yet spent makes, less what the generic recruit still has to pay (`stampScarceDemand`). A land the controller can still play from hand this turn counts as one more source.
2. A permanent's colours are those of all of its candidates, in the scarcity mark and in the colour-count tier (`permanentGenericTiers`). So a painland's {C} ranks with its coloured half, and a Hallowed Fountain under Urborg ranks with the duals.

**Back-outs** are in `autotap_affordable_demand_test.go`. Counting every card again fails `TestAutoTapHoldsNoColorForACardTheRestCannotPay`. Reading the candidate's own colours fails `TestAutoTapHoldsAPainlandsColorWhenItsColorlessWouldPay` and `TestAutoTapRanksAPermanentByAllTheColorsItMakes`. Three older tests held a colour for a card that the mana left could not pay. They now hold it for one it can: a one-mana blue spell, a {1}{B}{B} card, and a land in hand for the Omnath case.

### Amendment 2026-12-17: a Signet pays before a Treasure or a point of life ([#6779](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6779))

**Why.** The costed planner (#2455) funds a Signet's {1} from the plan's other sources, but the auto-tapper asks it only when the sources that owe nothing have no plan. When those sources can pay by cracking a Treasure, paying life (Mana Confluence, a painland's coloured half), exiling a card from hand, spending energy or a once-a-turn ability, they do. A Signet that the same lands could fund is never considered, although it pays with nothing spent but taps. The tiers' own rule (#1215, #2392) is to reach for those only when nothing cheaper can pay. Lotus Cobra was paid with Hinterland Harbor and a Treasure beside a Simic Signet.

**What changes.** When the ordinary plan spends a dear source (`dearSource`: the sacrifice, granted-creature, hand, once-a-turn, energy, pain and table tiers), the costed planner is asked once more over the candidates that are not dear (`cheapSource`). The filter works per candidate, so a painland's {C} may still fund a Signet while its coloured half may not. The costed plan is kept only when the payment would fund the cost with it, by the same clone check the payment itself is held to (`planFundsLocked`). Otherwise the ordinary plan stands. So nothing payable becomes unpayable, and a cost whose plan spends no dear source is planned exactly as before.

**Back-outs** are in `autotap_dear_costed_test.go`. Dropping the retry fails `TestAutoTapFundsASignetBeforeCrackingATreasure` and `TestAutoTapFundsASignetWithAPainlandsColorlessRatherThanItsPain`. `TestAutoTapStillCracksATreasureWhenNoSignetPlanExists` is the guard.

### Amendment 2026-12-18: the payment is weighed whole against the held cards ([#6857](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6857), [#6858](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6858))

**Why.** The marks of the amendments above rank sources one at a time and colour by colour. In a round-12 audit of 308 four-seat games (25,440 auto-tapped payments, each replayed for a player who casts with `auto_tap` and no locks), 45 payments left a held card unpayable that another payment of the same cost kept payable. Terminate's {B}{R} needs two colours from two sources, and the per-colour mark saw the Mountain as spare because a Talisman also makes red. Boros Reckoner's {R/W}{R/W}{R/W} was paid with the two Plains Seal of Cleansing needed, because the coloured pass has no mark at all. Separately, 108 payments tapped a utility land, a rock or a mana creature where a plain source would do. One cause: a land the player can still play counted as mana but not as a source of its colour, so Mind Stone was tapped to keep back a Plains the land drop would have replaced.

**What changes.** After the ordinary planner finds a plan, `keepHeldCardsLocked` (`autotap_held.go`) asks what a player paying by hand asks: after this payment, which of my held cards could I still pay for? A held card is a nonland card in hand or the command zone whose printed cost has a colour, other than the spell being paid for. *Changed 2026-12-18 (#6938): or any other pip a particular source must pay, such as {C}, so Urza's Tower is no longer spent on a generic pip while Eldritch Immunity {C} waits.* A card counts as payable when the planner can pay its printed cost from the sources this payment leaves. A land from hand, played first, counts while the player has a land drop left. *Changed 2026-12-24 ([#7767](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7767)): only a land that could tap this turn, so not one whose own entry is always tapped (Barren Moor) or one that would be a summoning-sick creature (Dryad Arbor, CR 302.6); and a filter land counts only what its free abilities make, so Mystic Gate counts {C} ([#7770](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7770)).* The check then tries the plans the planner finds with one more of the planned permanents left out, hill-climbing from the best so far, at most 24 plans. It takes a plan that leaves more held cards payable. With equal counts it takes the plan that taps fewer `Keep` sources, then the one that leaves more untapped sources of a colour a held card needs. It takes a plan only when it spends nothing the first plan did not: no more dear sources (`dearSource`), life, energy or taps, no frozen source the first plan avoided, no fewer wished or colour-read sources, and no worse riders. It never leaves out a permanent the cast sacrifices.

**Never weaker.** The alternatives are plans of the same cost from the same candidates. A caller's locks and exclusions stay excluded, so a lock still overrides. A changed plan is carried out on a clone first (`planFundsLocked`) and is dropped if it would not fund the cost, so every cost that paid before still pays. The affordability probe the enumerator asks (`AutoTapTopUpForEffectExcluding`) skips the check, since its answer cannot change. The preview (`AutoTapPlanToppingUp`), the enumerator's plan (`AutoTapPlanToppingUpForEffect`) and every payer read the same planner, so they show and pay the same plan.

**Back-outs** are in `autotap_held_card_test.go` and `autotap_spare_keep_test.go`. Dropping the check fails `TestAutoTapKeepsTheForestForAHeldTwoColorCard`, `TestAutoTapPaysAHybridWithTheColorNoHeldCardNeeds`, `TestAutoTapCountsTheLandDropAsASourceOfItsColor`, `TestAutoTapKeepsAStripMineWhenTheLandDropCoversTheColor` and `TestAutoTapLeavesTheStripMineWhenTheLandDropMakesTheColor`. `TestAutoTapSpendsNoTreasureToKeepAHeldCard` and `TestAutoTapStillTapsTheRockWhenTheColorIsShort` are the guards. #6777's land-drop test now holds a Plains in hand instead of a Mountain. With a Mountain the land drop makes the red itself, so the Strip Mine is no longer tapped.

### Amendment 2026-12-18: a payment does not strand a Signet ([#6931](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6931))

**Why.** The costed planner (#2455) is asked when the sources that owe nothing have no plan, or (#6779, #6834) when their plan spends a dear source or taps a `Keep` source. When plain lands pay, a Signet is never considered. That is right while a land is left to pay the Signet's {1} later. But a payment that taps the last lands and leaves the Signet untapped strands it: nothing is left to activate it with, and its mana is lost for the turn. In a round-13 audit (209 four-seat games, every auto-tapped payment replayed for a player who casts with `auto_tap` and no locks, and compared with every payment reachable by locking sources), this was the commonest payment that left the player less mana than another payment of the same cost: Harsh Mentor {1}{R} paid with Smoldering Marsh and a Swamp beside Rakdos Signet, Withering Torment {2}{B} with three Swamps beside it. A player paying by hand taps a Swamp into the Signet and keeps the other land. The same holds for a Signet the cast sacrifices (Deadly Dispute): it leaves anyway, so a land that funds it on its way out is a land saved.

**What changes.** When the ordinary plan leaves a costed source it can no longer fund (the cast sacrifices it, or its cost is more than the mana the plan leaves untapped), the costed planner is asked once more over the plain candidates (`plainSource`: nothing dear and no `Keep` source). Its plan is kept when it leaves more mana to make (`manaLeftAfter`: each untapped permanent's largest output, plus each costed source's net gain when the mana left could pay a costed source's cost), keeps as many held cards payable and taps no more `Keep` sources (the [held-cards check](#amendment-2026-12-18-the-payment-is-weighed-whole-against-the-held-cards-6857-6858)'s judge), spends nothing the first plan did not, and funds the cost on a clone (`planFundsLocked`). A Signet the lands left could still fund is left alone, so two Swamps and a Signet still pay {B} with one Swamp (`autotap_stranded.go`).

**Never weaker.** Both plans pay the same cost from the same candidates. A caller's locks stay excluded, and the affordability probe skips the check. The preview, the enumerator's plan and every payer read the same planner.

*Extended 2026-12-18 (#6953):* the check also runs when the ordinary plan leaves a held card unpayable, since the held-cards check tries only the ordinary planner's plans. It then weighs the costed planner's plan and those with one more of its ordinary sources left out (at most 24), and takes one that leaves more held cards payable, or as many and more mana, under the same bounds. Propaganda was paid with both Islands beside Dimir Signet while Counterspell and Mana Drain waited; the Swamp now funds the Signet and the Islands stay (`TestAutoTapFundsASignetToKeepAHeldCardsLands`, guard `TestAutoTapLeavesTheSignetWhenNoHeldCardNeedsTheLands`).

**Back-outs** are in `autotap_stranded_test.go`. Dropping the check fails `TestAutoTapFundsASignetTheLandsWouldStrand`, `TestAutoTapFundsASignetBeforeTappingOut` and `TestAutoTapFundsTheSignetDeadlyDisputeSacrifices`. `TestAutoTapLeavesASignetTheLandsCanStillFund` and #2455's `TestSignetIsNotTappedWhenALandPays` are the guards.

### Amendment 2026-12-18: a payment uses the mana it makes ([#6933](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6933))

**Why.** The [amendment of 2026-10-14](#amendment-2026-10-14-which-source-pays-a-generic-cost-3604) prefers a source whose output the cost uses in full, but only between sources the generic order cannot otherwise tell apart. So a colour the hand might want (`HandDemand`) still had Sol Ring pay a lone {1} beside a spare Mountain, and the greedy fit took Adarkar Wastes' {C} for Windfall's {2} and then needed Thran Dynamo anyway, floating two. The [held-cards check](#amendment-2026-12-18-the-payment-is-weighed-whole-against-the-held-cards-6857-6858) would have found the better plan, but it ran only when a held card or a `Keep` source was at stake. In the round-13 audit (#6931) this was the commonest payment that left the player less mana than another payment of the same cost.

**What changes.** `keepHeldCardsLocked` also runs when the plan makes more mana than the cost asks for (`overshoots`). Its score gains a key after held cards payable and `Keep` sources tapped and before colour coverage: the mana the untapped sources can still make (`manaLeftAfter`). Its thrift rule is unchanged, so it never spends a Treasure, life, a card or an extra tap to keep mana. The key, and the overshoot trigger, count only for a plan that spends no dear source: a costless once-each-turn ability such as Vivi Ornitier's {0} stays a last resort (#1621), so Island and Vivi still pay {2}{U} with Vivi's surplus floating rather than Vivi alone. Kessig Flamebreather {1}{R} beside two Mountains, Sol Ring and a Treasure is now paid with the Mountains: the second Mountain was held for Purphoros {3}{R}, which neither payment leaves payable. When the Mountain is a held Lightning Bolt's only red, Sol Ring is still tapped, because held cards come first.

**Back-outs** are in `autotap_overshoot_test.go`. Dropping the key or the trigger fails `TestAutoTapKeepsSolRingWhenTheLandsPayInFull`, `TestAutoTapKeepsSolRingForAColorlessHeldCard` and `TestAutoTapDoesNotTapALandBesideADynamoThatPaysAlone`. `TestAutoTapStillOvershootsToKeepAHeldCardsColor` is the guard.

### Amendment 2026-12-18: a firing rider yields to a held card ([#6954](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6954)); a Signet is a source left ([#6858](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6858))

**Why.** The held-cards check refused any plan with a worse `rider` than the first. So a spend rider that fires on the spell (#3853: Path of Ancestry's scry) ranked above every held card, and Path was tapped for its scry 1 even when the colour it would have kept was the only way to cast a held card this turn. The round-13 audit counted 8 such payments in 209 games: Forest and Path paid Cankerbloom while Atraxa, the commander, waited for Path's colour. Separately, the check counted only the sources that owe nothing as sources left for a held card, so a Signet left untapped was no source, and a mana creature was tapped to keep a land whose colour the Signet would have made.

**Decision.** The owner's direction for the round-13 routines (2026-12-18) is #6954's recommended option (a): a plan that leaves more held cards payable may give up a firing rider. Riders still decide between plans that leave the same held cards payable.

**What changes.** After the climb above, when the plan still leaves a held card unpayable, `keepHeldCardsLocked` climbs once more (`climbHeldLocked`) from that plan over the alternatives that leave strictly more held cards payable and spend nothing else the first plan did not, riders aside. Among those it takes the one that leaves the most held cards payable, then the one that keeps the most riders, then the usual order. A plan that leaves as many held cards payable never gives up a rider, so Forger's Foundry with nothing held at stake is still tapped for its rider. And a held card counts as payable from a Signet left untapped, funded from the other sources left (`autoTapCostedPooledLocked`, with no floating mana: the pool is the payment's).

**Never weaker.** The bounds of the check are unchanged: plans of the same cost from the same candidates, locks and exclusions kept, the changed plan funded on a clone first.

**Back-outs** are in `autotap_held_rider_test.go`. Dropping the second climb fails `TestAutoTapGivesUpAFiringRiderForAHeldCard`'s held-{R} case; its held-{W} and nothing-held cases are the guards that the rider still wins. Dropping the costed count fails `TestAutoTapCountsASignetLeftAsASourceForAHeldCard`. `TestAutoTapKeepsAManaCreatureWhenTheLandsCoverTheHeldCard` pins #6858's mana-creature case (seeds 21417, 21201).

### Amendment 2026-12-18: the costed plan and the plans the hill-climb cannot reach are weighed too ([#6988](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6988), [#6989](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6989))

**Why.** A round-14 audit (tapaudit6: 209 four-seat games on eleven mixed tables, every auto-tapped cast replayed for a player who casts with `auto_tap` and no locks, and compared with every payment reachable by locking sources) found 56 payments in 12,328 that left the player worse off than another payment of the same cost. The two commonest causes (20 of them) are these. First, when no plan from the sources that owe nothing pays, the payment takes the costed planner's plan (#2455): the shortest Signet chain, funded from whichever source its order meets first. None of the checks above ran on it. So The Ur-Dragon was paid with Birds of Paradise or Llanowar Elves where a second Signet in the chain paid the {1}, Mulldrifter spent the Command Tower a held Llanowar Elves needed to fund a Signet another Signet could fund, and Sol Ring funded a Signet and floated a {C} where an Island paid in full. Second, the held-cards hill-climb leaves out one planned permanent at a time and keeps a step only when it scores better, so three plans were out of its reach: with two utility lands beside plain ones (Inventors' Fair and Rogue's Passage beside seven Islands), leaving out one had the planner tap the other; and a land enchanted with Weirding Wood was tapped for its own {G} beside other Forests, which neither overshoots nor taps a `Keep` source, so the hill-climb never ran; and Sol Ring paid a lone {1} and floated because, without it, the planner kept the Plains for the hand and tapped a utility land instead.

**What changes.** After the costed fallback finds a plan, `betterCostedLocked` (`autotap_costed_better.go`) runs when the plan taps a `Keep` source, leaves a held card unpayable or makes more mana than the cost asks for. It weighs the costed plan with every `Keep` and dear candidate left out (#6834's filter), then hill-climbs over the costed plans with one more planned permanent left out, at most 24. It scores them with the held-cards judge, counting a Signet left by its net gain (`manaLeftAfter`), and takes one that scores better and spends nothing the first plan did not. After the held-cards check, `fullerPlanLocked` weighs the ordinary plan with every `Keep` source left out at once, with any permanent the plan taps for less than its largest ability left out, and with each source that overshoots left out together with the `Keep` sources, under the same score and thrift rule.

**Never weaker.** The alternatives pay the same cost from the same candidates. A caller's locks and exclusions stay excluded, so a lock still overrides. A changed plan is carried out on a clone first (`planFundsLocked`), and the affordability probe skips both checks. The preview, the enumerator's plan and every payer read the same planner.

**Back-outs** are in `autotap_costed_fallback_test.go` and `autotap_fuller_test.go`. Dropping the costed check fails `TestAutoTapChainsASecondSignetBeforeTappingAManaCreature`, `TestAutoTapFundsASignetFromALandBeforeSolRing` and `TestAutoTapChainsASignetToKeepAHeldCardsLand` and `TestAutoTapFundsASignetFromASwampBeforeThranDynamo`; dropping the second fails `TestAutoTapLeavesTwoUtilityLandsWhenTheIslandsPay` and `TestAutoTapDoesNotTapAWeirdingWoodLandForOne` and `TestAutoTapLeavesSolRingWhenOnlyUtilityLandsWouldReplaceIt`. `TestAutoTapCostedFallbackCracksNoTreasureToSpareAnElf` and `TestAutoTapStillTapsAUtilityLandForAHeldCardsColor` are the guards.

### Amendment 2026-12-18: a widened symbol is paid cheap first; a tap trigger's damage is pain; a sacrificed source pays alone ([#6993](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6993), [#6994](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6994))

**Why.** The round-14 audit (tapaudit6) found three payments that spent life or a Treasure another payment of the same cost did not. A symbol a spend grant widened (`ColorRequirement.AnyMana`: a card cast from exile under "spend mana as though it were mana of any type") was paid by its printed colour first among every source, so a Treasure that made the {W} was cracked ahead of a Swamp that pays the widened {W} for nothing (seeds 36407, 36411). City of Brass's damage rides its "whenever this land becomes tapped" trigger, not its mana ability, so the planner read a painless five-colour land and tapped it where a rock made the colour (seed 36614). And under Goldspan Dragon a Treasure has a granted ability that adds two mana; the planner paid {1}{W} with Battlefield Forge's {W} and the Treasure's one where the Treasure's two pay alone (seed 36907).

**What changes.** `solveTapPlanLocked` first solves with every dear candidate (`dearSource`) barred from booking a widened symbol's printed colour; any mana pays that symbol, so a cheap land of another colour pays it. Only when that finds no plan does the solve run as before. Among cheap sources the printed colour still comes first (#1928), so a spell that reads the colours spent keeps its mode. A triggered row may declare `TapSelfDamage`, the damage it deals its controller when its source becomes tapped; City of Brass declares 1, and the planner adds it to the candidate's `Pain`, so it ranks with the painlands and counts against the plan's life budget like them. The trigger is unchanged: it still fires on every tap, by any route. After the solve, `sacrificeAloneLocked` takes a lone candidate of a permanent the plan already sacrifices when that candidate pays the whole cost and costs no life, energy, card or rider.

**Never weaker.** All three are ordering: the candidates and the cost are the same, a lock still overrides, and a plan is carried out on a clone first as before. A widened symbol is still paid by its printed colour when only a dear source can pay it; City of Brass is still planned when it is the only source of a colour, within the life budget; a Treasure's one-mana ability is still used when its two would not pay alone. Manual tapping is unchanged.

**Back-outs.** Dropping the cheap-first pass fails `TestAutoTapPaysAWidenedSymbolWithALandBeforeATreasure` and `TestAutoTapPaysAWidenedSymbolAndGenericWithLandsBeforeATreasure`; dropping `TapSelfDamage` from the planner fails `TestAutoTapLeavesCityOfBrassWhenARockMakesTheColor`; dropping `sacrificeAloneLocked` fails `TestAutoTapUsesATreasuresTwoManaRatherThanAPainland`. `TestAutoTapStillPaysAWidenedSymbolsPrintedColorFromACheapSource`, `TestAutoTapStillCracksATreasureForAWidenedSymbolNothingElsePays`, `TestAutoTapStillTapsCityOfBrassForAColorOnlyItMakes` and `TestAutoTapStillKeepsAGoldspanTreasureWhenLandsPay` are the guards.

### Amendment 2026-12-18: a plan one swap away; a stranded Signet's funding is weighed; a hand-only ability keeps nothing ([#6995](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6995), [#6996](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6996))

**Why.** After the amendments above, the round-14 audit still found nine payments that tapped a utility source or a mana creature, or spent a colour a held card needed, where another payment of the same cost did neither. Replaying the seeds and restoring the table at each cast named three causes. First, the hill-climb leaves a permanent out and lets the planner split the cost afresh, and the planner may then keep the wrong lands: with Arch of Orazca left out it paid Hakbal's {6}{G}{U} with four Forests and four Islands, stranding Alandra's {U}{U}, so the climb never moved off Arch (seed 36613); the same shape took the Island Counterspell needed beside Myriad Landscape (36014), Shipwreck Marsh where Shattered Sanctum paid (36217), the Swamp Pawn of Ulamog needed for Ulalek's {C/B} (36308), and Drowned Catacomb where a Forest paid Swift End (36409). Second, when lands alone pay and strand a Signet, the costed plan is taken (#6931) with the Signet funded from whichever land its order meets first, and its alternatives were tried only when the Signet was not stranded: Orzhov Signet was funded from the Plains Doomed Traveler needed (36718). Third, a land with cycling ranked as a utility land, though cycling works only from the hand (CR 113.6), so the retry that leaves every utility source out could not pay with Sheltered Thicket out and tapped Elvish Mystic instead of funding Gruul Signet (36718).

**What changes.** After the climbs, while the plan leaves a held card unpayable or taps a `Keep` source, `swapHeldLocked` tries the plans that tap one planned permanent fewer and one named unplanned permanent instead (every other unplanned candidate left out for that solve), permanents of one name counted once and `Keep` sources swapped out first, at most `heldSearchCap` of them, judged with a solve budget of their own. It moves to the best that scores better on the held-cards judge and spends nothing the first plan did not. `unstrandCostedLocked` tries the costed plans with one more planned permanent left out also when the first plan strands the Signet and the costed plan leaves a held card unpayable. `autoTapKeepRank` counts only activated abilities that function on the battlefield (`AbilityFunctionsFromZone`). The swap is skipped when no `Keep` source is tapped and the plan already leaves every held card payable that the untapped board could pay. The swap's judge gathers through the payment's source memo (`heldSourceMemo`, #7001), as the climbs' does.

**Never weaker.** The alternatives pay the same cost from the same candidates, a caller's locks and exclusions stay excluded, the thrift rule is unchanged (no more Treasures, life, cards, energy, taps or riders), and a changed plan is carried out on a clone first (`planFundsLocked`). The Keep rank is ordering only. Manual tapping is unchanged.

**Back-outs** are in `autotap_held_swap_test.go`. Dropping the swap fails `TestAutoTapSwapsAUtilityLandForAForestThatKeepsTheHand`, `TestAutoTapSwapsTheSwampAHeldCardNeedsOutOfAHybrid`, `TestAutoTapSwapsADualForTheOneAHeldCardDoesNotNeed` and `TestAutoTapSwapsAUtilityLandForTheForestBesideABounceLand`; dropping the stranded change fails `TestAutoTapFundsAStrandedSignetFromTheLandAHeldCardDoesNotNeed`'s {2}{B} case; dropping the zone test fails `TestAutoTapCountsACyclingLandAsPlain`. Seed 36407's Wildsear (Perception Bobblehead tapped beside Thought Vessel) no longer pays that way on this branch.

---

### Amendment 2026-12-19: a neighbour left out for a fuller ability; a Signet spares a second dear source ([#7029](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7029), [#7030](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7030))

**Why.** A round-15 audit (tapaudit7: 209 four-seat games on the eleven tapaudit6 tables, seeds 37000 and up, every auto-tapped cast replayed without locks and compared with the payments reachable by locking sources) found 44 worse payments in 12,704; 27 are the rider tier the owner set, and the two commonest of the rest are these. First, a land enchanted with Weirding Wood was still tapped for its own one mana beside two neighbours: #6989's alternative leaves the enchanted land out, and then the planner reaches for a utility land, which scores no better, so Final-Word Phantom's {2}{U} took Command Tower, the Island's {U} and a Plains where the Island's two and the Plains pay (seeds 37211, 37213, 37403). Second, #6779's retry asks the costed planner for a plan with no dear candidate at all; when one is unavoidable that retry fails, so a Signet that spares a second was never tried. Cyclonic Rift cracked a Treasure beside City of Brass where an Orzhov Signet paid, The Ur-Dragon paid Mana Confluence's life beside City of Brass where a Dimir Signet did, and Wildsear and Bane of Progress tapped a Saproling's granted mana where a Gruul Signet did (seeds 37114, 37106, 37412).

**What changes.** When the plan taps a permanent for less than its largest ability, `fullerPlanLocked` also weighs the plans with each other planned permanent left out, alone and with the `Keep` sources, under the same score and thrift rule. When a plan spends two or more dear candidates and #6779's cheap-only retry finds nothing, `lessDearCostedLocked` asks the costed planner once per dear permanent the plan spends, with that one left out and every other candidate allowed, and takes a plan that spends strictly fewer dear candidates and no more life, energy, frozen sources or riders, with as many held cards payable: the fewest sacrifices first, then the fewest dear candidates, then the least life. It may tap more permanents, the trade #6779 already makes.

**Never weaker.** Both are ordering: the same cost from the same candidates, a caller's locks and exclusions stay excluded, the affordability probe skips both, and a changed plan is carried out on a clone first (`planFundsLocked`). A dear source the cost needs is still spent.

**Back-outs** are in `autotap_fuller_neighbour_test.go` and `autotap_dear_costed_partial_test.go`. Dropping the neighbour loop fails `TestAutoTapPaysWithAWeirdingWoodLandsTwoBesideANeighbour` and `TestAutoTapPaysAGenericCostWithAWeirdingWoodLandsTwo`; dropping `lessDearCostedLocked` fails `TestAutoTapFundsASignetToSpareASecondDearSource` and `TestAutoTapFundsASignetToSpareASecondPoint`. `TestAutoTapStillTapsBothWhenTheWeirdingWoodLandCannotSpareOne` and `TestAutoTapStillSpendsTwoDearSourcesWhenNoSignetPlanSparesOne` are the guards.

---

### Amendment 2026-12-21: plainer lands for a source that floats; fewer sources beside a dear one ([#7031](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7031), [#7032](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7032), [#7033](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7033))

**Why.** Four more of tapaudit7's worse payments. A Forest enchanted with Utopia Sprawl and Wild Growth makes three, and was tapped alone for Rampant Growth's {1}{G}, floating one, beside two plain Forests: `fullerPlanLocked` tried the plan without it, but the thrift rule refused any plan that taps more permanents (seed 37113). Two Treasures under Goldspan Dragon were cracked for one mana each beside a Swamp where their two each pay Aetherborn Marauder's {3}{B}, and a Goldspan Treasure was cracked beside Command Tower and a Mountain where it and one land pay (#6994 only reached a single sacrificed candidate; seeds 37705, 37902). Conversion Apparatus's three mana for energy paid Satya's {1}{U}{R}{W} beside a Mountain and a Plains, floating one (seed 37500). And Urza's Tower paid a lone {1} beside Talisman of Impulse's {R}, floating two, because a plan with any dear source never counted as overshooting (seed 37318).

**What changes.** For the overshoot alternatives alone, `fullerPlanLocked` takes a plan that taps more permanents when it keeps as many held cards payable, taps no more `Keep` sources and leaves strictly more mana to make, which, from the same sources for the same cost, is floating less; the rest of the thrift rule is unchanged. After the solve, `fewerBesideDearLocked` (`autotap.go`, after #6994's `sacrificeAloneLocked`) retries a plan that spends a dear source beside others, from the plan's own permanents only: a dear one keeps its booked ability (a sacrificed one may also use any of its sacrifice candidates that costs nothing more), the others keep theirs, and one of the others is left out at a time; a plan with fewer entries is taken. `overshoots` and the held-cards judge's mana left now set aside only a dear source of more than one mana: a one-mana dear source has no surplus to float, and every comparison still asks that the alternative spend nothing dearer.

**Never weaker.** Ordering only: the same cost from the same candidates, nothing dear is spent that the plan did not spend, a caller's locks and exclusions stay excluded, and a changed plan is carried out on a clone first (`planFundsLocked`). A Treasure is still the last resort: a plan that pays without one never reaches the retry.

**Back-outs.** Dropping the more-taps case fails `TestAutoTapLeavesATripleForestForTwoPlainOnes` (`autotap_double_aura_test.go`); dropping `fewerBesideDearLocked` fails `TestAutoTapLeavesALandOutBesideTreasuresThatPay`, `TestAutoTapTapsOneLandBesideAGoldspanTreasure` (`autotap_sacrifice_fuller_test.go`) and `TestAutoTapLeavesALandOutBesideAnEnergySourceThatPays` (`autotap_energy_test.go`); restoring the old dear bail-out fails `TestAutoTapLeavesUrzasTowerBesideATalismanForASpareIsland` and `TestOvershootsStillIgnoresAPlanThatFloatsADearSurplus` (`autotap_overshoot_pain_test.go`). `TestAutoTapTapsATripleForestWhenItIsTheOnlyGreen` and `TestAutoTapKeepsGoldspanTreasuresWhenTwoLandsPay` are the guards.

---

### Amendment 2026-12-21: a Weirding Wood land's two from its sibling and from outside the plan; a stranded Signet beside a painful colour ([#7037](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7037), [#7039](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7039))

**Why.** Three of tapaudit7's boards that the amendment above split out still reproduced. Replayed, the Ugin's Mastery board (seed 37203) had a deeper cause: with On the Trail {1}{G} in hand, Sunpetal Grove enchanted with Weirding Wood could not pay {1}{G} or {1}{W} on its own, so a payable cast was refused and the held cards' judge read On the Trail as unpayable from the Grove. The coloured pass booked the Grove's own {G|W}, and #6833's move onto its {G}{G} sibling was refused because the booked candidate kept the gather's hand-demand stamp while the recruit had re-stamped the sibling (`stampScarceDemand`). On the Knowledge Is Power board (seed 37216) the planner tapped an Island enchanted with Weirding Wood for its {U} among five lands, the held cards' climb swapped it for Hostile Desert, and `fullerPlanLocked`'s neighbour tries ran only for a source the plan taps. On the Salvation Colossus board (seed 37509) lands alone paid and stranded Izzet Signet, and #6931's retry asked the costed planner over plain candidates only: without Talisman of Progress's painful {W} they cannot make {W}{W}, so the Signet plan that leaves a land for Thought Vessel was never weighed.

**What changes.** `swapBookedForFullerSiblings` compares two candidates of one permanent without their hand demand (`sameSiblingGroup`): tapping either spends the same permanent and every colour it makes (#6777). `fullerPlanLocked` also runs its neighbour tries when the plan leaves out a plain permanent whose fuller candidate makes more than its smallest. `unstrandCostedLocked`, when the plain candidates find no plan and the first plan already spends something dear or a `Keep` source, asks once more with every candidate allowed; its comparison is unchanged (as many held cards payable, no more `Keep` sources, nothing dearer by `heldThrift`, more mana left).

**Never weaker or stronger.** The sibling fix makes a payment the rules allow (the ability Weirding Wood grants) that the planner refused; it changes no plan the planner already found. The other two are ordering only, under the bounds above: the same cost from the same candidates, a caller's locks and exclusions stay excluded, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `autotap_tapaudit8_test.go`. Dropping `sameSiblingGroup` fails `TestAutoTapPaysOneAndAColourFromAWeirdingWoodLandAloneBesideAHeldCard`; dropping the idle-source trigger fails `TestAutoTapReachesAnIdleWeirdingWoodLandsTwoBeforeAUtilityLand`; dropping the every-candidate retry fails `TestAutoTapFundsAStrandedSignetWhenThePlanMustSpendTheTalismansColour`. `TestAutoTapLeavesAnIdleWeirdingWoodLandWhenNothingIsGained` and `TestAutoTapFundsAStrandedSignetWithoutTheTalismanWhenPlainsPay` are the guards.

---

### Amendment 2026-12-21: a bounce land beside two basics; a Treasure where two dual lands pay ([#7091](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7091), [#7092](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7092))

**Why.** tapaudit8 (209 games after tap8 and tap9) found 7 worse payments in 7,018 audited casts; 4 are not owner policy, and these two causes are 3 of them. Growth Spiral {G}{U} (seed 38006) was paid with a Forest and Simic Growth Chamber, floating the Chamber's {G}, and Lightning Helix {R}{W} (seed 38913) with a Mountain and Boros Garrison. With one such basic out, the held cards' climb leaves it out and finds the bounce land alone; with two, leaving one out lets the planner take the other, which scores the same, and the climb moves only on a strict improvement. Anguished Unmaking {1}{W}{B} (seed 38704) cracked a Treasure beside Vault of Champions, a Mountain and an untapped Spectator Seating: the coloured pass is first-found, it booked the Vault for {W}, and the Treasure was the only {B} left. #6779's retry for a plan that spends something dear asks only the costed planner, which finds nothing on a board with no source whose ability costs mana.

**What changes.** `climbHeldLocked` tries each planned permanent left out alone, as before, and also together with its unplanned twins of the same name (`unplannedTwinsLocked`; the swap already treats permanents of one name as one choice); twins left out by a step stay out for the next. When the first plan spends something dear, `fewerDearPlainLocked` solves once more from the same candidates less the dear ones, keeping a dear candidate the spell asks for (`Wanted`), and the top-up takes its plan when it spends strictly fewer dear candidates; the held cards' checks then run on it as on any plan.

**Never weaker or stronger.** Ordering only, under the bounds above: the same cost from the same candidates, a caller's locks and exclusions stay excluded, the affordability probe skips both, and a changed plan is carried out on a clone first (`planFundsLocked`). A payment that needed a Treasure still cracks one. Manual tapping is untouched.

**Back-outs** are in `autotap_tapaudit8_twins_test.go`. Dropping the twin tries fails `TestAutoTapPaysWithABounceLandAloneBesideTwoBasicsOfItsColour`; dropping `fewerDearPlainLocked` fails `TestAutoTapCracksNoTreasureWhereTwoDualLandsPay`. `TestAutoTapPaysWithABounceLandAloneBesideOneBasic` and `TestAutoTapStillCracksATreasureNoDualLandSpares` are the guards.

---

### Amendment 2026-12-21: a painland beside a Signet; a filter land's {C} for a held card ([#7093](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7093), [#7108](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7108))

**Why.** Two boards from tapaudit8 and tap10 that are not owner policy. Tribute to the World Tree {G}{G}{G} (seed 38706) was paid with a Forest, Karplusan Forest, Gruul Signet and Sol Ring, floating a {C}, where a Mountain funds the Signet and Sol Ring's two stay: the costed fallback's check (`betterCostedLocked`) counted mana left, and asked whether the plan overshoots, only for a plan that spends nothing dear, and the painland's one {G} is dear. Boltbender {3}{R} (seed 114417) was paid with Orzhov Signet, Rugged Prairie's {C}, Spectator Seating and a Swamp, where Isolated Chapel in the Prairie's place keeps the {C} that Glaring Fleshraker {2}{C} in hand needs: `unstrandCostedLocked`'s retries (#6995) skipped every permanent that has a costed ability, so the Prairie, tapped for its plain {C}, was never left out.

**What changes.** `betterCostedLocked` and `costedOvershoots` set aside only a dear source of more than one mana (`leansOnBigDear`), as the held cards' judge and `overshoots` already do (the amendment above, #7033). `unstrandCostedLocked`'s retries skip only an entry that books a costed ability (the same permanent and ability ref), not every ability of that permanent.

**Never weaker or stronger.** Ordering only, under the bounds above: the same cost from the same candidates, nothing dearer by `heldThrift` (no more life, Treasures or taps), a caller's locks and exclusions stay excluded, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs.** Restoring the dear gate fails `TestAutoTapFundsASignetFromAMountainBesideAPainland` (`autotap_tap10_pain_signet_test.go`); restoring the per-permanent skip fails `TestAutoTapLeavesAFilterLandsColorlessForAHeldCard` (`autotap_tap10_filter_held_test.go`). `TestAutoTapBesideAPainlandPaysNoMoreLifeToSpareSolRing` and `TestAutoTapFilterLandWithNoColorlessHeldCardCracksNoTreasure` are the guards.

---

### Amendment 2026-12-22: a mana trigger that doubles a kind of land ([#7136](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7136))

**Why.** tapacts1 audited what the earlier audits left out: auto-paid activated abilities (mana sinks, equip), X spells, and costs paid at instant speed or during combat (152 games, 3,004 such payments). Two of the three worse payments share one cause. With Nissa, Who Shakes the World out, every Forest makes {G}{G}. Chitterspitter's {G} (seed 135404) was paid with a Forest, floating a {G}, where Hinterland Harbor pays exactly: leaving one doubled Forest out had the planner take another, or Canopy Vista, a Forest too. Arch of Orazca's {5} (seed 135413) took three doubled Forests, floating one and leaving held Ruinous Intrusion {3}{G} unpayable, where one Forest and Incubation Druid's three pay exactly and leave two Forests: that plan is reached only by leaving two of the planned Forests out at once.

**What changes.** `fullerPlanLocked`'s overshoot tries (#6933, #7031) gain two. Once for each size of big source the plan taps, every candidate that makes at least as much is left out, with the `Keep` sources and without them. And with two or more big sources planned, all of them but one are left out (once per name). The same rule as the other overshoot tries takes a result: a plan that taps more permanents must leave as many held cards payable, tap no more `Keep` sources and leave strictly more mana to make; any other must score better and spend nothing dearer.

**Never weaker or stronger.** Ordering only, under the bounds above: the same cost from the same candidates, nothing dearer by `heldThrift`, a caller's locks and exclusions stay excluded, and a changed plan is carried out on a clone first (`planFundsLocked`). `Keep` still comes before mana left, so a mana creature is not tapped only to float less. Manual tapping is untouched.

**Back-outs** are in `autotap_tapacts1_trigger_test.go`. Dropping the same-size tries fails `TestAutoTapPaysOneManaWithALandTheTriggerDoesNotDouble`; dropping the all-but-one tries fails `TestAutoTapLeavesDoubledLandsForAHeldCardWhenAManaCreaturePaysExactly`. `TestAutoTapKeepsAManaCreatureUntappedWhenNothingHeldIsAtStake` and `TestAutoTapPaysTwoWithOneDoubledLand` are the guards.

---

### Amendment 2026-12-22: a Signet chain before a Treasure in the costed fallback ([#7143](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7143))

**Why.** tapacts1's audit (152 games, seeds 135000 + 100 × table + game) found two Ur-Dragon boards with every land tapped. There no ordinary plan pays, and the costed fallback (#2455) takes its shortest Signet chain. Teval, Arbiter of Virtue {1}{B}{G}{U} (seed 135309) was paid with Arcane, Boros and Simic Signets and a Treasure, where Boros Signet's spare mana also funds the untapped Dimir Signet and the four Signets pay exactly. Beledros Witherbloom {4}{B}{G} (seed 135308) cracked two Treasures where Simic Signet pays in one's place. #6779's retry (every dear candidate left out) and #7030's (one at a time) ran only after an ordinary plan. `betterCostedLocked` cannot take the longer chain either, because a Signet tapped counts as a `Keep` source and a Treasure does not.

**What changes.** `lessDearFallbackLocked` runs both retries on the fallback's plan when it spends a dear candidate. It first asks the costed planner with every dear candidate left out (`cheapSource`), then, when that finds nothing and the plan spends two, uses `lessDearCostedLocked`'s one-at-a-time tries. A plan with no dear candidate is taken only when it spends nothing else dear the first did not (`heldThrift`, taps aside, the trade #6779 already makes) and leaves as many held cards payable. Then `betterCostedLocked` runs on the result as before.

**Never weaker or stronger.** Ordering only, under #6779's bounds: the same cost from the same candidates, a caller's locks and exclusions stay excluded, the affordability probe skips it, and a changed plan is carried out on a clone first (`planFundsLocked`). A payment that needs a Treasure still cracks one. Life still comes before a sacrifice: on a Treasure Cruise board the re-run found (table 1, round 22), the Treasure is now kept and City of Brass's point of life is still paid. Manual tapping is untouched.

**Back-outs** are in `autotap_tap11_chain_test.go`. Dropping the retry fails `TestAutoTapChainsASignetBeforeCrackingATreasure` and `TestAutoTapChainsASignetBeforeCrackingASecondTreasure`. `TestAutoTapStillCracksATreasureNoSignetChainSpares` is the guard.

---

### Amendment 2026-12-22: the held cards' judge gives every plan the same budget ([#7144](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7144))

**Why.** tapacts1's audit found Farewell {4}{W}{W} (seed 135101, the Y'shtola deck) paid with six lands, leaving City of Brass and Dimir Signet: they make {U}{B} between them. With the Signet funded in a land's place, two lands of any colour stay, and with the land drop they pay Counterspell, Cyclonic Rift and three more of the twelve held cards. `unstrandCostedLocked` reached that plan (#6953) and judged it to leave no held card payable. `heldJudge.payable` caps its planner runs at `heldSearchCap` × 8, and the count was kept for the judge's whole life, not reset for each plan. With twelve held cards and eight lands in hand, the first plan judged used up the cap, and every alternative after it read 0 payable, so none could score better than the plan it was weighed against.

**What changes.** `judge` starts the count afresh for each plan, so every plan weighed gets the same cap. A board that never reached the cap is judged exactly as before. Only a board of many held cards and many lands in hand gets more planner runs: at most the cap for each plan judged.

**Never weaker or stronger.** Ordering only. No comparison changes: the judge now reads the plans that came after the first fairly. The same cost is paid from the same candidates, nothing dearer by `heldThrift`, a caller's locks and exclusions stay excluded, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `autotap_tap11_held_budget_test.go`. Keeping the count across plans fails `TestHeldJudgeBudgetIsPerPlan` and `TestAutoTapTapsASignetInALandsPlaceForHeldCards`. `TestAutoTapLeavesTheSignetWhenNothingHeldIsAtStake` is the guard.

---

### Amendment 2026-12-22: a second dear source left out by a later round; every planned twin left out at once ([#7160](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7160), [#7161](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7161))

**Why.** tapaudit9 (209 games on develop after roll-up 24) found 5 worse payments in 7,180 audited casts. Utter End {2}{W}{B} (seed 39108) was paid with Hallowed Fountain into Orzhov Signet, Mana Confluence and a Treasure, where the Treasure funding Dimir Signet pays and Mana Confluence stays: the first plain plan spends three dear sources, and #7030's retry (`lessDearCostedLocked`) left out one of them at a time, so every plan it found still spent two. Convert to Slime {3}{B}{G} (seed 39406) tapped three Forests and both Swamps beside Golgari Rot Farm, which cannot pay Mask of Griselbrand's {1}{B}{B} in hand; the Rot Farm and the Forests pay and leave both Swamps. The held cards' climb left a planned Swamp out alone, or with its unplanned twins (#7091), and with the other Swamp still in, the planner took the Rot Farm beside it and floated a mana, which scores no better.

**What changes.** `lessDearCostedLocked` repeats: a round that finds a plan spending strictly fewer dear candidates (by the same comparison as before) moves to it and keeps the permanent it left out excluded, and the next round leaves out one more of the new plan's dear permanents, while that plan still spends two or more. `climbHeldLocked` gains a third try per planned permanent when the plan taps others of its name: all of them at once, with any unplanned twins (`plannedTwinsLocked`).

**Never weaker or stronger.** Ordering only, under the bounds above: the same cost from the same candidates, nothing dearer by `heldThrift`, a permanent the cast sacrifices is never left out, a caller's locks and exclusions stay excluded, and a changed plan is carried out on a clone first (`planFundsLocked`). Between a point of life and a Treasure the planner's tier order still decides (`tapSource.lastResort`), so on the Utter End board the life is paid and both Treasures stay. Manual tapping is untouched.

**Back-outs.** Dropping the later rounds fails `TestAutoTapSparesTwoDearSourcesWithTwoSignets` (`autotap_tapaudit9_test.go`); dropping the all-twins try fails `TestAutoTapLeavesBothSwampsBesideABounceLandForAHeldCard` (`autotap_tapaudit9_twins_test.go`). `TestAutoTapStillSpendsTwoDearSourcesWithOneSignet` and `TestAutoTapBounceLandBesideTwoPlannedBasicsNothingHeld` are the guards.

---

### Amendment 2026-12-22: a plain plan before a filter the Keep retry does not need ([#7189](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7189))

**Why.** tapaudit10 audited Standard 1v1 games with two- and three-colour decks (480 games, seed 41000 + 100 × table + game) and found one worse payment in 4,022 audited casts. SP//dr, Piloted by Peni {3}{W}{U} (seed 42322, turn 7) first planned Fabrication Foundry's artifact-only {W}, a `Keep` source. #6834's retry then took the costed planner's plan over the plain candidates, and that planner books at least one costed ability in every plan: it paid two Islands, a Plains, Abandoned Campground and both Surveillance Rooms, one Room filtering the Campground's mana, where the Islands, the Plains and both Rooms' {C} pay and the Campground stays untapped.

**What changes.** When #6834's costed plan funds the cost, `plainKeepingLocked` solves the shortfall once more from the same plain candidates (`plainSource`) with the ordinary planner. Its plan is kept in the costed plan's place when it taps no more permanents (`plannedPermanents`). When #6834 finds no costed plan, nothing changes.

**Never weaker or stronger.** Ordering only, under #6834's bounds: the same cost from a subset of the same candidates, nothing dear and no `Keep` source, a caller's locks and exclusions stay excluded, the affordability probe skips it, and the plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `autotap_tapaudit10_test.go`. Dropping the plain retry fails `TestAutoTapFilterLandsNotFundedWhenPlainLandsPay`. `TestAutoTapFilterLandsWithNoKeepSourcePayAsBefore` is the guard.

---

### Amendment 2026-12-22: the #6779 costed plan weighed for the held cards; every one-mana source left out beside an untapped bigger one ([#7163](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7163), [#7162](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7162))

**Why.** tapaudit9 left two worse payments that tapaudit9-1 does not reach. Dig Through Time, {3}{U}{U} after delve (seed 39318), was paid with an Island, Izzet Signet funded by a Mountain, Reliquary Tower and Talisman of Creativity tapped for {C}, where a second Mountain pays the same and leaves the Talisman, which pays either held Lightning Bolt or Swan Song. The first plain plan spent the Talisman's painful {U}, so #6779's retry asked the costed planner with every dear candidate left out and returned its plan unweighed: the Talisman's {C} is not dear, and the costed planner met it before the third Mountain. Hedron Archive {4} beside Forsaken Monument (seed 39308) took Urza's Mine, a Mountain and the Forest, where the Mine and a Talisman, each {C}{C}, pay exactly and leave the Forest for held Vile Redeemer {2}{G}. The first plan was the Mine, the Mountain and a Talisman, five mana; the held cards' climb left the Talisman out and the planner took the Forest, and leaving either basic out had it take the other.

**What changes.** #6779's costed plan gets `betterCostedLocked`, the check the costed fallback's plan already gets (#6988), before it is returned. `fullerPlanLocked` gains one try: when the plan taps a one-mana source while a plain candidate that makes more stays untapped, every candidate that makes one mana (nothing dear, nothing the cast sacrifices) is left out at once. A plan that taps fewer permanents is taken only when it scores better and spends nothing dearer, as for the other tries.

**Never weaker or stronger.** Ordering only, under the bounds of the checks extended: the same cost from the same candidates, nothing dearer by `heldThrift`, a caller's locks and exclusions stay excluded, the affordability probe skips both, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `autotap_tap12_test.go`. Dropping the check on #6779's plan fails `TestAutoTapLeavesATalismanForAHeldCardWhereAMountainPays`; dropping the one-mana try fails `TestAutoTapPaysWithTwoDoubledColorlessSourcesBesideForsakenMonument`. `TestAutoTapTalismanBesideMountainsNothingHeld` and `TestAutoTapPaysFourWithoutForsakenMonument` are the guards.

---

### Amendment 2026-12-22: a painful source left out beside a sacrifice ([#7145](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7145))

**Why.** tapacts1 found Salvation Colossus {6}{W}{W} (seed 135316 t8) paid with Talisman of Progress's {W} for 1 damage beside a Treasure under Goldspan Dragon, while an untapped Plains that pays the same {W} stayed out; nothing held was payable from the Plains alone. The first plan was right: the Plains and the Talisman's {W}, the lands, Urza's Power Plant and the Treasure's one. `fewerBesideDearLocked` (#7032) then let the Treasure make its two and left out one other entry to shorten the plan, but it never left out a dear one, so it dropped the first plain entry it could, the Plains, and kept the life.

**What changes.** `fewerBesideDearLocked` may leave out any entry the plan does not sacrifice, a painful or energy one included, and of the shorter plans that pay it takes the one spending the least life, then energy, the first found on a tie. A plan found spending neither ends the round, so a board with no painful or energy entry beside the sacrifice is planned exactly as before.

**Never weaker or stronger.** Ordering only, under #7032's bounds: the alternatives come from the plan's own booked candidates (and the sacrificed permanent's clean ones), so nothing is spent that the plan did not spend and no source is added; a caller's locks and exclusions stay excluded, and the plan is carried out on a clone first (`planFundsLocked`). When the painful {W} is needed (no Plains, {5}{W}{W}{W}), it still pays. Manual tapping is untouched.

**Back-outs** are in `autotap_sweep8_test.go`. Keeping dear entries out of the one-out tries, or taking the first shorter plan, fails `TestAutoTapPaysThePlainsNotATalismansLifeBesideAGoldspanTreasure`; `TestAutoTapStillPaysATalismansLifeWhenNoPlainSourcePays` is the guard, and `autotap_sacrifice_fuller_test.go` and `autotap_energy_test.go` keep #7032's cases.
### Amendment 2026-12-22: one more land tapped to keep a held card payable ([#7038](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7038))

**Decision (owner, 2026-12-22).** Auto-tap may tap one more permanent than its first plan when that keeps more held cards payable and spends nothing dearer.

**Why.** Stone Idol Generator {5} was paid with a Forest, Shrine of the Forsaken Gods and Urza's Power Plant (two mana each), which left the held Eldritch Immunity {C} without a colourless source. Two Forests, an Island and the Power Plant pay the same {5} and keep the Shrine. The held-cards check found that plan and refused it for one tap: 4 against 3 (tapaudit7, seed 37304 r10).

**What changes.** After its climbs and swap, when a held card is still unpayable that the untapped board could pay for, `keepHeldCardsLocked` climbs once more (`oneMoreTapLocked`) over plans that may tap one source more than the first plan. It takes one only when strictly more held cards stay payable. The rest of the thrift rule is unchanged: no more Treasures, cards, life, energy, once-a-turn abilities or frozen sources, and no fewer wished sources. Between such plans the one that taps less wins. The same step takes a plan with no extra tap that the earlier climbs missed.

**Not changed.** Two or more extra taps are still refused. The costed fallback's own check (`betterCostedLocked`, a payment only a Signet's mana can fund) keeps the strict tap count. #7031's trade, more taps to float less, is separate and unchanged.

**Tests.** `TestAutoTapTapsOneMoreLandToKeepAHeldCardPayable` (internal/game) fails without the change. `TestAutoTapOneMoreTapIsBounded` pins that two extra taps, a point of life, or a trade of one held card for another are refused.

---

### Amendment 2026-12-23: a plan that still overshoots is trimmed to its own permanents ([#7320](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7320))

**Why.** tapaudit14 found Giant Spider {3}{G} (seed 81400 r12) paid with a Forest and Gaea's Cradle, six creatures out, floating three mana, where the Cradle pays alone and the Forest stays untapped. `keepHeldCardsLocked`'s climb leaves one permanent (and its same-name twins) out and lets the planner split the cost again over every other candidate. With the Forests left out it paid the {G} with Woodland Cemetery, which strands a held {B} card, so the Cradle alone was never tried.

**What changes.** `keepHeldCardsLocked` has a new last step, `trimOvershootLocked`. While the plan makes more mana than the cost asks for (`overshoots`), it tries the plans that tap only the plan's own permanents with one of them left out, every unplanned candidate excluded from that solve. It moves to the best one the held-cards judge ranks higher, and tries at most `heldSearchCap` plans.

**The order: climbs, swap, one more tap (#7038), then the trim.** The one-more-tap step may change which permanents the plan taps, so a trim before it would leave its plan untrimmed and would give its climb fewer planned permanents to leave out. A trim after it cannot undo it: the trimmed plan taps a subset of the same permanents, so no held card loses a source. Both orders were run on 50,000 random boards. They scored the same on every one, so the order rests on that guarantee and not on a measured difference. Against no trim, 318 boards ended better by the judge, none ended worse, and none became unpayable or spent more.

**Never weaker or stronger.** Ordering only: the same cost from a subset of the same candidates, and nothing spent (`heldThrift`) that the plan being trimmed does not spend. The bound is that plan and not the first one, because an earlier step may have given up a rider for a held card ([#6954](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6954)), and the first plan's riders would then refuse every trim. A caller's locks and exclusions stay excluded, a permanent the cast sacrifices is never left out, the affordability probe skips the step, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Not changed.** `fullerPlanLocked` runs after this check, and a plan it picks is not trimmed.

**Back-outs** are in `autotap_held_trim_test.go`. Dropping the trim fails `TestAutoTapPaysWithGaeasCradleAloneBesideAHeldBlackCard`. Bounding it by the first plan fails `TestAutoTapTrimsAPlanThatGaveUpARider`. `TestAutoTapStillTapsAForestBesideAColourlessBigLand` is the guard: a {C}-only land cannot pay the {G}, so one Forest is still tapped.

---

### Amendment 2026-12-22: a Signet funded from the plan's own spare mana; a stranded Signet's costed plan weighed when it floats ([#7222](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7222), [#7223](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7223), [#7230](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7230))

**Why.** tapaudit11 (four- and five-colour Commander decks, seed 45000 + 100 × table + game) found three shapes the costed checks do not reach. Breya {W}{U}{B}{R} (seed 45016 r4) funded Izzet Signet from Talisman of Hierarchy's {C} and floated Azorius Chancery's spare {U}; `betterCostedLocked` left the Talisman out, and the costed planner took Talisman of Creativity's {C}, which scores no better. Archwing Dragon {2}{R}{R} (seed 45011) started the Signet chain from an Island; left out, the planner started it from Hallowed Fountain, the other land held Distinguished Conjurer {1}{W} needs, so the chain Sulfurous Springs' {C} starts through Darkwater Catacombs was never reached. Faerie Trickery {1}{U}{U} (seed 45702 r6) tapped an Island, Watery Grave and Sol Ring, floating a {C} and stranding two Signets and the Catacombs; #6931's retry took the costed planner's first plan, which funded a Signet from Sol Ring's spare {C} and floated more, so it left no more mana, and the alternatives (#6953, #6995) ran only while a held card was unpayable.

**What changes.** `betterCostedLocked`'s climb also leaves out each plain entry together with every plain candidate the plan leaves untapped (`unplannedPlain`), so the chain is funded from the plan's own spare mana or from a costed source. `unstrandCostedLocked` tries its one-out alternatives also when the plan strands a Signet and the costed plan makes more mana than the cost (`costedOvershoots`).

**Never weaker or stronger.** Ordering only, under the bounds of the checks extended: the same cost from a subset of the same candidates, nothing dearer by `heldThrift` (no life, Treasure or tap more), a caller's locks and exclusions stay excluded, the affordability probe skips both, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `autotap_tap13_test.go`. Dropping the spare-candidates try fails `TestAutoTapStartsASignetChainFromAFilterLandForAHeldCard` and `TestAutoTapFundsASignetFromABounceLandsSpareMana`; dropping the overshoot condition fails `TestAutoTapFundsAFilterLandBeforeFloatingSolRing`. `TestAutoTapPaysNoLifeToStartAChainForAHeldCard` is the guard: City of Brass's {R} would spare the held card's Island, and no life is paid for it.

---

### Amendment 2026-12-22: the costed plan's one-for-one swap step ([#7240](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7240))

**Why.** tapaudit11 audited four- and five-colour Commander decks and 40-card cube decks heavy in filter, pain and bounce lands, Signets and Talismans (seed 45000 or 46000 + 100 × table + game). It found 142 worse payments in 15,955 audited casts on develop `38a03a4e0`. Replayed from their snapshots, tap13's wider climb (the amendment above) pays 20 of those boards the better way. Ten more need one planned permanent traded for one specific unplanned one. Nim Shambler {2}{B}{B} (seed 45904) was paid with Golgari Rot Farm and Golgari Signet funded by Sol Ring, floating Sol Ring's other {C}, where Yavimaya Coast's {C} funds the Signet exactly. Leaving Sol Ring out alone, or with every unplanned plain candidate, lets the planner take what its order meets first, and neither try reaches the Coast.

**What changes.** When the costed plan still leaves a held card unpayable or taps a `Keep` source after the climb, `swapCostedLocked` tries the plans that tap one planned permanent fewer and one named unplanned candidate, with every other unplanned candidate left out for that solve. It asks the plain candidates (`cheapSource`) first and every candidate only when they find no plan. This is #6995's swap step (`swapHeldLocked`) for the costed plan: permanents of one name are one choice, it makes at most `heldSearchCap` tries, and it moves while the plan scores better and spends nothing dearer.

**Never weaker or stronger.** Ordering only, under `betterCostedLocked`'s bounds: the same cost from the same candidates, nothing dearer by `heldThrift`, a permanent the cast sacrifices is never left out, a caller's locks and exclusions stay excluded, the affordability probe skips it, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `autotap_tapaudit11_test.go`. Dropping the swap step fails `TestAutoTapSwapsSolRingForAPainlandsColorlessToFundASignet`. `TestAutoTapKeepsSolRingFundingWhenOnlyAPainlandsColorCouldSwapIn` is the guard.

---

### Amendment 2026-12-22: a dear source left out with every unplanned dear candidate ([#7238](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7238))

**Why.** tapaudit11 found plans that spend two dear sources where a filter land's mana funds a Signet or a second filter land and one pays. Consult the Necrosages {1}{U}{B} (seed 47402 r11, cube) paid Mana Confluence's life and cracked a Treasure into Darkwater Catacombs beside an untapped Dimir Signet; Atraxa, Praetors' Voice {4}{G}{W}{U}{B} (seed 45909 r17) paid City of Brass's life and cracked a Treasure beside an untapped Sungrass Prairie. #7030's retry (`lessDearCostedLocked`) leaves out one dear permanent per try, and #7160 keeps what earlier rounds left out; with three or four Treasures out, leaving out the painful source had the costed planner crack another Treasure for the filter land's {1}, which spends no fewer dear candidates, so the chain was never weighed.

**What changes.** Each try also leaves the dear permanent out together with every permanent the plan does not tap whose every candidate is dear (`unplannedDear`: a Treasure, City of Brass, Mana Confluence, not a painland, whose {C} is free). The acceptance rule and the order between plans are unchanged: strictly fewer dear candidates, nothing else dear more, as many held cards payable, then the fewest sacrifices (`tapSource.lastResort`). So on both boards the plan that keeps every Treasure is taken, and the one dear source spent is the point of life, the planner's tier order (a sacrifice is reached for after life).

**Never weaker or stronger.** Ordering only, under #6779's bounds: the same cost from a subset of the same candidates, a caller's locks and exclusions stay excluded, the affordability probe skips it, and the plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `autotap_tap14_test.go`. Dropping the second try fails `TestAutoTapChainsAFilterLandIntoASignetBesideTreasures` and `TestAutoTapChainsTwoFilterLandsBesideTreasures`. `TestAutoTapStillPaysConfluenceLifeWhenOnlyItStartsTheChain` (no Treasure: Mana Confluence alone starts the chain) and `TestAutoTapStillSpendsTwoDearSourcesWithNoSignetBesideTheCatacombs` are the guards.

---

### Amendment 2026-12-24: a {2/R} pip paid with two plain mana before a second dear source ([#7675](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7675))

**Why.** The coloured pass gives a two-mana hybrid (CR 107.4e) every source of its colour, a point of life and a Treasure included, before it pays the pip as two generic. #6779's plain retry asks only for a plan with no dear source at all. So Flame Javelin {2/R}{2/R}{2/R} from a Forest, an Island and three Treasures cracked all three, though the two lands pay one pip.

**What changes.** `lessDearTwobridLocked` (`autotap_twobrid.go`) runs when the plan still spends a dear source after the held cards' climb. It solves each choice of those pips as two generic apiece, as it is and with one of the plan's dear permanents left out. It keeps the plan with the fewest dear sources, then the least life, then the least energy. More permanents may be tapped, the trade #6779 made. Every other rule is the judge's: no fewer held cards payable, no dear permanent the first plan did not book, no more frozen sources, and no wanted source, reading or rider given up. The result is weighed for the held cards once more. At most 24 solves are asked, and none for a cost without such a pip.

**Never weaker or stronger.** Ordering only. A plan that finds nothing better pays as before, and `planFundsLocked` carries the new plan out on a clone first.

**Back-outs** are in `autotap_twobrid_test.go`. Without the retry the Sol Ring row and both "lands for a Treasure" rows of `TestAutoTapPaysATwobridPipWithTwoPlainMana` fail. The rows with only Treasures, with red lands, with a plain {R}{R} and with a held card that needs the two lands are the guards.

---

### Amendment 2026-12-26: a {2/R} pip paid as {2} by lands a held card can spare ([#8566](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8566))

**Why.** Plains, Plains, Mountain and Island paid {2/R} with the Mountain beside a held {W}{R} instant, so the held card couldn't be cast; Plains and Island pay the pip as {2} (CR 107.4e) and keep it. The held cards' climb left the Mountain out, the planner paid {2} with the first two lands it found, the two Plains, and that scored no better, so the climb never moved. #7675's retry solves the pip as generic only when the plan spends a dear source. Board order decided it: with the Island first the first plan was already right (tap66).

**What changes.** `twobridHeldLocked` (`autotap_twobrid_held.go`) runs in `keepHeldCardsLocked` just before #7038's one-more-tap step, only when a held card is still unpayable that the untapped board could pay for and the cost has a two-mana hybrid pip. It solves each choice of those pips as two generic apiece, climbs each plan for the held cards, and takes one only when strictly more held cards stay payable, under #7038's bound: one permanent more than the first plan at most, and nothing dearer. Between such plans the one that taps less wins, then the usual order.

**Never weaker or stronger.** Ordering only. A {2/R} pip paid with two mana of any type is a legal payment, and `planFundsLocked` carries the plan out on a clone first. With nothing held, or a held card two extra taps would save, the pip is paid as before.

**Back-outs** are in `cards/effects/tests/m/mana_twobrid_held_test.go`. Without the step the "issue's order", "Mountain first" and "beside Mana Confluence" rows of `TestAutoTapPaysATwobridPipAsGenericToKeepAHeldCard` fail. The "Island first" row and `TestAutoTapTwobridHeldIsBounded` are the guards.

---

### Amendment 2026-12-22: a plan whose every entry is dear ([#7246](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7246))

**Why.** Beside Goldspan Dragon the auto-tapper paid City of Brass's point of life where a land that costs nothing, or a Treasure's second mana, pays the same. Obelisk Spider {1}{B}{G} (seed 45103 r7) was paid with City of Brass, Sulfurous Springs' {B} and a Treasure's one mana, two life, where the Treasure's two and one of the lands pay for one. Every entry of that plan is dear, and `fewerBesideDearLocked` returned early on such a plan, so the change above (#7145), which lets it leave a painful entry out, never ran. Deathbloom Ritualist {3}{B}{G} (seed 49904 r8, and Rendmaw 49908 r6) paid City of Brass beside two Treasures and an untapped Overgrown Tomb; #7145's change already pays those with the Tomb.

**What changes.** `fewerBesideDearLocked` returns early only when no entry is dear or every entry is sacrificed. A plan of dear entries alone (a painland's colour, City of Brass, a Treasure) is weighed like any other: one entry the plan does not sacrifice is left out at a time, and of the shorter plans that pay, the one spending the least life, then energy, is taken.

**Never weaker or stronger.** Ordering only, under #7032's and #7145's bounds: the alternatives come from the plan's own booked candidates and the sacrificed permanent's clean ones, so nothing is spent that the plan did not spend and no source is added; a caller's locks and exclusions stay excluded, and the plan is carried out on a clone first (`planFundsLocked`). When City of Brass is the only source of a colour, it still pays. Manual tapping is untouched.

**Back-outs** are in `autotap_tap15_test.go`. Restoring the early return fails `TestAutoTapPaysOneLifeNotTwoBesideAGoldspanTreasure`; `TestAutoTapPaysOvergrownTombNotCityOfBrassBesideGoldspanTreasures` fails without #7145's change; `TestAutoTapStillPaysCityOfBrassWhenOnlyItMakesTheColor` is the guard.

---

### Amendment 2026-12-22: a second costed source in a plain one's place ([#7248](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7248))

**Why.** tap14's four-seat cube audit (seed 49000 + 100 × table + game) found costed plans that fund a filter land or a Signet from a plain source while a second costed source stays untapped, where that source, funded inside the plan, pays in the plain source's place and leaves its mana to make. Snow Hound {2}{W} (seed 49406 r19) funded Skycloud Expanse from Adarkar Wastes' {C} beside an untapped Azorius Signet: Talisman of Progress's {C} funds the Signet and the Signet's {U} funds the Expanse, and the Wastes stays untapped. `betterCostedLocked`'s climb ran only while a held card was unpayable, a Keep source was tapped or the plan overshot, so that plan was never weighed.

**What changes.** The climb also runs when the plan funds a costed source and another net-positive costed source (one that makes more than it owes) is untapped, not excluded and not doomed (`unplannedCostedBeside`). The climb, its scoring (held cards payable, Keep sources tapped, then mana left, counting a Signet left by its net gain) and its thrift rule (nothing dearer, no more taps) are unchanged, so a plan is taken only when it leaves more mana to make and spends nothing more.

**Never weaker or stronger.** Ordering only, under the climb's bounds: the same cost from a subset of the same candidates, a caller's locks and exclusions stay excluded, the affordability probe skips it, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched. The cost is more climbs on boards with two or more costed sources; each stays within `heldSearchCap` solves.

**Back-outs** are in `autotap_tap15_costed_test.go`. Restoring the early return fails `TestAutoTapChainsASignetIntoAFilterLandToKeepAPainland`; `TestAutoTapKeepsTheShorterChainWhenTheSignetNeedsMoreTaps` (funding the Signet would tap one more permanent) is the guard.

### Amendment 2026-12-22: #6931's costed retry for an ordinary plan that floats, and against what the pool leaves to pay ([#7272](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7272), [#7273](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7273))

**Why.** tapaudit12 audited four-seat tables of cube decks beside precons and cube decks alone (seed 63000 + 100 × table + game) and found two payments that float mana where a costed source pays exactly. Silent Submersible {U}{U} (seed 64501 r6) was paid with Simic Growth Chamber's {G}{U} and Watery Grave's {U}, which floated the {G}. Watery Grave's {U} funds Sunken Ruins, and Sunken Ruins pays {U}{U} exactly. The plan stranded nothing and no held card was at stake, so `unstrandCostedLocked` returned at once, and the overshoot checks (`keepHeldCardsLocked`, `fullerPlanLocked`) weigh only plain plans. Fame {1}{R} (seed 64407 r7) was cast with an {R} floating and paid with the pool and a Swamp beside an untapped Rakdos Signet. The retry's first costed plan funded the Signet from the Swamp and floated one mana. `costedOvershoots` measured that plan against the whole cost, not against what the pool leaves to pay, so it read the plan as exact, and the plan in which the pool's {R} funds the Signet was never tried.

**What changes.** `unstrandCostedLocked` takes the pool's shortfall (`short`) beside the cost. It also runs when the ordinary plan makes more mana than the shortfall asks for (`overshoots`), and it then tries its one-out alternatives as it does for a stranded Signet. The costed plan's overshoot is measured against the shortfall (`costedOvershoots(cplan, all, short, 0)`). When nothing floats in the pool, the shortfall is the cost with X folded in, so nothing else changes. The acceptance rule is unchanged: more mana left, as many held cards payable, no more `Keep` sources, and nothing dearer by `heldThrift`.

**Never weaker or stronger.** The change is ordering only, under the bounds of #6931's retry. The plan pays the same cost from the same candidates, a caller's locks and exclusions stay excluded, the affordability probe skips it, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `autotap_tapaudit12_test.go`. Dropping the overshoot trigger, or the overshoot condition on the alternatives, fails `TestAutoTapFundsAFilterLandRatherThanFloatABounceLandsSpare`. Measuring against the whole cost again fails `TestAutoTapFundsASignetFromTheFloatingPoolRatherThanTapALand`. The guards are `TestAutoTapKeepsAPlainPlanThatFloatsNothingBesideAFilterLand`, `TestAutoTapFloatsABounceLandsSpareWhenNothingElseFundsTheFilter` and `TestAutoTapTapsTheSwampIntoTheSignetWhenThePoolIsNotEnough`.

---

### Amendment 2026-12-22: the plain source left untapped makes the most colours ([#7248](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7248))

**Why.** Replayed from tap14's audit snapshots, the 49506 r11 board (Pitiless Plunderer, six mana with an opponent's tax) and the 49807 r9 board (Nightshade Schemers {4}{B}) now fund Darkwater Catacombs or Shadowblood Ridge in a plain source's place, as the amendment above makes them. But of the two plain sources the plan could leave untapped, the climb left the basic (an Island, a Swamp) and tapped the dual (Watery Grave, Steam Vents). Each plan leaves one mana to make, so the climb kept whichever it met first. The 49411 r8 board (Vorstclaw) already pays as filed.

**What changes.** `heldScore` gains a last tie-break, `colours`: how many of the five colours the plain sources the plan leaves untapped make between them for a tap alone (`coloursLeftAfter`). A dear candidate (a painland's coloured half, City of Brass, a Treasure: `dearSource`) counts for nothing, so a painland left beside a basic is worth only its {C}, and #7222's Archwing Dragon board still keeps the Island. Only `betterCostedLocked`'s score sets it, so every other planner that reads `heldScore` compares zeros and is unchanged. It follows the generic recruit's order (#2278): what stays untapped should make as many colours as it can. It ranks after held cards payable, Keep sources tapped, mana left and held-colour coverage, so a held card that needs the basic's colour still keeps the basic.

**Never weaker or stronger.** Ordering only, under the climb's bounds: the same cost from a subset of the same candidates, nothing dearer by `heldThrift` and no more taps, a caller's locks and exclusions stay excluded, the affordability probe skips it, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `autotap_follow4_test.go`. Dropping the tie-break fails `TestAutoTapLeavesWateryGraveNotAnIslandBesideFundedCatacombs` and `TestAutoTapLeavesSteamVentsNotASwampBesideAFundedRidge`; `TestAutoTapLeavesTheSwampAHeldCardNeedsOverSteamVents` (a held {B} keeps a Swamp) is the guard.

#### Follow-up 2026-12-26: the generic recruit spares the only source of a colour ([#8560](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8560))

**Why.** The tie-break above is read only by `betterCostedLocked`'s score. The ordinary plan's generic recruit ranked equal plain sources by board order, and with nothing held `keepHeldCardsLocked` has nothing to weigh. So a `{1}` beside a Forest and two Plains could be the Forest, and a `{2}` beside a Swamp, two Mountains and two Forests could be both Mountains, which leaves no `{R}`. tap63's probe of 400 random boards found it on 4 of the 16 boards still flagged after #8507.

**What changes.** `genericRank` gains `lone`: how many of the colours a candidate's permanent makes that no other permanent the plan leaves untapped makes (`stampLoneColours`). `recruitGeneric` stamps it before the order is made and again before each pick. It ranks after #6690's Keep and before #2278's colour-count tier, so a dual whose colours the basics beside it make pays before the lone Forest. It sits below the wish, every thrift tier and the hand's demand (#3604), so a held card's colours still decide first.

**Never weaker or stronger.** Ordering only (#1212): the candidates and the cost are the same. Manual tapping is untouched. The tests are in `tests/a/autotap_tap63_lone_colour_test.go`. `TestTap63HeldDemandStillBeatsTheLoneColour` is the guard: a held `{W}{W}` keeps both Plains, and the Forest pays.

**A held ability out of reach (tap68, 2026-12-26).** The held judge's colour demand and coverage (`heldJudge.judge`) counted every held ability's colours, payable or not. So Castle Ardenvale's `{2}{W}{W}` beside two Plains and Arcane Signet kept both Plains back from a `{1}{W}{U}` and the only Forest paid, though no payment leaves the ability payable. A held ability now adds its colours to `need` and `pips` only for a plan that leaves it payable. A card in hand counts as before. `TestTap68HeldAbilityOutOfReachKeepsNoColour` fails without it; `TestTap68HeldAbilityInReachStillKeepsItsColour` (a Swamp pays `{1}{B}` so the Castle keeps both Plains) is the guard.

**The held climb reads the colours left too (tap68, 2026-12-26, [#8559](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8559)).** `heldScore.colours` was set only by `betterCostedLocked`, so `keepHeldCardsLocked`'s climb broke a tie between two equal plans by the order it met them. With Jeskai, Birds of Paradise, a Plains, a donated Llanowar Elves and Ancient Tomb paying `{4}`, leaving out either creature tied, and it kept the Elves untapped. `heldJudge.judge` now sets `colours` from `coloursLeftAfter`, which counts a colour outside a known commander identity for nothing (`stampOffIdentity`), so Birds stays. It is the last key, and it is left at zero for a spell that reads the colours it is paid with (a named colour or converge, #3853), whose wish ranks first. Tests: `tests/a/autotap_tap68_climb_tie_test.go`, both board orders, plus the issue's boards with the off-identity land stolen (Castle Ardenvale, Treetop Village, Command Tower beside Mind Stone). One of them is a guard the other way: Grixis, Treetop Village, a Mountain and two Islands paying `{2}` keeps Treetop, because an Island and its own `{G}` can still animate it, and #6690's Keep ranks above the `{R}`. `TestAutoPaySpreadsAConvergeSpellAcrossColours` is the guard for the reader.

---

### Amendment 2026-12-22: the held-card judge widens its costed solve to every candidate ([#7292](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7292))

**Why.** tapaudit13 found the held-card judge (`heldJudge.payable`, [#6857 and #6858](#amendment-2026-12-18-the-payment-is-weighed-whole-against-the-held-cards-6857-6858)) reading a card unpayable that the payment itself pays. Seed 70107 r7: Etrata, the Silencer was paid and left Mana Confluence, a Forest, Talisman of Hierarchy and Darkwater Catacombs untapped. Held Aether Storm {3}{U} is payable from them: the Talisman's {C} funds the Catacombs, and its {U}{B}, the Forest and Mana Confluence pay. The judge asks the ordinary planner, which may use every candidate but funds no costed source, and the costed planner over the cheap candidates only (`cheapSource`), so a payment that needs both a filter land's chain and a dear source read unpayable. The payment's own costed fallback (`autoTapCostedLocked`) takes every candidate and pays it. Every climb that counts payable held cards scored such a plan as if it stranded the card.

**What changes.** When the cheap costed solve finds no plan and a dear candidate is among the sources left (`heldJudge.dearLeft`), the judge asks the costed planner once more over every candidate, as the costed fallback does. With no dear candidate left the widened solve could find nothing new, so it is skipped, and the solve count still caps the judge.

**Never weaker or stronger.** The judge decides only which of the plans paying the same cost is carried out; it pays nothing. A held card now reads payable exactly when a payment from those sources would pay it. Manual tapping is untouched.

**Back-outs** are in `autotap_tap16_test.go`. Dropping the widened solve fails `TestHeldJudgeReadsAFilterChainBesideCityOfBrassPayable`; `TestHeldJudgeStillReadsTooLittleManaUnpayable` is the guard ({3}{U} from three mana, {4}{U} from four with City of Brass).

---

### Amendment 2026-12-24: only a held card that can be cast before the lands untap keeps mana ([#7678](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7678))

**Why.** A re-run of the auto-tapper audit, on hand-built boards, found Think Twice {1}{U} paid on an opponent's turn with an Island and a Mountain, which kept the Forest for a held Llanowar Elves and Elvish Mystic and stranded a held Lightning Bolt. The lands untap before either creature can be cast. Neither the held cards' judge (`heldCardsFor`) nor the generic recruit's colour hold (`handNeedsFor`) asked whose turn it was.

**What changes.** Both now count a card only when it could still be cast before its player's permanents untap (`heldCastableLocked`, `autotap_held_timing.go`). On the player's own turn, every card counts until the last main phase of the turn is over, with a spell on the stack or without, so those payments are planned as before. From their end step, and on an opponent's turn, a card counts when it could be cast at instant speed: an instant, a card with flash, or one that a permission lets them cast as though it had flash, less what an effect such as Dosan the Falling Leaf forbids. Split second is not such an effect, since the card can be cast once that spell is gone. A card with an ability that works from the hand (cycling) still counts, as before.

**Never weaker or stronger.** Ordering only: it changes which cards two plans of the same cost are compared on. No candidate source is added or dropped. Manual tapping is untouched.

**Back-outs** are in `autotap_held_timing_test.go`. Dropping the check fails `TestAutoTapKeepsAHeldInstantOverCreaturesOnAnOpponentsTurn` in every land order with two creatures held. `TestAutoTapStillKeepsManaForCreaturesWithFlashOnAnOpponentsTurn`, `TestHeldCardWithAHandAbilityCountsOnAnOpponentsTurn` and `TestAutoTapKeepsManaForCreaturesUntilTheOwnMainPhasesAreOver` (all but its end step) are the guards.

---

### Amendment 2026-12-24: a held card is weighed at what it costs now ([#7677](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7677))

**Why.** The held cards' judge and the generic recruit's colour hold read a held card's printed cost. So {2} from Llanowar Elves, an Island, a Mountain and a Plains kept the Elves and the Island for a Kinnan {G}{U} in the command zone that had been cast once and cost {2}{G}{U}, and a held Izzet Charm lost its Mountain. Beside Goblin Electromancer the reverse happened: Cultivate, {1}{G} there, was given up as a three-mana card.

**What changes.** Both read `heldCostLocked` (`autotap_held_cost.go`): the cast pricer's own total (`priceCastLocked`) for a cast that announces nothing, X as zero. The commander tax, the increases, the reductions and a Trinisphere are in it. This replaces "the held card's printed cost" in the amendments above. The printed cost still stands for a card the pricer refuses. It also stands for a card that a "the next spell you cast costs less" promise reprices, because the payment may be the spell that spends the promise. A card nothing reprices has its printed cost, so its payments are planned as before. The hand is priced once per payment for each of the two readers, and once per pass for the legal-move enumerator (`ManaSourceMemo`).

**A limit.** "The first creature spell you cast each turn costs {2} less" is a condition the board's modifier tests itself, so the planner can't see that the spell being paid for is the one that uses it up. A second such card in hand reads {2} too cheap during that one payment.

**Never weaker or stronger.** Ordering only: the price decides which cards two plans of the same cost are compared on, and nothing is paid from it. Manual tapping is untouched.

**Back-outs** are in `autotap_held_cost_test.go`. Reading the printed cost again fails `TestAutoTapKeepsNothingForACommanderItsTaxPutsOutOfReach`, `TestAutoTapKeepsManaForACardACostReducerBringsIntoReach` and `TestHeldCostIsWhatTheCardCostsNow`. The untaxed commander in the first and the plain creature in the last are the guards.

---

### Amendment 2026-12-24: restricted mana is left for a held card it can pay for ([#7676](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7676))

**Why.** The held cards' judge plans a held card as a cost with no spell behind it, and for such a cost the planner refuses every restricted source. So Ancient Ziggurat was worth nothing to a held creature. Delver of Secrets {U} tapped it beside two Islands, and a held Goblin Guide was stranded.

**What changes.** When no other payment of a held card is found and the payer controls an untapped source of restricted mana, `heldJudge.payable` solves once more as that card's own cast (`restrictedWish`, `autotap_held_restricted.go`). A source then counts exactly when its restriction admits that card in that zone: a creature for the Ziggurat, a creature of the chosen type for Cavern of Souls. The solve carries none of the cast's preferences, and it is asked for the printed cost and for each land drop's cost alike. The costed planner still takes no restricted mana, here as in a payment. A board with no restricted source is judged as before, with one look at the battlefield per payment.

**#7325 stands.** Of two plans that leave the same held cards payable, the one that spends restricted mana first still wins.

**Never weaker or stronger.** Ordering only. A plan is still built and checked by the same planner, and the judge only ranks it.

**Back-outs** are in `autotap_held_restricted_test.go`. Without the retry `TestAutoTapLeavesZigguratForAHeldCreature`, `TestAutoTapCountsZigguratForTheHeldCreaturesBesideABolt` and the Goblin row of `TestAutoTapLeavesCavernForAHeldCreatureOfItsType` fail. `TestAutoTapStillSpendsZigguratFirstWithNothingItCouldCast` is the guard.

---

### Amendment 2026-12-22: #7030's plan weighed for the held cards and the overshoot ([#7293](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7293))

**Why.** tapaudit13 found Unexpected Windfall {2}{R}{R} (seed 72206 r7) paid with City of Brass, Golgari Rot Farm, Rakdos Signet and a Swamp beside Karplusan Forest. The Swamp funded the Signet and the Rot Farm's spare {G} floated, where the Rot Farm's {B} funds the Signet and three permanents pay with one point of life. One dear source is unavoidable there, so #6779's cheap costed retry finds nothing and [#7030's](#amendment-2026-12-19-a-neighbour-left-out-for-a-fuller-ability-a-signet-spares-a-second-dear-source-7029-7030) `lessDearCostedLocked` finds the plan. That plan was carried out as the costed planner first built it: the cheap costed plan just above it gets `betterCostedLocked` ([#7163](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7163)), and this one never did.

**What changes.** `lessDearCostedLocked`'s plan gets `betterCostedLocked` before it is returned, as #6779's costed plan and the costed fallback's do.

**Never weaker or stronger.** Ordering only, under `betterCostedLocked`'s bounds: the same cost from the same candidates, nothing dearer by `heldThrift`, a caller's locks and exclusions stay excluded, the affordability probe skips it, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `autotap_tap16_dear_test.go`. Dropping the check fails `TestAutoTapFundsASignetFromABounceLandBesideCityOfBrass`; `TestAutoTapPaysNoLifeBesideTheRotFarmWithAMountain` is the guard (with a Mountain in City of Brass's place no life is paid and the Rot Farm stays untapped). The test needs the [held-card judge's widened solve](#amendment-2026-12-22-the-held-card-judge-widens-its-costed-solve-to-every-candidate-7292): without it the climb scores every plan here as leaving nothing payable and keeps the first.

---

---

### Amendment 2026-12-22: restricted mana is not mana left for any spell ([#7325](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7325))

**Why.** tapaudit15 (6,516 audited casts) found Wistfulness {3}{G/U}{G/U}, a creature spell, paid with a Forest, Fyndhorn Elder and two Islands beside an untapped Ancient Ziggurat (seed 87002 r4). The ordinary plan made six for five and the held cards' climb trimmed it. Its score counted the Ziggurat's creature-only candidate, admitted for this cast ([amendment of 2026-10-16](#amendment-2026-10-16-restricted-mana-counts-for-the-casts-it-admits-3976)), as mana left, so leaving the Ziggurat and leaving the Forest scored the same and the climb kept the first plan it met.

**What changes.** `manaLeftAfter` counts a permanent's largest output among its unrestricted candidates only; what its restricted candidates could add beyond that is a separate count (`manaLeftRestricted`) that the held cards' judge compares only between plans that leave the same unrestricted mana. So the plan that taps the Ziggurat and leaves the Forest is taken. An instant does not admit the Ziggurat, so it is not a candidate and stays untapped, as before.

**Never weaker or stronger.** Ordering only: the same cost from the same candidates, a caller's locks and exclusions stay excluded, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `autotap_tap17_test.go`. Counting restricted candidates in `manaLeftAfter` again fails `TestAutoTapSpendsAncientZigguratBeforeAForestForACreature`; `TestAutoTapLeavesAncientZigguratForAnInstant` is the guard.

---

### Amendment 2026-12-23: one more mana left beats a held-back rider ([#7366](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7366))

**Why.** #3853 holds a source back when its spend rider would be wasted on the spell: Path of Ancestry's scry fires only for a creature that shares a type with the commander. #3604's overshoot fit never crossed that line, so Cliffhaven Kitesail {1} tapped Sol Ring and floated a {C} with Path of Ancestry untapped beside it.

**What changes** (the owner's decision, 2026-12-23). When the generic recruit's pick would float a mana and no source of its own group fits, a source held back only for its rider pays instead, if it pays what is owed exactly (`exactHeldRider`). A pick that floats nothing, a pick whose own rider fires, and a rider source that differs in any other tier (pain, sacrifice, a colour the hand needs) are unchanged. Ordering only: what can be paid does not change.

**Tests.** `TestAutoTapPaysWithAHeldRiderRatherThanFloat` fails without the change.

### Amendment 2026-12-22: a Ramos artifact's tap before a land it could spare ([#7326](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7326))

**Why.** tapaudit15 found 3 of its 4 worse payments in 6,516 audited casts on the Ramos artifacts (Heart, Skull, Eye and Horn of Ramos: "{T}: Add one" and "Sacrifice this: Add one", the second with no {T}). The planner books one candidate per permanent (ADR 0093 Decision 6), so one payment reaches one of the two rows. Reiterate {1}{R}{R} (seed 86104 r7) was paid with a Forest and two Mountains beside an untapped Skull of Ramos, where the Skull's {T} pays the {1} and leaves the Forest and the Skull's sacrifice row: two mana the auto-tapper can reach, not one. Change of Plans with X=1 and Invert // Invent (seed 86603) did the same beside Heart of Ramos.

**Decision.** #7326 offered (1) booking a permanent's {T} row and its tapless sacrifice row in one plan, or (2) an ordering key. This amendment is (2): it needs no executor change and is the narrower of the two. (1) stays open for the owner if a Ramos artifact should ever count as two mana in one auto-tapped payment.

**What changes.** A {T} candidate whose permanent also has a candidate that needs no {T} is marked (`tapSource.KeepsTapless`, `autotap_tapless.go`). Between sources equal on every other key, both recruit orders take it first: the coloured order as its last key, the generic order after the colour-count tier. `manaLeftAfter` counts the tapless row of a permanent a plan only taps, so the held cards' climb does not undo the choice. The sacrifice row is still a last resort: no payment sacrifices a Ramos artifact where its tap pays.

**Never weaker or stronger.** Ordering only: the same cost from the same candidates, a caller's locks and exclusions stay excluded, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual activation of either row is untouched.

**Back-outs** are in `autotap_tap17_test.go`. Dropping both order keys fails `TestAutoTapTapsHeartOfRamosForAGenericBesideThreeLands`; dropping them and the `manaLeftAfter` count fails `TestAutoTapTapsARamosArtifactBeforeALandItCouldSpare`. `TestAutoTapNeverSacrificesARamosArtifactWhereItsTapPays` is the guard.

### Amendment 2026-12-23: a generic recruit a later recruit covers is left out again ([#7361](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7361))

**Why.** tap18's audit found Coal Stoker {3}{R} (seed 88705 r12) paid with a Mountain, Scorched Ruins ({C}{C}{C}{C}) and Model of Unity, floating two, where the Mountain and Scorched Ruins pay it and float one. #3604's overshoot fit in `recruitGeneric` swapped Scorched Ruins (4 for a deficit of 3) for Model of Unity (1), and the recruit then took Scorched Ruins anyway for the two still owed. Nothing took Model of Unity back out, so its mana floated beside the Ruins' spare.

**What changes.** The recruit notes each pick the overshoot fit swapped in. When it has met the deficit, `dropCoveredRecruits` walks those picks, latest first, and leaves out each one whose mana the overshoot still covers. A pick the order named itself stays, so the climbs after the recruit see the plan they saw before (tap17's Ancient Ziggurat board keeps its Forest). A source the spell reads (`Wanted`, `ReadsColor`), one whose rider fires (`RiderRank < 0`) and one the converge spread booked a colour on (`Prefer`) stay.

**Never weaker or stronger.** Ordering only: the plan taps a subset of what it tapped before and pays the same cost, and the pain budget is refunded for each source left out. A caller's locks and exclusions are untouched, and manual tapping is unchanged.

**Back-out** is in `autotap_tap19_test.go`. Dropping the call fails `TestAutoTapLeavesModelOfUnityOutWhenScorchedRuinsCoversIt`; `TestAutoTapStillTapsASmallSourceScorchedRuinsDoesNotCover` ({5}{R}) is the guard.

### Amendment 2026-12-23: the neighbour try leaves the untapped dear sources out too ([#7370](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7370))

**Why.** tap19's audit found David and Carol Marcus {2}{G} (seed 93101 r6) paid with Canopy Vista, a Forest enchanted with Gift of Paradise (for its own {G}) and a Plains, two Treasures untapped, where the Forest's two and the Plains pay and Canopy Vista stays. `fullerPlanLocked`'s neighbour try (tapaudit7, #7029) left Canopy Vista out, but the coloured pass then booked the Forest's {G} and the greedy recruit cracked a Treasure for the mana still owed: #6778's sibling retry runs only when the recruit fails. The plan spent a Treasure, so `heldThrift` dropped it. Hippo-Cows {4}{G} beside a Forest under Weirding Wood (seed 93711 r8) is the same.

**What changes.** Each neighbour try is also made with every dear source (`dearSource`) the plan leaves untapped left out, except one the spell asks for (`Wanted`) and one a caller named. With the Treasures out of the solve the recruit fails, the sibling retry reaches the Forest's two, and the held cards' judge weighs that plan as before.

**Never weaker or stronger.** Ordering only, under the climb's bounds: the same cost from a subset of the same candidates, nothing dearer by `heldThrift`, a caller's locks and exclusions kept, and the plan carried out on a clone first. Manual tapping is unchanged.

**Back-out** is in `autotap_tap19_dear_test.go`. Dropping the extra try fails `TestAutoTapPaysAnEnchantedLandsTwoBesideUntappedTreasures`; `TestAutoTapStillCracksTreasuresTheLandsCannotCover` ({5}{G}) is the guard.

---

### Amendment 2026-12-23: a frozen source the first plan taps is conceded in the costed retry ([#7423](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7423))

**Why.** tapaudit18 (5,930 auto-tapped payments on snow decks) found Frost Raptor {2}{U} paid with Mana Vault and a Snow-Covered Island, floating a {C}, beside an untapped Arcum's Astrolabe (seed 103306 r3). The Vault's spare {C} funds the Astrolabe, and the two pay alone, so the Island and Highland Weald stay untapped. The lands alone can't pay, so the frozen Vault (#1242) is tapped either way. The ordinary plan overshoots, so `unstrandCostedLocked` runs. The costed planner books every plain source before a frozen one, so its plan taps both lands, and the one-out retries still tap one of them.

**What changes.** When the first plan taps a frozen source, `unstrandCostedLocked` makes one more costed solve. That solve leaves out every plain entry of the costed plan except the frozen sources the first plan taps (`frozenTapped`). The result is weighed by `consider` like the one-out plans: no fewer held cards payable, no more utility sources, nothing dearer by `heldThrift`, and more mana left.

**Never weaker or stronger.** Ordering only: the same cost from the same candidates, a caller's locks and exclusions stay excluded, and a changed plan is carried out on a clone first (`planFundsLocked`). A frozen source the first plan leaves untapped is never conceded. Manual tapping is untouched.

**Back-outs** are in `autotap_tapaudit18_test.go`. Dropping the solve fails `TestAutoTapFundsArcumsAstrolabeFromAFrozenManaVaultsSpare`. `TestAutoTapFundsArcumsAstrolabeFromAnUntappingRock` and `TestAutoTapLeavesAFrozenManaVaultWhenTheLandsPay` are the guards.

### Amendment 2026-12-23: #6834's Keep retry weighed for the held cards and the mana left ([#7435](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7435))

**Why.** tapaudit19 found Bladewing the Risen's {B}{R} (seed 111601 r11) paid with Sol Ring funding Rakdos Signet, a {C} floating, beside an untapped Exotic Orchard that funds it and leaves Sol Ring. Galvanic Key's {3} (112602 r12) tapped Island → Overflowing Basin and the Plains, where funding Skycloud Expanse from the Basin leaves the Plains and Horizon of Progress for a held Warping Wail {1}{C}. In both the first plan tapped a Keep source (#6690), and #6834's retry with every Keep and dear candidate left out returned the costed planner's first find. #6779's costed plan just below it gets `betterCostedLocked` ([#7163](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7163)), as do [#7030's](#amendment-2026-12-22-7030s-plan-weighed-for-the-held-cards-and-the-overshoot-7293) and the costed fallback's; this one never did.

**What changes.** When tapaudit10's plain plan does not replace it, the Keep retry's costed plan gets `betterCostedLocked` before it is returned. The judge counts Keep sources tapped (`heldScore.keep`) before mana left, so it does not trade back into the Keep the retry left out.

**Never weaker or stronger.** Ordering only, under `betterCostedLocked`'s bounds: the same cost from the same candidates, nothing dearer by `heldThrift`, a caller's locks and exclusions stay excluded, the affordability probe skips it, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `autotap_tap20_keep_test.go`. Dropping the check fails `TestAutoTapFundsASignetFromExoticOrchardBesideSolRingAndAManland` and `TestAutoTapLeavesABasicAndAHorizonLandForAHeldColorlessSpell`; `TestAutoTapSolRingAndOrchardBesideASignetNoKeep` (no Keep, so the already weighed fallback pays) and `TestAutoTapKeepRetryStillTakesThePlainLands` (tapaudit10's plain plan still wins) are the guards.

---

### Amendment 2026-12-23: a one-mana land left out with its twins beside a big source ([#7441](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7441))

**Why.** tapaudit19 found Marhault Elsdragon {5}{R}{R}{G} (seed 115702 r9) paid with two Mountains, two Forests and Bighorner Rancher's five {G}, floating one, where the Mountains, one Forest and the Rancher pay exactly. The first plan tapped all six basics and then the Rancher (a mana creature is a Keep, so it comes last), and the held cards' climb trimmed it to two Forests. tap19's `dropCoveredRecruits` ([#7361](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7361), queued in roll-up 47) takes back only the picks #3604's overshoot fit swapped in, and the Forests here were the order's own picks. `fullerPlanLocked`'s overshoot try leaves out the Rancher and finds no plan. With one Forest left out, the recruit took another Forest.

**What changes.** When the plan overshoots beside a source of more than one mana, `fullerPlanLocked` also tries each planned one-mana source left out together with every untapped source of the same name, once per name. As with the other tries, the plan it finds is kept only when the held cards' judge scores it better and it spends nothing dearer.

**Never weaker or stronger.** Ordering only: the same cost from the same candidates, a caller's locks and exclusions stay excluded, the affordability probe skips it, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `autotap_tapaudit19_twins_test.go`. Dropping the try fails `TestAutoTapPaysExactlyBesideABigManaCreatureWithTwinLands`. `TestAutoTapStillTapsTwoForestsBesideABigManaCreatureForNine` is the guard: {6}{R}{R}{G} still taps both Forests.

### Amendment 2026-12-23: a big source that funds a Signet is left out with its peers ([#7446](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7446))

**Why.** tap20's audit found Spitfire Handler's {R} (seed 113201 r11) paid with Thran Dynamo funding Izzet Signet, three mana floating, where a Forest funds it and only the Signet's {U} floats. No plain source makes {R}, so the costed fallback pays and `betterCostedLocked` weighs its plan. That climb leaves out one planned permanent at a time. With Thran Dynamo out, the costed planner funded the Signet from Gaea's Cradle (four creatures), which floats more, so the climb stopped before it reached the Forest. With only one of the two big sources on the board, the Forest already paid. Gruul Signet and the Islands play no part.

**What changes.** When the plan floats mana, the climb also tries each planned ordinary source of more than one mana left out together with every untapped ordinary source that makes as much or more (`unplannedAsBig`). A smaller big source it lands on is stepped down from in turn.

**Never weaker or stronger.** Ordering only, under the climb's bounds: the same cost from the same candidates, no fewer held cards payable, nothing dearer by `heldThrift` (so no life and no extra tap), and a better `heldScore`. This try also never taps one more Keep source, not even to keep a held card payable. The try counts against `heldSearchCap`. A caller's locks and exclusions stay excluded, the affordability probe skips it, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-out** is in `autotap_tap7446_big_funder_test.go`. Dropping the try fails `TestAutoTapFundsASignetFromAForestBesideTwoBigSources`, `TestAutoTapSpitfireHandlerBoardLeavesBothBigSources` and `TestAutoTapFundsASignetFromTheSmallestBigSource`. `TestAutoTapThranDynamoStillPaysWhereNoPlainLandFundsTheSignet` is the guard: Thran Dynamo still pays where the only other land costs life or is a utility land.

### Amendment 2026-12-23: a costed source's coloured cost is funded only by a source of its colour ([#7473](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7473))

**Why.** tap21's colour-fixing audit found Sarkhan the Mad {3}{B}{R} (seed 7520705 r6) paid with both Islands, the Mountain, Graven Cairns and Dimir Signet beside Apprentice Wizard ({U}, {T}: add {C}{C}{C}), leaving the Swamp. The Wizard then has no {U}, so one mana is left and the Arcane Signet in hand can't be cast. With the Swamp tapped in an Island's place, the Island funds the Wizard and three mana are left. `manaLeftAfter` and `strandsCosted` compared the amount a costed source owes with the amount left, never its colour, so the two plans tied.

**What changes.** `colourFundable` (`autotap_stranded_colour.go`) matches each coloured pip of a costed source's cost to a different permanent the plan leaves untapped that can make it: an ordinary source, or a costed source whose own cost prints no colour. A costed source that fails the match adds no mana left, and the plan strands it. In `unstrandCostedLocked`, the costed plan's one-out alternatives are also tried when that plan itself strands a costed source this way. Phyrexian, snow, legendary and numeric-alternative pips are read by count alone, as before.

**Never weaker or stronger.** Ordering only: it changes how two plans of the same cost from the same candidates are ranked, and the alternatives still pass `consider` (as many held cards payable, no more Keep sources, nothing dearer by `heldThrift`). A caller's locks and exclusions are kept, and the plan is carried out on a clone first. Manual tapping is unchanged.

**Back-out** is in `autotap_tap21_colour_test.go`. Dropping the colour match fails `TestAutoTapLeavesAnIslandForApprenticeWizardsBluePip`; `TestAutoTapPaysSarkhanWithNoWizardAsBefore` is the guard.

### Amendment 2026-12-23: the costed plan is also tried with its filter left out ([#7247](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7247))

**Why.** tap21's colour-fixing audit found Bishop of Rebirth {3}{W}{W} (seed 7520200 r17) paid with a Plains, Temple Garden, Plaza of Harmony, a Mountain and a Forest, leaving Fellwar Stone, Sunscorched Divide ({1}: {R}{W}) and Mossfire Valley ({1}: {R}{G}). Only one {W} could be made from those, so the held Dauntless Veteran {1}{W}{W} couldn't be cast. The costed plan `unstrandCostedLocked` weighs funded the Divide from the Mountain, and its one-out alternatives leave out only plain entries, so the planner's first choice of filter was never questioned. With the Divide left out, the Forest funds Mossfire Valley. The Mountain, the Divide and Fellwar Stone are left, and they pay the Veteran.

**What changes.** While the costed plan leaves a held card unpayable and another costed source is left untapped, `otherCostedPlansLocked` asks the costed planner again with each costed source the plan books left out, once per permanent and never one a caller named. `consider` weighs each of those plans as it weighs the one-out plans.

**Never weaker or stronger.** Ordering only, under `consider`'s bounds: the same cost from a subset of the same candidates, as many held cards payable, no more Keep sources and nothing dearer. A caller's locks and exclusions are kept, and the plan is carried out on a clone first. Manual tapping is unchanged.

**Back-out** is in `autotap_tap21_filters_test.go`. Dropping the call fails `TestAutoTapLeavesTheMountainForSunscorchedDivideBesideMossfire`; `TestAutoTapPaysBishopWithNothingHeldAsBefore` is the guard.

### Amendment 2026-12-23: the lands a spell untaps are mana back ([#6767](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6767))

**Why.** §2's members add mana as rocks, hasty dorks and untapped ramp lands. Frantic Search untaps up to three lands, which nothing on the wire said, so the plan paid its three mana and never found the four-drop its lands pay for (`judged-baaf2a72-962-s3`).

**What changes.** `Config.PlanLandRefunds` (on by default, off in `BaselineConfig`), `plan_land_refunds.go`:

1. **The purpose names the N.** `refunds_lands` is additive on the wire and declared for a spell's resolution or a permanent's enters trigger, as `lands_untapped` is. Nothing prices it.
2. **Only tapped lands count, at a floor.** The lands are the bot's own that are tapped now, or that the plan taps up to that member, and each gives at most one mana. N or fewer come back as themselves. Of more than N, a colour counts only as often as the worst choice of N leaves it, because the untap pick does not weigh colours.
3. **Lands pay for it.** A rock that paid would stay tapped. `ManaKeep` prices every nonland source above any reserve for such a cast, as one group, so the enumerator locks them out where the lands and the pool can pay. The walk pays the same way. Where they cannot, it assumes the rocks paid first.
4. **Order.** Free is not urgent. A set payable without the untap keeps its §4 order and its §5 holds, so the switch only adds sets. In a set only the untap pays for, the member goes as late as the set is still payable: before the four-drop that needs its lands, but after a Lightning Bolt and a Primal Amulet the mana already pays for (`judged-f5ae1ab5-1982-s2`). Where the floor of item 2 cannot show a later place is payable, it still goes first, with one exception: a member that also discards never goes ahead of a sweep the mana pays for without the untap, because the sweep may be what it discards (`judged-2d9fb3ec-1804-s0`).

### Amendment 2026-12-23: a sweep before the draw that may discard it ([#6767](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6767))

**Why.** §4 casts draws before the rest. Item 4 of the amendment above kept a draw that also discards behind a paid sweep only in a set the untapped lands pay for. With the mana for both Faithless Looting and Damnation, the plan still cast the Looting first, and a sweep is among the cheapest cards of a hand to keep.

**What changes.** `Config.PlanSweepBeforeLoot` (on by default, off in `BaselineConfig`), `plan_sweep.go`: in a set payable in that order, a member that discards goes behind the last sweep from hand it may take. It may take the sweep when it discards more cards than the hand holds outside the set at a lower keep value (`handKeepValue`, the discard prompt's own price). With enough cheaper cards the draw stays first. A set that order cannot pay for keeps §4's.

### Amendment 2026-12-23: the costed retry leaves a land out with its twins ([#7493](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7493))

**Why.** tap21's second audit batch found Star Compass {2} (seed 7523302 r6) paid with two Islands beside Cinder Glade and Ferrous Lake ({1}: {U}{R}), so a held Illusionary Terrain {U}{U} couldn't be cast. The costed plan funded the Lake from an Island. Its one-out retry left that Island out, and the planner booked the other Island in its place, so the plan where the Glade funds the Lake was never weighed.

**What changes.** While the costed plan leaves a held card unpayable, `twinsOutCostedPlansLocked` (`autotap_stranded_colour.go`) also asks the costed planner with a plain entry left out together with every untapped twin of it (`sameTwin`, the costed search's own twin test), once per twin class. A caller's named source is never left out. `consider` weighs each plan. This is tapaudit19's twin fix in `fullerPlanLocked` (#7441), applied to `unstrandCostedLocked`'s retries.

**Never weaker or stronger.** Ordering only, under `consider`'s bounds: the same cost from a subset of the same candidates, as many held cards payable, no more Keep sources and nothing dearer. A caller's locks and exclusions are kept, and the plan is carried out on a clone first. Manual tapping is unchanged.

**Back-out** is in `autotap_tap21_twins_test.go`. Dropping the call fails `TestAutoTapFundsFerrousLakeFromCinderGladeBesideTwoIslands`; `TestAutoTapPaysWithTwoIslandsBesideFerrousLakeWithNothingHeld` is the guard.

### Amendment 2026-12-23: #6834's Keep retry where one Keep source is unavoidable ([#7445](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7445))

**Why.** tap20's payment audit (64 four-seat games on `ta23k-*` decks with utility lands, manlands, mana creatures and Signets) found four payments that tapped two Keep sources (#6690) where a Signet chain taps one. Asceticism's {1}{G} (seed 113103 r10) tapped Lair of the Hydra and Maraleaf Pixie beside Ancient Tomb, where the Lair funds Simic Signet and the Pixie stays untapped. Sting, Bilbo's Sword's equip {3} (113203 r11), Rogue's Passage's {4} (113601 r15) and Restless Cottage's {2}{B}{G} (113602 r11) did the same with Howltooth Hollow, Cradle of the Accursed and Inventors' Fair. #6834's retry asks the costed planner for a plan with no Keep and no dear candidate at all, so when one Keep is unavoidable it finds nothing and the first plan stands. [#7030](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7030) is the same shape for dear sources.

**What changes.** When #6834's retry finds no plan and the first plan spends nothing dear, `fewerKeepCostedLocked` (`autotap_keep_second.go`) weighs the first plan with `betterCostedLocked` and keeps the result only when it taps fewer Keep permanents. A plan that spends something dear still goes to #6779's and #7030's retries, as before.

**Never weaker or stronger.** Ordering only, under `betterCostedLocked`'s bounds: the same cost from the same candidates, nothing dearer by `heldThrift`, no fewer held cards payable, a caller's locks and exclusions stay excluded, the affordability probe skips it, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-out** is in `autotap_tap20_keep_second_test.go`. Dropping the call fails `TestAutoTapFundsASignetFromAUtilityLandWhereOneKeepIsUnavoidable`. The guards `TestAutoTapStillPaysWithAPlainsAndASwampBesideAUtilityLand` (the plain lands still pay and the Signet stays untapped) and `TestAutoTapFundsASignetFromAPlainsWhereOneUtilityLandIsUnavoidable` pass both ways.

### Amendment 2026-12-23: #6931's overshoot retry may tap one more permanent ([#7446](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7446))

**Why.** tap20's audit found Accursed Duneyard's {2} (seed 113201 r10) paid with Thran Dynamo alone, floating a {C}, where an Island funds Izzet Signet exactly and the Dynamo stays untapped. Intet, the Dreamer's "pay {2}{U}" in the same game tapped Gaea's Cradle and an Island and floated two. Each first plan overshoots beside a costed source, so `unstrandCostedLocked`'s overshoot trigger (tapaudit12) finds the Signet plan. Its thrift check (`heldThrift.taps`) then refused it, because a Signet and the land that funds it are two taps where the big source is one. `fullerPlanLocked`'s overshoot tries already allow that trade ([#7031](#amendment-2026-12-21-plainer-lands-for-a-source-that-floats-fewer-sources-beside-a-dear-one-7031-7032-7033)).

**What changes.** When the first plan overshoots, `unstrandCostedLocked` lets an alternative tap more permanents if it leaves more mana to make (`manaLeftAfter`). From the same sources for the same cost, that means it floats less. Every other part of the check stands: no fewer held cards payable, no more Keep sources, and nothing else dearer by `heldThrift`.

**Never weaker or stronger.** Ordering only: the same cost from the same candidates, a caller's locks and exclusions kept, the affordability probe skips it, and the plan is carried out on a clone first (`planFundsLocked`). Manual tapping is unchanged.

**Back-out** is in `autotap_tap20_dynamo_test.go`. Dropping the allowance fails `TestAutoTapFundsASignetFromAnIslandBesideThranDynamo`. The guards are `TestAutoTapStillPaysWithThranDynamoAloneBesideAnUnfundedSignet`, `TestAutoTapPaysWithTwoIslandsBesideThranDynamoAndASignet` (#6933's exact plain plan stands) and `TestAutoTapFundsASignetFromAForestForARedPipBesideThranDynamo`. The same game's Spitfire Handler {R} board (113201 r11, Thran Dynamo funding Izzet Signet) comes from another path and is not changed here.

### Amendment 2026-12-23: the payer's own board abilities count as held ([#7557](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7557))

**Why.** tap24's whole-turn audit (128 games on manland and utility-land decks) flagged 26 payments in 5,701, and 15 of them had one cause. The held cards' judge asked only about the cards in hand and the command zone, never about the activated abilities already on the payer's board. Knight of Dawn's Light {1}{W} (seed 7620203 r10) was paid with Mana Prism's {C} and a Plains beside six Swamps, which leaves Icatian Priest's {1}{W}{W} one {W} short. A Swamp in the Prism's place pays the same. Nephalia Drownyard's {1}{U}{B} (7620002 r14) tapped both Islands and a Swamp, so Knight of Dusk's {B}{B} was lost, where an Island funding Dimir Signet pays the same.

**What changes.** `heldCardsFor` also lists the payer's own non-mana activated abilities on the battlefield (`heldAbilitiesFor`, `autotap_held_abilities.go`). It takes those that work there and whose mana cost prints a pip only some sources pay, as for a card, at most eight, with an identical cost and source counted once. An ability whose cost includes {T} counts only while its source is untapped and able to activate. The judge counts it unpayable when the plan taps that source, and the source never pays toward its own ability. Loyalty abilities cost no mana and are left out. Nothing else changes: an ability is one more held item in every climb that already weighs held cards.

**Never weaker or stronger.** Ordering only, under the same thrift rule (`heldThrift.noDearerThan`): no Treasure, life, card or extra tap is spent to keep an ability payable. Nothing is activated, the same cost is paid from the same candidates, a caller's locks and exclusions stay excluded, and manual tapping is untouched.

**Back-outs** are in `autotap_tap24_abilities_test.go`. Making `heldAbilitiesFor` return nothing fails `TestAutoTapLeavesManaPrismForIcatianPriestsSecondWhite` and `TestAutoTapLeavesBothSwampsForKnightOfDusk`. `TestAutoTapPaysAWhiteTwoBesideManaPrismWithNoAbilityAsBefore` is the guard, and `TestHeldAbilitiesSkipATappedSourceAndExcludeItsOwnTap` pins the {T} rule.

### Amendment 2026-12-23: an activation's own permanent pays last ([#7559](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7559))

**Why.** tap24's whole-turn audit found Restless Vinestalk's {3}{G}{U} (seed 7621705 r16) paid partly with Vinestalk's own mana. The 5/5 it became was then tapped, so it could neither attack nor block. Lumbering Falls, another manland and so the same `Keep` tier, paid the same. Between two equal `Keep` sources, the planner took the one it met first.

**What changes.** When the payment is an activation's (the wish's spend context is `SpendPurposeActivate`, and its `Object` is the source, as `ManaSpendForAbility` sets it), `stampActivating` (`autotap_keep.go`) gives that permanent a `Keep` rank above every other, `keepActivating`. It runs in both gather paths, before `stampDoomed`. The auto-tap preview's `?ability=` branch builds its spend context with the same function, so it shows the same plan.

**Never weaker or stronger.** Ordering only, as #6690's `Keep` is: the source is still a candidate, and a cost nothing else pays still taps it (`withoutKeep`'s fallback is unchanged). A source whose cost taps or sacrifices it was already excluded. Manual tapping is untouched.

**Back-outs** are in `autotap_tap24_manland_test.go`. Dropping the stamp fails `TestAutoTapPaysAManlandsAnimationWithTheOtherManland` with Vinestalk listed first. `TestAutoTapStillTapsTheManlandWhenNothingElsePays` is the guard.

**Change note 2026-12-24 ([#7926](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7926)).** A mana creature that the spell or ability being paid for targets gets the same rank, on the cast and activation paths (`stampTargetedCreatures`, which `stampActivating` calls). Bonesplitter's equip onto Llanowar Elves, or a Rancor cast on it, no longer taps the Elves beside an idle Elvish Mystic that entered later. A targeted land keeps the board's order. It's ordering only, as above. The back-outs are in `server/internal/cards/effects/tests/a/autotap_tap36_target_test.go`.

### Amendment 2026-12-23: the smaller mana creature taps first ([#7558](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7558))

**Why.** tap23's audit of creature and artifact mana found Myriad Landscape's {2} (seed 7615204 r9) paid with Chameleon Colossus (4/4) and a Forest, with Gemhide Sliver (1/1) untapped beside it: both make any colour through the Sliver's grant. #6690's Keep rank puts every mana creature in one rank, and no key below it tells two creatures apart, so the stable sort fell back to battlefield order. A Werebear that entered before a Llanowar Elves paid the {G}.

**What changes.** `tapSource.Fight` (`autoTapFightRank`) is a creature's body as it is now: its power, then its toughness, and zero on a source that is not a creature. It is the last key of both comparators, `sortTapSources` and `cmpGenericBelow`, so between two candidates equal on every other key the smaller creature taps first.

**Never weaker or stronger.** Ordering only: no candidate is added or dropped, and every key above it still decides first. Birds of Paradise (any colour) is still kept over a 4/4 that makes only {G}, and Llanowar Tribe still pays {G}{G}{G} alone over three Elves. Manual tapping and locks are untouched.

**Back-outs** are in `autotap_tap23_fight_test.go`. Dropping the key fails `TestAutoTapTapsTheElvesNotTheWerebearForAGreen` and `TestAutoTapPaysAGenericWithTheSmallerManaCreature`. `TestAutoTapBodyIsBelowColoursAndSlotCount` is the guard and passes both ways.

### Amendment 2026-12-23: the costed retry sets a held card's own payment aside ([#7247](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7247))

**Why.** Drogskol Reaver {5}{W}{U} (seed 7522502 r12) was paid with the Mountain and the Plains beside an untapped Desolate Mire and Rakdos Signet, so a held Faeburrow Elder {1}{G}{W} couldn't be cast from Fellwar Stone's {G}. The Mire and the Signet pay in the two lands' place with the same seven taps. `heldThrift` doesn't refuse that plan (neither plan taps a Talisman for its coloured mana, so neither pays life). It was never tried. Every alternative `unstrandCostedLocked` weighs changes the costed plan in one place, and here two lands have to stay at once: with either one left out, the planner booked Fellwar Stone for the gap. Eon Hub {5} (70609 r5), Azlask (70703 r7) and Gruul Signet {2} (71302 r9) from tapaudit13's rows, and Ultimo, Civilization's End (7523400 r8), which spent Command Tower where Overflowing Basin and Sunken Hollow pay, have the same cause.

**What changes.** While the best plan `unstrandCostedLocked` has found still leaves a held card unpayable, `reservedCostedPlansLocked` (`autotap_stranded_reserve.go`) asks the question from the other end. It finds a payment for the held card (the printed cost, or that cost less what one land drop pays, the same costs the judge asks about), leaves those sources out, and asks the costed planner to pay from the rest. When none of those plans helps, the held card's payment is looked for among the sources the plan leaves and one of the plan's own at a time: Experiment Kraj (70501 r9) could not spare Selesnya Sanctuary for a held {1}{W}, but Command Tower and the Fetid Heath it left pay that too, and Rakdos Signet pays in the Tower's place. `consider` weighs every plan. A held card that costs more than the board could make beyond the payment itself is skipped.

**Never weaker or stronger.** Ordering only, under `consider`'s bounds: the same cost from a subset of the same candidates, as many held cards payable, no more Keep sources, nothing dearer and no more permanents tapped (but for #7446's allowance for a first plan that overshoots, which these plans get too). A caller's locks and exclusions are kept, the affordability probe skips it, and the plan is carried out on a clone first. Manual tapping is unchanged.

**Back-out** is in `autotap_7247_test.go`. Dropping the call fails `TestAutoTapLeavesTwoLandsForAHeldCardBesideTwoSignets`, `TestAutoTapSparesCommandTowerForAHeldCard` and `TestAutoTapSparesASwampSourceUnderAnyTypeMana`; `TestAutoTapPaysDrogskolWithNothingHeldAsBefore` and `TestAutoTapPaysDrogskolBesideAHeldCardItCannotPay` are the guards.

### Amendment 2026-12-23: a Spawn is sacrificed before a Treasure on a generic pip ([#7562](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7562))

**Why.** #1242 ([ADR 0011](0011-mana-pool-and-auto-tapper.md), amendment of 2026-09-23, decision 4) puts a sacrificed creature body behind every other sacrifice, so a Spawn kept to chump-block is not spent. tap23's audit (5,787 auto-tapped payments) found six payments where that cracked a Treasure or a Gold beside an untouched Eldrazi Spawn or Scion and left the player no source of any colour for the rest of the turn. Illusionary Informant {1}{U} (seed 7615304 r9) paid its {1} with the Treasure. The Spawn pays the same {1}, and the Treasure's mana of any colour stays.

**Decision** (the owners', 2026-12-23). When a generic pip has to be paid by sacrificing one of the two, the Spawn or Scion goes and the Treasure or Gold stays, "but not if you need a blocker more" (Ian). A player who wants the other order pays by hand or locks a source in the preview.

**When the body is needed as a blocker** (`autotap_blocker.go`). The Spawn stays and the Treasure is cracked when all three hold, read from the visible board alone:

1. the body is untapped, so it could block;
2. sacrificing it would leave its controller at most two other untapped creatures, not counting any this payment taps or sacrifices; and
3. the opponents' creatures threaten lethal or near-lethal before the controller's next turn: their total power is within 5 of the controller's life, or one opponent's commander's power is within 5 of what is left of the commander-damage limit against it. Every opponent's creature counts, tapped and summoning-sick ones too, since each untaps and may attack before then, except one with defender. Evasion, the other blockers' sizes and tricks are not weighed.

**What changes.** `spawnForTreasureLocked` (`autotap_spawn.go`) is one step on the finished plan, ordinary or costed. For each Treasure or Gold the plan cracks, it asks the planner whether the plan's other sources and an unspent Spawn pay the same cost, and takes that plan when they do. It is not a key in the generic comparator, because the rules have no common order: a Treasure can sort ahead of another noncreature sacrifice (one with a use besides its mana, or one that costs life), which #1242 in turn puts ahead of the Spawn. The held cards' judge would also undo a key, since it counts a Spawn as a mana creature (#6690).

**How it narrows #1242.** Only an Eldrazi Spawn or Scion token whose one planned mana ability is its own sacrifice for {C} goes first, and only before a noncreature Treasure or Gold that makes one mana of any colour. #1242's order stands for the rest:

- A creature that sacrifices itself for coloured mana stays behind the Treasure: it gives up a colour as well as the body.
- A creature card that sacrifices itself for mana (Generator Servant, Blood Pet) stays behind it, whatever mana it makes: that spends a card, not a token body. So does any other token, a copy of such a card among them.
- A Spawn with a counter, an Aura or Equipment on it stays: it is more than the 0/1 or 1/1 body the decision weighed. So does a Spawn that the spell or ability being paid for targets, which would lose its target (CR 601.2c, 601.2g).
- A Lotus Petal, or any other noncreature sacrifice, keeps its place against both.
- A Treasure the spell reads (the #1212 wish, the colours or riders of #3853) is still cracked, and the Spawn is kept when a held card needs its {C} (#6938).

**Never weaker or stronger.** Ordering only: the same cost from the same candidates, one source for one source of the same amount, a caller's locks and exclusions kept, the affordability probe skips it, and the plan is carried out on a clone first (`planFundsLocked`). A pip that needs a colour, and a payment that needs no sacrifice, are unchanged. Manual tapping is untouched. The cast preview is not told a spell's targets, so for a spell that targets the player's own Spawn it can name the Spawn where the cast then cracks the Treasure.

**Back-out** is in `autotap_spawn_test.go`. Dropping the step fails `TestAutoTapSacrificesASpawnBeforeATreasureForAGenericPip`, `TestAutoTapSwapsOneSpawnPerTreasure`, `TestAutoTapFundsASignetWithASpawnBeforeATreasure` and `TestAutoTapPreviewNamesTheSpawn`. Dropping the blocker exception fails `TestAutoTapKeepsASpawnNeededAsABlocker` and `TestAutoTapKeepsThreeBlockersAcrossOnePayment`. The other tests there are the guards for the limits above. #1242's `TestAutoTapCracksAGoldBeforeASpawnForGeneric` pinned the order this decision reverses, and is now `TestAutoTapSacrificesASpawnBeforeAGoldForGeneric`.

### Amendment 2026-12-24: the costed retry may tap one more permanent for a held card ([#7609](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7609))

**Why.** #7038's ruling lets auto-tap tap one more permanent than its first plan when that keeps more held cards payable and spends nothing dearer. `oneMoreTapLocked` applies it to plain plans only. A Signet and what funds it are two taps where a bounce land is one, so `unstrandCostedLocked` still refused every costed plan of that shape. Two Izzet Boilerworks paid {3}{U} and left two Izzet Signets nothing could fund, so a held {1}{R} couldn't be cast. One Boilerworks funds both Signets, three taps, and the other pays for the held card. #7609's own five boards already kept their held card with no extra tap once #7247 and the retries before it were in, and they are pinned.

**What changes.** `unstrandCostedLocked` takes a costed plan that taps one more permanent than the planner's first plan when it leaves strictly more held cards payable. The count is from the first plan (`firstTaps`), so a tap `oneMoreTapLocked` already added is not added to. It is taken only when it keeps more held cards payable than the best plan without it, and that search is unchanged.

**Never weaker or stronger.** Ordering only: the same cost from the same candidates, no more Keep sources, and nothing else dearer by `heldThrift`. A caller's locks and exclusions are kept, the affordability probe skips it, and the plan is carried out on a clone first. `betterCostedLocked`, which weighs a payment only a Signet can fund, keeps its strict tap count. Manual tapping is unchanged.

**Back-out** is in `autotap_7609_test.go`. Dropping the allowance fails `TestAutoTapFundsTwoSignetsFromOneBounceLandForAHeldCard` and `TestAutoTapOneMoreCostedTapIsCountedFromTheFirstPlan`. `TestAutoTapOneMoreCostedTapNeedsAHeldCard` is the guard, and `TestAutoTapKeepsTheHeldCardOnTheOneMoreTapBoards` passes both ways.

### Amendment 2026-12-24: a converge recruit that adds no colour is left out ([#7703](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7703))

**Why.** Wildgrowth Archaic {2/G}{2/G} beside Sol Ring and three Mountains tapped all four and floated {R}; Sol Ring and two Mountains pay it with the same one colour. Beside Sol Ring, two Mountains and an Island it also tapped all four, where Sol Ring, a Mountain and the Island pay with the same two colours. The card declares `WantsDistinctColors`, so every coloured source is stamped `ReadsColor` and the generic recruit takes them before Sol Ring. Only the first Mountain books a colour (`colorSpread.colorFor`); the later ones add none, and Sol Ring then overshoots the one still owed. #3604's `dropCoveredRecruits` only undoes picks its overshoot fit swapped in, and keeps every `ReadsColor` source.

**What changes.** After the recruit, `dropReadsAddingNoColor` (`autotap_wish.go`, called from `solveTapPlanPassLocked`) leaves out the recruit's own entries that are `ReadsColor` and booked no colour (`Prefer` empty), latest first, while the plan's spare slots still cover the generic it owes.

**Never weaker or stronger.** Ordering only: the plan taps a subset of what it tapped before and pays the same cost. The colours spent are the same, because an entry with no booking offers only colours the cost's pips, a booked source or an earlier recruit's booking already make, and none of those is dropped. A source the spell wants by name (`Wanted`) or whose rider fires (`RiderRank < 0`) stays, and so does one the coloured pass booked a slot on. A spell that reads no colours has no `ReadsColor` source, so its payments are unchanged. Manual tapping is untouched.

**Back-out** is in `server/internal/cards/effects/tests/u/wildgrowth_archaic_autotap_test.go`. Dropping the call fails the Sol Ring and three Mountains and the Sol Ring, two Mountains and an Island cases of `TestWildgrowthArchaicAutoPayTapsNoLandThatAddsNoColour`. Its Sol Ring, Forest and Mountain case, which still taps all three for a second colour, is the guard and passes both ways.

### Amendment 2026-12-24: a cast that is worth more the earlier it goes ([#6659](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6659))

**The problem.** The two-turn comparison (the amendment of 2026-10-09) could weigh which cast goes first, but only a mana source was ever offered to it. With five mana, Goreclaw, Terror of Qal Sisma leaves one, so `PlanCostCuts` has no set to pay for and the bot cast Phyrexian Hydra; Goreclaw first makes next turn's creatures {2} cheaper. A landfall payoff has the same shape: its price counts this turn's land, so Tatyova, Benthic Druid is worth less if she waits for Wurmcoil Engine.

**What changes** (`plan_early.go`). With `Config.PlanDiscountTwoTurns` the comparison also weighs a permanent that makes a card the bot holds cheaper, by the `discounts` and `affinity_for` that `PlanCostCuts` reads, and next turn's casts are charged less when it is cast this turn. With `Config.PlanLandfallTwoTurns` it weighs a permanent with a landfall payoff while a land drop is left, and one left for next turn loses this turn's trigger. `PlanNextTurnDiscount` and `PlanCommanderEngine` apply as before.

**What it never puts off.** A removal spell is priced by the threat it answers now. For these two kinds of cast the comparison runs only when everything the line would leave for next turn is a permanent that targets nothing and removes nothing. Without that rule the bot cast Goreclaw ahead of the Bite Down that stopped a lethal swing (`judged-c3ad5edc-1189-s2`). The rock comparison is unchanged.

Both switches are on in `DefaultConfig()` and off in `BaselineConfig()`. Measured in [6659-casts-worth-more-early.md](../bot-measurements/6659-casts-worth-more-early.md).

### Amendment 2026-12-24: the one-mana sources left out beside an idle mana creature or utility rock ([#7846](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7846))

**Why.** tap33's audit found Hedron Archive {4} paid with one Kozilek's Channeler ({C}{C}), a Mountain and a Forest, where both Channelers pay and leave the lands for a held Grizzly Bears {1}{G}. Two Hedron Archives, a Channeler and an Archive, and a Channeler and Sol Ring did the same. The 2026-12-22 amendment's one-mana try (#7162) leaves every one-mana candidate out at once, but only when the idle candidate that makes more is a plain one. Leaving out one land has the planner tap the other, so the held cards' climb never moves. Reality Smasher {4}{C} beside Battlefield Forge, a Snow-Covered Forest, both Channelers and Shrine of the Forsaken Gods (fewer than seven lands) took the Forge, the Forest, the Shrine and one Channeler, stranding two held Bears. With every one-mana source out, the two Channelers are one mana short.

**What changes.** In `fullerPlanLocked` the one-mana try also fires beside an idle mana creature or utility rock that makes more than one mana. After it, every one-mana candidate except those of one name is left out too, once per name in candidate order.

**Never weaker or stronger.** Ordering only, under the other tries' bounds: the same cost from the same candidates, nothing dearer by `heldThrift` and no more permanents tapped. A plan that taps one more Keep source scores worse (`heldScore.keep`) unless it leaves more held cards payable, so with nothing held the lands still pay beside one Channeler. A caller's locks and exclusions stay excluded, the affordability probe skips it, and a changed plan is carried out on a clone first (`planFundsLocked`). Manual tapping is untouched.

**Back-outs** are in `server/internal/cards/effects/tests/a/autotap_tap33_big_keep_test.go`. Putting back the plain-only condition fails `TestAutoTapPaysWithTwoBigKeepSourcesToKeepAHeldCard`. Dropping the once-per-name tries fails `TestAutoTapPaysWithTwoChannelersAndOneSmallSourceToKeepAHeldCard`. `TestAutoTapBigKeepSourcesNothingHeldStillTapsTheLands` is the guard and passes both ways.
### Amendment 2026-12-24: held cards are weighed together as well as alone ([#7880](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7880))

**Why.** The held-cards judge counted each held card as payable on its own. Two held cards that need one scarce colour then read as both payable from a single source of it. Grizzly Bears {1}{G} beside Llanowar Elves, a Forest and two Mountains was paid with the Forest and a Mountain, keeping the Elves (#6690's Keep). Lightning Bolt and Shock were each payable from the Mountain left, but only one of them could be cast. The Elves and the Forest pay too, and they leave both Mountains. tap34's sweep of mixed boards found this shape in 10 of 1,536 auto-tapped casts. In some of them nothing `Keep` was tapped, so `keepHeldCardsLocked` returned before weighing anything else.

**What changes.** `heldScore` gains `together`, which sits after `payable` and before `Keep`. It is how many of the held cards payable alone could be paid for one after another from the sources left (`heldJudge.together`). The cards are added cheapest first, and each is kept when the sum of the costs so far is still payable, so one land from hand counts once for all of them. At most `heldTogetherCap` (4) cards are added. An ability that taps its own source counts alone. With fewer than two cards no solve is spent. `keepHeldCardsLocked` also runs its climb and its swap when `together` is short of `payable`. Held cards already rank above `Keep` sources, so the Elves pay. In seed 21009's hand, Village Rites and Viscera Seer ({B} each) beside Wurmcoil Engine's {6} are payable together only from Path of Ancestry and the Swamp played, so Strip Mine pays there. With one of them held, Strip Mine still stays untapped.

**Never weaker or stronger.** Ordering only: the same cost from the same candidates, under the judge's thrift rule (nothing dearer, no more taps, no life). A plan that leaves fewer cards payable alone never wins on `together`. The costed retry (`unstrandCostedLocked`) keeps its own comparison, so a plan that funds a Signet is not taken for a pair. A caller's locks and exclusions are kept, the affordability probe skips it, and manual tapping is unchanged.

**Back-out** is in `autotap_tap34_together_test.go` and `autotap_spare_keep_test.go`. Dropping the key fails `TestAutoTapKeepsTwoMountainsForTwoHeldRedCards`, `TestAutoTapSpendsTheSwampToKeepTwoMountainsForTwoHeldCards`, `TestAutoTapKeepsBothBlueSourcesForTwoHeldBlueCards` and `TestAutoTapSpendsAStripMineToKeepTwoHeldBlackCards`. `TestAutoTapStillKeepsTheElvesForOneHeldRedCard`, `TestAutoTapStillKeepsTheElvesWhenNoPaymentKeepsBothHeldCards` and `TestAutoTapKeepsAStripMineWhenTheLandDropCoversTheColor` are the guards.

### Amendment 2026-12-24: the held-cards climb trims an alternative that floats a mana ([#8058](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8058))

**Why.** The held-cards climb (`climbHeldLocked`) leaves one planned permanent out at a time and lets the planner split the cost again. For a cost that is all generic, the generic recruit takes the one-mana sources first and a bounce land last. So beside Simic Growth Chamber, every alternative tapped one permanent too many and floated a mana, and it scored no better than the plan. The exact payment was never reached. In seed 3939002 (tap39, turn 31) a {4} tax was paid with three Islands and a Forest. That left the Chamber, which with Ancient Tomb as the land drop gives one blue, so a held Temporal Adept {1}{U}{U} was stranded. The Chamber, an Island and the Forest pay {4} exactly with one tap fewer and keep two Islands. tap39's audit found this one payment in 3,175 (48 four-seat games on hybrid-heavy two-colour decks with Ancient Tomb, Temple of the False God, the pair's bounce land and Sol Ring).

**What changes.** An alternative in the climb that makes more mana than the cost (`overshoots`) is trimmed to its own permanents before it is judged, by the same trim the finished plan gets at the end (`trimOvershootLocked`, #7320).

**Never weaker or stronger.** Ordering only. The trimmed alternative pays the same cost from a subset of the alternative's candidates. It is taken only under the climb's own acceptance and thrift rule, and the payer carries out its plan on a clone first (`planFundsLocked`). A caller's locks and exclusions are kept, the affordability probe skips it, and manual tapping is unchanged.

**Back-out** is in `autotap_tap39_test.go`. Dropping the trim fails `TestAutoTapSpendsTheBounceLandOnAGenericCostToKeepTwoIslands`. `TestAutoTapGenericCostBesideABounceLandNothingHeld` is the guard and passes both ways.

### Amendment 2026-12-24: a source the plan does not tap is swapped in when it pays with less ([#8059](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8059))

**Why.** Under Heartbeat of Spring a basic makes two mana and Simic Growth Chamber three. For a three-mana cost the generic recruit took an Island (two mana, no overshoot yet), then a Forest for the last one, and floated a mana, where the Chamber alone pays exactly. #3604's overshoot fit swaps a pick only within its size group. The trim at the end (`trimOvershootLocked`, #7320) only leaves out the plan's own permanents, and the climbs never offer the planner the Chamber without a basic beside it. tap39's audit found 15 such payments in 2 games, out of 3,175 (seeds 3939004 and 3939011). One of them also left a held Camouflage {G} and the commander {2}{G/U} payable only one at a time.

**What changes.** When the plan still overshoots after the trim, `swapInFitLocked` tries each unplanned candidate (one per name) in place of each planned permanent (one per name). It solves over the plan's permanents with that swap, trims the result to its own permanents, and takes the plan the held-cards judge ranks highest that beats the plan and spends nothing it does not. It makes one pass of at most 24 swaps, each trimmed as the plan is. The climb's trim of an overshooting alternative (#8058) is the trim half alone (`trimOwnLocked`).

**Never weaker or stronger.** Ordering only: the same cost from the same candidates, under the held-cards judge's thrift rule, carried out on a clone first (`planFundsLocked`). A caller's locks and exclusions are kept, the affordability probe skips it, and manual tapping is unchanged. It runs only for a plan that makes more mana than the cost, so a payment that floats nothing is unchanged.

**Back-out** is in `autotap_tap39_heartbeat_test.go`. Dropping the swap fails `TestAutoTapHeartbeatPaysThreeWithTheBounceLandAlone` for `{3}`, `{1}{G/U}{G/U}` and `{2}{G/U}`. `TestAutoTapHeartbeatStillPaysFourWithTwoBasics` is the guard and passes both ways.

### Amendment 2026-12-24: a painful colour gives way to the same permanent's {C} ([#7919](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7919))

**Why.** A painland, a Talisman, Grand Coliseum and Tarnished Citadel each have a painless {C} ability beside a coloured one that costs life, and each ability is a candidate of its own. The coloured pass books the first candidate that fits a pip. Beside a second source of the same cost (City of Brass, Mana Confluence), or a Treasure, which ranks below the pain tier, it booked the painful half for the colour and left the generic to the other source. tap35's audit of painful mana (40 four-seat games, about 7,300 payments) found 16 such payments. Talisman of Impulse and City of Brass paid {1}{G} for 2 life at 5 life (seed 3535105 r8), where the City's {G} and the Talisman's {C} pay for 1. Tarnished Citadel and two Treasures paid {2}{R} for 3 (seed 3536000 r5), where a Treasure's {R} and the Citadel's {C} pay for none.

**What changes.** `painlessHalfLocked` (`autotap_painless_half.go`) is one step on the finished ordinary plan, after `spawnForTreasureLocked`, in `autoTapTopUpMemoLocked` and `autoTapPreferringLocked`. For each permanent the plan taps for an ability that costs life, it takes that permanent's painless ability of the same size, if it has one. It then solves the cost again from that ability and the abilities the plan books for its other permanents. The new plan is kept when it taps the same number of permanents for less life. A plan with a costed entry (a Signet's or a filter land's mana), a colour a spell reads, or trigger mana is left alone.

**Never weaker or stronger.** Ordering only: the same permanents are tapped and sacrificed, each other one for the ability the plan booked, so no more Treasures, cards, energy or once-a-turn abilities are spent, and the held cards are left the same sources. Only the life goes down. A caller's locks and exclusions are kept, the affordability probe never reaches it, and a payer's plan is carried out on a clone first (`planFundsLocked`). Where only the painful half makes the colour, it still pays. Manual tapping is unchanged.

**Back-out** is in `autotap_painless_half_test.go`. Dropping the step fails `TestAutoTapPaysAGenericWithATalismansPainlessHalf`, `TestAutoTapPaysAGenericWithGrandColiseumsPainlessHalf` and `TestAutoTapLetsATreasureItSpendsAnywayPayTheColourOverTarnishedCitadel`. `TestAutoTapStillPaysATalismansColourWhenNothingElseMakesIt` is the guard and passes both ways.

### Amendment 2026-12-24: a colour that costs life is no spare for a held card ([#7920](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7920))

**Why.** The generic recruit keeps back a source of a colour a held card needs only when that colour is short (`stampScarceDemand`, #6704). Short meant the untapped permanents that make the colour are no more than the card needs. That count included a permanent that makes the colour only by paying life, so beside Grand Coliseum a lone Mountain never read as a held Lightning Bolt's last red source. The colour-count tier (#6777) then spent the Mountain before the Coliseum's {C}, and the Bolt was left to the Coliseum's 1 damage. tap35's audit (40 four-seat games on painful mana bases) found 33 such payments. At 3 life, Stormcatch Mentor's {1} was paid with a Mountain beside Grand Coliseum with {R} held (seed 3535001 r11). Three Plains paid {1}{W}{W} beside Tarnished Citadel with a {W} card held, which left the {W} to the Citadel's 3 damage (seed 3537102 r6).

**What changes.** For each colour a held card needs, a permanent that makes it for nothing (no life, energy or sacrifice) is short when the untapped permanents that make it **for nothing** are no more than the card needs. A permanent that makes it only with life keeps the old test, every untapped permanent that makes it, so Grand Coliseum is still kept when nothing else makes the Bolt's {R}. `genericRecruitOrder.stamp` (#7126) reads the same rule, and `TestGenericRecruitOrderAsSort` and `TestRecruitGenericAsBefore` still hold it to `stampScarceDemand`.

**Never weaker or stronger.** Ordering only: it changes which candidate the generic recruit takes first, from the same candidates, for the same cost. A board with no source that costs life is stamped exactly as before. Every check after the recruit (the held cards' judge, the costed retries, the clone check) runs unchanged. Manual tapping is unchanged.

**Back-out** is in `autotap_painless_half_test.go`. Dropping the rule fails `TestAutoTapPaysAGenericWithAPainlessHalfToKeepAFreeColourForAHeldCard` and `TestAutoTapSpendsATalismansPainlessHalfBeforeTheLastFreeSourceOfAHeldColour`.

### Amendment 2026-12-24: tapaudit10's plain plan in the Keep retry is weighed for the held cards ([#8018](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8018))

**Why.** When the ordinary plan taps a `Keep` source, #6834's retry asks the costed planner for a plan that taps none. tapaudit10 (#7189) then returns the plain plan over the same candidates when it taps no more permanents. tap32 (#7815) weighed the costed plan for the held cards (`keepRetryKeepsHeldLocked`), but the plain plan returned before that check. In seed 3870023 r2, Sol Ring {1} beside Delighted Halfling, a Forest and Flooded Grove: the held-cards judge paid with the Halfling's {C}. That leaves the Forest's {G} into the Grove for a held Pongify {U}, and the Forest for Exploration {G}. The retry put the Grove's {C} back, and Pongify was stranded, because the Halfling's coloured mana is for legendary spells only. tap38's early-turn audit (168 four-seat games, rounds 1–4, 2,500 payments) found this one payment.

**What changes.** The plain plan is returned only when `keepRetryKeepsHeldLocked` says it leaves at least as many held cards payable as the plan it replaces. Otherwise the retry goes on as before, to the costed plan and its own check. tapaudit10's own board (#7189) changes with it. SP//dr {3}{W}{U} beside Fabrication Foundry used to be paid with two Islands, a Plains and both Surveillance Rooms' {C}. That left Abandoned Campground beside the Foundry, whose {W} is for artifact spells only, so the held Bilbo's Gambit {1}{W} and No More Lies {W}{U} were both stranded. The Foundry's {W} now pays the artifact spell itself, and an Island and the Campground stay for either held card. The Campground is still left untapped, no filter is funded and nothing floats, which is the part of the test #7189 was about.

**Never weaker or stronger.** Ordering only: either plan pays the same cost from the same candidates, and the payer carries out its plan on a clone first (`planFundsLocked`). A plain plan that leaves as many held cards payable is still taken, so a Keep source with nothing held at stake stays untapped (#6690). A caller's locks and exclusions are kept, the affordability probe skips it, and manual tapping is unchanged.

**Back-out** is in `autotap_tap38_keep_retry_test.go` and `autotap_tapaudit10_test.go`. Dropping the check fails `TestAutoTapKeepRetryKeepsTheHeldCardsTheHalflingSpares` and `TestAutoTapFilterLandsNotFundedWhenPlainLandsPay`. `TestAutoTapKeepRetryStillSparesTheHalflingWithNothingHeld` and `TestAutoTapKeepRetryStillSparesTheHalflingWhenTheHeldCardStaysPayable` are the guards and pass both ways.

### Amendment 2026-12-24: mana a payment floats counts toward a held card cast in the same step ([#7905](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7905))

**Why.** The held-cards judge planned each held card from the untapped sources only ("the floating pool is the payment's"), and [#6933](#amendment-2026-12-18-a-payment-uses-the-mana-it-makes-6933) scores a plan that floats mana as worse. tap34's sweep found plans that strand a second spell for that reason. Simic Signet, a Swamp and Sol Ring paid {1}{U} by tapping the Swamp into the Signet, which left Sol Ring alone for a held {1}{G}. Sol Ring funding the Signet pays the same cost and floats the {G}, which with the Swamp pays the {1}{G} in the same step. On Mountain ×2, a Forest and Sol Ring, {1}{G} was paid with a Mountain and the Forest, so only one of a held {R} and {1}{R} was castable after. The Forest and Sol Ring pay too, and the {C} they float with both Mountains pays both. That is 3 of the 18 casts tap34 found still stranded after #7880.

**Owner decision (Ian, 2026-12-24).** Yes, count it: the held-card judge counts mana a payment leaves floating toward a held card the player could cast in the same step.

**What changes.** `heldJudge.judge` reads what each plan leaves floating once it has paid the cost (`floatAfter`, `autotap_held_float.go`): the mana its sources make, less the mana that funds a costed entry, less the cost (coloured pips first, from the mana with the fewest options; generic from colourless first). `heldScore` gains `floatPayable` and `floatTogether`, `payable` and `together` counted again with that mana struck from the cost of each held card the player could cast before the step ends (`heldCard.now`, CR 500.4): a card at instant speed, or any card in the player's own main phase, and an ability that isn't sorcery-speed, or any in that main phase. They rank right after `payable` and `together` and before `Keep`. A plan that keeps a card payable from untapped sources, which stay for a later step, is never traded for one that keeps it payable only from mana that empties with this step (Incubation Druid and doubled Swamps, `TestAutoTapLeavesDoubledLandsForAHeldCardWhenAManaCreaturePaysExactly`, is unchanged). Where those counts tie, the plan that floats the mana a held card can still spend now wins, ahead of #6690's `Keep` and #6933's mana left. A plan whose float the check can't read (a source that makes several of one pick, a costed plan with unbooked slots, a source not in the gather) counts none, as before.

**Never weaker or stronger.** Ordering only: the same cost from the same candidates, under the judge's thrift rule (nothing dearer, no more taps, no life). Whether a payment is made is unchanged, and nothing is cast for the player: the floated mana empties at the end of the step if they don't use it (CR 106.4). A caller's locks and exclusions are kept, the affordability probe skips it, and manual tapping is unchanged.

**Back-out** is in `autotap_held_float_test.go`. Dropping the keys fails `TestAutoTapCountsFloatingManaTowardAHeldCardCastThisStep` and `TestAutoTapFloatsSolRingsSecondManaForTwoHeldRedCards`. `TestAutoTapCountsNoFloatingManaForAHeldSorceryOutsideAMainPhase` (sorceries held at the beginning of combat) and `TestAutoTapStillFloatsNothingWithNoHeldCard` are the guards, with every earlier auto-tap test.

### Amendment 2026-12-25: held cards are priced as they will cost after the paid spell is cast ([#8091](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8091))

**Why.** The held-cards judge priced each held card at what it costs now (`heldCostLocked`, #7677). A held card is cast after the spell being paid for, and by then two things have changed. First, the paid spell has become cast (CR 601.2i) and is in its caster's tally for the turn, so a "first … spell you cast each turn" reduction it uses up is gone. Under Artificer Class, an artifact payment still read a held {1}{G} artifact at {G}. That tied a lone Forest with an Island left for Opt, the tie went to the Forest, and both held cards were stranded. Second, a permanent spell that makes held cards cheaper (Foundry Inspector, Melek, or an artifact that affinity counts) was ignored, and a tie at today's prices went to the plan that strands the card it brings into reach. With three Islands and Mind Stone, Foundry Inspector {3} took the three Islands, so Emry, Lurker of the Loch, {U} once the Inspector is out, had no blue source (seed 41414214, turn 10). tap41's audit of cost reductions (64 four-seat games, 4,093 payments) found 81 payments that read a once-per-turn reduction the payment used up, none of which changed the payment, and 2 decided by the second part.

**What changes.** `heldCardsFor` prices a held card through `heldPricer` (`autotap_held_cost.go`). When a held card's price differs from its printed cost and tax, so some cost modifier reads it, it is priced again on a trial copy of the game in which the paid spell is counted in its caster's tally. The count uses `tallyCastSpellLocked`, which the cast path's own tally code now calls (`castSpellLocked`, no change to what it counts). For a permanent spell with a cost modifier of its own, or beside a held card a modifier already reads, `heldResolvedCostsFor` also prices the held cards with the permanent on the trial copy's battlefield. `heldScore` gains `afterPayable` and `afterTogether`: `payable` and `together` counted at those costs. They rank after every count at today's costs (`floatTogether`) and before `Keep`, so they only break a tie. A payment that keeps a card castable now is never traded for one the spell would bring into reach, since the spell may be countered. Held cards ranking above `Keep` sources is #6857's existing order.

**Never weaker or stronger.** Ordering only: the same cost from the same candidates, under the judge's thrift rule. What the paid spell costs, and whether a payment is made, are unchanged. A payment that is not for a spell, and a held card no modifier touches, are priced as before with no trial copy. A caller's locks and exclusions are kept, the affordability probe skips it, and manual tapping is unchanged.

**Back-out** is in `autotap_tap41_first_spell_test.go` and `autotap_tap41_reducer_cast_test.go`. Dropping the tally fails `TestAutoTapHeldCardLosesTheFirstSpellReductionThePaymentUses`; dropping the resolved costs fails `TestAutoTapKeepsTheIslandForACardTheReducerBeingCastBringsIntoReach`. `TestAutoTapFirstSpellReductionMirrorKeepsTheForest`, `TestAutoTapFirstSpellReductionStaysForTheHeldCardWhenThePaymentDoesNotUseIt` and `TestAutoTapReducerCastStillSparesMindStoneWithNothingHeld` are the guards and pass both ways.

### Amendment 2026-12-25: a generic-only held card counts beside restricted mana that may pay for it ([#8122](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8122))

**Why.** The held-cards judge leaves out a held card whose cost is generic mana alone (#6938), because any mana pays it. Beside a source with both a plain ability and restricted mana, that is not so: Eldrazi Temple's `{C}{C}` pays only a colourless Eldrazi spell, Shrine of the Forsaken Gods' only a colourless spell, and Cavern of Souls', Secluded Courtyard's and Unclaimed Territory's only a creature of the chosen type. The plain `{C}` was spent on a cost a land pays, and the held card only the restricted mana could pay was stranded. Filigree Racer `{3}{R}` was paid with the Shrine's `{C}` beside two Swamps, so a held Altar of the Goyf `{5}` was left with four mana where the Shrine's two made five (seed 4442012).

**What changes.** `heldCardsFor` also counts a generic-only card when an untapped permanent the payer controls has a restricted mana ability that may pay for casting it (`heldRestricted`, `autotap_held_generic.go`). It asks the auto-tapper's own test, `autoTapAdmitsRestricted`, under the card's own cast after the paid spell, as #7676's `restrictedWish` does. The judge then plans the card under that cast, so the restricted mana counts.

**Never weaker or stronger.** Ordering only: which held cards are counted changes, never what a plan may spend or the cost paid. Without an untapped restricted source the held cards are exactly as before. A caller's locks and exclusions are kept, the affordability probe skips the judge, and manual tapping is unchanged.

**Back-out** is in `autotap_tap44_generic_held_test.go`. Dropping the widening fails `TestAutoTapKeepsEldraziTempleForAHeldGenericEldrazi`. `TestAutoTapStillSpendsTheTemplesColorlessBesideAHeldNonEldrazi` and `TestAutoTapStillSpendsTheTemplesColorlessWithNothingHeld` are the guards.

### Amendment 2026-12-25: a held card cast from the graveyard or exile counts ([#8165](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8165))

**Why.** The held-cards judge read only the hand and the command zone. A card the payer can still cast from their graveyard (flashback, escape, a card's own graveyard permission) or from exile under a permission (a foretold card, a creature on an adventure, an impulse draw) was never weighed, so board order decided which colour survived. With a Mountain and three Islands, a `{1}` tapped the Mountain whenever it came first, and Faithless Looting's flashback `{2}{R}` was stranded (tap47).

**What changes.** `heldCardsFor` also walks the payer's graveyard, and exile while any cast permission is live (`autotap_held_zones.go`). A card counts when the engine would let the payer cast it from there: a live permission, or the card's own declaration in its owner's graveyard, the same two questions the legal-move enumerator asks. It is weighed at the cheapest mana price among the casts the engine offers from that zone (`CastOffersForLocked`, priced by `priceCastLocked`). A card with no price from there isn't weighed, so its printed cost never stands in.

**Never weaker or stronger.** Ordering only: which held cards are counted changes, never what a plan may spend or the cost paid. An empty graveyard and an exile with no live permission leave the held cards exactly as before.

**Back-out** is in `autotap_tap47_held_zones_test.go`. Dropping the widening fails `TestAutoTapKeepsTheMountainForAFlashbackInTheGraveyard` and `TestAutoTapKeepsTheMountainForAnImpulseDrawInExile`. `TestAutoTapStillIgnoresAGraveyardCardWithNoGraveyardCast` and `TestAutoTapWithAnEmptyGraveyardIsUnchanged` are the guards.

### Amendment 2026-12-25: the held-cards check also starts from a plan that taps none of the first plan's permanents ([#8212](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8212))

**Why.** The climb and the swap move one permanent at a time, and only to a plan that scores better. A better plan with none of the first plan's permanents is out of reach when no single move towards it scores better. In tap49's audit (seed 4949802, turn 32), under Vorinclex, Voice of Hunger, Command Tower and Simic Guildgate made two mana each and paid a `{3}{G}`. That left Llanowar Elves and Priest of Titania, which make green only, and stranded a held Opposition `{2}{U}{U}` and Cloud of Faeries `{1}{U}`. The two Elves pay the `{3}{G}` alone and leave both lands. Swapping either land for either Elf leaves one of each, which pays for no more held cards. The lands have different names, so the twins rule (tapaudit8) does not leave both out together. With Keep ranks cleared (tap46, #8162), the planner still takes the lands.

**What changes.** After `keepHeldCardsLocked`, when the plan still leaves a held card unpayable, or the payable ones not castable together, `disjointHeldLocked` (`autotap_held_disjoint.go`) plans the cost again with every planned permanent left out, except one the cast sacrifices anyway (ADR 0135 §4). It climbs from that plan and takes the result when the held-cards judge ranks it higher and it spends nothing the first plan did not (`heldThrift.noDearerThan`: no more taps, dear sources, life, energy or riders).

**Never weaker or stronger.** Ordering only. It covers the same cost from the same candidates, a caller's locks and exclusions are kept, the plan is carried out on a clone first (`planFundsLocked`), and the affordability probe skips it. Held cards rank above `Keep` (`heldScore.better`), so this only reaches a plan that rule already prefers.

**Back-out** is in `autotap_tap49_disjoint_test.go`. Dropping the call fails `TestAutoTapLeavesBothLandsWhenTheElvesPayAlone`. `TestAutoTapStillTapsTheLandsWhenTheElvesKeepTheHeldCard` and `TestAutoTapWithNothingHeldStillTapsTheLands` are the guards and pass both ways.

## Worked: the evidence windows under the plan

Prices are today's (re-ranked on `a5f7d2639`). Mana counts use the model in §2.

| Window | Best single move | The plan, in order | Plan value | First move |
|---|---:|---|---:|---|
| seq 133 | Ornithopter +1.96 | Arcane Signet, Ornithopter (3 lands + the Signet's 1 = 4 mana, 4 spent) | +2.76 | Arcane Signet |
| seq 180 | Explosive Vegetation +2.80 | Explosive Vegetation (the best pair, Signet + Rampant Growth, is +1.60) | +2.80 | unchanged |
| seq 226 | Uro +7.71 | Signet, Uro (5 of 5) | +8.51 | Arcane Signet |
| seq 292 | Tatyova +3.71 | Signet, Tatyova (7 of 7) | +4.51 | Arcane Signet |
| seq 402 | Tatyova +3.71 | Oracle, Harmonize (8 of 8). Adding the Signet makes it 10 of 9 | +5.16 | Oracle of Mul Daya (§4's amendment of 2026-10-08; PR 4 cast Harmonize first) |
| seq 475 | Tatyova +3.71 | Oracle, Harmonize (8 of 9). With the Signet it is 10 of 10 but worth +4.96, so the Signet is left out | +5.16 | Oracle of Mul Daya, as seq 402 |
| cantrip position, with today's purposes | Exquisite Blood +1.90 | Night's Whisper, Bastion of Remembrance (5 of 5) | +2.70 | Night's Whisper (draws first) |
| `develop-before-harrow` (gated) | Peregrine Drake +3.70 | Peregrine Drake. Harrow, then Eureka Moment on the lands it nets, is +2.00 | +3.70 | unchanged |

In each window where today's choice changes, the first move is one the issue or the owner named. The two windows the plan should leave alone are left alone. The ramp premium in these rows is the shared one from §3; at seq 133 and 226 the deficit (to Avenger of Zendikar's 7) is large enough that sharing it changes nothing.

---

## Snapshot and wire impact

- **Snapshot:** none. A plan is computed from the view in each window and never stored. `SnapshotSchemaVersion` stays at 7 and no shape file changes.
- **The move list** (owner answer 1): `legal.MoveCost` gains an additive `mana` string on cast moves, the total mana cost the move charges (CR 601.2f), such as `"{5}{G}{U}"` for Tatyova with {2} tax. Absent on every other kind. Clients ignore it. `docs/protocol.md` documents it.
- **`PurposeView`** (owner answer 4): an additive `lands_untapped` count, declared on the curated ramp spells whose lands enter untapped (simic-ramp's Harrow, Nature's Lore and Three Visits), and checked by `TestCuratedDeckPurposes`. Catalog data projected into the view, like every purpose; no snapshot change.
- **The decision log:** an additive `plan` field in the trace (§7).
- **The arena report:** additive columns (§8).

---

## Delivery

One lever per PR, as ADR 0052 asks. Every PR is in S67 (or the bot sprint that follows it), targets `develop`, and carries ADR 0052's report block. PRs 4 and 5 change the bot's decisions, so they run the nightly E2E on their branch.

| PR | What | Acceptance | Needs |
|---|---|---|---|
| 1 | **This ADR.** Docs only. | docsguard | — |
| 2 | **Measurement.** The arena's stranded-mana and plan-miss numbers, the `heuristic-noplan` contestant (equal to `heuristic` until PR 4), and runs 1 and 3 on `develop` recorded here as the baseline. No behaviour change. | Unit tests for the two tallies on hand-built observer feeds; the baseline rows in [Measurements](#measurements) | 1 |
| 3 | **The two wire facts.** The cast move's total mana cost (Q1) and `lands_untapped` with its curated declarations (Q4), `docs/protocol.md`. Touches `legal`, `protocol`, `effects` and `decks`, and nothing under `aiseat/`. | Enumerator tests: the stamped cost for a taxed commander, an X spell, a cost reduction and an alternative cost; `TestCuratedDeckPurposes` | 1 |
| 4 | **The plan** (§1–§4, §6, §7): the mana model, the set search, the shared ramp premium, the order, the reason and the trace, `PlanTurnMana` on. Instants are not held yet. | Unit tests for the mana model over the six evidence views (feasibility, filter lands, a sick dork, an Orchard); runs 1 and 2 against P1–P3, P5–P7; the four seq positions and the cantrip position proposed | 2, 3 |
| 5 | **Held instants** (§5). Delivers #2668 (owner answer 6). | Run 3 against P4; #2668's two positions stay gated; runs 1 and 2 hold P3 and P5–P7 | 4 |
| 6 | **Exit.** A "How the heuristic plans a turn" section in `docs/bot.md`, the Measurements rows, and the evidence on #2458. | — | 4, 5 |

PRs 2 and 3 can be built in parallel. The owner's answers leave this plan as it was drafted. PR 5 also delivers #2668 (owner answer 6): its `## Issues` section closes #2668 if that issue is still open, and otherwise says which rule it replaced.

---

### Amendment 2026-12-25: each colour kept counts up to the pips the held cards print in it ([#8106](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8106))

**Why.** The held-cards judge breaks its last ties on `coverage`, the number of untapped sources of any colour a held card needs. A held commander that prints every colour of the mana base (Kess, Dissident Mage `{5}{U}{B}{R}` on Grixis lands) makes every land count, so coverage reads the same whichever lands a generic cost taps. In tap43's audit of rounds 5+ (seed 4343205, round 12), Rakdos Signet's `{2}` was paid with a Mountain and Smoldering Marsh. Lightning Bolt `{R}` and Jaya's Immolating Inferno `{R}{R}` were held, and that left two red sources for the two of them. Drowned Catacomb and Fetid Pools pay the same `{2}` and keep four red sources. The climb leaves out one planned land at a time. With one red source left out, the planner took a blue-black land beside the other red one, which scored the same, so the climb stopped one step short.

**What changes.** `heldScore` gains `demand`, ranked just before `coverage`. For each colour it counts the untapped sources of that colour, capped at the pips of it that the held cards print between them, and sums the colours. A hybrid or Phyrexian pip has another way to pay, so it is not counted (`colorPips`). The first step now scores higher (three red sources against two, capped at the four red pips held), and the climb reaches the blue-black pair.

**Never weaker or stronger.** Ordering only. It is a tie-break below payable, together, the float counts, keep, mana left and restricted mana, so it moves a payment only between plans that score the same on all of those. It is bounded as every held-cards preference is: the same cost from the same candidates, spending nothing dearer, carried out on a clone first (`planFundsLocked`). A caller's locks and exclusions are kept, the affordability probe skips it, and manual tapping is unchanged.

**Back-out** is in `autotap_tap43_generic_test.go`. Dropping `demand` fails `TestAutoTapGenericCostKeepsTheRedSourcesBesideAHeldCommander`. `TestAutoTapGenericCostBesideAHeldCommanderAlone` is the guard and passes both ways.

### Amendment 2026-12-25: the card a hand ability spends is not held ([#8166](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8166))

**Why.** The judge leaves out the spell a cast pays for, but an activation names no spell. So paying for an ability that takes its own card out of the hand still counted that card as held at its printed cost. Cycling Miscalculation (`{2}`) beside three Plains, an Island and a held `{W}{W}` kept the Island for the Miscalculation the cost discards, and tapped two Plains when the Island came last. The `{W}{W}` was stranded (tap47).

**What changes.** The activation marks its spend context when the ability, activated outside the battlefield, discards, exiles or bottoms its own card, or is ninjutsu (`ManaSpendContext.WithSourceLeaving`, `autotap_held_leaving.go`). The mark is set at the activation's payment and in the auto-tap preview, and `heldCardsForWish` leaves that card out, as `heldCardsFor` leaves out a cast's spell. A hand ability that leaves the card where it is (forecast's reveal) is not marked, and the card is still weighed.

**Never weaker or stronger.** Ordering only. A battlefield ability and a cast are never marked, and their held cards are exactly as before.

**Back-out** is in `autotap_tap47_leaving_test.go`. Dropping the mark fails `TestAutoTapCyclingDoesNotHoldTheCycledCard`. `TestWithSourceLeavingMarksOnlyAbilitiesThatMoveTheirCard` is the guard.

### Amendment 2026-12-25: a held card payable without life outranks one payable only with it ([#8184](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8184))

**Why.** The held-cards judge asks whether each held card could still be paid for, not what paying for it would then cost. With an Island, Underground River, Fetid Heath and a Swamp, a `{1}` was paid with Fetid Heath's `{C}`. A held `{B}{B}` was then "payable" from the Swamp and the River's `{B}`, for 1 life, where the Island pays the `{1}` and the Swamp funds Fetid Heath's `{B}{B}` for none. The first plan left every held card payable with no Keep source tapped, so `keepHeldCardsLocked` returned it without looking further.

**What changes.** `heldScore` gains `painless`: how many of the payable held cards the sources left could pay for with the planner's life budget at 0 (`autoTapWish.painless`, `heldPainlessCount` in `autotap_held_painless.go`). It ranks after `keep` and before `left`. The first plan is returned at once only when `painless` equals the held count, and the swap step also runs when it is short. On a board with no source that costs life, the count costs no solve.

**Never weaker or stronger.** Ordering only. It ranks below every count of what stays payable, so no held card is stranded to save life. Every comparison still asks `heldThrift.noDearerThan`, so no life, Treasure, card or extra tap is spent now to save life later (that question is #8138's). It ranks below `keep`, so a utility land or a mana creature is not tapped now to spare life on a held card that may never be cast. Noble Hierarch beside City of Brass and a Mountain stays untapped, and a held `{R}` then costs a point of life. Whether that should change is the owner's question on #8184. Manual tapping is unchanged.

**Back-out** is in `cards/effects/tests/a/autotap_tap48_painless_held_test.go`. Dropping `painless` fails `TestAutoTapKeepsAFilterLandForAHeldCardOverAPainland`. The three guards pass both ways: the Hierarch kept with a held `{R}` and with nothing held, and no life spent now beside City of Brass and a Mountain.

### Amendment 2026-12-26: a held card only a sacrificed source pays is not free either ([#8556](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8556))

**Why.** `painless` (#8184, above) counted a held card that only a Treasure could pay for as free. Forest, Sol Ring, Watery Grave and Twilight Mire paid `{3}{B}` with the Grave's `{B}`, Sol Ring and the Mire's `{C}`, which leaves a held `{U}` to a Treasure (or to Mana Confluence's life). The Forest's `{G}` into the Mire pays the same with the same three taps and keeps the Grave for the `{U}`. That plan funds the filter land, so the ordinary held-cards climb never reached it, and `betterCostedLocked` returned early without asking what the held cards would cost.

**What changes.** `heldScore` gains `free`: how many of the payable held cards the sources left could pay for with neither life nor a source the payment sacrifices (`tapSource.lastResort`: a Treasure, a Lotus Petal, a creature's granted ability, a source that loses its last counter), in `heldFreeCount`. It ranks just after `painless`, so it only breaks a tie there, and it costs no solve while no such source is left. `betterCostedLocked` returns its first plan at once only when `free` equals `payable`. When the ordinary plan spends nothing dear and leaves a held card payable but not free, `freeHeldCostedLocked` (`autotap_held_free.go`) asks the costed planner with every dear candidate left out and weighs its plan with `betterCostedLocked`. It is taken only when the held-cards judge ranks it higher with more held cards free, it spends nothing the ordinary plan did not (`heldThrift.noDearerThan`, taps included), it floats nothing, and the payment funds it on a clone. `keepHeldCardsLocked`'s early return is unchanged, so the ordinary climb runs where it ran before.

**Never weaker or stronger.** Ordering only, with the bounds of the amendment above. Manual tapping is unchanged. On 1,500 random boards (basics, the ten painlands, City of Brass, Mana Confluence, Watery Grave, Twilight Mire, Sol Ring, Mind Stone, Treasures, 0 to 2 held instants), 3 payments changed, each the same taps and life now with one more held card payable for free. (Folding sacrificed sources into `painless` itself changed 22, because the climb then ran on every Treasure board and moved on lower keys.)

**Back-out** is in `cards/effects/tests/a/autotap_tap65_held_dear_test.go`: the Treasure and Mana Confluence boards fail without it, and the board with neither passes both ways.

### Amendment 2026-12-25: the swap is skipped only when the held cards are also payable together ([#8211](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8211))

**Why.** `keepHeldCardsLocked` calls the swap when the plan leaves the payable held cards not castable together (tap34, #7880). But the swap returned at once when no `Keep` source was tapped and every held card the board could pay was payable, and it never compared `together`. In tap49's audit (seed 4949906, turn 24), Nyxbloom Ancient's seat paid a `{5}{G}{U}` with Command Tower and Tropical Island, holding Opposition `{2}{U}{U}` and Mana Drain `{U}{U}`. That left three Forests and an Island. Each blue card was payable alone, but the two together were one blue short. Tropical Island and a Forest pay the same cost and keep the Tower. The climb left the Tower out, the planner took the Tropical Island and the Island, which scored the same, and the swap that would have tried the Forest returned before it started.

**What changes.** The swap's early return also needs the plan's `together` to reach that of the untapped board (`judge(nil)`).

**Never weaker or stronger.** Ordering only: the swap is asked in one more case, and it moves only to a plan of the same cost from the same candidates that the held-cards judge ranks higher and that spends nothing dearer.

**Back-out** is in `autotap_tap49_together_test.go`. Dropping the `together` comparison fails `TestAutoTapKeepsCommandTowerSoTwoHeldBlueSpellsAreCastTogether`. `TestAutoTapWithOneHeldBlueSpellIsUnchanged` is the guard and passes both ways.

### Amendment 2026-12-26: the held-cards climb re-splits an alternative that costs more life ([#8555](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8555))

**Why.** Beside Mana Confluence or City of Brass, a `{1}{U}` was paid with a Forest and Yavimaya Coast's painful `{U}`, and a held `{G}` then costs Confluence's life too. Confluence's `{U}` and the Coast's painless `{C}` pay the same point now and keep the Forest. The climb left the Forest out, the planner booked the Coast's `{U}` and Confluence's `{1}` (two points), and the thrift rule refused it. #7919's re-split (`painlessHalfLocked`) runs on the finished plan only.

**What changes.** In `climbHeldLocked`, an alternative that costs more life than the plan it climbs from is passed through `painlessHalfLocked`. The re-split is kept only when it costs less life and books no source sacrificed for its mana (`tapSource.lastResort`) that the climb's first plan does not book (`sacrificesBeyond`), so a point of life is never traded for a Treasure.

**Never weaker or stronger.** Ordering only: the alternative still has to pass `heldThrift.noDearerThan` and `heldScore.better`. On 1,500 random boards (basics, the ten painlands, City of Brass, Mana Confluence, shocks, Twilight Mire, Sol Ring, Mind Stone, Treasures, 0 to 2 held instants), 5 payments changed: one keeps a held `{3}` free at the same life, two float a mana fewer at the same life, and two with nothing held keep Mind Stone (a Keep source) and tap Confluence at the same life. None spends a Treasure or more life.

**Back-out** is in `cards/effects/tests/a/autotap_tap65_painland_held_test.go`: the Confluence, City of Brass and two-Coast boards fail without it, and the nothing-held guard passes both ways.

### Amendment 2026-12-25: a held card is weighed at every face it may be cast as ([#8345](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8345))

**Why.** The held-cards judge weighed a hand card at one cost: its front face. A split card's right half (CR 709.3), an adventure's instant or sorcery half (CR 715.3), a modal DFC's spell back face (CR 712.11) and a prototype's inset cost (CR 718.3) are other ways to cast the same card, and none was weighed. In tap53's audit, Mind Stone's `{1}` from Island, Mountain and Mountain tapped the only Island beside a held Fire // Ice, a held adventure card with a `{U}` instant half, a modal DFC with a `{U}` instant back face, and a prototype with a `{U}` inset. A Mountain pays the same `{1}` and keeps the blue face castable. On an opponent's turn an adventure creature without flash isn't castable, so its card was dropped from the judge entirely, even though its instant half is castable then. About 330 Commander cards have such a face (149 adventures, 123 split cards, 38 spell-backed modal DFCs, 19 prototypes).

**What changes.**
- **Faces.** `heldCard` gains `alts`: the costs of the card's other castable faces (`heldOtherFacesLocked`, `autotap_held_faces.go`). Each face is priced as the cast would be (`priceCastLocked` with that face) and read at its own timing (`heldCastableLocked`, `heldNowLocked` on the faced copy).
- **Payable.** A held card is payable when any of its faces is (`heldJudge.payable`). When the front can't be cast now, its first castable face stands in for it.
- **Counted faces.** `heldScore` gains `faces`, ranked after `painless` and before `left`: each face of each multi-face held card that is payable on its own. Fire // Ice payable as both Fire and Ice counts 2, so a plan that keeps both halves outranks one that keeps only Fire.
- **Early return.** The first plan is returned at once only if it keeps as many faces payable as the untapped board does (`boardFaces`, asked only when a held card has another face). The swap also runs when it keeps fewer.
- **Demand.** `demand` counts each colour at the most pips any one face prints of it (`heldColorPips`).

Left out: a land face (played, not cast), a fused cast (CR 702.102, both halves at once), and a card cast from the graveyard or exile, which tap47's permissions already price. In the joint check (`together`), a card is summed at the face it is weighed at.

**Never weaker or stronger.** Ordering only, as every held-cards preference is: the same cost from the same candidates, spending nothing dearer, carried out on a clone first. A board where no held card has a second face spends no extra solve and pays exactly as before. Manual tapping is unchanged.

**Back-out** is in `autotap_tap53_faces_test.go`. Dropping `alts` fails `TestAutoTapKeepsTheIslandForEachFaceOfAHeldCard` (all four layouts) and `TestAutoTapKeepsTheIslandForAHeldAdventuresInstantHalfOnAnOpponentsTurn`. Dropping `faces` fails the Fire // Ice case alone, since Fire stays payable either way. `TestAutoTapFacesGuards` passes both ways: nothing held, a single-faced `{U}`, and a land back face.

### Amendment 2026-12-26: another permanent's toll on a tap for mana is pain or a lost untap ([#8386](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8386), [#8387](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8387))

**Why.** #6994 priced City of Brass's own tap trigger as pain (`TapSelfDamage`). The same toll can sit on another permanent or a face-up plane, and the planner read it as nothing. In tap55's audit, on real catalog rows:
- Under Tember City, an opponent's Manabarbs or an opponent's Overabundance, a `{1}` was paid with an Island for 1 life beside a Mind Stone. Under Tember City the planar die's `{1}` did the same.
- On an opponent's turn under Price of Glory, a `{1}{U}` tapped both Islands, and both were destroyed, where an Island and the Mind Stone lose one.
- Storm Cauldron (the land goes back to hand), an opponent's Vorinclex (it stays tapped) and an opponent's Mana Web (every Island taps) were tapped ahead of the rock in the same way.

**What changes.**
- **The toll.** A triggered row may declare a `TapToll` (`autotap_tap_toll.go`), data with no func. It names the damage dealt to the player who taps (`Damage`) or that the tapped permanent is lost or kept tapped (`Loss`). It also names what is watched: a land (the zero value), a nonbasic land, a land of one subtype, or an artifact. Two conditions narrow it: a tap by an opponent of the row's controller only (`OpponentsOnly`), and a tap off the tapper's own turn only (`OffTurnOnly`).
- **Declared rows.** Damage: Manabarbs, Tember City, Burning Earth (nonbasic), Scald (Island) and Haunting Wind (artifact). Loss: Price of Glory (off turn), Storm Cauldron, and the opponent-only rows of Vorinclex, Mana Web, War's Toll and Treasure Nabber (artifact).
- **The gather.** It reads every declared toll once (`tapTollsLocked`): the battlefield, a face-up vanguard or conspiracy, and a face-up plane. For a candidate whose ability taps, the damage is added to `Pain`, so it ranks with the painlands and counts against the plan's life budget, as #6994's does. A loss sets #1242's `Frozen`.
- **Mana triggers.** Their damage counts too (`LandDamagesTapper`, `SourceDamagesTapper`: Barbflare Gremlin, Overabundance), and so does Winter's Night's `TappedSkipsNextUntap`, through the trigger mana a candidate carries (`triggerMana.pain`, `frozen`).

**Never weaker or stronger.** Ordering only. Every trigger fires by its own `AppliesTo`, as before, on whatever tap the executor makes. The candidates and the cost are the same, so a cost that was payable stays payable, except where the life budget already refuses a painland: a land whose tap would deal lethal damage. A land that alone makes a colour is still tapped for it. Manual tapping is unchanged.

**Back-out** is in `tests/m/mana_tap_toll_test.go`. Dropping the gather's reads fails `TestAutoTapPaysAroundAnOpponentsManabarbs`, `TestAutoTapPaysAroundTemberCity` (the planar die included), `TestAutoTapKeepsLandsFromPriceOfGloryOnAnOpponentsTurn`, `TestAutoTapKeepsLandsFromStormCauldron` and `TestAutoTapKeepsLandsFromAnOpponentsVorinclex`. Dropping `triggerMana.pain` fails `TestAutoTapPaysAroundAnOpponentsOverabundance`. `TestAutoTapIgnoresPriceOfGloryOnYourOwnTurn` and the guard halves pass both ways: the `{U}` only an Island makes, and your own Vorinclex as a doubler. `TestTapTollRowsDeclareTheirToll` pins each declaration, and `TestTapTollOfFilters` pins the filters.

### Amendment 2026-12-26: a utility ability whose activation condition is unmet keeps nothing ([#8503](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8503))

**Why.** #6690's Keep ranks a land or rock with a non-mana activated ability after plain sources, so its ability stays open. Arch of Orazca's draw is "Activate only if you have the city's blessing" (CR 602.5b). Without the blessing it can't be activated, but the Arch was still kept back. A `{1}{B}` from the Arch, a Swamp and a Mountain was paid with the Mountain and the Swamp, so the Mountain's `{R}` was gone for the rest of the turn. Beside Sol Ring, a lone `{1}` floated a `{C}` that the Arch would have paid exactly. The Arch is in all four Lost Caverns of Ixalan Commander precons. tap62's precon-source sweep found it in 8 of the 18 payments that left fewer colours or less mana than another payment of no more taps, life, sacrifices or held cards.

**What changes.** `autoTapKeepRank` skips an ability whose `Condition` is false as the board stands, as it already skips one that works only from the hand (#6996). With no other battlefield ability, the permanent ranks as a plain source. The condition is read now: a condition the paid spell would meet on resolving is not foreseen.

**Never weaker or stronger.** Ordering only (#1212). The candidates and the cost are the same, and with the blessing the Arch is kept back as before.

### Amendment 2026-12-26: a utility source is kept back only while what the payment leaves could use it ([#8507](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8507))

**Why.** #6690's Keep holds a land or rock with a non-mana ability back so that ability stays open. A permanent tapped now untaps in its controller's next untap step, and so does everything else the payment taps. So keeping it back is worth something only while the sources the payment leaves could still activate the ability before then. The auto-tapper didn't ask. A `{2}` from a Forest, a Swamp and Hedron Archive tapped both lands, though nothing was then left for the Archive's `{2}`: the Archive alone pays, with one tap, and both colours stay open. Shivan Gorge cost a Mountain's `{R}` the same way. Hall of Heliod's Generosity was kept back with no enchantment card in the graveyard to target. tap62's precon-source sweep flagged 8 such payments out of about 420 boards.

**What changes.** `emptyKeepLocked` (`autotap_keep_empty.go`) looks at the finished payment. A Keep-ranked utility source the plan leaves untapped is *futile* when none of its battlefield abilities could be activated afterwards: the "Activate only if" instruction is met (CR 602.1b), the first target clause has a legal target, and the mana cost can be paid from the sources left without the permanent's own mana. A manland's animation has no `{T}` in its cost but is read as if it had: a tapped creature can neither attack nor block, so Mutavault beside a single Forest pays a `{1}` itself. The auto-tapper plans again with the futile sources ranked as plain ones, for up to three rounds, each adding the futile sources of the last plan. A source the plan taps is read the same way, against what the rest of the plan leaves: in a `{3}` from Hedron Archive, Rogue's Passage and a Swamp with no creature for the Passage to target, the Archive kept back would have only the Passage's `{C}` for its `{2}`, so both pay and the Swamp stays. Without the rounds, two futile sources only trade places: beside a lone Swamp, with Shivan Gorge ranked plain, Gavony Township was kept back instead and the Swamp paid a `{2}`. It takes the last new plan that taps no more permanents, spends nothing dearer (`heldThrift`), leaves the held cards as well placed, and funds the cost on a clone. The held-abilities judge (tap24) likewise no longer counts an ability that has no legal target or an unmet condition.

**Where it stays as it was.** It changes nothing while mana floats in the pool, while the payer may still play a land from hand this turn, for an ability whose cost has no `{T}` (Commander's Sphere's "Sacrifice: draw", which a tap doesn't stop), or for a card with no such ability (tap51's computed mana rows). Costs other than mana and `{T}` (a sacrifice, life) count as payable. The affordability probe skips the step.

**Never weaker or stronger.** Ordering only (#1212). The candidates and the cost are the same, so no payment the planner finds is lost. Where the sources left can fund the ability, the utility source is kept back as before. Manual tapping is unchanged.

### Amendment 2026-12-26: a costed plan is trimmed to its own permanents ([#8546](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8546))

**Why.** `betterCostedLocked`'s climb leaves out one planned permanent at a time, and the costed planner then books a costed ability again over the rest. In tap64's audit (real catalog rows, every pre-tapped subset of each board tried), Swamp, Twilight Mire and Gruul Signet paid `{B}{R}` beside a Treasure and floated a `{G}`. With the Mire left out, the planner booked Swamp, Graven Cairns and the Signet, which also taps three, so Swamp into Graven Cairns, which pays exactly, was never tried. Every alternative also scored the same, and nothing preferred the plan that taps fewer permanents. The same shape funded Rakdos Signet from Sol Ring beside two Talismans of Impulse, floating a `{C}` where a Talisman's `{C}` funds it exactly.

**What changes.** `trimCostedOwnLocked` (`autotap_costed_trim.go`) is #7320's `trimOwnLocked` for a costed plan. While the plan makes more than the cost, it solves over the plan's own permanents with one of them left out. It moves to the plan that taps fewer permanents, spends nothing the plan does not, and scores highest among those. The climb trims each alternative before it scores it. A plan that scores the same as the best so far is taken when it taps fewer permanents (`costedTrimBetter`). Last, after the swap, the best plan is itself trimmed.

**Never weaker or stronger.** Ordering only: the same cost from a subset of the plan's own candidates, under the climb's thrift rule, carried out on a clone first (`planFundsLocked`). A caller's locks and exclusions are kept, the affordability probe skips it, and manual tapping is unchanged. On 6,000 random boards from tap64's pool, 4 payments changed. One taps one permanent fewer and floats nothing, and keeps both held cards payable. One taps one fewer and floats nothing, and its two held cards would then cost a Treasure or life, which the held-cards judge scores the same. Two swap one filter land or one Signet for another of the same yield.

**Back-out** is in `tests/m/mana_filter_trim_test.go`. Dropping the trim fails `TestAutoTapFundsOneFilterLandExactlyBesideATreasure` (the Swamp and Blood Crypt orders) and `TestAutoTapFundsASignetFromATalismanBesideSolRing`. `TestAutoTapFundsOneFilterLandExactlyWithNoTreasure` is the guard and passes both ways.

### Amendment 2026-12-27: a counter is weighed before the mana left untapped ([#8484](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8484))

**Why.** A row that removes a counter from its source (a Vivid land's or Mirrodin's Core's "{T}, Remove a charge counter") ranks after a row that costs only a tap, and the Keep steps count it as they count a mana creature. That made the two a tie in the held-cards judge. Its next key that differed was the mana left untapped (#6933), which kept a creature that makes two mana and spent the counter. Greenweaver Druid beside Vivid Creek paid a `{G}` with the Creek's counter, and Birds of Paradise under Llanowar beside Mirrodin's Core did the same for a `{U}`. The mana kept is gone at the end of the turn, and the counter never comes back.

**What changes.** `heldScore` gains `counters`: how many of the plan's rows remove a counter from their source. Fewer is better. It ranks after every key that reads the held cards (`payable`, `together`, `painless`, `free`, `faces`) and `keep`, and just above `left`.

**Where it stays as it was.** A counter is still spent when the other payment would leave a held card unpayable: with a `{G}{G}` instant in hand, the Druid stays and the Creek pays. A plain land still pays before either. A granted creature with no mana row of its own (Grizzly Bears under Llanowar) stays a last resort (ADR 0093 Decision 6), so a counter is spent before it is tapped.

**Never weaker or stronger.** Ordering only (#1212): the candidates and the cost are the same, and manual tapping is unchanged.

**Measured.** tap61's audit was not saved, so it was rebuilt from the issue's description: the same card list, planes and seeds, but not the same boards. On seeds 31 to 34 (3,200 boards), boards where another payment taps no more permanents, leaves the same held cards payable and removes fewer counters fell from 63 to 12, all of them under Llanowar. Over seeds 31 to 54 (19,200 boards) they fell from 279 to 51. Of those 51, 44 are boards where every such payment taps Grizzly Bears, which ADR 0093 keeps last.

**Back-out** is in `tests/t/tap_counter_before_mana_left_test.go`: without the key, `TestTapCounterSparedBesideATwoManaCreature` fails on all five boards. `TestTapCounterStillPaysForAHeldCard` is the guard and passes both ways.

### Amendment 2026-12-27: a held-cards swap may give up a spend rider for a held card ([#8730](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8730))

**Why.** tap74's probe (48 real deck lists, two of a deck's spells on a random board of its own lands and rocks) found Forger's Foundry left untapped for a creature's `{U}`. Its rider fires only for a cheap instant or sorcery, so the planner holds it back (`RiderRank` +1, #3853). The swap step (`swapHeldLocked`) kept every alternative to the first plan's rider count, so the swap that pays with the Foundry was refused. On the Quick Draw precon's board, Training Center's `{R}` paid for Stella Lee, Wild Card and stranded a held Mass Mutiny `{3}{R}{R}`.

**What changes.** A swap that leaves strictly more held cards payable may spend more rider sources than the first plan (`swapSpendsNoDearer`). This is #6954's rule for the climb and #7366's "one more mana beats a rider kept for a later spell". Every other bound stands: no more life, dear sources, energy, frozen sources or taps. Once a swap gives up riders, later swaps are bounded by its count. A swap that leaves as many cards payable keeps every rider, so with nothing at stake the Foundry still waits for its instant.

**Never weaker or stronger.** Ordering only: the same cost from the same candidates, carried out on a clone first. Manual tapping and the preview's locks are unchanged.

**Back-out** is in `tests/a/autotap_tap74_rider_swap_test.go`. Reverting `swapSpendsNoDearer` to `noDearerThan(first)` fails `TestAutoTapGivesUpAHeldBackRiderForAHeldCard`. `TestAutoTapStillHoldsForgersFoundryBackWithNothingAtStake` is the guard and passes both ways.

### Amendment 2026-12-27: one more tap may float a two-mana source's spare for a held card ([#8734](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8734))

**Why.** tap74's probe found bounce lands paying a two-mana cost exactly and stranding a held card. On the Jump Scare precon's board, Simic Growth Chamber paid Stratus Dancer's `{1}{U}` with its `{G}`, beside Mind Stone, and a held Elvish Mystic was never offered. The Chamber and Mind Stone pay `{1}{U}` and float the `{G}`. #7905 counts floating mana toward a held card cast in the same step, and #7038 allows one more tap, but neither step could reach that plan: the climb only leaves sources out, and the solver never overpays.

**What changes.** After `oneMoreTapLocked`, `floatOneMoreLocked` (`autotap_held_float_more.go`) solves once for each held card that can be cast before the pool empties (`heldCard.now`). It solves for the payment's cost plus that card's coloured pips, and judges the plan against the payment's own cost. It takes the plan only when it leaves strictly more held cards payable with the floating mana spent (`floatPayable`), and no fewer from the untapped sources. It is held to #7038's bound: one permanent more than the first plan, and nothing else dearer. It books only plain sources. It books no restricted source, because `floatAfter` reads what a source makes and not what its mana may be spent on: Ancient Ziggurat's mana would float toward a held Lightning Bolt. It books no dear source either (energy, life, a sacrifice, a once-a-turn ability), which stays a last resort (#6933).

**Not covered.** A costed source's spare (a filter land funded by a land, a Signet chain) goes through the costed planner, and `floatAfter` doesn't read it. tap76's amendment below covers those rows.

**Never weaker or stronger.** Ordering only: the payment still pays the cost it was asked for, from the same candidates, carried out on a clone first. With nothing held, or a held card for a later step, nothing changes.

**Back-out** is in `tests/a/autotap_tap74_float_more_test.go`. Dropping the step fails `TestAutoTapFloatsABounceLandsSpareForAHeldCard` and `TestAutoTapFloatsARotFarmsGreenForAHeldCreature`. `TestAutoTapPaysWithABounceLandAloneWithNothingHeld` and the two `TestAutoTapFloatsNothing...` tests are guards and pass both ways.

### Amendment 2026-12-27 (tap76): the same one more tap for a filter land or a Signet chain ([#8734](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8734))

**Why.** The previous amendment's step runs only on the ordinary planner's plans, and a costed source makes two mana the same way a bounce land does. Both rows below come from tap74's probe.
- **Trial 5442, a Boros deck.** Inspiring Vantage's `{W}` and Rugged Prairie's own `{C}` paid Selfless Spirit's `{1}{W}`, which left Mind Stone and Sol Ring and no `{W}` for a held Danitha, Sword of Hope `{2}{W}`. The Vantage can fund the Prairie for `{W}{W}`: Mind Stone pays the `{1}`, and a `{W}` floats.
- **Trial 806, a Dragon deck.** Godless Shrine funded Simic Signet for Sylvan Library's `{1}{G}`, which left Swords to Plowshares with two unfunded Signets. The Shrine can fund Orzhov Signet, whose mana funds Simic Signet, and a white mana floats.

**What changes.**
- **The step.** `floatCostedOneMoreLocked` (`autotap_held_float_costed.go`) is the previous step for the costed planner, with the same bounds: one more tap, nothing dearer, no restricted or dear source, and no fewer held cards payable from the untapped sources. It runs after `betterCostedLocked` on #6834's Keep retry and on #2455's fallback. It also runs on a plain plan that spends nothing dear, from an empty pool, where only a funded source makes the bigger cost. For each held card that can be cast now, it asks the costed planner for the cost plus that card's pips, and it also weighs `betterCostedLocked`'s climb of that plan. So the `{1}` is paid by Mind Stone, and Sol Ring isn't tapped to float a `{C}` as well.
- **The clone decides.** The step doesn't trust the judge's model of the float (`castableAfterLocked`). It carries each candidate out on a clone, pays the cost from the pool as the cast pays it, and counts the held cards castable in this step as the move list asks. A candidate is taken only when that count is higher than after the plan it replaces. There are two reasons. The pool's own spend can pay the generic with the mana a plan booked for the held card: Azorius Signet's `{W}` paid a `{2}{B}`'s generic and floated the `{U}`. And floating mana can fund a Signet, which the judge doesn't see: the Signet chain's floated mana funds Boros Signet for Swords' `{W}`.
- **`floatAfter`** pays a cost's generic part in the pool's own order (`SpendPreserveColors`: colourless, then W U B R G, and mana that may still be made in more than one colour last). It used to take the first mana it met, so the judge read a floated `{C}` where the pool spends the `{C}` first.

**Not covered.** The dear costed retries (#6779, #7030) aren't weighed: a payment that already spends a Treasure or life isn't made longer to float. The pool's generic spend order itself ignores held cards, so a plan with the right taps can still float the wrong colour: [#8987](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8987), covered by tap78's amendment below.

**Back-out** is in `tests/a/autotap_tap76_float_costed_test.go`. Dropping the step fails `TestAutoTapFloatsAFilterLandsSpareForAHeldCard` and `TestAutoTapFloatsASignetChainsSpareForAHeldCard`. The `...NothingHeld`, `...LaterStep`, `...APlainsPays...` and `...PaysNothingHeld` tests are guards and pass both ways.

### Amendment 2026-12-27 (tap78): an auto-paid cast keeps the colour a held card needs in what floats ([#8987](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8987))

**Why.** A plan could tap the right sources and still float the wrong colour, which stranded a held card the same taps could have kept. Two choices made that colour, and neither read the held cards.
- **The pool's generic spend** (`SpendPreserveColors`: colourless, then W U B R G). Selesnya Sanctuary and Dimir Aqueduct paid a `{2}{U}` with `{W}{B}` and floated the `{G}`. Paying with `{G}{W}` floats the `{B}`, and Boros Garrison pays a held `{1}{B}`'s `{1}`.
- **The executor's pick for mana that pays no pip still owed.** Plains funded Fetid Heath for a `{B}`, and the Heath made `{W}{B}` and floated the `{W}`. Making `{B}{B}` keeps the held `{1}{B}` castable with Azorius Chancery.

**What changes.**
- **The wish.** A cast sent with `AutoTap` adds to its spend wish (#3853's `spendWish`) the colours its controller's held cards need (`spendWish.keep`, `autotap_held_keep_colours.go`). That's each colour's single-colour pips for every held card castable in this step (`heldCard.now`), taking the most any one card asks for. A hybrid pip is left out, since either colour pays it.
- **The pool.** The generic pass spends those colours last (`spendGenericKeeping`), after the wish's own preferences and before mana whose rider would be wasted.
- **The executor.** For mana that pays no still-owed coloured requirement and funds no costed entry, the executor makes a held colour when the slot offers one (`keepRecolor`). The spell's own `Prefer` comes first.
- **The judge.** `floatAfter` reads the same order for a cast, so the held-cards steps see the float the pool will leave. Simic Growth Chamber and a Forest now pay an `{X}{G}` at X=1 or a `{1}{G}` and float the `{U}` a held card needs.

**Never weaker or stronger.** Ordering only, under #761's contract. The coloured pass is untouched, and the generic pass walks every run either way, so a cost is payable exactly when it was. The executor changes the colour only of mana that pays nothing the cost still needs a colour for. A cast without `AutoTap` (manual payment) and an activation read no held card, and keep the old order. So does a cast with nothing held.

**Measured.** On the probe below (3 seeds × 6,000 random boards of bounce lands, filter lands, Signets, Mind Stone, Sol Ring and basics, 2,638 boards that can pay both spells), stranded held cards fall from 393 on `feat/tap76-1` to 201. 192 boards are fixed and none newly fail.

**Not covered.** Which of a source's mana funds a Signet or a filter land's `{1}` ([#9051](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9051)). A twobrid pip paid with the held colour ([#9052](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9052)). Both are covered by tap80's amendment below. Phyrexian life (#7495).

**Back-out** is in `tests/a/autotap_tap78_float_colour_test.go`. Reverting the change fails `TestAutoTapPoolKeepsAHeldCardsColourWhenPayingGeneric`, `TestAutoTapFilterLandsFreePickKeepsAHeldCardsColour`, `TestAutoTapPoolKeepsABounceLandsHeldColour`, `TestAutoTapPoolKeepsAHeldColourOnX` and the AutoTap half of `TestPoolSpendForAManualCastIgnoresHeldCards`. `TestAutoTapPoolSpendOrderIsUnchangedWithNothingHeld` and the manual half are guards and pass both ways.

### Amendment 2026-12-27 (tap80): the funding colour and the twobrid pip keep a held card's colour ([#9051](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9051), [#9052](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9052))

**Why.** tap78's `spendWish.keep` reached the pool's generic spend and the executor's free pick, but two more choices still spent the colour a held card needed when other mana from the same taps could pay.
- **Which mana funds a chain member's `{1}`** (#9051). The costed solver booked a Signet's or a filter land's generic onto the first free slot made before it. Gruul Turf funded Dimir Signet with its `{R}` beside a held `{R}`, and Izzet Boilerworks funded Mossfire Valley with its `{U}` beside a held `{U}`.
- **A twobrid pip** (#9052, CR 107.4e). The coloured pass pays `{2/B}` in its colour whenever that colour is there (#4177). Orzhov Basilica and a Plains paid it with the Basilica's `{B}` beside a held `{B}`, where `{W}{W}` pays the `{2}`.

**What changes.**
- **The funding** (`autotap_costed_keep_funding.go`). Once a chain is solved, `keepFunding` moves a member's generic booking off a colour the held cards need more of than the plan leaves open, onto an open single-colour slot of a source already in the plan and made before that member, whose colour is open more than the held cards need. An open slot is a free one, or one booked for the spell's own generic, which the pool pays at cast time in the keep order anyway. The search hands the solver the cast's keep (`searchCostedChains`'s new argument).
- **The twobrid pip** (`autotap_twobrid_keep.go`). For an auto-paid cast with a keep, the pool also allocates the cost with each twobrid pip of a needed colour paid as its two generic (`twobridKeptAsGeneric`). It takes that allocation only when it pays the whole cost and leaves strictly more of the needed colours (`keepCoverage`). `floatAfter` makes the same choice, so tap74's float step sees that tapping the Plains too floats the `{B}`. `floatAfter` also pays a twobrid pip after the plain pips, and as its two generic when no mana of its colour is left, as the pool does (#4177). It used to read no float at all for such a plan, so Azorius Chancery alone paid a `{2/R}` with `{W}{U}` beside a held `{U}`, where a Forest and the Chancery pay `{G}{W}` and float the `{U}`.

**Never weaker or stronger.** Ordering only. The funding moves only between slots of sources the plan already taps, keeps the cycle rule (mana made before the member pays it), and a generic mana takes any colour. The twobrid allocation is taken only when the printed allocation pays too, so whether a cost can be paid never changes, and paying `{2/B}` with two mana is a choice CR 107.4e gives the player. Manual payment, activations and a cast with nothing held have no keep and are unchanged.

**Measured.** On a two-spell probe like tap78's (3 seeds × 6,000 random boards of bounce lands, filter lands, Signets, Mind Stone, Sol Ring and basics, with twobrid costs added; 5,771 boards that can pay both spells), stranded held cards fall from 311 on `feat/bot-r11-tap78-1` to 249. None newly fail.

**Back-out** is in `tests/a/autotap_tap80_funding_colour_test.go`. Reverting `keepFunding` fails `TestAutoTapFundsASignetWithTheColourNoHeldCardNeeds` and `TestAutoTapFundsAFilterLandWithTheColourNoHeldCardNeeds`; reverting the twobrid choice fails `TestAutoTapPaysATwobridPipAsTwoForAHeldCardsColour`, and reverting `floatAfter`'s twobrid fallback fails `TestAutoTapWeighsATwobridPipPaidAsTwoForAHeldCard`. `TestAutoTapFundsASignetAsBeforeWithNothingHeld` and `TestAutoTapPaysATwobridPipWithItsColourWithNothingHeld` are guards and pass both ways.

### Amendment 2026-12-27 (tap82): the Signet-chain float may pay a held card's generic ([#9154](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9154))

**Why.** tap76's step asks the costed planner for the payment's cost plus a held card's pips. When the floated mana is meant for the held card's generic (a partner's `{1}`, or a commander's tax), that bigger cost also books the land that makes the held card's colour. That's two taps more, past the bound, so the step found nothing. tap82's commander audit found it at Sultai tables. With Opulent Palace, Dimir Signet, an Island and a Swamp, a partner's `{B}{B}` was paid with the Palace and the Swamp, and the other partner's `{1}{G}` was stranded. The Swamp and the Island funding the Signet pay the same `{B}{B}` with one more tap and float the `{U}`. The Palace's `{G}` and that `{U}` then pay the `{1}{G}`. A `{G}` commander cast once (`{2}{G}`) is stranded the same way beside a `{B}{B}` sorcery.

**What changes.** `floatCostedOneMoreLocked` also plans the cost alone with the costed planner, once for each permanent of the plan it replaces, with that permanent left out. It weighs each such plan and `betterCostedLocked`'s climb of it the same way as the bigger-cost plans. The bounds and the clone check are unchanged: one more tap, nothing dearer, plain sources only, and a plan is taken only when strictly more held cards are castable in this step.

**Measured.** tap82's commander probe (random boards of basics, duals, tri-lands, any-colour lands, Signets, painlands, Talismans and Sol Ring, with UBG, BRG, WUB and WUBRG commanders, tax 0–4; it keeps the boards that can pay spell A, the commander and its tax as one cost). On `feat/bot-r11-tap78-1` → this branch, same seeds: partners 21 → 16 stranded of 1,361 boards; one commander 3 → 2 of 1,394. No board is newly stranded.

**Not covered.** A float that would leave a partner payable only from mana that empties with the step, where the plan replaced leaves each partner payable from untapped sources but not both together. #7905's order ranks payable from untapped sources first, so that plan stays. Boards that keep the commander only through a painland's or a Talisman's life (#7495).

**Back-out** is in `tests/a/autotap_tap82_commander_float_test.go`. Dropping the leave-one-out plans fails `TestTap82PartnerFloatsTheOtherPartnersGeneric` and `TestTap82SignetFloatPaysACommandersTax`. `TestTap82NoFloatForACommanderTheBoardCannotPay` is a guard and passes both ways.

### Amendment 2026-12-27: a channel land in hand is held once no land drop is open ([#9301](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9301))

**Why.** `heldCardsFor` skips every land in hand, since a land is a land drop and `landDropColors` counts it as a source. The Kamigawa channel lands are held for their instant-speed ability from the hand (Boseiju's `{1}{G}`, Sokenzan's `{3}{R}`, Otawara's `{3}{U}`, Takenuma's `{3}{B}`, Eiganjo's `{2}{W}`), and once the land drop is spent, or on another player's turn, that ability is all the card is. So no colour was kept for it: a `{1}` from a Forest, a Swamp and an Island, beside a held `{U}` instant and Boseiju, tapped the Forest.

**What changes.** While the player has no land to play now, `heldHandLandAbilitiesFor` (`autotap_held_hand_lands.go`) holds each ability of a land in hand that works from the hand, can be activated now (tap63's condition and target check), and whose mana cost prints a pip only some sources pay, as tap24 holds a permanent's ability. It weighs the same as any held card. Cycling and landcycling are left out. With a land drop open the land is left to `landDropColors`, as before, so the judge never counts a land as the source of its own channel. Paying for that very ability leaves it out (`heldCardsForWish`, #8166). The printed cost is read, without the channel discount for legendary creatures, and restricted mana is not planned for it.

**Never weaker or stronger.** Ordering only: one more question the judge asks, under `heldThrift.noDearerThan`. Nothing is activated, and manual tapping is unchanged.

**Back-out** is in `cards/effects/tests/a/autotap_tap85_channel_held_test.go`.

### Amendment 2026-12-27 (tap83): a stranded-filter retry and the Signet float weigh the held card's whole cost ([#9188](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9188), [#9189](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9189))

**Why.** tap80's two-spell probe found two more shapes where a held card was stranded though the same taps, or one more, keep it.
- **A filter chain taken over a basic** (#9188). Plains, Mossfire Valley and Dimir Aqueduct paid `{1}{U}` beside a held `{B}`. The held-cards steps had picked the Aqueduct and the Plains, which float the `{B}`. Then #6931's stranded-source retry (`unstrandCostedLocked`) saw Mossfire Valley left unfunded and took the Aqueduct's `{B}` into Mossfire, because that leaves more mana (the Plains). It compared held cards payable from the untapped sources only, which is none either way, so it never saw that its plan floats a `{G}` where the plan it replaced floated the `{B}`.
- **A second Signet never asked for** (#9189). tap76's float step asks the costed planner for the cost plus a held card's coloured pips. For a held `{1}{U}` beside `{1}{G}` that's `{1}{G}{U}`, which Sol Ring and one Signet already pay, so the second Signet was never tried. Sol Ring's two `{C}` funding both Signets pay `{1}{G}` and float two, `{U}` among them. Izzet Boilerworks funding both Dimir and Boros Signet for `{1}{B}` is the same shape.

**What changes.**
- `unstrandCostedLocked`'s `consider` also refuses a plan that leaves fewer held cards payable once the float counts (`heldAboveKeep`, the same comparison tap32's `keepRetryKeepsHeldLocked` makes for the Keep retry).
- `floatCostedOneMoreLocked` also asks for the cost plus the held card's whole cost, generic included, when it has a generic. The bounds and the clone check are unchanged: at most one more tap, nothing dearer, plain sources only, and a plan is taken only when strictly more held cards are castable in this step.

**Never weaker or stronger.** Ordering only. The retry gains a reason to refuse, so it can only keep the plan it was given. The float step weighs one more candidate plan for the same cost from the same sources. Nothing changes with nothing held: both changes read the held cards and do nothing without them.

**Measured.** A two-spell probe like tap80's (3 seeds × 6,000 random boards of 3–4 sources from basics, bounce lands, filter lands, four Signets, Mind Stone and Sol Ring, on real rows; 3,982 boards pay A and B as one cost). On tap80-1 + tap82-1, stranded held cards fall from 187 to 159. 28 boards are fixed, and none newly fail.

**Not covered.** The 159 left are tap83's follow-up issue: among them, which source funds a Signet when one that makes two mana would leave a spare with the same taps (Selesnya Sanctuary over an Island for Dimir Signet), and chains that need two more taps (a bounce land funding two Signets for a cost the bounce land pays alone), past #7038's bound.

**Back-out** is in `tests/a/autotap_tap83_chain_swap_test.go`. Reverting the retry's check fails `TestAutoTapPaysWithABasicOverAFilterChainForAHeldColour`. Reverting the whole-cost ask fails `TestAutoTapFundsBothSignetsFromSolRingForAHeldCard` and `TestAutoTapFundsBothSignetsFromABounceLandForAHeldCard`. `TestAutoTapPaysTheFilterBoardWithTheAqueductWithNothingHeld` and `TestAutoTapFundsOneSignetFromSolRingWithNothingHeld` are guards and pass both ways.

### Amendment 2026-12-27 (tap84): a hybrid pip paid from floating mana keeps a held card's colour ([#9303](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9303))

**Why.** The pool's coloured pass pays a hybrid pip (`{U/B}`, `{G/W/P}`; CR 107.4e, 107.4f) with the first run in its order that pays it. tap78's keep reaches the generic pass and tap80's the twobrid pip, but not this one. With `{U}{B}` floating, Oona's Gatewarden's `{U/B}` was paid with the `{U}` beside a held `{U}` and lands that make no blue.

**What changes** (`autotap_hybrid_keep.go`). For an auto-paid cast with a keep and a hybrid pip, the pool also allocates the cost with the runs of the needed colours walked after the rest of their restriction tier (`keepLastOrder`). It does this for the printed cost and for tap80's twobrid alternative. It takes that allocation only when it pays the whole cost and leaves strictly more of the needed colours (`keepCoverage`). `floatAfter` pays a hybrid pip the same way: of the mana with the fewest options, a colour no held card needs goes first.

**Never weaker or stronger.** Ordering only. The alternative is taken only when it pays the whole cost, so whether a cost can be paid never changes. Which colour pays a hybrid pip is the player's choice under CR 601.2h. Manual payment, activations and a cast with nothing held have no keep and are unchanged.

**Measured.** tap84's probe deals random boards: basics, 1–2 mana floating, a hybrid or Phyrexian spell auto-paid at each life claim, and 1–2 held cards. A held card counts as stranded when a joint payment that spends the pool first (ADR 0118) would have kept it. On `feat/bot-r11-tap80-1`, 13 held cards were stranded on 2,232 jointly payable boards (seeds 4 and 8). Here it's 11, with none newly stranded. Nine of the 11 left are Providence of Night's five hybrid pips, where the land plan picks the colours. The other two are generic pool spends that must spend one of the colours a held `{W}{U}` needs, and pick by colour order rather than by what the lands can still make. Without floating mana (basics, duals, painlands), 0 boards miss before and after, apart from ADR 0136's pain ranking.

**Back-out** is in `tests/a/autotap_tap84_hybrid_pool_test.go`. Reverting the alternative fails `TestFloatingBPaysAHybridBesideAHeldBlueCard` and `TestFloatingWPaysAjanisHybridPhyrexianBesideAHeldGreenCard`. `TestFloatingHybridSpendIsUnchangedWithNothingHeld` and `TestFloatingHybridStillPaysWhenEveryColourIsHeld` are guards and pass both ways.

### Amendment 2026-12-28 (tap86): floating mana credited to the pips the lands can't spare, and the colour a land remakes spent first ([#9323](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9323))

**Why.** tap84's probe left two causes on floating-mana boards. ADR 0118's top-up plans what the pool leaves unpaid, and a hybrid cost can be credited more than one way (`poolShortfalls`). The planner took the first way it could fund. Providence of Night `{W/U}{U/B}{B/R}{R/G}{G/W}` from `{R}{U}` floating, Plains, Mountains and one Swamp credited the `{U}` to the `{W/U}`, so the Swamp paid the `{U/B}` and a held `{1}{B}` was stranded. And when every floating colour is held, the pool's generic pass (`spendGenericKeeping`) and tap84's hybrid pass spent them in colour order. Dismember claiming one symbol from `{U}{W}` beside an Island spent the `{W}`, though the Island makes the `{U}` again and nothing makes `{W}`.

**What changes.** For an auto-paid payment with held cards, the shortfalls that spend the whole pool are weighed by what their first plan, after the held-cards climb, leaves the held cards (`heldRankedShortfallsLocked`, `autotap_pool_credit_held.go`). The caller's first moves back only for one that leaves strictly more (`heldAboveKeep`). An auto-paid cast's wish also counts the untapped sources of each colour (`spendWish.remake`). The generic pass spends the held-back colours with the most such sources first (`spendHeldByRemake`). tap84's hybrid pass also tries the needed colours in that order (`keepLastOrderBy`), and takes it when it keeps as many of them and more of the ones no source makes (`keepScarce`).

**Never weaker or stronger.** Ordering only. Each shortfall is one the caller would have tried in turn, and the plan must still fund the cost. Only shortfalls that spend all the floating mana are compared, so the same amount floats either way. The pool passes walk the same runs and take an alternative only when it pays the whole cost. Which mana pays which pip is the player's choice under CR 601.2h. Manual payment and a cast with nothing held are unchanged. The affordability probe skips the shortfall ranking.

**Measured.** tap86's probe (uncommitted) is tap84's on basics with 1–2 mana floating. It auto-pays a hybrid or Phyrexian spell at a random life claim, then casts a held card. An exact joint matching that spends the pool first is the oracle. Over 8 seeds × 4,000 boards (11,130 jointly payable), `feat/bot-r11-tap84-2` stranded 67 held cards (51 of them Providence). This branch strands 0, and 0 are newly stranded. Nothing is refused on either.

**Back-out** is in `tests/a/autotap_tap86_hybrid_pool_test.go`. Reverting fails `TestProvidenceFloatingManaKeepsTheSwampForAHeldB`, `TestDismemberGenericSpendsTheColourALandRemakes` and `TestFloatingHybridSpendsTheHeldColourALandRemakes`. `TestProvidenceFloatingManaPaysWithNothingHeld` and `TestDismemberGenericSpendIsUnchangedWithNothingHeld` are guards and pass both ways.

### Amendment 2026-12-28 (tap86): #6931's unstrand retry gets the one-more-tap float step ([#9305](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9305))

**Why.** tap83's two-spell probe still stranded a held card on 159 of 3,982 boards. On the filter-land and Sol Ring boards, the plain plan strands a costed source. #6931's retry (`unstrandCostedLocked`) then returns a costed plan that funds it. That return came before tap76's one-more-tap step (`floatCostedOneMoreLocked`), which the Keep retry and the costed fallback already get. Fetid Heath, Mossfire Valley and a Mountain paid `{1}{R}` with the Heath's `{C}` funding Mossfire for `{R}{R}`, and a held `{G}` was stranded. With the Mountain added, Mossfire's `{R}{G}` floats the `{G}`. The same return also cut off the funder swap on Island, Selesnya Sanctuary and Dimir Signet beside a held `{B}`.

**What changes** (`autotap_topup.go`). The retry's plan is offered to `floatCostedOneMoreLocked` before it is returned, under that step's bounds: at most one more tap (#7038), nothing dearer, and taken only when the clone leaves strictly more held cards castable.

**Never weaker or stronger.** Ordering only, the same as tap76's step. The candidates and exclusions are the same, the plan still pays the cost, and a cast with nothing held is unchanged.

**Measured.** tap86's probe (uncommitted) follows tap83's. It deals 3 seeds × 6,000 boards of 3–4 real sources (basics, the eight bounce lands, Fetid Heath, Mossfire Valley, four Signets, Mind Stone and Sol Ring), a spell A and a held B. It keeps the boards whose move list offers A's and B's costs as one card: 7,332 of them. On `feat/bot-r11-tap83-1`, 259 held cards were stranded after an auto-paid A. Here it's 124, with 0 newly stranded and nothing refused. Of the 124 left, 111 have a Signet, and 71 have two (#9305's shape 3, past #7038's bound).

**Back-out** is in `tests/a/autotap_tap86_chain_test.go`. Reverting fails all four `TestTap86…ForAHeld…` tests. `TestTap86ChainBoardsTapTwoWithNothingHeld` is a guard and passes both ways.

### Amendment 2026-12-28 (tap88): a held card's symbol paid by a source the plan leaves untapped ([#9539](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9539))

**Why.** tap86's probe still stranded a held card on 124 of 7,332 boards. On some of them one more tap keeps the card castable, but the source the winning plan leaves untapped is one the costed planner books. Gruul Turf's `{R}{G}` paid a `{1}{G}` beside a held `{1}{W}`, with a Plains and Mossfire Valley untapped. `floatCostedOneMoreLocked` asked for the cost plus the held card's pips, `{1}{G}{W}`. The planner booked the Turf, the Plains and Mossfire, three taps, past the bound. The two-tap plan, the Turf funding Mossfire for `{R}{G}`, floats one mana that pays the `{1}{W}` with the Plains. Nothing asked for it.

**What changes** (`autotap_held_float_costed.go`). For each plain one-mana source the plan leaves untapped, and each held card castable now, the step strikes one mana that source makes from the held card's cost: a coloured symbol it pays, or else one generic (`heldLessOneMana`). It then asks the costed planner for the payment's cost plus the rest, with that source left out. For the Turf board that's `{2}{G}` without the Plains. The plan goes through the same `consider` as tap76's and tap82's asks, under the same bounds: at most one more tap (#7038), nothing dearer, plain booking only, and strictly more held cards castable on the clone.

**Never weaker or stronger.** Ordering only. The candidates are the same, the caller's locks and exclusions are kept, the plan still pays the cost it was asked for, and a cast with nothing held never reaches the step.

**Measured.** The probe is tap86's rebuilt (uncommitted, its own random deals): 3 seeds × 6,000 boards of 3–4 sources from the same pool, a spell A and a held B, kept when the move list offers A + B as one card. 6,956 boards were kept. On `feat/bot-r11-tap86-3`, 180 held cards were stranded. Here it's 139: 41 fixed, 0 newly stranded, 0 casts refused. Run again with the bound widened to two more taps, only 4 of the 139 stay stranded. The other 135 need two more taps, so they're past #7038's bound and left as they are. The 4 are a different cause: a Signet funded by the wrong colour, and Mind Stone never tried for a bounce land's generic.

**Back-out** is in `tests/a/autotap_tap88_unplanned_test.go`. Reverting fails `TestTap88TurfFundsMossfireForAHeldW` and `TestTap88GarrisonFundsTheSignetForAHeldW`. `TestTap88BounceLandBoardsTapOneWithNothingHeld` is a guard and passes both ways.

### Amendment 2026-12-28 (tap91): the Keep retry sees the float, and a chain's funding moves twice ([#9599](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9599))

**Why.** tap88's probe left 4 held cards stranded that a wider bound did not clear. Two causes.

1. **The Keep retry counted no floating mana.** Mind Stone and Dimir Aqueduct paid a `{1}{B}` beside a held `{U}`: the Stone's `{C}`, the Aqueduct's `{B}`, and the `{U}` floated. The plan taps a Keep source (#6690), so the Keep retry (#6834) offered the Aqueduct alone, which pays the `{1}{B}` with its `{U}`. `keepRetryKeepsHeldLocked` judged both plans with no cost named, so it counted no float for either and took the swap. Mind Stone beside Golgari Rot Farm for a held `{B}`, and the `{2}{W}` board with a Plains, are the same.
2. **A chain member's funding could move only to a slot made before it that was free.** Two Orzhov Signets and Gruul Turf paid `{B}{B}` beside a held `{1}{R}`. The Turf's `{R}` funded the first Signet and its `{G}` the second, and `{W}{W}` floated. Only the Turf is made before the first Signet, and its `{G}` was booked, so tap80's `keepFunding` left the `{R}` where it was. And a `{C}` slot never counted as spare: Boros Garrison's `{W}` funded Dimir Signet beside a held `{W}` when Sol Ring's spare `{C}` could.

**What changes.**
- `autotap_keep_held.go`: the retry's judge is told the cost both plans pay (`keepRetryPaid`, from an empty pool only), so it reads what each floats. A swap that leaves fewer held cards castable in this step with the float is refused, as one that leaves fewer payable already was.
- `autotap_costed_keep_funding.go`: when no spare slot is made before a member, `freeEarlierSlot` first moves a later member's funding off a slot made before this one, onto a spare slot made before that later member, and only when the freed colour then floats more than the held cards need. The first move then finds the freed slot. `spareFreeSlot` also takes an open `{C}` slot, which is always spare.
- `autotap_held_float_costed.go`: tap88's ask, which leaves out a one-mana source to pay a held card's symbol, now plans under a wish that keeps one less of that colour (`keepingLess`). Without it the deeper re-book stranded a board the audit found: Forest, Simic Signet, Simic Growth Chamber and Dimir Signet pay `{2}{G}` beside a held `{G}{B}`. With the Forest left out for the `{G}`, `keepFunding` still kept a `{G}` and moved the Chamber's `{G}` off Simic Signet's funding, so a `{G}` floated and the `{B}` did not.

**Never weaker or stronger.** Ordering only. The same sources are tapped or the plan is one the retry already offered. Every member is still funded by mana made before it, a generic mana is paid by any colour, and nothing changes with nothing held (`keep` is zero, `keepRetryKeepsHeldLocked` returns early).

**Measured.** The probe is now committed (`tests/a/autotap_tap91_probe_test.go`, off unless `CMDCTRL_TAP91_PROBE=3x6000`): its own random deals of 3–4 sources from tap88's pool, a spell A and a held B, kept when the move list offers A + B as one card. Against `feat/bot-r11-tap88-2`, with 0 casts refused anywhere:

| deal | kept | stranded on tap88-2 | here | newly stranded |
|---|---:|---:|---:|---:|
| seeds 1–3 × 6,000, 3–4 sources | 4,414 | 117 | 111 | 0 |
| seeds 21–23 × 6,000, 3–4 sources (audit) | 4,364 | 120 | 119 | 0 |
| seeds 11–13 × 4,000, 4–5 sources (audit) | 4,963 | 98 | 93 | 0 |

On the first deal, run with the bound widened to two more taps (test run only), 3 of the 112 stranded before `keepingLess` stayed stranded. Each needs all four sources tapped for the first spell, three more than its one. So what is left is past #7038's bound (#9539).

**Back-out** is in `tests/a/autotap_tap91_keep_held_test.go`. Reverting the Keep retry's float fails the three Mind Stone tests; reverting `freeEarlierSlot` fails `TestTap91TwoOrzhovSignetsAndTurfForAHeld1R`, the `{C}` spare `TestTap91SolRingFundsTheSignetForAHeldW`, and `keepingLess` `TestTap91ForestPaysTheHeldGAndTheChainFloatsB`. `TestTap91BoardsTapAsBeforeWithNothingHeld` is a guard and passes both ways.

### Amendment 2026-12-30: an instant sweep waits for the end step before the bot's turn ([#9818](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9818))

**Owner decision (2026-12-30).** This extends §5 and the [held-instants amendment](#amendment-2026-10-09-held-instants)'s question 2, which held only a ramp or draw instant. An instant-speed sweep (a declared `Sweep` that takes an opposing permanent, overload included: Cyclonic Rift, Evacuation) is held for the end step of the seat before the bot's turn, its mana kept open. The owner's words: "you should hold it if you can", and cast it earlier in two cases:

- **(a) While the counters are tapped out.** If every opponent that could counter it is tapped out now and would not be at that end step, cast it now. In code (`Config.SweepReleasesWhileCountersTapped`): in an end step, when every opponent with a card in hand whose deck may be blue (or who has countered a spell this game) has no counter it can cast (`counterChance` is zero, ADR 0246), and the seat whose turn comes next is one of them. That seat untaps before the window the sweep waits for, and this is the last window in which it is still tapped out. With no such opponent, or one with blue open, the sweep waits.
- **(b) For a significant attack.** "If someone attacks you with a significant amount of damage" the sweep goes at that attack. This widens the "it stops the attack that kills me" case to a large share of the bot's life and narrows the earlier release on any attack (`Config.SweepHoldsMinorAttacks`): in an opponent's turn, an attack lets the sweep go when the combat damage it stops is `SweepAttackLifeShare` (a quarter) of the bot's life or more, when the attack kills the bot by life or commander damage and stops killing it without the creatures it takes, or when the attackers it takes would remove one of the bot's planeswalkers or battles.

The hold itself is #9818's `Config.SweepWaitsForMyUntap` (`sweep_hold.go`, a check in `holdsRemovalUnless` beside #6596's held removal, not a plan member), with its other releases unchanged: the bot's upkeep, draw step and own combat; an opponent's stack item aimed at something it takes; and, before the bot's attack, a swing it makes lethal. ADR 0136's member rule ("removal is never held") is unchanged. All three switches are on in `DefaultConfig()` and off in `BaselineConfig()`.

### Amendment 2026-12-31 (tap130): an added row does not make a payment dearer ([#10361](https://github.com/krakenhavoc/cmd_and_ctrl/issues/10361))

**Why.** tap130's in-game audit (seed 1301104, turn 48) found Horizon Stone {5} paid with Thran Dynamo, Ancient Tomb and a Treasure while Chromatic Lantern, already tapped, gave the Tomb a painless "{T}: Add one mana of any color". The passes book each permanent once, cheapest tier first, so the Tomb's granted one was booked, its own {C}{C} was never weighed again, and the last mana came from the sacrifice tier. Without Lantern the same board pays with the Dynamo and the Tomb's {C}{C} and keeps the Treasure, the tiers' order (life before a sacrifice). The later retries kept the first plan because the other spends life the first did not (`heldThrift`).

**What changes.** `fullerRowForSacrificeLocked` (`autotap_fuller_row.go`) runs on a finished top-up plan that sacrifices a source the spell did not ask for and taps another permanent for less than a row of its own that sacrifices nothing makes. It solves the cost once more over the permanents the plan already taps, every row of each, with the sacrificed sources left out, and takes that plan when it taps no more permanents.

**Never weaker or stronger.** Ordering only: the same cost from rows of a subset of the same permanents, so no held card loses a source; no card from hand, energy, once-a-turn ability or other sacrifice is booked; the solver's life budget (`painBudgetFor`) still bounds the life; a caller's locks and exclusions stay excluded; and the payer carries a changed plan out on a clone first (`planFundsLocked`). What 2 life is worth against a Treasure in general is not changed. Manual tapping is untouched.

**Tests.** `TestAutoTapPaysAncientTombsFullerRowBeforeATreasureUnderLantern` (`cards/effects/tests/a`) fails without the change. `TestAutoTapFullerRowStillCracksATreasureItCantReplace` is the guard: {3} from the Tomb and a Treasure still cracks it, and a plan that sacrifices nothing is unchanged.

### Amendment 2026-12-31 (tap131): a held cards' retry sacrifices no more than the plan it replaces ([#10394](https://github.com/krakenhavoc/cmd_and_ctrl/issues/10394))

**Why.** tap131's in-game audit (seed 1310213, turn 46) found Domri, Anarch of Bolas {1}{R}{G} paid with Rootbound Crag, Sol Ring and a Treasure, beside a Saproling that Brightcap Badger gives "{T}: Add {G}." The planner booked the Saproling, since a source that stays on the battlefield sorts before one the payment sacrifices (tap96). Then #6857's retry (`keepHeldCardsLocked`) took the Treasure's plan: it taps one mana creature fewer (#6690's `Keep`), and `heldThrift` counted the creature's granted tap (ADR 0093's last-resort tier) as used up, the same as a cracked Treasure. No held card was in hand.

**What changes.** `heldThrift` also counts the permanents a plan sacrifices (`tapSource.Sacrifices`), and `noDearerThan` refuses a plan that sacrifices more than the one it replaces.

**Never weaker or stronger.** It only adds a refusal to the held-card retries, so each of them keeps the first plan more often. The tiers, the candidates and the cost are unchanged. A creature's granted mana stays in the last-resort tier, and a Treasure is still cracked where nothing else pays. Manual tapping is untouched.

**Tests.** `TestAutoTapTapsAGrantedSaprolingBeforeCrackingATreasure` (`cards/effects/tests/a`) fails without the change. `TestAutoTapStillCracksATreasureTheGrantedSaprolingCantReplace` is the guard: without Sol Ring the Crag, the Saproling and the Treasure are all needed.

### Amendment 2026-12-31 (own-scion): the held-card climb may spend one Spawn or Scion ([#10302](https://github.com/krakenhavoc/cmd_and_ctrl/issues/10302))

**Owner decision (Ian, 2026-12-31).** "can we make it smart enough to know do I need the scion for a blocker or not. if not then spend the scion but a player would most likely not sac the scion unless they were trying to cast a big spell so they kept blockers up for saving their life totals."

**Why.** tap127's audit found the auto-tapper keeping an Eldrazi Spawn or Scion and tapping the land a held card's colour needs. Seed 1270002, turn 20: Deep Forest Hermit {3}{G}{G} took both Forests, both Swamps and Temple of Malady beside three Spawn, and Squirrel Sovereign {1}{G} stayed in hand. A sacrifice-self source is planned last, and every held-card retry spends no more sacrifices than the first plan (#7038's bound, tap131's `heldThrift.sacs`), so the Spawn never stood in for the Forest.

**What changes.** `keepHeldCardsLocked` has one more step after the float step (`spawnForHeldLocked`, `autotap_held_spawn.go`). When a held card castable in this step is still unpayable and the board could pay it, the step climbs once more with one sacrifice allowed beyond the first plan's, and takes a plan only when it leaves strictly more of this step's held cards payable. The token must be one `spendableSpawnsLocked` admits (#7562): a bare Eldrazi Spawn or Scion that makes only {C}, not the spell's target. Every other sacrifice source the plan does not already spend is left out of the solve, so a Treasure or a Gold is never cracked for a held card (it makes any colour, so spending it costs the flexibility the held card wants), and the result may add no once-a-turn source, card or life.

**The blocker read.** The token is kept, as #7562's exception keeps it, when fewer than three other untapped creatures would stay and the controller is threatened. Here the threat is wider (`heldSpawnThreatLocked`): #7562's near-lethal read, or one opponent's creatures together having power of at least 40% of the controller's life, the bar #10137 and #10348 set for a big hit. Tapped and summoning-sick creatures count, since they untap before that opponent attacks; a creature with defender does not.

**Never weaker or stronger.** Ordering only: the same cost from the same candidates, a caller's locks and exclusions kept, and the plan carried out on a clone first. Manual tapping and the preview's locks are untouched.

**Tests.** `TestAutoTapSpendsASpawnToKeepAHeldCard1270002`, `TestAutoTapSpendsAScionToKeepAHeldCard1272002` and `TestAutoTapSpendsAScionOnAColorlessHybridPip1270501` are the audit's three boards and fail without the step. `TestAutoTapKeepsASpawnForAHeldCardWhenItMayBlock` covers the 40% bar and the blocker count; `TestAutoTapHeldSpawnGuards` keeps a Treasure, refuses a second Spawn and leaves a held card that is already payable alone.

## Measurements

PRs 4c and 5 add their rows under PR 2's baseline, and PR 6 records the exit run against P1–P7. PRs 4, 4b and 4d reported theirs in their pull requests (#2752, #2776, #2778).

### PR 2: the baseline, before any plan (2026-10-08)

On this branch, cut from `develop` at `e2b731dd3`. All runs use `--rotate --lockstep` and the real dump. No plan is made yet, so `planned windows`, `checked` and `plan misses` are 0 in every run, and `heuristic-noplan` plays as `heuristic`. **0 stalls in every run.**

**Run 1:** `boteval arena --seats heuristic,heuristic,heuristic,heuristic --decks esper-control,izzet-aggro,mono-black-aristocrats,simic-ramp --games 64 --rotate --lockstep --seed 1`. 64 games, turns p50 15.

| Deck | Won | Own turns | Stranded | Stranded % | Idle | Mean unspent |
|---|---:|---:|---:|---:|---:|---:|
| esper-control | 27 / 64 | 869 | 136 | 15.7% | 306 | 1.73 |
| izzet-aggro | 2 / 64 | 755 | 39 | 5.2% | 143 | 1.01 |
| mono-black-aristocrats | 24 / 64 | 872 | 81 | 9.3% | 185 | 1.06 |
| simic-ramp | 11 / 64 | 794 | 47 | 5.9% | 149 | 0.91 |
| **all** | | **3,290** | **303** | **9.2%** | **783** | **1.19** |

P1's baseline, A2 in run 1: 7 of the 31 rock and dork rows reach 80% (Sol Ring on all four decks, Worn Powerstone, Birds of Paradise and Delighted Halfling). Pooled, they were used in 267 of 628 seat-games in which they were offered (42.5%). The Signets, Talismans, Mind Stone, Arcane Signet and Commander's Sphere sit at 0% to 38%. Decision p99 is 507 µs.

**Run 2:** two `heuristic` and two `heuristic-noplan`, `--games 48 --rotate --lockstep --seed 1` twice: half A seats `heuristic` on esper-control and izzet-aggro and `heuristic-noplan` on mono-black-aristocrats and simic-ramp, and half B swaps them. 96 games, turns p50 15 in both halves.

| Contestant | Won (pooled) | 95% CI | Own turns | Stranded | Stranded % | Mean unspent | Decision p99, half A / B |
|---|---:|---|---:|---:|---:|---:|---|
| heuristic | 49 / 192, 25.5% | 19.9%–32.1% | 2,484 | 240 | 9.7% | 1.20 | 456 µs / 554 µs |
| heuristic-noplan | 47 / 192, 24.5% | 18.9%–31.0% | 2,480 | 238 | 9.6% | 1.18 | 457 µs / 458 µs |

The two contestants are the same policy here, so the gap is the deck split, which the swap cancels: by deck the two halves agree within one game and a few turns (esper 115 stranded of 670 turns in both halves).

**Run 3:** simic-ramp ×4, `--games 40 --seed 1` and `--games 120 --seed 1000`. 160 games, turns p50 12. Harrow used in 76 of 218 seat-games offered (34.9%). Stranded: 293 of 6,563 own turns (4.5%), mean unspent 0.76.

**Unchanged decisions.** `boteval suite run --policy heuristic` gives 41 of 41 (100%) on this branch and on `develop`, with the same move, layer and reason string at every position. Run 1 on `develop` at `e2b731dd3` gives the same winner and the same turn count in all 64 games. Its Cards table differs from this branch's by one window at a time on a few cards (Day of Judgment against Wrath of God, Sheoldred, Commander's Sphere). A second `develop` run differs from the first in the same way (Damnation against Day of Judgment), so this is run-to-run noise in how lockstep games break ties between equally priced cards, not this PR.

### PR 4c: a rock against a spell over two turns, and an idle late rock (2026-10-09)

"Before" is `develop` at `02da8bccb`, which includes PR 4b. "After" is the same tree with `PlanRockTwoTurns`, `PlanNextTurnDiscount` 0.75 and `IdleLateRocks` on. All runs use `--rotate --lockstep` and the real dump. **0 stalls in every run.** P1 is counted the owner's way from run 1's and run 3's decision logs: seat-games in which a rock or dork was offered in the bot's main phase while the deficit was open. A seat-game counts as used if the rock was cast at any point in the game. The stricter count requires the rock to have been cast in a window where the deficit was still open. The idle-rock rule casts some rocks later, after the deficit has closed, so the two counts now differ more than they did.

| # | Measure | Before | After |
|---|---|---|---|
| P1 | run 1, rock used in a game where it was offered with an open deficit | 187 / 262, 71.4% (65.6–76.5); 6 of 18 cards at ≥ 80% | **211 / 249, 84.7% (79.7–88.7); 13 of 18 cards** |
| P1 | the same, cast while the deficit was open | 174 / 262, 66.4% | 178 / 249, 71.5% |
| P1 | run 3 (40 logged games), both counts | 122 / 142, 85.9%; 115 / 142 | 132 / 142, 93.0%; 124 / 142 |
| | class (d) in run 1: windows, and turns in games where the rock was never cast | 100; 56 | **65; 24** |
| P2 | run 1 stranded share | 281 / 3,063, 9.2% (`noplan` 8.7%) | **109 / 2,971, 3.7%** (`noplan` 109 / 2,996, 3.6%) |
| | stranded turns whose best cast was a rock or dork priced ≤ 0 (run 1) | 169 of 248 | 15 of 107 |
| P3 | run 2, `heuristic` won (seed 1, 96 games) | 51 / 192, 26.6% (20.8–33.2) | 44 / 192, 22.9% (17.5–29.4) |
| P3 | run 2 with seed 101 added (192 games) | 101 / 384, 26.3% (22.1–30.9); `noplan` 91 | 92 / 384, 24.0% (20.0–28.5); `noplan` 100 |
| P5 | suite | 41 / 41 | 41 / 41, the same move, layer and reason at every position |
| P6 | plan misses, runs 1 / 2 (seed 1) / 3 | 6.0% / 3.9% / 5.7% | 6.0% / 4.4% / 5.7% |
| P6 | turns p50, runs 1 / 3 | 14 / 10, 11 | 13 / 10, 11 |
| P7 | decision p99, run 1, `heuristic` / `noplan` | 380 / 456 µs | 445 / 562 µs |

Both rules act on `heuristic-noplan` differently. The two-turn comparison is part of the plan, so `noplan` never runs it. The idle late rock is ADR 0126's price, so `noplan` has it too. That is why `noplan`'s stranded share fell with `heuristic`'s, from 8.7% to 3.6%, and why P2 is not met against this branch's `noplan` (3.7% against a bar of 1.8%). Against `develop`'s `noplan` (8.7%) the bar is 4.35%, which is met.

**The two-turn comparison alone.** In a scratch build, a contestant with only `PlanRockTwoTurns` off sat against `heuristic`, over the same two run-2 seed blocks. `heuristic` won 95 / 384 (24.7%, 20.7–29.3) and the contestant 97 / 384. The rule makes no detectable difference to strength. Run 2's move against `noplan` (101 to 92 wins) is within its noise: its interval still clears P3's bar.

**Canaries (A3).** Run 1: Rhystic Study on simic-ramp 11 / 24 → 9 / 24 (below its 50% bar before and after), on esper-control 13 / 19 → 15 / 19; Harrow 14 / 30 → 14 / 25. Entomb, Mary Read's loot, Viscera Seer and Sol Ring meet their bars before and after. Run 3, pooled: Rhystic Study 108 / 218 (49.5%) → 108 / 229 (47.2%); Harrow 89 / 245 (36.3%) → 81 / 256 (31.6%). On simic-ramp an open deficit now sends the turn's mana to a rock that the bot used to spend on Rhystic Study or Harrow. Harrow's P4 is PR 5's.

**The review-game windows** (game `8a9f18d7`), re-decided on this branch. On the logged views nothing changes: seq 133, 226 and 292 cast Arcane Signet, 180 casts Explosive Vegetation, and 402 and 475 cast Harmonize. With Oracle of Mul Daya's purpose as the catalog declares it today, 292 casts the Oracle and 402 and 475 cast the Oracle first, as before. Seq 180 changes. Before this change it cast the Oracle. Now the two-turn comparison casts Explosive Vegetation (`two turns: Explosive Vegetation now, then Arcane Signet → Tatyova, Benthic Druid (+6.19) over Oracle of Mul Daya now, then Explosive Vegetation (+5.36)`), which is the choice the worked table above gives for 180.

### PR 5: held instants (2026-10-09)

`Config.PlanHoldInstants`, on in `DefaultConfig()` and off in `BaselineConfig()` (`aiseat/heuristic/holdinstants.go`). What its first build implemented (the [held-instants amendment](#amendment-2026-10-09-held-instants) narrows the first item to ramp and draw instants):

- **§5's rule, in a plan of two or more casts.** Every instant-speed member (an instant, or a card with flash) starts held. While the set cannot be paid, the first held member in §4's order that adds mana is cast now instead, because a later member needs its mana. Then each held member that draws or tutors is cast now if any mana is left right after it.
- **A held member's mana is reserved.** The mana model (§2) pays it after every member cast this turn, so no other member can spend it. What it adds arrives only for the other held members. It keeps its value in the plan. When every member is held the bot passes.
- **Harrow is a member.** §1 leaves out casts with a sacrifice, but §2 and §5 name Harrow as a member, so under this switch a cast whose only other cost is sacrificing lands that its own purpose more than replaces is one (`landSacrificeIsNetMana`, #2469's rule). Its lands are counted net of the one it sacrifices.
- **The trace and the arena.** The trace marks held members and the reason names them ("Harrow at the end step"). The arena does not count a plan with fewer than two members cast this turn as a planned window, because it names no next cast to look for.

The first build held only inside a plan of two or more, so the hold lasted one window: once the members cast this turn had resolved, the held member was a plan of one and was cast. The rows below are that build's. The owner's answers, and the rows for the build that ships, follow them.

"Before" is `develop` at `067a66153`. "After" is this branch. All runs use `--rotate --lockstep` and the real dump. **0 stalls in every run.**

| # | Measure | Before | After |
|---|---|---|---|
| P4 | run 3, Harrow used in a seat-game where it was offered (both blocks) | 75 / 254, 29.5% (24.3–35.4) | **206 / 244, 84.4% (79.3–88.4)** |
| P4 | run 3 (40 logged games), Harrow cast in the end step before the bot's turn | 0 of 20 casts | 0 of 45 casts |
| P4 | run 3 win rate | simic ×4, 25.0% by construction | the same |
| P1 | run 1, rocks offered with the deficit open and used | 212 / 250, 84.8% | 211 / 245, 86.1% |
| P2 | run 1 stranded share | 103 / 2,965, 3.5% | 96 / 2,936, 3.3% |
| P3 | run 2, `heuristic` won (seeds 1 and 101, 384 seat-games) | 92 / 384, 24.0% (20.0–28.5); `noplan` 100 | 97 / 384, 25.3% (21.2–29.8); `noplan` 95 |
| | heuristic against `heuristic-baseline`, izzet-aggro and simic-ramp, 48 games | 28 / 96 against 20 / 96 | 30 / 96 against 18 / 96 |
| P5 | suite | 41 / 41 | 41 / 41, the same move, layer and reason at every position |
| P6 | plan misses, runs 1 / 2 (seed 1) / 3 | 3.8% / 2.7% / 2.7% | 4.1% / 3.5% / 3.5% |
| P6 | turns p50, runs 1 / 3 | 13 / 10, 11 | 13 / 11, 11 |
| P7 | decision p99, run 2 seed 1, `heuristic` / `noplan`, halves A and B | 367 / 435 µs; 365 / 349 µs | 356 / 442 µs; 416 / 370 µs |

Harrow's use rises because Harrow is now a plan member, so the plan casts it beside a rock or a spell that its lands pay for. The hold itself moves few casts. In run 3's logged games it held Harrow in 26 windows, and none of those holds reached the end step: Harrow was never offered in the end step before the bot's turn, before or after. In the before run the bot reached that step with Harrow in hand 200 times, with two or fewer lands untapped every time. The runner does offer that window: the before run has 1,465 such windows for heuristic seats, and ADR 0119's stack hold does not apply with the stack empty.

Canaries (A3): Rhystic Study on simic-ramp 10 / 23 → 9 / 22 in run 1 and 110 / 225 → 114 / 248 in run 3. Entomb, Mary Read's loot, Viscera Seer and Sol Ring meet their bars before and after.

**A scratch build that held every plan of one** (question 1's option a, which the owner did not choose) shows what holding every lone instant does. On the same seeds:

- Harrow cast in the end step before the bot's turn in 5 of 47 casts in run 3's logged games, and used in 212 / 252 seat-games (84.1%). In the logged games Harrow was held in 41 windows. In the cases traced by hand, a later window's plan used Harrow's mana for its lands, or an opponent's Rhystic Study tax spent it.
- Run 1's stranded share rose from 3.3% to 5.1%, because the held mana is counted as unspent at the bot's last main-phase pass.
- Run 2: `heuristic` won 93 / 384 (24.2%), against 97 on this branch.
- Run 1: esper-control won 16 games, against 17 on this branch, and izzet-aggro 1 against 3.
- It fails the gated position `harrow-sacrifices-the-tapped-land` by passing: a lone Harrow in the first main phase is held. It also passes on Lightning Bolt in `never-bolt-yourself`, which is not gated.

**The owner's answers** (2026-10-09) are recorded in the [held-instants amendment](#amendment-2026-10-09-held-instants): question 1 (b), a lone instant is held only when it is what remains of a plan chosen earlier this turn; question 2 (b), only ramp and draw instants are held. Their measurements follow.

The build that ships has the first build's rules plus the amendment, on `develop` merged at `689be62f1`, which changed no bot code. "Before" is the same `develop` run as above. All runs use `--rotate --lockstep` and the real dump. **0 stalls in every run.**

| # | Measure | Before | After |
|---|---|---|---|
| P4 | run 3, Harrow used in a seat-game where it was offered (both blocks) | 75 / 254, 29.5% (24.3–35.4) | **206 / 249, 82.7% (77.5–86.9)** |
| P4 | run 3 (40 logged games), Harrow cast in the end step before the bot's turn | 0 of 20 casts | 2 of 44 casts |
| P1 | run 1, rocks offered with the deficit open and used | 212 / 250, 84.8% | 209 / 245, 85.3% |
| P2 | run 1 stranded share | 3.5% | 3.4% |
| P3 | run 2, `heuristic` won (seeds 1 and 101, 384 seat-games) | 92 / 384, 24.0% (20.0–28.5); `noplan` 100 | 97 / 384, 25.3% (21.2–29.8); `noplan` 95 |
| | heuristic against `heuristic-baseline`, izzet-aggro and simic-ramp, 48 games | 28 / 96 against 20 / 96 | 30 / 96 against 18 / 96 |
| P5 | suite | 41 / 41 | 41 / 41, the same move, layer and reason at every position |
| P6 | plan misses, runs 1 / 2 (seed 1) / 3 | 3.8% / 2.7% / 2.7% | 4.2% / 3.3% / 3.4% |
| P6 | turns p50, runs 1 / 3 | 13 / 10, 11 | 13 / 11, 11 |
| P7 | decision p99, run 2 seed 1, `heuristic` / `noplan`, halves A and B | 367 / 435 µs; 365 / 349 µs | 347 / 433 µs; 399 / 358 µs |

`harrow-sacrifices-the-tapped-land` passes with no relabel: no plan was chosen earlier in its turn, so its lone Harrow is today's choice. Both of #2668's positions pass.

**Why Harrow is still rarely cast in the end step.** In run 3's logged games Harrow was cast 44 times. 35 of those were plan casts in the first main phase, where §5 casts it now because a later member of the plan pays with the lands it puts onto the battlefield. 5 were a lone Harrow with no plan chosen that turn, which the amendment leaves as today's choice. 2 came from the two-turn comparison, and 2 were cast in the end step. Harrow was held in only 12 turns. Of those, 2 ended in an end-step cast and 3 in a later main-phase cast, after a draw or a Rhystic Study tax changed the plan. In 4 the bot reached its next turn with Harrow uncast, and in 3 the seat had no later window in the log. End-step casts stay rare because the holds are rare, not because the window is missing. No value was tuned on these numbers.

Canaries (A3): Harrow 13 / 25 → 24 / 25 in run 1. Rhystic Study on simic-ramp 10 / 23 → 9 / 22 in run 1 and 110 / 225 → 110 / 245 in run 3. Entomb, Mary Read's loot, Viscera Seer and Sol Ring meet their bars before and after.

### PR 6: the exit run (2026-10-09)

On `develop` at `987d545b1`, which has PRs 4, 4b, 4c, 4d and 5. This PR changes no code. All runs use `--rotate --lockstep` and the real dump. **0 stalls in every run, and no runner fallbacks.** Runs 1 and 3 are the same seeds as PRs 4c and 5, and they reproduce PR 5's figures for the build that shipped. The raw decision logs were deleted once the tables were extracted.

**The strength re-check** (owner, on #2780: "merge, re-check at PR 6"). Run 2 was played on eight seed blocks: seeds 1 and 101, as in PRs 4c and 5, and the new blocks 201, 301, 401, 501, 601 and 701. Each block is 48 games with `heuristic` on esper-control and izzet-aggro and 48 with the seats swapped, so the run is 768 games: four times PR 5's 192. `heuristic` against `heuristic-baseline` was played the same way on the same seeds.

| Contestants | Seeds | `heuristic` won | 95% CI | Other won | 95% CI |
|---|---|---:|---|---:|---|
| `heuristic` against `heuristic-noplan` | 1 and 101 (PR 5's) | 97 / 384, 25.3% | 21.2–29.8% | 95 / 384, 24.7% | 20.7–29.3% |
| | 201 to 701 (new) | 275 / 1,152, 23.9% | 21.5–26.4% | 301 / 1,152, 26.1% | 23.7–28.7% |
| | **all eight (768 games)** | **372 / 1,536, 24.2%** | **22.1–26.4%** | 396 / 1,536, 25.8% | 23.7–28.0% |
| `heuristic` against `heuristic-baseline` | all eight (768 games) | **499 / 1,536, 32.5%** | **30.2–34.9%** | 269 / 1,536, 17.5% | 15.7–19.5% |

- **P3 is met, narrowly.** Against `heuristic-noplan` the upper bound is 26.4%, which is above 25%, so the plan is not detectably worse. The lower bound is 22.1%, so the plan does not clear 25% either. The point estimate is 0.8 points below even, and every deck is within its interval of `noplan`'s (esper 105 against 115 wins, izzet 10 against 12, mono-black 153 against 162, simic 104 against 107, of 384 seat-games each). The plan changes how the bot spends its mana, not how often it wins.
- **Against `heuristic-baseline`** the lower bound, 30.2%, clears 25%. Today's heuristic beats the frozen pre-S66 policy outright at this size.

**The acceptance bars** (§8, owner answer 9):

| # | Bar | Exit result | Verdict |
|---|---|---|---|
| P1 | Each rock and dork used in ≥ 80% of the games in which it was offered with an open deficit (run 1) | Pooled, the owner's way: 209 / 245, **85.3%** (80.3–89.2%), against `noplan`'s 196 / 269, 72.9%. 20 of the 31 contestant rows reach 80%; 10 of the 11 that do not were offered with the deficit open in 10 or fewer games, and the lowest are Thought Vessel on esper-control (2 / 4) and Commander's Sphere on mono-black (4 / 7). Counted over every offer, 381 / 547 (69.7%). Run 3: 535 / 588, 91.0%. | **Pass**, pooled. Not every row reaches 80%. PR 4c's stricter count, a cast made while the deficit is still open, was 71.5% |
| P2 | Stranded share at most half of `heuristic-noplan`'s (run 1) | 99 / 2,916, **3.4%**. PR 2's `noplan` was 9.2% to 9.6%, so its bar is 4.6% or lower; this run's `noplan` is 110 / 2,985, 3.7%, so its bar is 1.8%. | **Pass** against PR 2's baseline. **Fail** against today's `noplan`, which also casts the idle late rock (ADR 0126 §2), the change that removed most stranded turns. Run 2 shows the same: 3.8% against 3.9% |
| P3 | Plan against no plan (run 2): the upper bound not below 25% | 372 / 1,536, 24.2% (22.1–26.4%), above | **Pass**. The lower bound does not clear 25% |
| P4 | Harrow use rises against `develop` on the same seeds, with no win-rate regression (run 3) | 206 / 249, **82.7%** (77.5–86.9%), against 75 / 254, 29.5% before PR 5. Run 3 is a mirror, so its win rate is 25% by construction; in run 1 simic-ramp won 17 games, against 19 for `noplan`, which is within noise. | **Pass**. Cast in the end step before the bot's turn in only 2 of 44 casts (40 logged games); see below |
| P5 | Every gated position passes, no tag's agreement falls | `boteval suite run --policy heuristic`: 41 / 41, 100%, every tag at 100% | **Pass**. This ADR's proposed positions are not gated; see below |
| P6 | 0 stalls; rejected moves not above `noplan`'s; turns p50 within ±3; plan misses under 5% | 0 stalls in 1,824 games. No runner fallbacks for either contestant. Turns p50: run 1 13 against `noplan`'s 13, run 3 11. Plan misses: run 1 44 / 1,050 (4.2%), run 2 220 / 5,922 (3.7%), run 3 148 / 4,401 (3.4%) | **Pass** |
| P7 | Decision p99 within 5 ms of `noplan`'s | Run 1: 404 µs against `noplan`'s 455 µs. Run 2: 334–734 µs against 339–664 µs over the sixteen halves. Run 3 (simic ×4): 1.46 and 1.65 ms | **Pass** |

**What fell short, and why.**

- **Rhystic Study on simic-ramp (A3 canary).** 9 / 22 (41%) in run 1 and 110 / 245 (44.9%) in run 3, below its 50% bar. `noplan` casts it in 18 / 26 games in run 1. On simic-ramp the plan and the two-turn comparison send the turn's mana to rocks, Harrow and the spells those pay for, and the Study loses that mana. It was already below 50% before PR 4c (11 / 24). Nothing was tuned for it. On esper-control it is 14 / 17 (82%). The other canaries meet their bars: Sol Ring 75 / 77, Entomb 10 / 11, Mary Read and Anne Bonny's loot 52 / 63, Harrow 24 / 25 and Viscera Seer 18 / 18.
- **End-step Harrow casts are rare by design.** In run 3's 40 logged games, Harrow was offered in the end step before the bot's turn only twice, and cast both times. Harrow was held in 31 windows, and the other 42 of its 44 casts were in the bot's main phase. PR 5 broke those down on the same seeds: most are plan casts where a later member uses Harrow's lands (§5), and the rest are a lone Harrow with no plan that turn, which the owner's answer to PR 5's question 1 (b) leaves as today's choice, or the two-turn comparison. No cleanup discard gave up a held Harrow.
- **P2 against today's `noplan`.** See the table. The idle late rock is a price, so both contestants have it.

**#2458's positions.** None is gated, because the owner labels them.

- `cantrip-before-the-permanent` (owner answer 10): the `cantrip-with-leftover-mana` board, re-decided with the purposes the catalog declares today put on its hand (Night's Whisper `draws: 2`, Vampiric Tutor `tutors: 1`, Bastion of Remembrance `tokens: 1` and its death-payoff row). The bot casts Night's Whisper, with `plan: Night's Whisper → Bastion of Remembrance (+3.20)`. A capture from a live game is still to do. The gated `cantrip-with-leftover-mana` itself still picks Exquisite Blood, because its frozen view has no purposes. Every cast is accepted there.
- `rock-before-the-two-drop` (seq 133), `signet-then-uro` (226) and `signet-then-the-commander` (292) pick Arcane Signet on the logged views. `two-spells-over-the-taxed-commander` (402) picks Oracle of Mul Daya on a view that carries its purpose. These are PR 4c's re-decisions, and PR 5 changed none of them.

---

## Out of scope

- **Counterspell risk** (seq 180): one big spell into open blue mana against two smaller ones. The plan makes it possible to weigh later; this ADR does not.
- **Rituals and one-shot mana** (Dark Ritual, Lotus Petal, Treasures). They are not repeatable sources, so the mana model leaves them out, as ADR 0126 §2 does. One exception (2026-12-24, #7628): a one-shot source may help pay for a spell that untaps lands, cast first, when the lands sure to come back cover its whole cost. A second (2026-12-24, #7871): the Treasures a member of the plan is sure to make untapped as it enters may pay for the members after it, in a set nothing else pays for. Treasures already on the battlefield stay out.
- **Activated abilities as plan members** (Konrad's mill, equip, a loot). They keep their single-move prices ([Q3](#questions-for-the-owner-answered)).
- **Casting a draw spell before the land drop** when a land is in hand. The land is still played first.
- **Recasting a commander that keeps dying.** A threat question, not a mana one.
- **The model tiers.** They inherit the plan through Layer B. Showing the plan in their prompts is a later change.

## Consequences

- Rocks are cast on the turn they are drawn when they help the curve, and the bot spends its mana on two or three spells when that is worth more than one. The ramp deck's dead cards (Signet, Oracle) should start being played.
- The bot weighs the commander's tax against the rest of its hand.
- #2668's rule lives inside the plan rather than beside it.
- The heuristic gains its first model of its own mana. It is an approximation of the engine's auto-tapper, and the plan-miss counter is what says how good the approximation is.
- Each main-phase decision searches up to 1,024 sets. P7 bounds the cost.

---

## Questions for the owner (answered)

Each question lists the recommended option first. The recommendation is the most CR-faithful option where that applies. The owner chose the recommended option for all ten on 2026-10-08 ([Owner answers](#owner-answers-2026-10-08)). The questions are kept with the options not chosen.

1. **Where a cast's mana cost comes from (§2; CR 601.2f, 903.8).**
   - **(a) Recommended:** the enumerator stamps the total mana cost each cast move charges, as an additive `mana` string on `legal.MoveCost`. It already computes this when it checks the move is payable, so the plan sees the same cost the engine charges: the commander tax, X, cost reductions and increases (Thalia, a Medallion), and an alternative cost.
   - (b) The bot computes it from the card's printed `mana_cost`, plus {2} per entry in `commander_casts`, plus X. No wire change, but every cost reduction and increase is invisible to the plan, so it plans casts that do not fit or misses ones that do.

   **Answered: (a), as recommended (owner answer 1).**

2. **Who decides whether a set is payable (§2).**
   - **(a) Recommended:** a mana model in the bot, from the view, as §2 describes. It can see a rock's mana arriving mid-turn, and a wrong answer costs only a plan miss, which the arena counts.
   - (b) The enumerator answers it: each cast move lists the other cast moves still payable after it, from the engine's own payment check. Exact for pairs, but pairwise only, blind to a rock's new mana, and O(n²) payment checks on every enumeration for every seat.
   - (c) (a) now, and (b) added for pairs only if run 1's plan misses exceed 5% of planned windows.

   **Answered: (a), as recommended (owner answer 2).**

3. **What can be in a plan (§1).**
   - **(a) Recommended:** casts whose only costs are mana and the card, in the bot's own main phase with an empty stack. Anything else competes as a plan of one, priced as today.
   - (b) Also activated abilities whose only cost is mana (Konrad's mill, an equip). The plan then decides between a sink and a spell, but the flat `ActivateBase` (ADR 0126 owner decision 6) would compete as if it were a real price.
   - (c) Also casts with sacrifice or discard costs. Two members could then want the same card or creature, and the search has to track that.

   **Answered: (a), as recommended (owner answer 3).**

4. **Lands a ramp spell puts onto the battlefield (§2, §4).**
   - **(a) Recommended:** add `lands_untapped` to `PurposeView` and declare it on the curated ramp spells whose lands enter untapped (simic-ramp's Harrow, Nature's Lore and Three Visits). The plan can then cast Harrow first and spend its lands, as a player would.
   - (b) Treat every such land as entering tapped. No wire change, and the plan never counts their mana this turn, so it under-plans Harrow's turns.

   **Answered: (a), as recommended (owner answer 4).**

5. **Draw before deploying (§4).**
   - **(a) Recommended:** an order only. Within the chosen plan, draw and tutor members come after mana and before everything else. No new weight, so nothing that does not already fit the plan is cast for its draw.
   - (b) The order, plus a `DrawOption` premium for each card drawn while the plan still has mana left after the draw: the chance the card is castable this turn. It would let a cantrip beat a bigger spell that the plan prefers on price, but it is a new weight to tune.
   - (c) No draw rule: highest value first. Night's Whisper is cast second, after Bastion, and the card it draws comes too late to change the turn.

   **Answered: (a), as recommended (owner answer 5).**

6. **Instants and #2668 (§5).**
   - **(a) Recommended:** the plan holds an instant-speed member for the end step before the bot's turn unless its mana or its draw is used this turn, and this replaces #2668's rule (or is #2668's implementation if it has not landed).
   - (b) The plan casts instants like sorceries, and #2668 stays a separate rule. Two rules then decide the same Harrow window, and the second to land must be checked against the first.

   **Answered: (a), as recommended (owner answer 6).**

7. **The commander tax (§6; CR 903.8).**
   - **(a) Recommended:** the plan's mana budget weighs the tax paid now, and the forward charge stays a flat `CommanderTax × 0.5` per cast, because each cast adds the same {2} to the next.
   - (b) Also scale the forward charge with the casts already made. It would make the bot recast its commander less as the game goes on, but the {2} each cast adds does not grow.
   - (c) Price each mana spent at a small weight in single-move ranking too, outside the plan. It changes every existing position at once.

   **Answered: (a), as recommended (owner answer 7).**

8. **The contestant the plan is measured against (§8).**
   - **(a) Recommended:** a new arena name, `heuristic-noplan` (today's `DefaultConfig()` with the plan off). `heuristic-baseline` stays the frozen pre-S66 policy, as owner decision 5 of ADR 0126 says, because this ADR changes no price.
   - (b) Re-freeze `heuristic-baseline` at today's `DefaultConfig()`. One name fewer, but the S66 reference is lost.

   **Answered: (a), as recommended (owner answer 8).**

9. **The acceptance bar (§8).**
   - **(a) Recommended:** P1–P7 as written: A2's original 80%, stranded mana halved, run 2 not detectably worse, and the health and speed bounds.
   - (b) Also require run 2's lower bound above 25%: the plan must beat `heuristic-noplan` outright. A sequencing change may be worth too little per game to show in 96 games, so this bar could fail on a change that is right.

   **Answered: (a), as recommended (owner answer 9).**

10. **The cantrip position (§8; #2458's opening post).**
    - **(a) Recommended:** keep `cantrip-with-leftover-mana` as it is (every cast accepted, pass rejected), and add `cantrip-before-the-permanent`, re-captured on a view that carries today's purposes, with Night's Whisper the only accepted move.
    - (b) Narrow `cantrip-with-leftover-mana` itself to Night's Whisper. Its frozen view has no purpose on Night's Whisper (+0.10), so the plan picks Exquisite Blood there, and it passes only with Q5 (b)'s premium.

   **Answered: (a), as recommended (owner answer 10).**
