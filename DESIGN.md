---
name: C2 (cmd & ctrl)
description: >-
  A dark, quiet table for four-player Commander. Navy-steel surfaces, one
  signal-orange accent for the action, a separate gold for whose turn it is,
  and a fixed set of game-signal rings that mean the same thing in every skin.
  Three type voices: a grotesque display face, a plain UI sans, and a mono for
  counts. The card art and the seat colours carry the table; the chrome stays out
  of the way.
source: client/src/app.css
---

# DESIGN.md: the C2 design brief

This is the brief an agent reads before building or changing UI in `client/`.
It is written from the code, not from taste: every token below is defined in
[`client/src/app.css`](client/src/app.css) or a file it names, and every rule
cites where it comes from. **If this file and the code disagree, the code wins:
fix this file in the same PR.** If you need a token that does not exist, add it
to `app.css` (and this file) rather than hard-coding a one-off value. Short
paths below are relative to `client/src/` (`lib/…`, `routes/…`) or to
`client/src/lib/components/` (`board/…`, `decks/…`, `*.svelte`).

Related reading: [ADR 0156](docs/decisions/0156-a-front-door-site-shell-front-page-and-a-discord-gate.md)
(site shell), [ADR 0111](docs/decisions/0111-action-dock.md) (action dock),
[ADR 0105](docs/decisions/0105-legal-action-highlights.md) (the ready colour),
[ADR 0125](docs/decisions/0125-a-walkthrough-that-keeps-up.md) (hints and
labels), [ADR 0119](docs/decisions/0119-a-stack-you-can-follow.md) (the stack),
[ADR 0128](docs/decisions/0128-playmats.md) (playmats),
[ADR 0158](docs/decisions/0158-signed-in-pages-tables-with-history-decks-and-the-catalog.md)
(decks and catalog), and [PLAN.md](PLAN.md) §3 and §5.

## 1. Identity

C2 is a game table first and a website second. It should feel like a calm,
well-lit table at night: dark steel surfaces, crisp type, and colour reserved
for things that mean something. Card art and the seat colours are the
loudest things on screen; the chrome (bars, panels, buttons) is flat, quiet and
always in the same place, so a player's eyes stay on the cards. One accent marks
the action you can take; one gold marks whose turn it is; a small fixed set of
rings says what a card is doing (targeted, attacking, blocking, ready). The table
is automation-first: it does the work and offers the next sensible step, and the
manual sandbox actions are there as a fallback, never the main path
([PLAN.md](PLAN.md) §5.1). The public front-door pages may be a little more
expressive, but they are made of the same tokens.

Key characteristics:

- Dark by default (`color-scheme: dark`), navy-steel inks, flat chrome.
- One chrome accent (`--accent`, signal orange in the default skin), one turn
  signal (`--priority`, gold), and game-signal colours that never change meaning.
- Three type voices: display (Bricolage Grotesque), ui (Instrument Sans), mono
  (JetBrains Mono, for numbers and labels).
- Tablet (820px wide) is the smallest screen we design for.
- No decoration that competes with card art: no gradients on controls, no
  emoji, no illustrations.

## 2. Colour

All colours are CSS custom properties on `:root` in `app.css`. Components use
the tokens, never hex, except where a section below says a value is fixed.
Values shown are the default skin, **War room** (the bare `:root` block).

### Ground, surfaces and ink

| Token                                              | War room                        | Role                                                                                                                                                                                    |
| -------------------------------------------------- | ------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `--bg`                                             | `#070d14`                       | Page ground, flat: no glow and no gradient behind the page.                                                                                                                             |
| `--bg-1`, `--bg-2`, `--bg-3`                       | `#0c1520`, `#121e2c`, `#1a2a3c` | Ground steps. Older code; prefer the surface names.                                                                                                                                     |
| `--surface`                                        | `#121e2c`                       | Cards, panels, dialogs.                                                                                                                                                                 |
| `--surface-raised`                                 | `#1a2a3c`                       | Default buttons, raised rows, option numbers.                                                                                                                                           |
| `--surface-hover`                                  | `#22354b`                       | Hover fill for buttons and rows.                                                                                                                                                        |
| `--surface-sunken`                                 | `#0a121b`                       | Inputs, option rows, logs: things set into a surface.                                                                                                                                   |
| `--border`                                         | `rgba(140,180,225,0.11)`        | Hairline between surfaces.                                                                                                                                                              |
| `--border-strong`                                  | `rgba(140,180,225,0.2)`         | Button, input and dialog edges.                                                                                                                                                         |
| `--fg`                                             | `#e8eff7`                       | Body text and titles.                                                                                                                                                                   |
| `--fg-muted`                                       | `#8fa3ba`                       | Ledes, secondary text, hints, mono labels.                                                                                                                                              |
| `--fg-dim`                                         | `#5d7187`                       | Placeholders, disabled controls, separators and icons. **Never for words**: it is 2.9 to 3.9:1 in every skin but High contrast, and text needs 4.5:1. `dimText.test.ts` lists its uses. |
| `--overlay-ink`                                    | `#fff`                          | What washes are mixed from (black in the light skin).                                                                                                                                   |
| `--overlay-faint`, `--overlay`, `--overlay-strong` | 4%, 6%, 10% of `--overlay-ink`  | Hover washes on transparent controls.                                                                                                                                                   |
| `--scrim`                                          | 72% of `--bg`                   | Behind full-screen dialogs.                                                                                                                                                             |
| `--shadow-ink`                                     | `#000`                          | Shadow colour (warm brown in the light skin).                                                                                                                                           |
| `--casing`                                         | 78% of `--bg`                   | The dark edge a combat line is drawn over so it reads on any art (#4728). 85% white in the light skin.                                                                                  |

### The accent family

| Token                                    | War room                 | Role                                                                                                                                                                                           |
| ---------------------------------------- | ------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `--accent`                               | `#ff7a1a`                | The one chrome accent: the primary button, selection, the current page's underline in the header, the wordmark's Cs, focus outlines on inputs.                                                 |
| `--accent-strong`                        | `#ffa55e`                | Hover of the primary, link colour, `:focus-visible` outline on buttons, and accent words under 12px on a tinted ground or over the table, where `--accent` is under 4.5:1 in Arcade and Prism. |
| `--accent-soft`                          | `rgba(255,122,26,0.16)`  | Selected-row wash, input focus ring, `::selection`.                                                                                                                                            |
| `--accent-fg`                            | `#1f0b00`                | Text on an `--accent` fill.                                                                                                                                                                    |
| `--accent-line`, `--accent-glow`         | 50% and 7% of `--accent` | Derived borders and glows; follow any skin or custom accent.                                                                                                                                   |
| `--gold`, `--gold-strong`, `--gold-soft` | aliases of the accent    | **Legacy names** from before skins. New code uses `--accent` for chrome and `--priority` for the turn.                                                                                         |

A player can override the accent with one colour (`display.accent`);
`accentVars` in [`lib/skins.ts`](client/src/lib/skins.ts) derives
`--accent-strong`, `--accent-soft` and an `--accent-fg` chosen for contrast.
So never hard-code an accent shade: mix from `--accent` with
`color-mix(in srgb, var(--accent) N%, transparent)`.

### Game signals

What a ring or glow **means** on the board. They keep their meaning in every
skin (the comment above them in `app.css`). Only `--ready` and `--agent` are
retuned: by the light and high-contrast skins, and `--ready` by the colour-blind
palette.

| Token                                | Value     | Meaning                                                                                                                                                        | Where                                                                                                                       |
| ------------------------------------ | --------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------- |
| `--priority` (`-strong`, `-soft`)    | `#d9b45c` | You have priority; whose turn it is. Not the chrome accent.                                                                                                    | the active seat's edge (`.seat-turn`), the priority ring in `board/PlayerIdentity.svelte`, the dock's "your turn next" ring |
| `--ready` (`-glow`, `-soft`, `-ink`) | `#2fd8ee` | This card, pile or button has a legal action **now** ([ADR 0105](docs/decisions/0105-legal-action-highlights.md)). Shown only while you owe a decision.        | `.card.ready` outline in `board/Card.svelte`                                                                                |
| `--target`                           | `#6fe3a4` | A legal target while you choose one.                                                                                                                           | `.card.targetable`                                                                                                          |
| `--pick`                             | `#ffd07a` | Picked, or the source of what you are doing.                                                                                                                   | hand and strip picks, targeting arrows                                                                                      |
| `--attack`                           | `#ff7a7a` | Attacking, or a player you can attack.                                                                                                                         | `.card.attacking` glow, combat arrows                                                                                       |
| `--block`                            | `#91c3ff` | Blocking.                                                                                                                                                      | combat arrows                                                                                                               |
| `--danger` (`-soft`, `-line`)        | `#ff6b6b` | Destructive actions, errors, the "this pass ends your turn" ring, and the edge of a seat's commander-damage badge once one commander has dealt half of lethal. | `button.danger`, `.prompt-hint.error`, `.kw-warning`                                                                        |
| `--magenta`                          | `#b08aff` | A player override that is armed (hold, bluff).                                                                                                                 | `board/ActionDock.svelte`, `BluffChip.svelte`                                                                               |
| `--agent` (`-soft`, `-border`)       | `#c3a6ff` | A seat played by an outside AI agent ([ADR 0122](docs/decisions/0122-an-agent-at-the-table-a-local-mcp-seat.md) §7). Never the bot chip's seat tint.           | `AgentChip.svelte`                                                                                                          |
| `--mint`                             | `#5fd4a4` | Connected, live, success.                                                                                                                                      | `.tag-connected`, Lobby `.chip.live`                                                                                        |
| `--rose`                             | `#ff8aa5` | Accent within the ribbon stack lane only.                                                                                                                      | `board/StackLaneRibbon.svelte`                                                                                              |

Readiness is never colour alone: the ring is an outline, and the kind of action
is a pip **shape** (bolt, drop, star, sword, shield; ADR 0105 §7). The ready
ring is outset so it never hides the keyboard focus ring.

### Seat colours

Fixed per absolute seat, the same for every viewer
([`lib/colors.ts`](client/src/lib/colors.ts)); skins do not change them.

| Seat   | 0              | 1                | 2                | 3               | 4                | 5              | spectator / out of range |
| ------ | -------------- | ---------------- | ---------------- | --------------- | ---------------- | -------------- | ------------------------ |
| Colour | `#5fb0ff` blue | `#c98bff` purple | `#ffb45f` orange | `#5fd4a4` green | `#f0f040` yellow | `#ff80c0` pink | `#888888`                |

Seats 4 and 5 are for Star (five seats) and Emperor (six) tables (#10191).
A team's colour (`teamColor`, `lib/teams.ts`) is the seat colour of the seat
that leads it, so it is always one of its own players' and never the other
team's: the first seat of each Two-Headed Giant team (blue, orange), and each
Emperor team's emperor (purple, yellow).

The table is one open surface, not a box per seat. A seat's board
(`board/PlayerPanel.svelte`) sets `--seat-color` and draws a 13% wash of it from
the edge its hand is on, with a faint hairline between neighbours; the avatar's
ring carries the same colour. Only the seat whose turn it is has an edge, a gold
line with a gold wash on that side. High contrast draws every seat's edge. What
floats over the table keeps the boxed `.seat-panel` surface (`app.css`): the
summary cards and the expanded board. Use `seatColor(seat)`; never pick
seat hues by hand. A combat line stays `--attack`, and a small cap in the
attacking seat's colour sits where it leaves the creature (#4327), so a seat
colour never stands in for the attack signal.

At a team table (Two-Headed Giant, Emperor) each team sits together, your
teammates beside you in the bottom row and the other team across, in every table
layout (#9950, CR 810.3). A team's colour is the seat colour of its first seat in
Two-Headed Giant (`teamColor` in [`lib/teams.ts`](client/src/lib/teams.ts): team 1
blue, team 2 orange): a 2px band along the edge each of its seats turns to the
table's middle, its tag beside each player's name ("Your team" on yours), and its
plate (`board/TeamPlate.svelte`) where its seats meet. In Two-Headed Giant the
plate says the team's shared life and poison once, and the seats don't repeat it;
the dock's attack and target rows lead each team's players with "Team 2 · 24 life".

### Colour identity

`--identity-w`, `-u`, `-b`, `-r`, `-g`, `-c` (`#eadb9c`, `#3f8fe0`, `#8d6fb3`,
`#e2533a`, `#35a866`, `#94a3b3`) are a deck's colour identity, used for the aura
on the Decks grid ([ADR 0158](docs/decisions/0158-signed-in-pages-tables-with-history-decks-and-the-catalog.md) §2).
They are fixed: no skin may override them.

The draft screens use them for a card's slight colour edge (#5704, `lib/draftEdge.ts`):
one colour is that colour, two or more are equal diagonal bands in WUBRG order, and
colourless is `--identity-c`; a land takes its colour identity. It is decoration
only, with a hairline outside it so a light colour reads on a light skin.

### Chart colours

`--chart-1` … `--chart-6` are the stats charts' categorical inks
([ADR 0217](docs/decisions/0217-advanced-player-stats-per-deck-and-overall.md) §8):
blue, amber, green, rose, violet and olive (`#4ea8f5`, `#f2a33a`, `#43c59e`,
`#e8708f`, `#a68cf0`, `#c2bd6a` in every dark skin). Light and High contrast
retune all six for their ground in `app.css`; the other skins keep the dark set.
They are for charts only and always sit beside a label, a count or a position:
a chart never tells anything by colour alone. Don't use seat colours in a chart
(they mean a seat at the table), and use the fixed `--identity-*` tokens, not
these, for a colour of Magic. Charts are inline SVG built from
`lib/components/stats/` (`ChartFigure`, `BarChart`, `StackedBar`, `LineChart`,
`Histogram`, `Sparkline`, `StatTile`), with their geometry in `lib/statsCharts.ts`;
each is a `<figure>` whose caption states the finding in one sentence and which
offers **Show as table**.

### Skins

A skin is a block of palette tokens keyed on `:root[data-theme="<id>"]`; the
list is `SKINS` in [`lib/skins.ts`](client/src/lib/skins.ts). A skin overrides
ground, surface, ink, border and accent tokens only.

| id              | Name          | Ground    | Accent    | Notes                                                                                                                               |
| --------------- | ------------- | --------- | --------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| `warroom`       | War room      | `#070d14` | `#ff7a1a` | Default (`DEFAULT_SKIN`), the bare `:root` block.                                                                                   |
| `arcade`        | Arcade night  | `#0c0a1a` | `#ff4f9a` |                                                                                                                                     |
| `prism`         | Prism         | `#0b0c10` | `#8f6bff` |                                                                                                                                     |
| `classic`       | Classic       | `#0b0a09` | `#d9b45c` | The original gold.                                                                                                                  |
| `light`         | Light         | `#f3efe6` | `#9a7a2c` | Valid but **not in the picker** (`PICKER_SKINS`) until the table's on-art chips have light styles. Retunes `--ready` and `--agent`. |
| `high-contrast` | High contrast | `#000`    | `#ffd400` | White borders, no ready glow.                                                                                                       |

Two more root switches stack on any skin: `data-colorblind="1"` swaps `--ready`
for a near-white (near-black on light), and the custom accent above. All root
attributes are written by `applyRootSettings` in
[`lib/rootSettings.ts`](client/src/lib/rootSettings.ts).

**Every new colour must work in every picker skin.** Build from tokens and
`color-mix`, then look at it under at least War room, Classic and High contrast.

## 3. Type

Three voices, self-hosted (`client/public/fonts`, `@font-face` in `app.css`),
each with a metric-close fallback.

| Voice   | Token            | Family              | Weights | For                                                                                                                                        |
| ------- | ---------------- | ------------------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| display | `--font-display` | Bricolage Grotesque | 500–800 | Page and dialog titles, life totals, the step label, the wordmark, front-page hero. `h1`–`h3` default to it.                               |
| ui      | `--font-ui`      | Instrument Sans     | 400–700 | Everything else: names, buttons, body copy. The `:root` default.                                                                           |
| mono    | `--font-mono`    | JetBrains Mono      | 500–700 | Counts, zone labels, P/T, sequence numbers, keyboard hints (`.kbd`), tags. Use `font-variant-numeric: tabular-nums` where numbers line up. |

The mono voice is part of C2's identity: counts and small labels are mono,
often uppercase with 0.06–0.14em tracking (`.tag`, `.prompt-src`, the global
`h2` at the table). Keep it to labels and numbers; running text is always the ui
voice, and so are headings and the eyebrow on a site page.

There are no size tokens. The scale in use (px, from `app.css` and
`Page.svelte`):

| Size                             | Use                                                                                                  |
| -------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `clamp(38px, 4.9vw, 68px)` / 800 | Front-page hero title only (`routes/FrontPage.svelte`).                                              |
| 32px / 700, −0.02em              | Page title (`.page-title`, `Page.svelte`): one size on every site page.                              |
| 28px (`1.75rem`) / 800           | Bare `h1` outside the frame.                                                                         |
| 1.1875rem / 700                  | A section heading on a site page: the bare `h2` inside `.site-page`, one style everywhere.           |
| 1.125rem                         | Front-page lede.                                                                                     |
| 17px / 700                       | Dialog and prompt titles (`.prompt-title`).                                                          |
| 0.9375rem                        | Page lede (`.page-lede`); `.btn.lg` on the front page (15px).                                        |
| 14px / 700                       | `.btn`.                                                                                              |
| 12–13.5px                        | The table's and dialogs' working text (`.prompt-opt` 13px, `.prompt-hint` 12.5px, `.btn.sm` 12.5px). |
| 10–11px mono                     | Tags, counts, key caps.                                                                              |

Text scale is a player setting (`accessibility.textScale`, 0.9 to 1.5) applied
as `--font-scale` on `:root`'s `font-size`. Only rem and em sizes follow it, so
**use rem or em for body and reading text you add**; px is for chrome whose box
must not grow.

## 4. Space, radius, elevation, motion

**Space.** There is no spacing scale token; the code uses px. The working set is
4, 6, 8, 10, 12, 16, 24px gaps (by frequency in `client/src`), 22px card
padding (`.card`), and the frame's `--page-gutter`: 28px, 20px below 820px.
Page content gets `32px` top and `64px` bottom padding and a `24px` gap under
the head (`Page.svelte`). Reuse these rather than inventing new steps.

**Radius.**

| Token         | Value     | Use                                     |
| ------------- | --------- | --------------------------------------- |
| `--radius-sm` | 4px       | Key caps, tiny badges.                  |
| `--radius`    | 8px       | Buttons, inputs, `.btn`.                |
| `--radius-lg` | 12px      | `.card` and panels.                     |
| `--radius-xl` | 16px      | Dialogs (`.prompt-modal`).              |
| `999px`       | (literal) | Pills: `.tag`, chips, scrollbar thumbs. |

Many components still use literal 6, 10 and 14px radii; new code uses the
tokens.

**A box is an object.** On a site page a surface with a border means a thing you
can act on or pick up: a table, a deck, a form, a friend. Everything else (a
group of figures, a list of steps, a section) is a heading with space or a
hairline above it. Don't box a section, and don't put a box in a box to group
things.

**Elevation.** Surfaces are told apart by a step in tone and a hairline
(`--border`). Shadows are for what floats (menus, popovers, dialogs, the dock)
and the seat surfaces that float (`.seat-panel`).

| Token                                    | Value                                      | Use                                           |
| ---------------------------------------- | ------------------------------------------ | --------------------------------------------- |
| `--shadow-sm`                            | `0 1px 2px rgba(0,0,0,.4)`                 | A lifted chip.                                |
| `--shadow`                               | `0 8px 24px rgba(0,0,0,.5)`                | Menus, popovers.                              |
| `--shadow-lg`                            | `0 24px 60px rgba(0,0,0,.65)`              | Dialogs.                                      |
| `--shadow-glow`, `--ring`, `--ring-gold` | gold glow / 2px accent / 2px `--gold` ring | Stack lanes only (`board/StackLane*.svelte`). |

**Layers.** The table's z-index ladder (ADR 0111 §3, checked in code): game log
drawer 30, the face-up plane at a Planechase table 35 (`board/PlanarZone.svelte`,
ADR 0216 §10), top bar and strip 40, vote panel 50, action dock and its sheets 55,
table effects 57 (`board/TableEffects.svelte`, ADR 0209), the tutorial's coach
58 (`tutorial/TutorialCoach.svelte`, over the cues that cross its corner of the
board, #4410), hints 59, mana menus 60 and 70, full-screen dialogs 200, hover
zoom 300, card context menu 3000. The site header is sticky at 30. Put a new
layer on this ladder and say where in a comment.

**Motion.** One easing, `--ease: cubic-bezier(0.2, 0.7, 0.1, 1)`. Hover and
state transitions are 120ms; dialogs fade in 160ms and rise in 220ms
(`prompt-fade`, `prompt-in`). Transition named properties, never `all`. Game
animations live in [`lib/animations.ts`](client/src/lib/animations.ts) and scale
with `animations.speed`.

**Reduced motion is honoured three ways**, and new motion must respect all of
them: the setting `accessibility.reduceMotion` (seeded from and kept in step
with the OS signal, `lib/settings.ts`) sets `data-reduce-motion="1"`, which
cuts every animation and transition in `app.css` and runs a loop once;
`animations.enabled` gates the game animations, and either signal turns it off in
`lib/animations.ts` (ask `reducedMotion(settings)` in code); and components with their own keyframes add an
`@media (prefers-reduced-motion: reduce)` block. Information that motion
carries must still arrive without it (ADR 0119 §3: the outcome badge shows; the
flight does not).
The table's effect cues (ADR 0209) follow it: with any of the three signals, or
`animations.effects` Off, a cue draws a still badge where the permanent was and
no motion, and a click or Escape skips a cue that is playing.
The lobby card's ready-check moment (ADR 0212 §2, `lib/readyMoment.ts`) follows
it too: the seat checks pop in seat order, the tile whose deck landed and the
Start game primary each get one ring that fades, and with any of the three
signals none of it is drawn (the page never puts the classes on) while the
counter, the checks, the button and the live-region line change all the same.

## 5. Layout and screens

- **Tablet is the minimum screen.** Design at 820px wide and up
  ([PLAN.md](PLAN.md) §3: no phone-width table layouts). Below 820px the site
  frame wraps. The table and the app screens get no phone layout. The
  `max-width: 599px` rules that exist on the table (ADR 0111 §8, ADR 0119 §1)
  are kept but not extended; don't add new ones.
- **The public pages have a phone header** (owner decision, 2026-10-15, #3877).
  Below 600px `SiteHeader.svelte` is one row of about 60px: the wordmark, Help,
  Sign in or the account button, and a menu button. The nav links, the C2
  Discord and the bug report sit in a panel the menu button opens (a
  disclosure: `aria-expanded`, focus moves in, Escape closes). Its controls are
  44px targets, and below 360px the wordmark shows its mark alone. That is the
  one phone rule on the site frame; keep the page body to the one 819px
  breakpoint.
- **The header is one row at 820px.** From 600px to 1099px it tightens its gaps
  and shows the server ping as its dot alone (the words stay for a screen
  reader), and drops nothing. This belongs to the header; it is not a page
  breakpoint.
- **One breakpoint for site pages: 819px** (`max-width: 819px`). Don't add
  page-specific breakpoints.
- **Site pages sit in `Page.svelte`**: the header, then a centred column, `wide`
  (1200px, tables and grids) or `prose` (72ch, reading). `full` drops the cap
  and keeps the gutters, for a work surface that should grow with a large
  screen: today only the draft room's pick, build and pool (#5921). The footer
  is drawn once by `App.svelte`. No horizontal page scroll at 820px.
- **The table is its own world.** `routes/Game.svelte` is fixed-position, has
  its own command bar and the action dock, and never shows the site header or
  footer. The bottom-right corner belongs to the action dock; the stack pile is
  left; the hover zoom is top-right; the coach card is bottom-left (ADR 0111 §4,
  ADR 0119 §1). New table UI must not cover the dock (`--dock-w`, `--dock-h`).
- **A desktop at 200% browser zoom is a short window** (`max-height: 620px`,
  600px wide and up). The table may be cramped there, but every control stays
  reachable and every text readable (`browser-zoom.spec.ts`): the hover zoom and
  an expanded board stand left of the dock at the board's full height instead of
  above it, your creature row and your expand button end at the dock, and the
  opening hand's dock is its buttons alone until View table. An expanded board
  lies over the avatars there, so it opens on a click, never on hover. This is
  for zoom, not a phone layout; don't add other heights.
- **A battlefield tile's foot** holds keyword and ability chips on the left and
  power/toughness on the right, and nothing else. The chips' last line leaves
  room for the number. Don't add a badge there that most cards would carry.
- **The face-up plane** at a Planechase table (ADR 0216 §10) sits at the
  table's left edge, on the line between the opponents' row and your board,
  drawn landscape at about a command-zone card's size with its name, the
  planar deck's count and the planar controller. The stack pile opens right
  of it; it never covers the dock, the hover zoom or an avatar (checked at
  820px and 1440px).
- **Every seat sits at the middle of its hand's edge** (ADR 0204): a top-row
  opponent's avatar at the top centre of their board, in front of their fan; an
  upright one's at the bottom centre; yours just above the middle of your hand,
  left of the dock. Nothing is placed under an avatar, and an avatar covers no
  card in your hand.
- **Reflow's avatar cards are one column at the left** of the opponents' row
  ([ADR 0077](docs/decisions/0077-opponent-board-summary.md), amended
  2026-10-17): `--reflow-avatar-w` (176px) wide, stacked in the order the seats
  play, each with a mono turn chip and a four-line read-out. The active board
  fills the rest; the stack pile and an expanded board open right of the column.
- **An expanded board is a reading surface**
  ([ADR 0120](docs/decisions/0120-expand-a-players-board.md), amended
  2026-10-18): a header with the seat's one identity, its turn chip and the pin;
  every battlefield group, the command zone included, at one card size capped at
  240px; and a short strip along the bottom for the piles and the hand.
- **Installed app.** Under `display-mode: standalone` `#app` pays back the
  safe-area insets; respect them in anything fixed to an edge.

## 6. Components: what exists and when to use it

| Need                                                                                      | Use                                                                                               | Notes                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| ----------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| A non-game page                                                                           | `Page.svelte` with `eyebrow`, `title`, `lede`, `meta`, `actions`, `width`                         | Title is sentence case, display face, one size. `eyebrow` is for a fact the title doesn't carry (which pod, which deck); leave it out rather than restate the page. The page's first-use tip has its own row under the head (`PageTipSlot`), never over controls.                                                                                                                                                                                                                    |
| Site navigation                                                                           | `SiteHeader.svelte`, `SiteFooter.svelte`                                                          | Grouped nav (ADR 0156 §3), one row on the page ground with a hairline under it; the current page has a 2px `--accent` underline. The footer is links and the legal line, no wordmark. Don't add links ad hoc; the Discord placements hide when no invite is configured.                                                                                                                                                                                                              |
| A button on a site page, or a link styled as one                                          | `.btn`, `.btn.primary`, `.btn.ghost`, `.btn.discord`, `.btn.sm`                                   | 40px tall (32px `sm`), `--radius`, 700 14px. **One primary per surface.** `.btn.discord` is the one brand colour that is not ours (`#5865f2`).                                                                                                                                                                                                                                                                                                                                       |
| A button in the table or a dialog                                                         | plain `<button>`, with `.primary`, `.danger` or `.ghost`                                          | Default is the secondary style (raised surface, hairline). `button.ghost` is borderless and muted, unlike `.btn.ghost`. Disabled is 45% opacity; in the dock, buttons are **disabled, not hidden** (ADR 0111 §1).                                                                                                                                                                                                                                                                    |
| A form field                                                                              | the bare element: `input` of type text, password, number, date or time, `textarea`, `select`      | `app.css` styles them globally: `--surface-sunken`, a `--border-strong` hairline, `--radius`, and the `--accent` focus ring. Label every one with a `<label for>`; group radios in a `fieldset` with a `legend` (the Schedule a table form, ADR 0215).                                                                                                                                                                                                                               |
| A text link with intent ("See the roadmap →")                                             | `.link-arrow`                                                                                     | Accent-strong, the arrow nudges 2px on hover.                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| A content block on a site page                                                            | `.card` inside the frame                                                                          | `--surface`, hairline, `--radius-lg`, 22px padding; scoped by `:where(.site-page)` so the table's own `.card` is untouched.                                                                                                                                                                                                                                                                                                                                                          |
| A deck in the library                                                                     | `decks/DeckCard.svelte`                                                                           | The commander's art leads. Update deck and Coverage report are buttons; everything else (stats, printings, sideboard, rename, delete) is in the card's ⋯ menu, which takes arrow keys, Home, End and Escape. Put a new deck action in the menu.                                                                                                                                                                                                                                      |
| A small status label                                                                      | `.tag` (+ `.tag-connected`, `-disconnected`, `-connecting`)                                       | Mono, uppercase, pill. Pages also have local `.chip` styles in the same shape (Lobby, About, Join); reuse the pattern, keep it mono.                                                                                                                                                                                                                                                                                                                                                 |
| An icon                                                                                   | `Icon.svelte` with a name from [`lib/icons.ts`](client/src/lib/icons.ts)                          | One stroke set: 24-unit grid, 1.75 stroke, round caps, `currentColor`. Decorative by default; pass `label` when the icon is a control's only content. Add a glyph to `icons.ts` rather than using an emoji or a new icon font.                                                                                                                                                                                                                                                       |
| The brand                                                                                 | `Wordmark.svelte` (`bar`, `header`, `hero`)                                                       | The mark's Cs are `--accent` and its diamond `--fg`, so it follows the skin. Keep `client/public/icons` in step (`client/tools/gen-icons.sh`).                                                                                                                                                                                                                                                                                                                                       |
| A full-screen dialog not about the turn (settings, bug report, deck import, zone browser) | `.prompt-backdrop` + `.prompt-modal`, and mount `<ModalLayer />` inside its `{#if}`               | Scrim with 8px blur, z 200, max 760px, `--radius-xl`, `--shadow-lg`. Body family: `.prompt-title`, `.prompt-src`, `.prompt-hint`, `.prompt-options` / `.prompt-opt`, `.prompt-count`, `.prompt-foot`.                                                                                                                                                                                                                                                                                |
| Anything the game asks during play                                                        | An action-dock request: inline, or a `DockSheet` that grows up from the dock                      | **Never a centred modal** (ADR 0111 §2–3). The dock owns Enter / Escape; its primary sits in the corner. Register `<ModalLayer kind="sheet" />`.                                                                                                                                                                                                                                                                                                                                     |
| A deck's colour identity                                                                  | `IdentityPips.svelte`                                                                             | The mana symbols, {W} {U} {B} {R} {G} in WUBRG order, drawn by `board/ManaSymbol.svelte` as a cost is; {C} for a deck known to be colourless (`colorless`), nothing when unknown. One image with one name ("colour identity: white, blue"). A seat tile's status row and the deck picker's tiles (ADR 0212, #4847).                                                                                                                                                                  |
| Choosing a deck to sit down with                                                          | `DeckPicker.svelte` (tiles: `DeckGrid.svelte`)                                                    | The one deck picker (ADR 0212 §3): My decks, Pre-built and Paste a list as tabs, each grid a radio group of commander-art tiles that load their art only as they scroll into view (`lib/inView.ts`). It sends nothing until its caller commits: the lobby card's footer primary, or its own button in the table's deck dialog. The Add bot picker (`BotPicker.svelte`) reuses the grid.                                                                                              |
| A short list of actions from a button                                                     | `ContextMenu.svelte` with `align="end"` under the button                                          | Items may carry an icon, a line that says what each does, and a `group` heading (the lobby card's Invite menu, ADR 0212 §4). The same arrow keys, Escape and focus return as the right-click menu.                                                                                                                                                                                                                                                                                   |
| A first-use tip                                                                           | a `*.hint.ts` beside the feature, drawn by `HintLayer` / `TipCard`                                | Card plus ring, no scrim, never over the dock, a decision or an open dialog (ADR 0125 §3.5–3.6).                                                                                                                                                                                                                                                                                                                                                                                     |
| A keyboard hint                                                                           | `.kbd`                                                                                            | Mono key cap. Dock buttons also carry `aria-keyshortcuts`.                                                                                                                                                                                                                                                                                                                                                                                                                           |
| An AI seat                                                                                | the bot chip (dashed, seat-tinted, robot glyph) or `AgentChip.svelte` (solid violet, spark glyph) | Never swap their looks (ADR 0122 §7).                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| Not production                                                                            | `EnvBadge.svelte`                                                                                 | Not dismissible, click-through.                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| A keyword's atmosphere on a battlefield card                                              | the flourishes in `board/Card.svelte` (`lib/keywordFlourishes.ts`)                                | Flying lifts and sways, reach draws a bow, deathtouch has a dark inner edge, first and double strike carry one or two blades, lifelink glows blood red. They are decoration, not signals: the chip row is the fact, and the signal colours keep their meanings. They read effective keywords, sit under every badge and ring, and use `translate`, `rotate` and the resting `box-shadow` only. Reduced motion stops the sway and leaves the rest; Settings → Display turns them off. |

Before writing new CSS for a site page, check `app.css`'s shared primitives
(ADR 0156 §3 item 2): a page keeps its own CSS only for what is truly its own.

## 7. Copy and labels

- **Sentence case** for titles, headings, buttons and menu items ("Keep hand",
  "Try a practice game", "Sign in with Discord"). Not title case.
- **Accessible names are lower case** ("your hand", "turn and phase
  indicator") and, where tests, hints or the tutorial use them, are contract
  labels.
- **Render registered labels from [`lib/labels.ts`](client/src/lib/labels.ts)
  as `L.<key>`, never as a literal** (ADR 0125 §2; `labels.test.ts` enforces
  it). Renaming one is an edit to the registry plus the e2e specs and any
  `*.hint.ts` in the same PR. The generated list is
  [docs/labels.md](docs/labels.md).
- Name controls by their visible text. A button says what it does ("Copy
  invite", "Discard"), not "OK" or "Continue".
- Hint copy: a title of at most 32 characters, a body of at most 140, second
  person, present tense, no engine vocabulary, no rules teaching (ADR 0125 §3.4).
- Use the typographic ellipsis (`…`) and real quotes. Loading states end in `…`.
- The short name is **C2**; the full name is _cmd & ctrl_ (AGENTS.md §1).

## 8. Accessibility floor

Every PR that touches UI meets this:

- **Visible focus on every interactive element.** Buttons and `.btn` get a 2px
  `--accent-strong` outline at 2px offset on `:focus-visible`; inputs get an
  `--accent` border and a 3px `--accent-soft` ring. Links get the browser's ring
  unless their component styles one. A board card's is the button's, at 4px, outside
  the ring its state draws (target, pick, selection, attack, block), so both read;
  it stands in for the ready ring. Never remove an outline without a replacement. The
  `accessibility.alwaysShowFocus` setting forces outlines on `:focus` too.
- **Contrast.** Body text is `--fg` or `--fg-muted` on a surface (both
  5.6:1 or better in every picker skin). `--fg-dim` is never for words (section 2). Text on
  an accent fill is `--accent-fg`. Check a new colour pair under High contrast.
- **Small words are never faded.** No `opacity` on a word to make it quieter (a
  disabled control may fade): use `--fg-muted`, or its own accent at full strength. A counter pip's letters are black
  or white, whichever reads on its colour (`pipInk`). `smallTextContrast.test.ts`
  checks the table's small words in every picker skin.
- **Not colour alone.** Every signal also has a shape, an outline, a word or a
  position (ADR 0105 §7). Seat colours are paired with names.
- **Reduced motion** as in §4.
- **Forced colours** (Windows high contrast). The browser drops backgrounds,
  gradients and shadows, so a state drawn with only those vanishes. Chosen
  (`aria-pressed`, `aria-selected`, `aria-checked`, `aria-current`) and focus are
  drawn for every control by one block in `app.css`: set the ARIA attribute and
  the mark comes with it. At the table each state has its own line: attacking
  double, blocking dotted, a legal target dashed, picked solid. A new state drawn
  by colour or shadow needs a line in `@media (forced-colors: active)`, in system
  colours. Never set words on a `Highlight` fill: the browser plates text and
  they disappear.
- **Semantics.** `<button>` for actions, `<a>` for navigation, labels on form
  controls, `aria-label` on icon-only controls. A dialog is a `role="dialog"`
  with a name; a dock request is a non-modal dialog (ADR 0111 §2). Announce
  changes through the app's polite live region, once, not per frame.
- **Keyboard.** Every dock button keeps its shortcut, shows it in its tooltip
  and carries `aria-keyshortcuts` (ADR 0111 §1); shortcuts are listed in the
  `?` overlay. A hint never takes focus or swallows a key.

## 9. App screens and public pages

**The table, Tables (lobby), Decks, Catalog, Settings and Admin are app
screens.** Dense, quiet, predictable: tokens as given, the 12–15px working
sizes, controls in fixed places, smart defaults with the manual fallback one
menu away. Nothing animates for its own sake.

**The front door may go further.** The front page (`#/`), the gate page
(`#/request-access`), Roadmap, About and Guide address visitors who have not
sat down yet. They may use the display face at hero size, more space
and a wider measure for the pitch. The front page has one picture: a
screenshot of a real table (`FrontPage.svelte`), wide enough to read. Retake it
whenever the board's look changes (`tests-e2e/front-shot`). They still use the same tokens, the same
`.btn` and `.card` primitives, sentence case, and the same accessibility floor.
They are not a separate brand.

**Imagery.** C2 has no photographs and no illustrations. Card images come from
Scryfall, and only where cards are the subject: the table, Decks, and the
Catalog (public by rule, since card data is never gated, [PLAN.md](PLAN.md) §3
and [ADR 0042](docs/decisions/0042-card-catalog-page.md)'s amendment). **The
front-door pages carry no card art but the front page's screenshot of a table**
(owner decision, 2026-12-23), which shows the board as it is, artist credits
included; the Roadmap publishes card names and
caveats only, never art or oracle text
([ADR 0092](docs/decisions/0092-public-roadmap-and-site-portal.md) decision 1,
held by a test). Where an art crop is the main view of a card, print the artist
credit (`lib/artistCredit.svelte.ts`, #2982). A playmat is drawn under a scrim
of `--bg` at the owner's wash (30–90%, default 58%) so cards keep their
contrast (ADR 0128 §8, §10). Never generate card art or card text.

## 10. Known gaps and inconsistencies

- `app.css` and `lib/icons.ts` point at a "docs/design foundations sheet" that
  is not in the repo. This file is that sheet now.
- `.card.picked` and `.card.blocking` in `board/Card.svelte` use hex near
  `--pick` and `--block` (`#ffe69a`, `#9ec7ff`) instead of the tokens. The
  tokens are canonical.
- The Classic skin's accent equals `--priority` (`#d9b45c`), so chrome and the
  turn signal share a hue there, though the comment says a skin retunes a
  signal when its accent collides.
- The stack's top-item arrow is `var(--gold)` (`lib/stackArrows.ts`), which is
  the accent alias, though ADR 0119 calls it gold; and the Decks coverage ring
  (`decks/CoverageRing.svelte`) draws its amber with `--priority`. Neither is
  the turn signal; don't copy them.
- `--gold*`, `--bg-1..3` and literal radii (6, 10, 14px) are older names and
  values still in use; don't add more.
- The global `h2` is a small mono uppercase label, not a heading size, because
  the table's panels use it so. Inside `.site-page` it is a real heading;
  `.prompt-title` and others override it locally.
- `accessibility.colorblindPalette` swaps `--ready` only; the seat palette does
  not read it yet (`lib/rootSettings.ts`).
- There are no tokens for spacing, type sizes or durations; §3 and §4 describe
  the working values.

## 11. Do and don't

Do:

- Use `app.css` tokens and `color-mix` from them; check the result in War room,
  Classic and High contrast.
- Put every site page in `Page.svelte` and build it from `.btn`, `.card`,
  `.link-arrow` and `.tag`.
- Keep one primary action per surface, and in the dock keep it in the corner.
- Use `--priority` for turn and priority, `--accent` for chrome, and the signal
  tokens only for what they mean.
- Render contract labels from `labels.ts`; write sentence case.
- Use mono for counts and labels, with tabular numbers.
- Give every control a visible focus state and every icon-only control a name.
- Design at 820px and up, and look at 1440px too.

Don't:

- Hard-code a hex for chrome, a seat hue, or an accent shade.
- Use a game-signal colour for decoration, or the accent to mean "your turn".
- Open a centred modal for something the game asks during play.
- Add a phone-width table layout, a phone layout for an app screen, or a new page breakpoint.
- Put card art on the front-door pages, beyond the front page's table
  screenshot, or anything from Scryfall behind a
  sign-in.
- Use emoji, gradients or glows on controls, glass panels, decorative stripes
  and shapes, or mana colours as ornament.
- Add motion that ignores `data-reduce-motion` or `prefers-reduced-motion`.
- Hide a dock control that cannot be pressed; disable it.
