# AI bot seats (S31)

A bot is a seat at the table with no browser attached. A goroutine on
the server watches the room, asks a policy which of its legal moves to
make, and dispatches it down exactly the path a WebSocket client's
action takes — so a bot's move is one `seq`, one snapshot and one replay
line, the same as yours. Its undo entry is a barrier: nobody, the admin
included, can take a bot's move back or undo past it
([ADR 0194](decisions/0194-snapshot-only-what-someone-can-undo.md)). An
improvisation (below) is the exception, and anyone can undo it.

This page is the player-facing guide: how to add one, what the tiers
and decks are, and what a bot will and will not do. The architecture,
and the reasoning behind every decision below, is in
[ADR 0033 — AI bot seat](decisions/0033-ai-bot-seat.md); the eval loop
and decision harness that measure and tune the model tiers — decision
logs, the position suite and the bot-vs-bot arena — are in
[ADR 0052](decisions/0052-bot-decision-harness-and-eval.md). The HTTP
surface is specified in [docs/lobby.md](lobby.md); the chat and view
fields are in [docs/protocol.md](protocol.md).

A seat you run yourself, played by an AI agent through MCP rather than
by the server, is a different thing: see [docs/mcp-seat.md](mcp-seat.md).

> **What is actually wired today.** All four tiers and all four
> curated decks are reachable from the lobby. `random` and `heuristic`
> need nothing but the binary; `assisted` and `strong` call a model,
> and a server with no model endpoint configured reports them
> unavailable — with a reason the picker shows — rather than offering
> a seat that would play the heuristic under a model tier's name. See
> [the model endpoint](#the-model-endpoint) for the one environment
> variable that turns them on.
>
> **Improvisation is live on the model tiers.** An `assisted` or
> `strong` bot that casts a card the rules engine cannot run will
> apply the card's text **by hand**, announce it in chat, and leave it
> undoable by any player for free — see
> [below](#improvisation-and-why-an-undo-is-free) for exactly when,
> and for the one environment variable that turns it off. `random` and
> `heuristic` never improvise: neither has a model, and reading a
> card's oracle text is the whole job.

---

## Adding a bot

**Any player already seated at an unstarted table can add one** — this
is not an admin chore. Admins can too, and a spectator cannot: a
spectator's session carries the game ID but not a seat, and the
request is refused with a 403.

In the lobby, an open seat grows an **add bot** control. It opens a
small picker with two dropdowns — tier and deck — and the seat appears
immediately, filled, with a **BOT** chip. A bot seat carries a real
deck, so it satisfies the "every seat has uploaded a deck" gate and
**Start** lights up exactly as if a human had joined and uploaded.

Removing one is the same control in reverse, on the bot's seat, and
works only while the game is unstarted. Removing a bot closes the gap
in seat numbering, which is why the API keys the delete on the seat's
**player UUID** rather than its index — an index is a value the client
would have to re-read between reading it and using it.

### Seat arithmetic

**Bots take real seats.** The table holds four, so a seated human can
add **at most three**. There is no way for a player to make a
four-bot table: making one would require a fourth bot in the seat the
requesting human is sitting in.

A four-bot table is reachable only through the admin path (`POST
/games` is already admin-only, so an admin can create a table and fill
all four seats). That is deliberate — the all-bot table is the
engine's fuzz harness, not a player flow.

One human plus one bot is a legal game (`MinPlayers` is 2) and is the
solo-practice case.

### Under the hood

| | |
|---|---|
| `GET /bot/options` | What the picker renders from: the tier list and the deck catalog. Game-independent, so the client fetches it once. |
| `POST /games/{id}/seats/bot` | `{tier, deck}` — or `{tier, format, source}` to paste a decklist instead of naming a curated one. 201 with the updated game. |
| `DELETE /games/{id}/seats/bot/{player_id}` | While unstarted. 200 with the updated game. |

The deck travels exactly as it does for a human's upload: the same
`ParseText` → `Resolve` → `Validate` pipeline, the same 422 violation
shape. A bot cannot be seated with a deck you could not have uploaded
yourself, and a curated deck that rots — a renamed card, a new ban —
fails loudly at the same place a human's would rather than silently
seating a broken library.

Full request and response shapes, and every error code, are in
[docs/lobby.md](lobby.md#get-botoptions-s31).

### Lifecycle

`Start` launches one runner goroutine per bot seat. A runner exits on
its own the moment the game leaves the active state, so the end of a
game needs no explicit stop. Deleting a game and shutting the server
down both cancel the runners and wait for them. When the admin undoes
past the end of a game (ADR 0057) the lobby starts the bots and
stand-ins of that table again (`lobby/reopen.go`), unless it is archived.

`Start` **subscribes the seat to the room before it returns**, on the
caller's goroutine rather than on the runner's. That is what makes
"the bot is seated" a fact you can order other things against: nobody
schedules the runner goroutine, so a subscription taken inside it left
a window — as wide as a loaded machine cares to make it — in which a
commit reached every other seat at the table and not this one. The
runner would still see the *effect* of that commit, because its first
look is at the live game rather than at a payload; what it lost was the
WAKE. A seat that wants nothing from a window parks until the next
commit, so a commit that landed in the window is one it would never be
woken for, and the last bot seated at a busy table could sit out the
rest of the game (#938).

**A bot survives a deploy.** `is_bot`, `bot_tier` and `bot_deck` ride
both the engine snapshot and the persisted lobby metadata, and the
lobby's restore path relaunches a runner for every bot seat in a game
that came back active.

---

## The four tiers

> **The model tiers are not the stronger ones yet.** Until an arena run shows
> `assisted` or `strong` at or above the heuristic, the picker labels both
> "(experimental)" with their measured result, and `heuristic` is the
> default (#3341). Tier names run weakest-first in the picker's order, not
> in strength. Drop the label from `tierCatalog` in
> `server/internal/aiseat/tier.go` when a measurement justifies it.

The tier is the difficulty slider, set per bot at add time and shown
on the seat's chip. All four names are declared by the API from the
first release so the wire shape never changes as policies land.

| Tier | Plays | `MaxThink` | Needs |
|---|---|---|---|
| `random` | Picks uniformly among its legal moves. | 2s | nothing |
| `heuristic` | Scores the board and plays the best move it can see. Free and deterministic. | 2s | nothing |
| `assisted` | The heuristic, with a model consulted on the close calls. **Experimental**: it lost 58 of 60 games to the heuristic (#3059), so the client defaults to `heuristic` and the picker labels it so. | 2s | a model endpoint |
| `strong` | A model on every window that survives the rules filter, over a wider candidate list. **Experimental and never measured**; it may play worse than the heuristic. | **5s** | a model endpoint |

`MinThink` is 700ms for every tier: a fast decision is held so the
table does not feel precognitive. A seat whose only legal move is to pass has no decision to hide, so it
passes without the hold (#2898). One that chooses to do nothing while the stack is empty and
no creature is attacking waits at most 250ms, as long as a person is still in the game (#8944). A pass during an attack keeps the hold, so the strike stays on screen
(ADR 0134), and the stack hold below still applies. `MaxThink` is a hard deadline, not a
target — on expiry the runner takes the fallback answer and logs the
miss. **The table never waits on a model.**

**The table's own pace setting overrides both, per decision.** ADR
0075's host controls add a `bot_pace` table setting —
`fast` / `normal` / `slow` — and the runner re-reads it before every
single decision a bot makes, not once when the seat was added, so a
host changing it mid-game is live on the bot's very next move:

| Table pace | `MinThink` | `MaxThink` | Stack hold |
|---|---|---|---|
| `fast` | 0 | 2s | 0 |
| `normal` (default) | 700ms | 2s | 2s |
| `slow` | 2s | 8s | 3s |

The **stack hold** ([ADR 0119](decisions/0119-a-stack-you-can-follow.md)
§2) is how long another seat's spell or ability must have been on top
of the stack before the bot passes on it, so the people at the table
can read it. It is measured from the commit at which the bot first saw
the item, and it overlaps `MinThink` rather than adding to it. Since
[ADR 0143](decisions/0143-gameplay-settings-overhaul.md) §2.6 the
people at the table hold for the same time: the host's control is
called **Table pace** in the client, and each person's auto-pass reads
its hold from this same setting (`client/src/lib/stackHold.ts`
`STACK_HOLD_BY_PACE`, which a client test pins to `botPacePresets`). A bot
passes on its own item at once (CR 117.3c), and if the top of the stack
changes while it waits it decides again. Every seat measures from about
the same moment, so a table of bots holds once, not once per seat. A
seat built with a hand-made `Config` (tests) or stepped in lockstep
(`boteval arena --lockstep`) never holds.

`strong`'s longer 5s deadline is never shortened by the table pace —
a `fast` table still gives a model-backed seat its full budget, and
`MaxThink` is always the larger of the table's preset and the tier's
own deadline. Only `slow` (8s) lengthens it further. A game whose
settings were never given a pace (an old snapshot, or a raw `Game`
built outside the normal lobby path) behaves exactly as before this
setting existed.

Those `MaxThink` figures are sized for a hosted model. A model running
on your own hardware is usually slower than either, so the deadline is
a deployment setting (`CMDCTRL_BOT_MAX_THINK`) and defaults to **20s**
when a local endpoint is configured. Getting this wrong is quiet
rather than loud: a model that never answers in time means the
heuristic plays every window while the chip still says `assisted`. The
server logs `bot model call TIMED OUT` per window when that is
happening, and the funnel counts it separately from an outage.

**`random` is not a joke tier.** A four-`random` table playing
unattended is the cheapest rules-engine fuzzer this project will ever
get. Its first hour of unattended play found four engine bugs, two of
which had been wrong in every human game for months. It is not an
opponent; it is a warm body.

**`heuristic` is the safety net under everything above it.** It is the
fallback whenever a model call times out, errors, or returns an
unusable answer, which is why it had to be built before the model
tiers and why it must stand alone.

### What a bot gives up

**A prompt that asks a bot to name cards in its own hand is scored by
what the answer KEEPS**, so the bot pitches the cards it values least
rather than the first ones it happens to be holding. Every effect
discard arrives as that one prompt — Mind Rot's forced two, a loot's
discard after the draw, a rummage's before it — and the valuation is
the same one the cleanup-step discard to hand size uses, so "the worst
card in hand" means one thing wherever a bot has to give a card up.
Keeping is never worth less than nothing, so a prompt that says "up
to" is answered with as few cards as it will accept.

The rule is about giving cards up, and it reads every hand prompt that
way: asked to name a card from hand for something *good* — "you may
put a land from your hand onto the battlefield" — a bot names its
worst one, or, where the prompt allows it, declines.

**A prompt that asks a bot to name cards in its own library is scored
by what the answer TAKES (#1831)** — the opposite sign. Every such
prompt is a look at the top of the library that moves the named cards
somewhere the bot wants them: into its hand (Horn of the Mark, Explore
the Vastlands), onto the battlefield, or under a hideaway land. So the
bot takes the most valuable card it may, by the same valuation the
library search uses; "any number" takes them all, and a "you may" is
never declined while there is a card to take. Which sets are legal
(Explore the Vastlands' "a land and/or an instant or sorcery") is the
enumerator's business, so the bot only ranks the answers it is offered.

A prompt over anything else (the battlefield, a graveyard, an
opponent's hand or library) carries nothing on the wire that says what
naming a card costs, so the bot takes the first answer offered.

**Banding ([ADR 0224](decisions/0224-banding.md) §6, #5723).** The bot
never forms a band. It blocks a creature in a band (`attack_band` on the
view) only when it is otherwise dead this combat, and then counts the
damage the block stops from the whole band, since blocking one member
blocks them all (`aiseat/heuristic/banding.go`). A damage division that
banding hands it (`damage_assignment.banding`, CR 702.22j-k) is answered
with the enumerator's first split, which for such a prompt is the one
that loses it the least (`legal.CanonicalDamageSplit`).

### Automatic answers are for people (ADR 0127)

A person can tell the server to answer a repeated prompt for them —
"never pay for Rhystic Study", "always draw two off Consecrated Sphinx"
([ADR 0127](decisions/0127-answering-repeated-prompts-for-you.md),
`set_auto_answers`). Bots do not use it. A bot answers its own prompts
through the enumerator, as it always has: the enumerator never offers
`set_auto_answers`, the server refuses rules for a bot seat, and the room
checks that a seat is human before it answers anything for it. A
person's automatic answer reaches a bot as an ordinary state change and
an `auto_answer` log line.

The same holds for a remembered trigger order ("use this order again",
#3016, ADR 0018's eighth amendment). A bot orders its triggers from the
heuristic at no cost, so it is never offered the `remember: true` answer
and never sends `forget_trigger_order`; the server ignores `remember`
from a bot seat, which therefore never has a memory. An agent seat (MCP)
is offered one extra move on a keyed trigger-order prompt, "…, and use
this order again", since it pays for every prompt in tokens.

[What a bot answers when somebody else's card asks (#796 / #568 / #929)](bot/796-what-a-bot-answers-when-somebody-elses-card-asks.md) is its own page.

### An unavailable tier is refused, not downgraded

Every declared tier is listed by `GET /bot/options`, including the
ones no policy is wired for, each carrying an `available` flag. The
picker greys out the unavailable ones; asking for one anyway is a
**422**, deliberately, and never a silent downgrade to `random`.

A bot whose chip says "strong" and which plays at random is worse than
no bot at all, because you would tune your play against a label that
is lying to you.

### The model endpoint

`assisted` and `strong` need one, and either of two kinds will do. The
server picks the local one when both are set.

| Variable | What it is |
|---|---|
| `CMDCTRL_OPENAI_ENDPOINT` | An OpenAI-compatible `/v1/chat/completions` server — Ollama, LM Studio, llama.cpp's server, vLLM. A URL (`http://192.168.1.18:11434` for a box on the LAN), or `1` for a stock Ollama on this machine. |
| `CMDCTRL_OPENAI_API_KEY` | Optional; most local servers want no key at all. |
| `CMDCTRL_OPENAI_SEND_THINK` | `0` stops the client sending the two thinking-off fields below. Only for a server that rejects one of them — see below. |
| `CMDCTRL_BOT_MODEL` | The model id to ask for. **Required for a local endpoint** — it is the name your server serves, e.g. what you `ollama pull`ed. |
| `CMDCTRL_BOT_FRONTIER_MODEL` | The model for escalated windows. Defaults to `CMDCTRL_BOT_MODEL`; one model in both slots is a supported configuration, and escalation then changes how a window is asked, not which model answers it (see [Known limitations](bot/known-limitations.md)). |
| `CMDCTRL_BOT_MAX_THINK` | The model tiers' hard deadline, as a Go duration. Defaults to 20s with a local endpoint. |
| `CMDCTRL_BOT_THINK` | `1` lets the model think before it picks a move. An experiment, off by default — see [Letting the model think](#letting-the-model-think-2196). |
| `CMDCTRL_BOT_MAX_TOKENS` | The decision calls' reply budget in tokens. Unset keeps 128 routine / 256 frontier, or 8000 with `CMDCTRL_BOT_THINK` on. |
| `CMDCTRL_BOT_TEMPERATURE` | The decision calls' sampling temperature on a local endpoint, `0` to `2`. Unset sends none, so the server's own default applies. Its effect on play has not been measured. `boteval probe`, `suite run` and `arena` take it as `--temperature`. |
| `CMDCTRL_BOT_CONTEXT_TOKENS` | A local model server's context size in tokens. Set, a decision prompt estimated not to fit drops the opponents' graveyards, then the decklist. Unset or `0`, the default, never shrinks a prompt. Its effect on play has not been measured. |
| `CMDCTRL_BOT_IMPROVISE` | `0` turns [improvisation](#improvisation-and-why-an-undo-is-free) off. On by default for the model tiers. |
| `CMDCTRL_ANTHROPIC_API_KEY` | The hosted alternative. `CMDCTRL_ANTHROPIC_ENDPOINT` overrides the URL. Subject to the spend caps below. |
| `CMDCTRL_BOT_MODEL_DAILY_TOKENS` | Cap on hosted-model tokens per UTC day. Default `1000000`; `0` turns it off. |
| `CMDCTRL_BOT_MODEL_MONTHLY_TOKENS` | Cap on hosted-model tokens per UTC month. Default `10000000`; `0` turns it off. |

**On an Ollama host, raise the context length.** Set
`OLLAMA_CONTEXT_LENGTH=8192` or more in the environment of the Ollama
server itself (not this one), or `num_ctx` in a Modelfile, and restart
Ollama. A decision prompt is about 5,000 to 7,000 tokens, and Ollama's
stock context on a 16 GB card is 4,096. Ollama drops the front of a
prompt that does not fit and reports no error, so the instructions go
first and the bot plays on without them. This server cannot set it: the
`/v1/chat/completions` endpoint has no field for it. Thinking needs more,
because the reply is written into the same context: add
`CMDCTRL_BOT_MAX_TOKENS` to the size of the prompt.

- **Check it** with `boteval probe`, which reads the loaded model's
  context from Ollama and says whether the prompt fitted. While a bot
  plays, watch the log for `bot prompt may have been cut short`.
- **If you cannot raise it**, set `CMDCTRL_BOT_CONTEXT_TOKENS` to the
  context the server does have. The bot then chooses what to leave out.
  Its token estimate runs high, so it can drop material from a prompt
  that would just have fitted: raise the context first.

### Spend caps, the kill switch, and what is never charged for (#2980)

A hosted model costs the operator money, so the server bounds it
([ADR 0033](decisions/0033-ai-bot-seat.md), amendment 2026-10-12).

- **What the server does with a key.** With `CMDCTRL_ANTHROPIC_API_KEY`
  (or `ANTHROPIC_API_KEY`) set, `assisted` and `strong` call the hosted
  model while under the caps. With neither key nor
  `CMDCTRL_OPENAI_ENDPOINT`, they are `available:false` in
  `GET /bot/options` and a request to seat one is a 422. Both unset is a
  supported server, not a broken one. The code cannot see production's
  environment: whoever runs the server confirms which of these it is.
- **Daily and monthly caps**, counted in *weighted* tokens from the API's
  `usage` fields (input, output, cache reads and cache writes), per UTC
  day and UTC month. Each class is multiplied by the answering model's
  list price per million tokens, so a weighted token is a micro-dollar
  and the caps read as dollars: **on by default** at 5,000,000 a day
  (about $5) and 50,000,000 a month (about $50);
  `CMDCTRL_BOT_MODEL_DAILY_TOKENS` and `CMDCTRL_BOT_MODEL_MONTHLY_TOKENS`
  change them, and `0` turns a cap off. The default prices are Haiku
  1 / 5 / 0.10 / 1.25, Sonnet 3 / 15 / 0.30 / 3.75 and Opus
  5 / 25 / 0.50 / 6.25 dollars per million (input / output / cache read /
  cache write), matched by the model id; a model the table does not know
  is priced as Opus, so an unlisted model stops the cap early rather than
  late. `CMDCTRL_BOT_MODEL_PRICES` overrides or extends the table. It is
  a weight, not an invoice: list prices move, so refresh the table. The
  metric and endpoint names still say "tokens"
  ([ADR 0184](decisions/0184-weighted-model-budget-and-a-share-per-table.md)).
- **A share for each table.** One table may use `25`% of the daily cap
  (`CMDCTRL_BOT_MODEL_TABLE_SHARE_PERCENT`; `0` or `100` is off). Past
  it, that table's model seats play the heuristic until 00:00 UTC, as
  over a cap, and every other table still seats and runs model bots; the
  picker stays open and `GET /admin/bot/model` shows `tables_at_share`.
  The per-table counts are in memory, so a restart gives a table a fresh
  share; the persisted pool still bounds the sum. **Own-key seats**
  ([ADR 0182](decisions/0182-your-own-model-key-for-ai-seats.md)) spend
  their owner's key, so they are in neither the pool nor a table's share. They do not apply to a
  self-hosted `CMDCTRL_OPENAI_ENDPOINT` model, which has no bill. The
  counters live in the database and survive a restart.
- **Over a cap**, the model tiers behave as they do with no key: a seat
  already at a table keeps playing on the rules filter and the heuristic,
  the picker greys the tiers out with a reason, and `GET /bot/options`
  carries a `model_note` saying the budget is used up and when it resets
  (00:00 UTC).
- **The kill switch.** An admin turns every model call off without a
  redeploy with `PUT /admin/bot/model {"enabled": false}` and reads the
  counters with `GET /admin/bot/model`
  ([lobby.md](lobby.md#get-and-put-adminbotmodel-admin-only)). It
  survives a restart. Turning it back on does not lift a cap.
- **No tier is ever paywalled.** All four tiers are free to every player
  on a server that offers them. A cap protects the operator's bill; it is
  not a product boundary, and nothing in the code checks for payment or
  entitlement.

**Thinking is turned off on the local transport, and that is a
deadline decision.** Several strong local models — qwen3 among them —
ship hybrid thinking on by default, and a thinking model inside a
2-to-20 second budget spends the budget on thinking tokens and answers
nothing. Turning it off was measured, against a real host (Ollama
0.34.0, `qwen3:14b`), to need two fields, not one: `think: false`
alone is IGNORED by `POST /v1/chat/completions` — the model kept
thinking, the reply came back empty, and every call scored as a
malformed reply, with the seat quietly playing the heuristic under the
`assisted` label. `reasoning_effort: "none"` is the field that
endpoint actually honours, so the server now sends both — `think:
false` for a server that honours it, `reasoning_effort: "none"` for
one that (like Ollama's) does not. `CMDCTRL_OPENAI_SEND_THINK=0` stops
both fields being sent, for a server that rejects one of them — at the
cost of getting the behaviour above back.

### Your own model key (ADR 0182)

A signed-in player can run the `assisted` and `strong` bots **they** add on
their own model API key, on any server with a database and
`CMDCTRL_IDENTITY_KEY` set — whether or not the server has a model of its
own.

1. **Settings › AI opponents.** Pick a provider (Anthropic, OpenAI,
   OpenRouter, Groq, Together AI, Mistral, DeepSeek, or another
   OpenAI-compatible API by its https address), a model, and paste the key.
   Set your limits: games a day, and model calls per game. **Test key**
   makes one small call and says whether it worked.
2. **At a table**, open **Add bot** and tick **Run on my model key**. The
   tier list becomes `assisted` and `strong`; the model field starts at your
   key's model and can be changed for this seat. The seat is marked "own
   key" in the lobby.

The key is stored encrypted, never shown again (Settings shows the provider,
the model and the last four characters), never logged, and used only by bots
you add: there is no way to put a seat on somebody else's key. The calls go
to the provider you chose, on your account, and do not count against the
server's spend caps above.

If the provider refuses the key, says it is out of quota or does not know the
model, or one of your limits is reached, the bot keeps playing on the
built-in heuristic for the rest of the game, says so once in chat, and the
reason is shown under the key in Settings. A rate limit or a slow answer
only costs that one move. A custom address is held to the same guard as
every request on a key: https only, a public address checked when the
connection is made, no redirects, a short timeout and a size cap on the
reply. See [ADR 0182](decisions/0182-your-own-model-key-for-ai-seats.md).

### Letting the model think (#2196)

`CMDCTRL_BOT_THINK=1` (or `--think` on `boteval probe`, `suite run`
and `arena`) turns thinking back ON for the decision calls, as an
experiment. It is off by default and nothing about a default
deployment changes. With it on:

- the client stops sending `think: false` and `reasoning_effort:
  "none"`, and sends `think: true`;
- the reply budget rises from 128 / 256 tokens to
  `CMDCTRL_BOT_MAX_TOKENS` (`--max-tokens`), 8000 when unset, because
  the model writes its thinking out of the same budget;
- the deadline, when `CMDCTRL_BOT_MAX_THINK` (`--max-think`) is unset,
  is 120s rather than the local 20s. `CMDCTRL_BOT_MAX_THINK` still
  wins when it is set, and it can only widen a tier's deadline.

Measured on Ollama 0.35.1 with `qwen3.6:35b-a3b`: thinking works WITH
the `json_schema` constraint. The thinking arrives in
`message.reasoning`, unconstrained, and `content` is the
schema-constrained answer, written after it. The answer is read from
`content` only; the thinking is never parsed, and its length is
recorded (`Trace.ReasoningChars`, `Stats.ReasoningChars`, the suite's
`reasoning` line, the arena's note under the funnel table). A server
that sends the thinking inline as a leading `<think>…</think>` block
has that block moved out of the answer first.

The failure ADR 0052 §7 names is unchanged: **thinking that reaches
the token cap leaves `content` empty**, `finish_reason` is `length`,
and the window scores as malformed and plays the heuristic's move.
`boteval probe --think` says `THINKING: on, and it RAN OUT OF BUDGET`
when that happens. Raise `--max-tokens`, and the deadline with it: at
about 80 tokens a second on a 16 GB card, 8000 tokens of thinking is
about 100 seconds.

What it bought, measured 2026-10-04 on the 22-position suite with the
dump (`qwen3.6:35b-a3b`, Ollama 0.35.1, 16k context): agreement rose
from a mean of 54% over ten runs with thinking off (range 45–64%) to
62% at 4000 tokens / 60s and 70% at 8000 tokens / 120s (three runs
each, range 55–73% and 68–73%), and reject-hits fell from 8.7 a run to
6.0 and 5.7. The median model call went from about 1s to about 22s,
the median reply from 30 tokens to about 1,700, and 8000 tokens left
no reply cut off (4000 cut one). It is still worse than the heuristic
on mulligans: three of the six are missed on most thinking runs. And
it is too slow to play: one two-seat arena game against the heuristic
had not finished after 17 minutes. Use it to measure, not at a table.

**Probe the endpoint before you trust it.** `boteval probe` sends one
request in the funnel's exact shape and prints what came back: the
endpoint and model it dialled, the prompt's byte size and a rough
token estimate, `usage.prompt_tokens` and `completion_tokens`, the
server's prefix-cache hit count, `finish_reason`, whether the reply
text was empty, whether a `reasoning` field came back, the first 300
characters of the reply, the parsed index and copied label or the
parse error, whether the reply was constrained by a `json_schema`, the
move list it was shown with the answer marked, and the wall time. It
ends with a verdict line for each of the three failures that make a
model seat look like a heuristic seat: **truncation** (the server
counted far fewer prompt tokens than were sent, so it silently dropped
the front of the prompt — the primer and the instructions; when the
server's context size is known, from `--context N` or read from
Ollama's `/api/ps` after the call, a count under 90% of it is `ruled
out` and one that fills it is `likely`, and a reply that ignores the
format with a plausible count and no known context is only
`possible`), **thinking
not suppressed** (a `reasoning` field came back, or `finish_reason` was
`length` with nothing usable in `content`), and the **answer** — which
move the reply comes to, read exactly as a seat reads it, or `INDEX:
out of range` when it names a number that is not on the list and no
label that picks one out (#2196). It always exits 0: it is a
diagnostic, and "the endpoint is down" is a finding.

**A seat watches for truncation while it plays.** After every answered
decision call it compares the server's prompt token count with its own
estimate, and looks at the reply's shape. A count under 60% of the
estimate, or a reply that ignored the format with no thinking and no
budget cut-off to explain it, adds one to `Stats.PromptTruncations`, is
named in the trace as `prompt_truncation` (`count` or `format`), and logs
`bot prompt may have been cut short`, at most once per seat every ten
minutes. The move is played as usual. `format` is the weaker sign: a
model that read the instructions and ignored them looks the same, so
confirm it with `boteval probe`. `boteval arena` prints the count under
its funnel table when there is one. Seats on the Anthropic transport are not
watched: that API refuses a prompt that does not fit.

**The reply names its move twice, and on a local endpoint it cannot
name one that is not listed (#2196).** The model answers `{"index": n,
"move": "<that entry's text>", "why": "…"}`. On the OpenAI-compatible
transport the request carries `response_format: json_schema` with
`index` an enum of exactly the listed indices and `move` an enum of
their labels, so a server that applies the schema as a grammar (Ollama
does) cannot write a number past the end of the list — which was half
of qwen3.6:35b-a3b's replies on the probe's window before this. A
server that 400s on `response_format` is asked again without it, once,
and is not sent it again for the life of the process. Whatever the
transport, the funnel then resolves the reply against the list it
showed: the number when the label agrees or is absent; the label when
the number is off the list or names a different move and the label
names exactly one listed entry; the number again when the label names
none (or names two identical lines); and the heuristic's move when
neither names a move. Neither can select a move that was not shown.
How each used reply resolved is counted in `Stats.ByPick` and the
arena's `picks` column (`index`, `index-unlabelled`, `label-rescued`,
`label-corrected`, `label-mismatch`), next to `out-of-range` under
`fallbacks`.

**The picks land, and they are still worse than the heuristic's.**
Measured 2026-10-11 (#2196), `qwen3.6:35b-a3b` Q4_K_M on Ollama
0.35.1, 16k context, thinking off: on the probe's window the pre-fix
build named an unlisted move 4 times in 10 and the fixed build 0 in 10.
A 60-game two-seat arena (assisted against the heuristic, mirror
izzet-aggro, rotation on, seed 2026100401) made 3,199 model calls with
0 out-of-range replies and 0 timeouts (10 picks label-corrected, 6
replies malformed by a `why` cut off at the 128-token cap), and the
heuristic won 58 of 60: the model seat's win rate was 3.3%, 95% CI
0.9–11.4%. The model chose the heuristic's move on 35% of the windows
it decided. A third of the rest were a mana ability or an activation
where the heuristic passed or cast a spell, and the model seat missed
twice as many land drops in its turns 2–4 (19% against 10%).

The probe sends what the seat sends — the same `OpenAIClient`, so both
thinking-off fields go with it — which means **`THINKING: suppressed`
is the expected verdict now that `reasoning_effort` ships**. A probe
that still says "not suppressed" is telling you this server honours
neither field, and that tier will play the heuristic on every window.

Point it at a Scryfall dump. Without one the static block is the deck
NAME alone, about 1.5 KB, and the truncation verdict is then measuring
a prompt an order of magnitude smaller than the one a real seat sends.

```bash
make -C server build-boteval
CMDCTRL_BOT_MODEL=qwen3:14b \
  ./server/bin/boteval probe --endpoint http://192.168.1.18:11434 \
    --dump data/scryfall/default-cards.json
```

**Running without one is still a supported deployment.** The model
tiers are complete policies with no endpoint — they play the rules
filter plus the heuristic — which is what makes every model failure
cheap, and what the model-outage drill proves: kill the endpoint
mid-game and the table plays on to a winner without stalling. What a
server with no endpoint does NOT do is offer those tiers in the
picker, because a seat playing the heuristic under the `assisted`
label tells you something false about the game you are in. A seat
already at the table when an endpoint goes away keeps playing; a new
one cannot be seated at a tier this server cannot honour.

---

## How the heuristic prices a card

[ADR 0126](decisions/0126-bots-that-play-their-decks.md) (S66) rebuilt
this. Before it, every non-creature permanent was worth exactly what a
card in hand is worth (`Weights.Permanent` 1.20 against `Weights.Hand`
1.20), a small creature or a cheap spell was worth less, and the
heuristic never cast about a third of each curated deck: every mana
rock, every enchantment engine, the tutors, the loots and the
sacrifice outlets.

The heuristic still reads no oracle text ([ADR 0033
§3](decisions/0033-ai-bot-seat.md)). Every price below comes from a
field the seat's own view carries: `mana_abilities`, `ability_rows`,
`activated_abilities`, `additional_cost`, and the catalog-declared
`purpose` ([docs/protocol.md](protocol.md)).

The entries under this heading are files in [bot/](bot/README.md);
[bot/moved.md](bot/moved.md) lists the older ones in reading order.

## How the heuristic plans a turn

[ADR 0136](decisions/0136-planning-the-turns-mana.md) (S67,
[#2458](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2458)). The
prices above are for one move at a time. In its own main phase with an
empty stack, the heuristic also asks what the rest of this turn's mana
buys. So it casts the Signet before the two-drop, and it casts two
spells where one would leave mana unused. This section explains what
you see in its reasons and trace. The rules themselves are in the ADR,
and its [Measurements](decisions/0136-planning-the-turns-mana.md#measurements)
section has the arena numbers.

The entries under this heading are files in [bot/](bot/README.md);
[bot/moved.md](bot/moved.md) lists the older ones in reading order.

## The curated decks

Curated, not generated, and **every card in them is covered by a
build-failing test**: a card whose oracle ID has no registered effect
spec fails the build, with the back-face keys of double-faced cards
explicitly rejected so a card does not count as covered because its
back face registered. Without that test "curated" would rot the first
time a spec was refactored.

| ID | Name | Commander | Archetype |
|---|---|---|---|
| `mono-red-aggro` | Forge and Fury | Purphoros, God of the Forge | Aggro (R) — Goblins and tokens: every creature that enters is 2 damage to each opponent from Purphoros, and more from the pingers behind it. It was `izzet-aggro` (Raid and Ransack) until [#3071](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3071); the old ID still resolves to it |
| `simic-ramp` | Deep Roots | Tatyova, Benthic Druid | Ramp-stompy (UG) — landfall: extra land drops every turn, a card off each with Tatyova, and landfall payoffs that turn the lands into mana, tokens and threats |
| `esper-control` | The Long Answer | Y'shtola, Night's Blessed | Control (WUB) — big spells: every noncreature spell of mana value 3 or more drains each opponent, so the answers also win the game |
| `mono-black-aristocrats` | Body Count | Syr Konrad, the Grim | Aristocrats (B) — death triggers: sacrifice creatures for value, drain the table each time one dies, then reanimate the best of them |
| `mono-green-stompy` | Stampede | Goreclaw, Terror of Qal Sisma | Stompy (G) — ramp into oversized creatures a turn early; Goreclaw makes every big spell cheaper and every big attacker hit harder |
| `mono-white-weenie` | Strength in Numbers | Adeline, Resplendent Cathar | Weenie (W) — cheap white creatures and tokens; Adeline makes a Human every time you attack, and anthems turn the swarm lethal |
| `boros-voltron` | Armed and Dangerous | Aurelia, the Law Above | Voltron (RW) — twenty-one Equipment and four Auras on one big flier, protected by instant-speed answers |
| `wubrg-dragons` | Dragon Hoard | The Ur-Dragon | Tribal (WUBRG) — nineteen Dragons that The Ur-Dragon makes cheaper and turns into cards and free permanents. The one built-in deck with a companion: Jegantha, the Wellspring waits outside the game ([ADR 0172](decisions/0172-companion-a-card-outside-the-game.md) decision 8) |
| `mono-blue-artifacts` | Thopter Swarm | Sai, Master Thopterist | Artifacts (U) — cheap artifacts and mana rocks; every artifact spell is a flying Thopter from Sai, and spare Thopters become cards |
| `izzet-spellslinger` | Spell Echo | Veyran, Voice of Duality | Spellslinger (UR) — burn, card draw and counterspells behind creatures that reward each spell; Veyran makes every one of those rewards trigger twice |
| `orzhov-aristocrats` | Grave Dividends | Teysa Karlov | Aristocrats (WB) — tokens to sacrifice and drains on every death; Teysa makes each death trigger fire twice and gives the tokens lifelink |
| `gruul-counters` | Growing Pains | Grumgully, the Generous | Counters (RG) — +1/+1 counters: Grumgully and the counter doublers make every creature enter bigger, and the Hydras keep growing |

The decks are "upgraded precons" ([#2436](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2436)):
fetchlands and dual lands, but few tutors and little fast mana (Sol
Ring everywhere, Ancient Tomb only in mono-black), and each one
teaches the single mechanic in its row above.
Every non-basic card is graded `full` in the catalog, apart from any
minor caveats named in `internal/decks/full_test.go` (none since
[#3844](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3844) made
Path of Ancestry and Delighted Halfling, the last two, full), and that
test fails the build when a card falls below it. A saved table setup
names a deck by ID, so it seats the current list.

The three added by [#554](https://github.com/krakenhavoc/cmd_and_ctrl/issues/554)
(Stampede, Strength in Numbers, Armed and Dangerous) are held to a
stricter bar than the four above: every non-basic card in them is graded
`full`, with no entry on the minor-caveats list.

Dragon Hoard (`wubrg-dragons`, added for ADR 0172 decision 8) is held to
the same bar: all ninety non-basic cards, and Jegantha, are graded
`full`. It is the only deck whose commander is five-colour, which is
what lets it carry Jegantha as its companion: the companion must fit
the commander's colour identity. Jegantha's condition (no card in the
starting deck has more than one of the same mana symbol in its mana
cost) shaped the list, so there is no Wrath of God or Sun Titan in it.
`Deck.Companion` is written as a `Companion:` section by
`Deck.Decklist`, so the bot seat and a human picking the deck both seat
it through the same pipeline a pasted list runs, and the heuristic is
offered the `companion` special action like any seat with one.

The last four (Thopter Swarm, Spell Echo, Grave Dividends, Growing
Pains) are #554's second round, for the gaps it still listed: no
mono-blue deck, no second aristocrats or control option, and no
precon-style theme such as spellslinger. Each is in a colour or colour
pair no other deck uses, and each is held to the same bar: every
non-basic card graded `full` (72, 79, 78 and 80 cards), and every
instant declaring what it answers.

Each is exactly 100 cards: one commander and ninety-nine mainboard.
Deck IDs are wire values and will not be renamed.

All twelve are in the picker. The `placeholder-mono-red` stand-in that
sub-PR 4 shipped — a commander and ninety-nine Mountains — is gone
from it.

**A bot deck runs the identical pipeline your upload runs.** The
server holds the decklist as plain text — the same bytes you could
paste into the upload box — and then parses, resolves and validates it
against the same Scryfall index, so there is no second legality path
to keep in sync.

Not built: **combo**, which is out on principle — a bot
executing a combo line is a bad experience for the table regardless of
how well the catalog supports it.

---

### The Standard decks

[ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md)
slice 1 added two curated **Standard** decks (`server/internal/decks/standard.go`),
so a person can sit down at a Standard table against a bot. They are sixty
cards with no commander, mono-coloured, and built from Foundations cards only.
They are kept apart from the Commander catalog: `decks.All()` and `decks.IDs()`
are still the Commander decks, `decks.In(format)` is one format's, and
`decks.Every()` is what the pickers serve, each row naming its format. A deck
is offered only at tables of its format.

| ID | Name | Archetype |
|---|---|---|
| `standard-goblin-rush` | Goblin Rush | Aggro (R): cheap Goblins from turn one, Krenko to double them, and burn for the last points of damage |
| `standard-overgrowth` | Overgrowth | Stompy (G): mana Elves into creatures bigger than the other side's, with pump spells and Overrun to end it |

Every non-basic card in them is in the catalog and graded full, with no
minor-caveats list (`standard_test.go`), and the lists are legal by the numbers
offline (sixty cards, at most four of a name). **The card pool is not checked
in CI**: `deck.Validate` reads `legalities.standard` from the Scryfall dump,
which CI does not have. Run
`CMDCTRL_SCRYFALL_DUMP=… go test ./internal/decks/ -run RealDumpStandard -v`
after touching a list, and after a rotation or a ban. A deck that rots fails
at `Load`, where a player's upload would, and the fix is a new list.

The model tiers' primer names the game: a Standard deck's says two players,
sixty cards, twenty life and no commander (`model.DeckProfile.Format`). A
Commander deck's primer is unchanged.

### The draft bot

The booster-draft bot lives in `server/internal/draft`, not in `aiseat/`:
`rating.go`, `picker.go` (`BotPicker`) and `botdeck.go` (`BuildDeck`). What it
does and its measure (`TestTheDraftBotMeasure`, at least 19 of 20 seeded
drafts sane) are in ADR 0222, §7 and "Draft bots as built". Two build rules
were added when the packs took the published play-booster shape (#5916),
which has fewer commons and so fewer creatures to draft. Both follow from the
deck shape the ADR already gives the build (at least `MinDeckCreatures`, 13,
and at most `MaxTopEnd`, six cards of five mana or more):

- **The top end is kept for creatures.** If the deck can reach 13 creatures
  only by playing dear ones, the top-end slots those creatures need are not
  given to dear noncreature spells. A five-mana Aura no longer takes the slot
  a six-mana creature needs. A deck that needs more than six dear creatures
  still plays them, because the creature count comes first, as it did before.
- **A splash can supply creatures.** If the two colours have fewer than 13
  creatures, the build tries a splash for them before the creature slots give
  way. It takes the third colour with the most creatures it could splash, up
  to the shortfall and at most `SplashCards` (three). Each creature has one
  symbol of that colour and is rated playable, and the deck gets
  `SplashLands`. The splash is kept only when it adds creatures and leaves
  the deck no shorter. A deck the two colours do not fill still splashes as
  before, in the same colour.

The picks did not change. Changing the creature-need weights only moved the
measure within noise. The drafts that came up short of creatures were short
because of what the packs held, not because the weights were wrong.

On the fixture set, 100 drafts of other seeds (`-draft-wide=100`), sane drafts
of 100:

| Mode, bots | Before (#5916 packs) | After |
|---|---|---|
| pick one, 8 | 97 | 97 |
| pick one, 4 | 95 | 97 |
| pick one, 2 | 94 | 99 |
| pick two, 8 | 95 | 98 |
| pick two, 4 | 93 | 96 |
| pick two, 2 | 86 | 97 |

The fixed seeds of the CI gate pass 20 of 20 in both modes. The bots' mean
deck rating is unchanged in every shape. The random-pick baseline is built by
the same `BuildDeck`, so its decks splash for creatures too. That costs them
a little rating, which is part of why the "out-rates the random-pick deck"
counts rose.

## Improvisation, and why an undo is free

> **Which tiers.** `assisted` and `strong` only. `random` and
> `heuristic` never improvise — neither has a model, and reading a
> card's oracle text is the whole job — and a model tier with no
> endpoint configured does not either. Turn it off everywhere with
> `CMDCTRL_BOT_IMPROVISE=0`; a bot then casts an uncatalogued card,
> the card does nothing, and it is yours to apply by hand, which is
> what every tier did before
> [#686](https://github.com/krakenhavoc/cmd_and_ctrl/issues/686).

The catalog is several thousand cards, and a bot's deck is drawn entirely
from it — but a card can be registered without every clause of it
being implemented. When a bot casts a card the engine cannot run,
**the bot applies the text by hand**, with the same four sandbox verbs
you have: `move_card`, `change_life`, `add_counter`, `mark_damage`.

### When it happens, exactly

**After the spell resolves, never instead of casting it.** The bot
casts the card through the ordinary move list, the engine charges the
mana, the spell resolves and does nothing, and *then* the bot applies
the text. That order is the point: the four sandbox verbs cannot tap a
land, so a bot that moved the card out of its own hand and applied the
effect would have cast it for free.

It fires **once per card**, at the moment that card leaves the stack,
and only when all of these hold:

- the bot cast it itself,
- it was a *spell* on the stack, not an ability,
- the card is one the engine will not run (the same `manual` mark the
  deck-upload summary and the stack overlay show you),
- the bot's own decklist has the card's oracle text, and
- the bot does not owe a prompt — a bot answering "pay {2} or
  sacrifice" answers it, it does not wander off.

Nothing else triggers it. In particular an **unimplemented permanent's
triggered or activated abilities are never improvised**: there is no
way to tell from the board that a trigger should have fired, and the
condition would recur every turn. A bot also never improvises somebody
*else's* card.

**It is capped.** At most **8 improvisation model calls per bot seat
per game**, and at most one per card. A bot that hits the cap says so
in the server log and leaves the rest of its uncatalogued cards alone.
Between the two limits, the worst case is a known number rather than
"however many cards it draws".

**It can decline, and often will.** The model is told that answering
with nothing is a correct answer, and it is the right one whenever the
card cannot be done faithfully with four verbs. "Search your library"
is the common case: a bot cannot see any library's contents, so it
cannot pick a card out of one, and the honest answer is to leave that
clause out and say so.

**If the attempt is refused, the table is told that too.** A bundle
the server will not apply — a verb outside the four, a card that does
not exist, anything that fails validation — is dropped whole, and a
chat line names the card and says nothing was changed. That line is
the useful half: the card is sitting in a graveyard having done
nothing, and now you know to do it by hand yourself.

### What makes it safe

Three things, and all three are enforced in code rather than left to
the policy — which matters more here than anywhere else in the bot,
because the thing writing the bundle is a language model:

**It is one bundle, all or nothing.** Every verb in an improvisation
runs under a single hold of the room lock and commits as one `seq`,
one replay line and one undo entry — or, if any step fails, none of
them do. There is no reachable state where half an improvisation is
applied. The verb list is a closed allow-list: a bundle carrying
`concede` or `discard_selection` is refused outright.

**It must announce itself, before it happens.** The bot posts a chat
line naming the card, the intended effect, and the fact that it was
improvised, and the announcement is built and validated **ahead of**
the commit — a bundle that cannot name its card and its effect is
refused before anything is dispatched. The line is always the same
shape — the card, the effect, and a fixed suffix:

> *&lt;card&gt;*: *&lt;what it was meant to do&gt;* (improvised — the rules
> engine can't run this card, so I applied it by hand; any player can
> undo it)

This is **mandatory disclosure**. An unannounced improvisation is a
bot cheating, and a client that hid the announcement is what would
make it one. The same commit writes a `bot_improvisation` tag into the
replay log, so improvisations are greppable when a game goes wrong.

**Any player can undo it, and it costs them nothing.** This is the
part that will otherwise look like a bug, so it is worth stating
plainly:

- An improvisation is stamped with a nil caller rather than the bot's
  seat, so **any seated player can undo it** — not just an admin, and
  not just the bot.
- The undo is **free**. It does not spend your `UndosRemaining`, and
  it works even when you have already spent your take-backs this turn.

The budget exists to police the social cost of taking back *your own*
move. An improvisation is a bot asserting a rules interpretation the
engine could not execute; a human correcting it is doing maintenance
on a catalog gap. Charging for that would make the careful response —
read the announcement, check the card, put it back — cost more than
the lazy one, in a feature whose entire safety argument is that it is
reversible.

**The recourse is shallow, and the announcement matters more than the
undo.** Undo pops only the top entry of one room-wide stack, so an
improvisation followed by anything else is out of reach. That is a
known limit, and it is why the bundle is one entry and why the
disclosure is not optional.

One consequence worth knowing: the nil caller is a genuine power
grant. It bypasses the "you may only touch your own cards" gate — it
has to, since improvised removal reaches an opponent's board and an
improvised drain reaches their life total. Improvisation is the one
path on which a bot acts with admin authority, which is exactly why
the verb list is closed and the announcement is validated first.

### What it cannot see, and the one case to watch

The model writing the bundle is handed **the seat's own filtered view
and nothing else** — the same bytes a human in that seat receives —
plus the card's oracle text out of the bot's own decklist. It cannot
see your hand, it cannot see any library, and it has no handle that
could reach either.

The case worth knowing about: **a countered spell also leaves the
stack**, and from a filtered view that looks much like one that
resolved. The model is shown the board and told to answer with nothing
if the spell did not really resolve, which catches the obvious cases —
but if a bot ever improvises a card you countered, that is the
mechanism, and the recourse is the one every improvisation has: read
the line, undo it, free.

---

## Show bot reasoning

**Settings → Gameplay → Advanced → Show bot reasoning** (`settings.gameplay.showBotReasoning`,
off by default) surfaces the policy's own one-line justification for
each move it makes, in the bot feed on the board.

It is debug output, and it is honest debug output: a bot's reasoning
can name cards in **its own hand**. That is a disadvantage the bot
accepts, not a leak of yours — a policy is handed the same filtered
view a human at that seat receives and has no handle that could reach
another seat's hidden state.

The setting does **not** gate improvisation announcements. Those are
mandatory disclosure and are shown at every setting, to everyone.

---

## Decision log

**Off by default. Operator-only. Never served, never attached to a bug
report.** Rationale: [ADR 0052](decisions/0052-bot-decision-harness-and-eval.md).

`CMDCTRL_BOT_DECISION_LOG=<dir>` makes the server write one JSONL file
per game — `<dir>/<game-id>.decisions.jsonl` — with one line per
decision window per bot seat. A line records the turn and step, which
seat, which layer of the funnel answered, the Layer A rule or the
heuristic's whole ranking, the exact prompt the model was shown and
its raw reply, the index and label parsed out of it and the move they
resolved to (`parsed_index`, `parsed_move`, `model_index`, `pick`), why the server
says the reply ended (`stop_reason`; `length` is a reply cut off at the
budget), a sign that the server cut the prompt short
(`prompt_truncation`), what the context guard left out of the prompt
(`prompt_dropped`), the runner's own fallback
cause when it overruled the policy, whether the engine accepted the
move, and how long the decision took. A window in which the heuristic
chose a turn plan of two or more casts ([ADR 0136](decisions/0136-planning-the-turns-mana.md)
§7, from its PR 4) also carries `trace.plan`: the plan's members in
the order it will cast them, each as `index` into the window's moves
and `label`, with `held: true` on an instant kept for the end step
before the seat's turn. The field is absent otherwise, so older
readers see the records they always did.

Two facts are recorded separately on purpose: why the runner did not
use the answer the policy returned (a timeout, an error, an
out-of-range index) and what it did *instead* (forced a pass, took the
enumerator's unconditional answer, ran out of answers, or was
cancelled mid-window). A window can be both, and collapsing them loses
the half that says the model is too slow.

It exists because nothing else can measure the bot. Play strength,
the funnel's absorption rate, whether the model is being truncated,
whether a blunder was the heuristic's fault or the model's — all of
those need the evidence of individual windows, and until now that
evidence lived for a microsecond inside one function call. Because a
record carries the seat's whole `Input`, a window can be **replayed
offline**: the rules filter and the heuristic are pure functions of
it, so a recorded decision can be re-taken years later by a tool that
never touched a game.

`CMDCTRL_BOT_DECISION_LOG_MODE` sets how much is kept:

| Mode | What it writes |
|---|---|
| `escalated` (default) | Every window. The full board view only for windows that left Layer A; the rest keep their move list and trace. On the `heuristic` tier that is about 85% of windows compacted; a policy that never runs Layer A saves nothing. |
| `all` | Every window, with the full board view. Roughly 38 KiB per window at two seats, 59 KiB at four — a 12-turn two-seat game is ~23 MiB, and a four-seat game to a winner is 100–250 MiB. |
| `model` | Only the windows that actually reached a model, with the full view. The mode for reviewing a model tier's play. |

Writing happens on one background goroutine per game, fed by a bounded
queue; a bot seat hands over its record and returns. The log never
slows the table down, and the cost of that is that it can lose lines:
if the seats outrun the disk the record is dropped and counted, the
same way the byte cap does. `Stats` says which cause.

The static half of a model prompt — the rules primer and the deck
list, several KiB, identical on every window — is written **once per
file** and carried by a `system_hash` on every later record. A reader
walking the file in order keeps the blocks it has seen by hash; the
per-decision half of the prompt is always present.

One game's file is capped at 256 MiB; past the cap records are dropped
and counted, with a single WARN. A long four-seat game can reach that
cap, so this is a real limit, not a theoretical one: a big board's last
turns, often its slowest, are what it drops. `boteval arena
--decision-log-max-mib N` sets it for a run (a negative N lifts it; data159).
Nothing rotates
these files — the operator who turns them on cleans them up. The
directory is created `0700` and each file `0600`.

**Why operator-only.** Each individual record is the seat's *own*
filtered view — the same bytes a human in that chair receives — so no
record leaks anything its seat could not see. The *file* is the
problem: it aggregates every bot seat at the table, so reading it end
to end shows several hands at once. That is fine for an operator
debugging their own server and is not something to serve over HTTP,
paste into an issue, or leave on a shared box. It is off unless you
turn it on.

Whole-game tests have the same knob under `AISEAT_DECISION_LOG=<dir>`,
which is how the position corpus gets harvested.

A decision log also carries **one extra line at the end of each
game**: the spend record, `{"kind":"spend", ...}`. Every other line is
a decision window and has no `kind` at all. `decisionlog.Scan` hands
out the windows and skips the rest, so a reader that was counting
decisions counts the same number it always did; `decisionlog.ScanAll`
is the way in when you want the spend line.

It also carries **one `{"kind":"own_deck", ...}` line per seat whose
policy was told its decklist** (#9968, ADR 0247 §1): the list the
runner gave it, written once, just before that seat's first window, and
joined to its windows by `game` and `seat`. `suite harvest` reads it
into each position it takes from that seat (`own_deck`).

**Re-deciding a logged window (#10096).** The heuristic remembers things
between windows: the library clock's marks (#6790), the turn's holds, the
plan's tail. So a logged window re-decided with a fresh `heuristic.New()`
can pick a different move from the game's. On data163's seed 16303013, a
fresh policy casts the Shamanic Revelation that the game passed on.
`boteval redecide --log <game>.decisions.jsonl --seq S [--seat N]` first
feeds the seat's earlier logged windows through one policy. Layer A windows
never reach the heuristic, and an `escalated` or `all` log keeps the Input
of every window that does. It then prints window S's ranking and decision,
and lists each fed window that decided differently from the log. Build it
at the commit the games were played on, or every heuristic change since
then shows up as a divergence. Use it to explain or check a logged
decision. Use a fresh policy only to time a window.

---

## Per-game model spend (#735)

**Where to read it:** the server logs one line per bot game, at INFO,
when the table's last bot seat exits.

```
bot model spend for the game game=6a1f… seats=4 tiers="assisted x2, heuristic x2"
  calls=228 decision_calls=226 improv_calls=2
  input_tokens=87743 output_tokens=2736 cache_read_tokens=0 cache_write_tokens=0
  cached_prompt_tokens=0 model_time=41.2s
  per_seat="assisted 113c/1i 43811in/1368out; assisted 113c/1i 43932in/1368out; heuristic 0c/0i 0in/0out; heuristic 0c/0i 0in/0out"
```

It is emitted for **every** bot game, including the ones that spent
nothing. "This table cost nothing" is a measurement, and a line that
appeared only when there was a bill could not be told from a line that
failed to be written.

Three surfaces, same numbers:

| Surface | What it is for |
|---|---|
| The log line above | The operator's answer to "what did last night cost". One line per game, no configuration. |
| `aiseat.Runner.Stats().Spend` | One seat, live, while it plays. It is in `summary.json` for every `boteval arena` run, and in the arena's per-policy totals. |
| The decision log's `kind:"spend"` record | The machine-readable per-game copy: every seat, split by purpose, written just before the file closes. Needs `CMDCTRL_BOT_DECISION_LOG`. |

**Deciding and improvising are counted apart and never averaged
together.** They are two different calls with two different caps: a
decision asks for one integer against a prompt-cached prefix, and
[improvisation](#improvisation-and-why-an-undo-is-free) asks for a
whole bundle written from oracle text, with `MaxTokens` an order of
magnitude larger and a hard cap of eight calls per seat per game. A
single tokens-per-call number over the two would describe neither.
`Spend.Total()` adds them when what you want is the bill.

**A call that failed is still spend.** Timeouts, malformed replies and
out-of-range answers are all counted, because they were all billed.
That is the number that makes a too-slow self-hosted model visible:
read it next to `ModelTimeouts` in the funnel stats.

**What the tokens are.** `input_tokens` / `output_tokens` are the
provider's own usage fields as the transport reported them, not an
estimate — a provider that reports none leaves them at zero, which is
a measurement that could not be taken rather than a call that was
free. `cache_read_tokens` and `cache_write_tokens` are Anthropic's
explicit prompt-cache breakpoints; `cached_prompt_tokens` is a local
server's own prefix-cache hit count (Ollama's
`prompt_tokens_details.cached_tokens`), which is an optimisation
nobody is charged for and is deliberately not added to the other two.

### S31 exit criterion 4

> "Per-game model spend is measured and recorded, not estimated."

**The measurement path is built and proven end to end against the fake
client; the NUMBER is pending a keyed run.** Every deployment so far
has run a local model (Ollama), which reports tokens but has no bill,
and there is no API key in CI — so the figure that belongs in [ADR
0033](decisions/0033-ai-bot-seat.md) §5 in place of its
order-of-magnitude estimate cannot be taken here. What is settled is
that there is now one place to read it from, for any game, with no
extra flags.

To take it, point a seat at a keyed endpoint and play:

```bash
CMDCTRL_ANTHROPIC_API_KEY=sk-… \
  ./server/bin/boteval arena --seats assisted,heuristic,heuristic,heuristic \
    --decks mono-red-aggro,simic-ramp,esper-control,mono-black-aristocrats \
    --games 4 --seed 1 --rotate --out ./arena-out
```

and read `spend` off each seat in `summary.json`, or run a server with
`CMDCTRL_BOT_DECISION_LOG` set and read the `kind:"spend"` line of
each game file. Record the model ids with the numbers: a spend figure
without the model that produced it is not a measurement of anything.
Four-bot and one-human-plus-three-bots tables are both wanted — a
human at the table changes how many windows a bot sees.

The reference point to check the result against is ADR 0033 §5's
estimate of "cents per game", and the two facts that are already
measured: Layer A absorbs ~82% of windows (#7533, 2026-12-23; ~90% when
the ADR's update was written), and ~60–70% of the
survivors escalate to the frontier model rather than the ~20% the ADR
guessed.

---

## Measuring the bot

Nothing in the product measures play strength, and nothing can: a
table is one game, and one game of Commander tells you almost nothing
about a policy. The measurement lives in a separate local binary,
`boteval` (`make -C server build-boteval`), because the runs that
matter need a model endpoint, a Scryfall dump and minutes of wall
clock, none of which CI has.

### Arena

`boteval arena` plays N headless bot-vs-bot games and prints the
report block [ADR 0052](decisions/0052-bot-decision-harness-and-eval.md)
asks every bot PR to carry.

```
boteval arena --seats assisted,heuristic,heuristic,heuristic \
              --decks mono-red-aggro,simic-ramp,esper-control,mono-black-aristocrats \
              --games 10 --seed 1 --rotate \
              --model qwen3:14b --endpoint http://192.168.1.18:11434/v1 \
              --max-think 20s --dump ../data/scryfall/default-cards.json \
              --out ./arena-out --decision-log
```

There is no server, no websocket and no client: the arena builds a
`game.Game`, wraps it in the same `ws.Room` the server uses, and
starts one ordinary `aiseat.Runner` per chair — one goroutine each,
unless `--lockstep` asks for one goroutine in all (below). Every seat
sees exactly the filtered `aiseat.Input` it would see at a real table.

| Flag | What it does |
|---|---|
| `--seats` | one contestant per chair, comma-separated. 2–4 chairs. A contestant is a tier, `heuristic-baseline`, `heuristic-nohastetap`, `heuristic-blockbarsblind`, `heuristic-attackbarsblind`, `heuristic-lowlifepickblind`, `heuristic-keepflood`, `heuristic-taxflat`, `heuristic-attackersweepblind`, `heuristic-sacgrantblind`, `heuristic-chumpovertrade`, `heuristic-searchlandfallblind`, `heuristic-spendsbeforeswing`, `heuristic-delveflat`, `heuristic-doomedreborn`, `heuristic-loyaltyflat`, `heuristic-sylvanflat`, `heuristic-discardmissesgraveyard`, `heuristic-noreturnedcards`, `heuristic-nomassgoad`, `heuristic-stealsdoomed`, `heuristic-owncastlifefree`, `heuristic-preconrowsflat`, `heuristic-blindpicks`, `heuristic-unusedrows`, `heuristic-rampcurve`, `heuristic-sourcecounters`, `heuristic-noexert`, `heuristic-noplan`, `heuristic-notemporary`, `heuristic-noidleanswers`, `heuristic-noreconfigure`, `heuristic-nooutnumber`, `heuristic-nolandorder`, `heuristic-nogrants`, `heuristic-nomanasink`, `heuristic-sparetokens`, `heuristic-noriders` or `heuristic-noteampumps`. `heuristic-noteampumps` disables only #4320's team-pump price (`PriceTeamPumps`). `heuristic-noriders` disables only #4978's rider prices (`PriceRiders`: scry, learn, discover, amass and the Ring). `heuristic-cantblock` turns ON #4977's price of "can't block" by the attack it opens (`PriceCantBlock`), which today's heuristic ships with off. `heuristic-noresolutionmana` disables only #4980's price of the mana a row adds on a counted resolution (`PriceResolutionMana`, Soulbright Seeker's third). `heuristic-sparetokens` turns ON #4991's spare-token sacrifice price (`PriceSpareTokens`), which today's heuristic ships with off. `heuristic-rampcurve` turns ON #5084's ramp curve for a land search that sacrifices its source (`PriceRampCurve`), which today's heuristic ships with off. `heuristic-sourcecounters` turns ON #5083's price of a row's +1/+1 counter on its own source (`PriceSourceCounters`), which today's heuristic ships with off. `heuristic-triggermana` turns ON #4770's count of triggered mana in the turn plan's mana model (`PlanTriggerMana`, [The mana model](bot/the-mana-model.md)), which today's heuristic ships with off. `heuristic-nosparemana` disables only #5085's spare mana-rock sacrifice price (`PriceSpareManaSources`). `heuristic-nomanasink` disables #4559's mana-sink ordering and graveyard-exile pricing (`SinkManaLast`, `PriceGraveyardExile`). `heuristic-nolandorder` disables only #4317's land-drop ordering (`OrderLandDrops`). `heuristic-nooutnumber` disables only #4316's late-attacker loss pricing (`PriceOutnumberLoss`). `heuristic-noreconfigure` disables only #4321's reconfigure pricing (`PriceReconfigure`). `heuristic-noidleanswers` disables only #4318's defensive-row pricing (`PriceAnswerOnlyRows`). `heuristic-baseline` is the heuristic frozen as it priced cards before S66 ([ADR 0126](decisions/0126-bots-that-play-their-decks.md) §1, `heuristic.BaselineConfig`). `heuristic-noexert` is today's heuristic with [ADR 0130](decisions/0130-exert.md) §9's exert pricing off, to measure that pricing alone. `heuristic-noplan` is today's heuristic with [ADR 0136](decisions/0136-planning-the-turns-mana.md)'s turn plan off (`PlanTurnMana`), to measure the plan alone. `heuristic-notemporary` is today's heuristic with #4302's pricing of a change until end of turn off (`PriceTemporaryEffects`). `heuristic-nogrants` is today's heuristic with #4312's grant saves and evasion grants off (`PriceGrantSaves`, `PriceEvasionGrants`). `heuristic-xpumps` turns ON #4976's price of a pump of the announced X (`PriceXPumps`), which today's heuristic ships with off. `heuristic-nohastetap` disables only #4324's price of haste by the {T} ability it unlocks (`PriceHasteTapRows`). `heuristic-nostackdoom` disables only #3615's price of removal at a permanent the stack already removes (`PriceStackDoom`), and `heuristic-noidlepumps` only #3615's hold on a toughness-only self pump with nothing to stop (`PriceIdlePumps`). `heuristic-noutilitybodies` disables only #3615's floor under a creature cast with ability rows (`PriceUtilityBodies`). `heuristic-nolethaltrim` disables only #3615's trim of an all-in swing to one seat and no overkill (`TrimLethalPush`). `heuristic-nocounterrelevance` disables only #3615's price of a counter by what the countered spell does to the bot (`PriceCounterRelevance`). `heuristic-noattackersweeps` reads Aetherize's attacking-creatures sweep as every opposing creature, as before #3615 (`PriceAttackerSweeps`). `heuristic-nowastedtargets` disables only #3615's price of an instant's or a sorcery's pick that removes nothing, an indestructible permanent or one picked twice (`PriceWastedTargets`), and `heuristic-nostackremoval` only its reading of undeclared removal on the stack (`PriceStackRemoval`). `heuristic-noownremoval` prices removal at the seat's own permanent as a pump again, as before #6566 (`PriceOwnRemoval`), and `heuristic-notokenremoval` one-for-one removal at an opposing token as at any permanent, as before #6568 (`TokenRemovalShare` 1). `heuristic-nobeneficialpicks` prices a trigger's beneficial pick as any other pick, as before #6572's flag (`PriceBeneficialPicks`). `heuristic-nodestroyindestructible` prices a destroy trigger's or row's pick of an indestructible permanent as removal, as before #6699 (`PriceDestroyIndestructible`). `heuristic-nobeneficialrows` prices an activation's beneficial pick and Liliana of the Dark Realms' sign as before #6715 (`PriceBeneficialRows`). `heuristic-nofreechoicevalue` answers Agitator Ant's counters, explore's graveyard confirm and Brainstorm's put-back order as before #6764 (`PriceFreeChoiceValue`). `heuristic-notargetoutcomes` prices a trigger's fight, undeclared ping, Terastodon, Druid Class and Bojuka Bog picks, and declared damage at a seat in danger, as before #6763 (`PriceTargetOutcomes`). `heuristic-nolifelinkdrain` prices a team lifelink grant after blocks by the power it adds, as before #6919 (`LifelinkTeamDrain`). `heuristic-nodrawpunishers` prices a draw under an opponent's Sheoldred by its cards alone, as before #6920 (`PriceDrawPunishers`). `heuristic-nosacpunishers` prices a sacrifice under an opponent's Bloodroot Apothecary by the permanent alone, as before #7023 (`PriceSacrificePunishers`). `heuristic-nospreadtriggers` aims each of its own triggers at the best pick even when a batch-mate already takes it, as before #7025 (`SpreadTriggerPicks`). `heuristic-noattackpunishers` reads Aurelia, the Law Above as a body, as before #6922 (`AttackPunishers`). `heuristic-nopunisherkill` declares an all-in kill's attackers in the push's own order past an opponent's Aurelia threshold, as before #6922's second item (`PunisherKill`). `heuristic-nopickedremoval` leaves Council's Judgment at the cast floor, votes by board value and prices Kalonian Hydra at its size now, as before #6921 (`PricePickedRemoval`, `RemovalSeesAttackGrowth`). `heuristic-nopressleader` chooses an attack's seat without pressing a runaway leader, as before #6985 (`PressRunawayLeader`). `heuristic-noblockdrains` calls a combat survivable without the life the attackers' lifelink drains (Marauding Blight-Priest) take, as before #6791's drain slice (`BlockLifeGainDrains`). `heuristic-nosacrificepayoffs` answers every optional "you may sacrifice X. When you do, …" prompt with nothing, as before #6984 (`PriceSacrificePayoffs`). `heuristic-noengines9` charges a land given up for Yuma's draw its board value, prices Ghostly Pilferer's "can't be blocked" as an answer and Chatterfang's "+X/-X" as a benefit, as before #6984 and #6809 (`SacrificeSurplusLands`, `PriceSelfEvasion`, `PricePlusMinusX`). `heuristic-noengines10` prices a copy of Hakbal of the Surging Soul's combat explore at nothing, as before #6809's last Strionic Resonator window (`PriceCopiedTeamCounters`). `heuristic-noanimateattacks` prices Llanowar Loamspeaker's animated land at the flat activation price, as before #6665's animate slice (`PriceAnimateAttacks`). `heuristic-noshrinkpicks` gives up the cheapest creature to Plague Belcher's -1/-1 counters, as before #6699 (`PriceShrinkPicks`). `heuristic-notappicks` prices a tap-only ability's pick of an opposing creature as removal, already tapped or not, as before #6968 (`PriceTapPicks`). `heuristic-holdthroughcleanup` holds an instant through the bot's own end step into the cleanup's discard, as before #6969 (`ReleaseBeforeCleanup`), and `heuristic-nokillmargin` prices a secured kill's spare attackers on their own, as before #6970 (`MarginAtAnswerableKill`). `heuristic-tutorweight1` prices a tutored card at one card drawn (`TutorWeight` 1.00), as before #3615's pass 5. `heuristic-nountappicks`, `heuristic-nopiles`, `heuristic-nosurveil`, `heuristic-nosacrificeloss`, `heuristic-noscrysources`, `heuristic-notaxbeforemain` and `heuristic-nodiscardsources` each disable one of #3615's [pending-choice answers](bot/3615-pending-choice-answers.md), and `heuristic-nochoicepicks` the first five together. `heuristic-nocommanderfirst` prices the commander's first cast like a recast, as before #3615 (`CommanderFirstCastBonus`). `heuristic-nostrikeorder` disables only #3615's damage-step reading of an attack's blockers (`AttackStrikeOrder`). `heuristic-nodoomedlife` keeps a sacrifice outlet whose cost includes life off the dying-anyway bar, as before #6961 (`DoomedLifeOutlets`). `heuristic-noblockerremoval` leaves a removal spell's blocker out of the kill search, as before #6699 (`KillRemovesBlockers`). `heuristic-nofacedownblocker` counts a blocker gone when its removal hands its controller a face-down 2/2 (Reality Shift), as before #6724's manifest slice (`KillCountsFaceDown`). `heuristic-nolandspendrocks` prices the land drop's spend without a rock cast this turn or a land's trigger mana, as before #7050 (`LandSpendRocks`). `heuristic-freespecials` lets a special action spend a held answer's mana, as before #7115 (`HoldUpChargesSpecials`). `heuristic-shieldlifeonly` holds a shield against lethal life damage alone, `heuristic-millsfree` takes a "you may mill" or a self-mill row whatever its library holds, as before #7116 (`HoldCommanderShields`). `heuristic-lifeproxystack` adds the life-payment proxy to a declared payoff, as before #7117 (`DeclaredRowsPayLife`). `heuristic-threatenremoval` prices a threaten as removal, as before #7025 (`PriceThreatens`). `heuristic-earlyfaceburn` prices burn at a duel opponent's face out of reach as before #7186 (`DuelFaceBurnReach`). `heuristic-landaurashare` prices a buff Aura on the bot's own land at a quarter of the land, as before #7137 (`WholeLandAuraBenefit`). `heuristic-nopopulate` prices populate and proliferate riders at nothing, as before #7041 (`PricePopulateProliferate`). `heuristic-noforcedattacks` keeps Bident of Thassa's forced attack at the flat activation price, as before #7041 (`PriceForcedAttacks`). `heuristic-riderlifeproxy` pays the life-payment proxy on a rider row or a Harmful row, as before #7187 (`RiderRowsPayLife`). `heuristic-lostkeepscards` keeps its creature cards home when the next swing kills either way, as before #6791 (`BlockDeadEitherWay`). `heuristic-deathtriggerblind` does not count the opposing death triggers in what a combat takes, as before #6791 (`BlockDeathTriggers`). `heuristic-chumpnextturn` keeps home a creature card that must chump the next swing for less, as before #6791 (`BlockChumpNow`). `heuristic-declinedrawsfree` ignores the card a declined land offer draws, as before #6764 (`PriceDeclineDraws`). `heuristic-walkerlandsflat` prices a planeswalker's cast by its body and loyalty alone, as before #6715 (`PriceLandingAbility`). `heuristic-clockflat` is today's heuristic with a commander's removal capped at its tax until its next hit kills (#6719). `heuristic-tokenengineflat` is today's heuristic with an opposing token maker about to kill the bot priced as its body (#6719). `heuristic-discardmissesgraveyard` prices a discard pick blind to a payable flashback and to a spell whose own life loss would kill the bot, as before #7242 (`DiscardSeesGraveyard`). `heuristic-nomassgoad` keeps a mass goad's cast (Disrupt Decorum) at the flat proxy, as before #7154 (`PriceMassGoad`). `heuristic-copylandflat` is today's heuristic with Copy Land copying the first land offered (#7260). `heuristic-sylvanflat` prices Sylvan Library's pick as a discard and pays life for a land it can't play this turn, as before #7302 (`PriceSylvanPick`). `heuristic-delveflat` is today's heuristic paying a delve spell in mana whenever it can, as before #7318 (`DelveSavesMana`). `heuristic-doomedreborn` gives the dying-anyway bar to a token made after the item that dooms it, as before #7372 (`DoomedAtFirstSight`). `heuristic-counterbodyonly` prices the permanent a counter saves or stops by its board value alone, as before #7204 (`CounterReadsYield`). `heuristic-foodlifeblind` leaves Foods out of the life gain a payoff counts and eats them at the flat price, as before #7080 (`FoodFeedsLifePayoffs`). `heuristic-loyaltyflat` prices every loyalty counter the same, as before #6665 (`Weights.SpareLoyalty` 0). Arena names only; the lobby and `GET /bot/options` never offer them. |
| `--decks` | one curated deck id per chair, or none at all — a partial list is refused. No `--decks` deals a synthetic 65-card red deck that needs no Scryfall dump, and `exert-battle` (also synthetic) is that deck in red and white with fifteen exert cards, for [ADR 0130](decisions/0130-exert.md) §9's measurement, `monolith-battle` is that deck with six Basalt Monoliths and four Grim Monoliths, for #2500's, `answers-battle` is that deck with ten Basalt Gargoyles and eight Selfless Spirits, for [#2939](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2939)'s answer-pricing checks, `tricks-battle` is that deck with Brute Force, Dismember, Mother of Runes, Center Soul and a Rogue's Passage, for [#4312](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4312)'s, and `thopter-battle` is a mono-blue deck led by Sai, Master Thopterist with Ornithopters, Memnites, Hangarback Walkers, Burnished Harts and Mind Stones, for [#4991](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4991)'s, and `ghast-battle` is a black-green deck with six Crypt Ghasts and four Zendikar Resurgents, for [#4770](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4770)'s, and `xpumps-battle` is the battle deck in red and green with Tyvar's Stand, Mishra's Command, Primal Might and two Kessig Wolf Runs, for [#4976](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4976)'s. `cantblock-battle` is the synthetic deck with four Daring Discovery and four Untimely Malfunction, for [#4977](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4977)'s. `haste-battle` is the synthetic deck with six Expedite, four Hanweir Battlements and twelve creatures with a {T} ability (Frostwielder, Goblin Sharpshooter, Fervent Paincaster), for [#4981](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4981)'s. `taps-battle` is the synthetic deck in red, white and blue with four each of Pressure Point, Repel the Darkness, Hithlain Knots and Downpour, for [#9479](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9479)'s. |
| `--names` | one tally name per chair. Use it when every chair is the same tier and the thing being compared is the deck or the configuration. |
| `--games`, `--seed` | game *i* uses `seed+i`, so two policies can be compared on the same deals. By default the seats run one goroutine each, so the seed fixes the deal and the policies' randomness, not the interleaving — a rerun is the same deals, not always the same games (#1409). Add `--lockstep` for the same games. |
| `--lockstep` | plays each game on one goroutine, seat by seat, so the same `--seed` replays the same games move for move (#1503). Off by default — see "Lockstep runs" below for what it changes. |
| `--rotate` | moves each contestant one chair along per game (contestant *k* sits at position `(k+i) mod n`). **Use it.** Turn order in Commander is worth real percentage points; without rotation you are measuring the chair. |
| `--starting-life` | each seat's starting life (default 40, whatever the decks' format; pass 20 for Standard and Limited decks). |
| `--turn-budget`, `--wall`, `--stall` | when to stop a game that will not end (default 60 turns, 30 minutes, `3×max-think+15s` with no committed move). |
| `--max-think`, `--model`, `--frontier-model`, `--endpoint` | the model tiers' deadline and transport. With an endpoint set and no `--max-think`, the deadline defaults to **20s**, the same local default `cmd/server` applies and for the same reason (**120s** with `--think`). |
| `--think`, `--max-tokens` | [let the model think](#letting-the-model-think-2196), and set the decision calls' reply budget (8000 with `--think` when unset). Both are recorded on the report's model line. |
| `--temperature` | the model seats' sampling temperature, `0` to `2` (default: `CMDCTRL_BOT_TEMPERATURE`, else none is sent). Recorded on the report's model line. |
| `--out` | artifacts directory. Each run gets its own `<out>/<RFC3339 start>/`. |
| `--decision-log`, `--decision-log-mode` | per-game decision logs under `<out>/decisions`. **Operator-only** — see the section above. |
| `--replays` | per-game replay JSONL under `<out>/replays`. Off by default: a four-seat replay is ~320 MiB — and this flag hands the directory to `ws.Room`, which also writes `games/<id>.json` (the full authoritative state, rewritten on **every committed move**) and `restore/<id>.json` while a game is live. Budget for all three. |
| `--min-think` | holds every bot decision to at least this long, as a live table's bot speed does (700ms at normal). `0`, the default, is no pacing. A seat whose only legal move is a pass is never held (#2898), so the report's game `elapsed` shows what pass pacing costs. Ignored by `--lockstep`. |
| `--block-grace` | how long an attacking bot holds its pass in declare-blockers while a defender is still declaring blockers with a legal block to make. Defaults to production's value. `0` turns it off — see below. |
| `--md`, `--json` | what to print. Markdown by default. |

Env fallbacks match the server's: `CMDCTRL_OPENAI_ENDPOINT`,
`CMDCTRL_OPENAI_API_KEY`, `CMDCTRL_BOT_MODEL`,
`CMDCTRL_BOT_FRONTIER_MODEL`, `CMDCTRL_BOT_MAX_THINK`,
`CMDCTRL_BOT_THINK`, `CMDCTRL_BOT_MAX_TOKENS`,
`CMDCTRL_BOT_TEMPERATURE`, `CMDCTRL_SCRYFALL_DUMP`.

**A model tier with no endpoint is refused, not downgraded.** An
`assisted` seat with no client plays Layer A + B and still calls
itself `assisted`, so the run would report a heuristic's win rate
under a model's name. That is the one misconfiguration that corrupts
the measurement instead of breaking it, so the arena will not start.

**A stall is reported, not fatal.** A table that stops committing
moves still played twenty turns of real decisions, and the dump of
every seat's legal moves at the moment it froze is the evidence that
says why. The game is marked `stalled`, counted, and the run
continues.

**`games.jsonl` is operator-only, for the same reason the decision log
is.** A stall dump enumerates every seat's legal moves, and a cast
move is enumerated from that seat's hand — so the file names cards in
hands the reader was never entitled to see. It is written `0600`
inside a `0700` run directory, and it is exactly the file someone
would reach for when reporting a stall. Quote the structural head of a
dump (step, pending kinds, per-seat life and move counts) in a bug
report; do not attach the file. `summary.md` and `summary.json` carry
no dump and are safe to paste.

**Turn order only cancels over a whole number of rotations.**
`--rotate` seats contestant *k* in chair `(k+i) mod n` for game *i*,
which balances turn order exactly when `--games` is a multiple of the
seat count. It is not, the arena prints a warning naming the
imbalance and does **not** silently change `--games` — and the run's
chair histogram goes into the report either way, so a finished run is
auditable on the point. Turn order in Commander is worth real
percentage points, the same order as the differences being measured,
so prefer 12 games over 10 on a four-seat table.

**`--block-grace` used to be a fidelity knob; since #1279 it is a
speed knob.** Before #1279 an attacking bot that passed at once could
let the step end before a slower seat had declared a block, so a run
with it off understated every combat difference. The engine now
completes each defender's declaration explicitly — their own pass, a
`finish_blocks`, or having no legal block — and hands the attacker
priority back after the last one ([ADR 0045](decisions/0045-combat-restrictions.md)
Decision 38), so no block is lost either way; the grace only saves the
extra round of passes. It still defaults to production's value, so a
run matches what a live table does. Since #1501 it almost never has
anything to hold for: nobody holds priority while a defender is
declaring (CR 509.1), so an attacking bot has no pass to hold until the
declarations are in. A declaring bot defender finishes with the
`finish_blocks` move, which the enumerator offers as always-legal, so
a defender whose policy wants no block still ends its declaration
rather than sleeping on it.

#### Lockstep runs (#1503)

By default an arena seat is a runner goroutine, exactly as at a live
table, and after every commit the Go scheduler decides which seat acts
first. That is where a seeded game forks: a defender's block lands
before or after the attacker's pass depending on which goroutine woke
first. `--lockstep` takes the goroutines away. The arena steps each
seat in chair order, one wake's act-loop at a time
(`aiseat.NewStepped` / `Runner.Step`), round after round — the same
enumeration, policy, observer, forced answers and dispatch a woken
runner runs; only *when* a seat acts is the arena's. The same seed then
replays the same game, move for move, which is what you want when a
run turns up a strange game and you need to watch it again with a
decision log on.

What else it changes, all of it following from "nobody else can act
while a seat holds":

- **No pacing and no block grace.** `--block-grace` is ignored: the
  defenders it would wait for cannot act until the attacker's step
  returns, so it would cost its full length on every combat and change
  nothing.
- **Stalls are exact, not timed.** A full round in which no seat
  committed anything is a table nothing will move again, so the game is
  marked stalled then and there; `--stall` is ignored. The dump says
  `no move in a full lockstep round`. A table whose moves all apply but
  whose game never moves (every pass commits while the stack never
  resolves) is a stall too, after 200 such rounds: the game's
  fingerprint (turn, step, zone sizes, stack, prompts, life) read after
  each round has not changed. That dump says `moves applied but the game
  did not move` and lists the stack (#10043).
- **Nothing the policy computes may depend on an ID's value.** Seat and
  card IDs are fresh UUIDs in every game, so a sort, a tie-break or a
  float sum keyed by ID is a different order in every run. `ScoreEval`
  sums the opposition in value order for this reason (#2730 sorted by
  seat ID and still forked seeds 13 and 52 of a rotated four-deck run,
  #2904), and the cleanup release breaks a tie between two equally
  priced cards by hand position, as the discard itself does (#7387: on
  the ID's value it forked a `boteval strength` deal between two runs of
  one binary, which looked like CPU load and was not).
- **Nor on a map's order.** Go ranges a map in a new order every time,
  so a float summed over one rounds differently from run to run, and a
  loop that keeps the first of equals keeps a different one. The
  heuristic's battlefield index `st.bf` is a map: range `st.bfCards()`,
  its cards in the view's battlefield order, never the map itself
  (`bf_order.go`, #10238: `wipeBoardShare` summed `st.bf` and moved the
  last bit of Farewell's mode sets, so one binary cast it with or
  without "Exile all graveyards" at seed 2920113).
- **Model seats are only as reproducible as their endpoint.** Lockstep
  removes the scheduler, not the model's own sampling, and a decision
  that overruns `--max-think` falls back — the one place wall clock
  still reaches a lockstep game. A heuristic window reads its deadline
  too (plan, rank and lookahead stop early once it has passed), so in
  lockstep every seat that needs no model gets the game's wall clock as
  its deadline unless the caller set `Runner.MaxThink`: `boteval
  strength` since #7387, every lockstep `botarena.Play` since #10077,
  where a window a loaded machine held past the tier's two seconds
  forked a deal. A live table keeps the tier's deadline, so a lockstep
  game does not play the cut-short pick a slow live window would; the
  report's per-seat latency still shows those windows.
- **It is not how a live table runs.** Use it to reproduce and to
  compare two policies move for move; keep the default for a run whose
  numbers should reflect production's scheduling, races included. The
  report's games line says `schedule lockstep` or `schedule concurrent`,
  and `summary.json` carries `lockstep`, so two reports can be told
  apart on the one point that decides whether their seeds are
  comparable.

#### Wall clock

| Table | Per game |
|---|---|
| 2 heuristic seats, synthetic deck | ~0.2 s |
| 4 heuristic seats, curated decks | ~3.5 s |
| 4 random seats | seconds |
| 1 assisted seat (local 14B, 20s think) | 5–15 minutes |
| 4 assisted seats on one GPU | they serialise; budget 4× |

A ten-game baseline with one `assisted` seat is an hour or two, so
`games.jsonl` is written **as each game ends** and Ctrl-C stops
between games rather than killing the run.

#### Reading the report

`summary.md` is the block that gets pasted into a PR; `summary.json`
is the same numbers for a tool; `games.jsonl` has one full result per
game.

- **Play** — seat-games, decided seat-games, wins, win %, a Wilson
  95% interval, and the **null rate** (1/seats). The interval and the
  null are the whole point: "assisted won 30% of a four-seat table" is
  not a result, because the null is 25% and ten games cannot tell them
  apart. The `beats null` column is `yes` only when the entire
  interval clears the null. Expect it to say `no` for a long time.

  **Win % is over *decided* seat-games**, not all of them. The null is
  P(win | somebody won) — on a four-seat table exactly one chair takes
  a decided game, so the four rates sum to 1 — and counting undecided
  games in the denominator would scale every policy down while leaving
  the null where it is. On a run where 40% of games hit the turn
  budget, every policy's ceiling would be 0.60 and a policy winning
  45% of the games that ended would report 27% and `beats null: no`.
  `seat-games`, `draws` and `stalled seat-games` stay in the table so
  the undecided share is visible rather than buried.

  One more caveat the footnote repeats: two chairs of the same policy
  contribute two seat-games to one game and at most one of them can
  win, so those trials are negatively correlated. The interval treats
  them as independent, which makes it **conservative** — it will not
  manufacture a `beats null` — but `seat-games` is not a count of
  independent trials.
- **Play by contestant** — the same columns again, one row per
  policy *and deck* ([ADR 0126](decisions/0126-bots-that-play-their-decks.md)
  §1). Four `heuristic` seats on the four curated decks are one Play
  row, which wins 25% by construction, and four rows here, which is
  where the deck balance shows. Name the chairs with `--names` or not;
  the deck column says which is which either way.
- **Cards** — for each contestant, every non-land card of its own it
  was offered: a `cast` or `activate` move naming it. Per card: the
  windows it was offered in, the windows it was taken in, and the
  seat-games in which it was offered and in which it was used at least
  once. A window counts a card once however many ways it is offered
  (two targets, two abilities). A card offered in five or more windows
  and never taken is `never`, and the summary table lists each
  contestant's `never` cards. Below it, ADR 0126's acceptance-bar cards:
  every mana rock and dork (A2: a repeatable tap mana ability, so not
  Lotus Petal or an Altar), and the six A3 canaries (Sol Ring, Rhystic
  Study, Faithless Looting, Entomb, Harrow, Viscera Seer),
  each with the share of games it was used in and the bar it is held
  to. A canary nobody was dealt says `not offered`. Each A2 row also
  counts the owner's way (#2435), in the `deficit open` columns. These
  count the seat-games in which the rock or dork was offered while the
  seat's mana deficit was open, and the seat-games among those in which
  it was used. `heuristic.DeficitOpen` gives that answer from the
  heuristic's own deficit (`rampFor` under `DefaultConfig`, ADR 0126
  §2), and the same rule is used for every contestant. A rock offered
  only after the seat's sources already covered its hand is counted in
  the every-offer columns only. In `summary.json` these columns are
  `games_offered_deficit`, `games_used_deficit`, `rate_deficit` and
  `meets_deficit`. The full per-card
  tables are folded under `<details>`. The tally is the runner's
  observer, so it needs no decision log; `summary.json` carries it as
  `cards` and `canaries`, and each game's per-seat counts are in
  `games.jsonl`.
- **Turn mana** — [ADR 0136](decisions/0136-planning-the-turns-mana.md)
  §8's two numbers, one row per policy (deck `all`) and one per
  contestant. Each is read off the runner's observer, so it needs no
  decision log; `summary.json` carries it as `turn_mana` on every
  `per_policy` and `per_contestant` row, and `games.jsonl` per seat.
  - **Stranded mana.** `own turns` are the seat's own turns in which
    it passed in a main phase with an empty stack, and each is read at
    the last such pass: the mana the seat could still make then (its
    floating pool, plus each untapped permanent it controls with a
    repeatable mana ability it can activate now, at what one activation
    nets; a summoning-sick dork adds nothing), and whether a cast was on
    offer. A turn is `stranded` when that pass left 2 or more mana and a
    cast was on offer; `idle` is 2 or more mana with or without one.
    `stranded %` is stranded over own turns, and `mean unspent` the mana
    left per own turn. The count is of mana, not colours: two red open
    with only a blue spell in hand is not stranded, because the blue
    spell was not offered. Acceptance bar P2 holds `heuristic`'s
    stranded share to half of `heuristic-noplan`'s.
  - **Plan misses.** `planned windows` carried a turn plan of two or
    more casts (the decision log's `trace.plan`). After the seat makes a
    plan's first move, its next main-phase window with an empty stack in
    the same phase in which it holds priority (not a prompt the first
    move raised as it resolved, and not a window in which it plays a
    land the next cast waits for, #10023) is `checked`, unless another seat made a move other
    than a pass in between; a `plan miss` is a checked window in which
    the plan's next cast (skipping members held for the end step) is not
    offered. `miss % of planned` is P6's measure, held under 5%.
- **Opening hands** (#2693) — per policy and per contestant: the
  seat-games that kept a hand, the mulligans they took and mulligans per
  keep, the kept hands by size, and the seat's own turns 2–4 it reached
  with the ones in which it played no land (`missed land drops`). A land
  a spell puts onto the battlefield is not a land drop, so a ramp deck's
  misses read high. `summary.json` carries it as `opening`.
- **Funnel** — windows by layer, escalations, model calls, timeouts,
  fallback reasons, tokens, median prompt size. A model tier whose
  every window fell back to Layer B has the heuristic's win rate and a
  completely different explanation; this is where that shows up.
- **Latency** — decision p50/p99/p999/max and model-call p50/p99/max
  per policy. Read the tail, not the median: a seat whose p999 is nine
  seconds hangs the table twice a game and its mean says nothing about
  it.
- **Games** — one line each, so a stall or a runaway game is findable.

With `--decision-log` on, the header line also carries the writer's
own tally. The writer is asynchronous and **drops rather than blocks a
bot seat**, so a run can end with a corpus that has holes in it; the
report says `nothing dropped`, or names the cause (`queue` — the seats
outran the writer, `cap` — the 256 MiB per-game limit, `error`). A
position suite harvested from a run with drops is missing windows.

Record the model id and quantisation with every run (`--note` puts a
line in the report); the build's git revision is stamped
automatically.

### Position suite

A **position** is one frozen decision window with a human's answer
attached: the seat's own `GameView`, the exact list of legal moves it
was offered, and a label saying which of those moves are right, which
are specifically wrong, and why. They live one JSON file per position
under `server/internal/aiseat/suite/testdata/positions/`.

The answer is stored as **matchers, never as an index** — a move's
label, a regexp over it, a `legal.Kind`, or an action type plus a
subset of its params. The index is derived when the file loads. That
is the detail the whole suite rests on: a stored index stays correct
only until the enumerator's ordering changes, at which point every
position would silently start grading a different move while still
reporting a number. A matcher either still matches or it does not, and
one that matches nothing **fails to load**, naming the position.

A position can instead label how a cast is **paid** (`expected.keep`,
#6677, #6678): the spell, its mana, the sources to `keep` untapped, and
the sources that could pay in their place (`spend`). It has no accept
list. It asks the policy's `aiseat.ManaKeeper` and agrees when every
source to keep is priced above 0 and above the cheapest source in
`spend`. A policy without the hook disagrees, since its seat pays from
every source. Load refuses a keep label beside an accept list, and one
naming a source the seat does not have untapped.

A position may carry its seat's own decklist (`own_deck`, #8457): the
`aiseat.DeckCard` list a table's runner tells an `aiseat.OwnDeckReader`
policy at its first decision (ADR 0247, amendment 7). `Run` asks such a
position on its own, after the others, telling the policy the list just
before and clearing it just after, so nothing else is asked while the
list is known. Without it the policy is told no deck, so a price that
reads the own-library model (a tutor's find, a draw's outs) is at its
floor. `suite harvest` fills it in from the decision log's `own_deck`
line for the window's seat (#9968); a log written before that line
existed gives none. `testdata/owndeck` holds the seam's fixture. Three
judged strength positions from tutor windows carry their list
(`judged_tutor_9968_test.go`): `PriceTutorCasts` passes the one where a
tutor finds the answer to Sheoldred. In the other two it tapped out at
sorcery speed while instants should stay up; `HoldTutorWaits` (#10202,
`tutor_hold.go`) passes them, since in the hold-up comparison a tutor is
worth only the half of its find that waiting a turn loses.
A model tier's deck block is the list too (#9999): `suite render` shows
the position's `own_deck` (names, copy counts, and oracle text from the
dump) in place of the `--deck` profile, and `suite run` asks such a
position with a policy of the same tier built on that list
(`RunOptions.PolicyFor`). `--deck` is used only for a position without
one.

A position may also carry `lead_in` (#10269): the windows the same seat
decided just before it, oldest first, as `aiseat.Input`s. It is for an
answer that depends on what the policy remembers from an earlier window
of the same phase, such as the heuristic's turn plan (`tax.go`'s
`planTail`, written in the main-phase window that chose the plan and
read when the plan's first spell is on the stack). `Run` asks such a
position on its own, after the others, asking the policy each lead-in
first and grading only the position's own input. Load refuses a lead-in
from another seat or with no moves. `judged-5bb523e0-1529-s1` carries
seq 1528's window: judged151's game replayed on its commit with the same
seed, its ids mapped onto the position's. Without it the bot casts Suffer
the Past into its own Night's Whisper; with it `CastWaitsForOwnPlan`
passes (`issue10269_test.go`).

Each position also carries `gate`: the policy names for which a miss
**fails `go test`**. `aiseat/suite`'s own test runs the `heuristic`
tier over the whole suite on **every CI run** — it is pure computation
over frozen JSON, so it costs milliseconds and needs no endpoint — and
a gated position is a pinned invariant ("do not chump-block at 40
life") or a pinned bug that can never come back quietly. Model tiers
run through the `boteval` binary, because they need a server to talk
to.

**Harvest, label, run.** Build the binary with
`make -C server build-boteval` and run these from `server/`:

```bash
# 1. play some games with the decision log on (any whole-game test works)
AISEAT_GAME_TESTS=1 AISEAT_DECISION_LOG=/tmp/dl \
  go test ./internal/aiseat -run TestFourHeuristicBotsPlayToAWinner

# 2. pull the interesting windows into an inbox of UNLABELLED positions
./bin/boteval suite harvest --from /tmp/dl --to /tmp/inbox --escalated
./bin/boteval suite harvest --from /tmp/dl --to /tmp/inbox --disagree --limit 20 --seed 1

# 3. look at one the way the model would, and decide what the right move is
./bin/boteval suite render --pos /tmp/inbox/<id>.json

# 4. fill in expected.accept / expected.reject, move it into the suite, run it
./bin/boteval suite run --policy heuristic --md
./bin/boteval suite run --policy assisted --max-think 20s --out report.json
./bin/boteval suite run --policy assisted --think --max-tokens 8000 --max-think 120s --md
```

`--think` and `--max-tokens` are the
[thinking experiment](#letting-the-model-think-2196); the report's
header records them (and `--note`), and a thinking run adds the median
reply length and how much the model thought.

`harvest` filters by escalation, heuristic/model disagreement, fallback
cause, layer, seat and tag, and samples deterministically under
`--seed` when `--limit` cuts, so the same logs always produce the same
inbox. Every harvested position arrives with `expected` empty; an
unlabelled position is reported as `skipped` and is never counted as
agreement.

`render` prints the exact system blocks and user delta the model would
be shown, then the move list with its real indices and `<- accept`,
`<- reject`, `<- heuristic` and `<- model@capture` markers. It rebuilds
the prompt from the frozen input rather than replaying a recorded one,
which is what lets it render a position harvested from a game no model
ever played in.

`run` reports agreement overall and per tag, plus reject-hits and the
funnel's own failure counts — malformed replies, out-of-range indices,
timeouts. Those are read off the funnel's classification rather than
recomputed, so a window where the model produced nothing usable is
counted as a model failure even though the heuristic underneath
answered it correctly. Counting that as agreement is exactly how a
broken endpoint would hide. `run` exits non-zero when a gated position
misses.

**Labelling rules of thumb.** Label only windows where the right move
is unambiguous to a competent player — make the land drop, block when
the alternative is lethal, do not chump-block at 40 life, never target
yourself with a burn spell. Write the one-line `note` that explains the
label; a position nobody can review is a position nobody will trust.
Gate a policy only once you have run the suite and seen it pass.


---

## Cashing an edge two turns out (#1409)

The heuristic plans an attack one creature at a time, and two checks
used to decide it: `lethalPush` ("does everything I have kill them
now?") and `attackValue` ("is this one attack a good trade?"). Between
them sat the board that stalled the S31 gate: two seats under 7 life
behind full, even boards, one side a Drake up. All-in puts one Drake
through for 3, which is not lethal, and every single attack is blocked
at a loss, so neither seat declares the first attacker and the game
waits for a library to run out.

`heuristic/race.go` adds the two-turn race, three numbers computed
with the same blocker matching `lethalPush` uses:

- **now**: what the swing connects for after the defender blocks to
  survive, losing as few creatures as it can;
- **next**: what the bot's survivors connect for next turn into what
  the defender kept;
- **crack-back**: what every opponent's creatures connect for on the
  turn in between, all of them swinging at the bot, into what it kept
  home.

The bot commits when now + next is at least the defender's life and
the crack-back is less than its own. The swings it tries are prefixes
of the bot's creatures in evasive-first order, and the one it sends is
the one that ends the game soonest ([Which swing the race
sends](bot/2400-which-swing-the-race-sends.md)). Every creature outside it
stays home, because that reserve is what the crack-back check counted
on. The
decision's reason says so in those numbers: `attack: two-turn race — 3
now + 3 next turn ≥ their 6 life; crack-back 0 < my 6`.

It is deliberately pessimistic wherever the estimate could make the bot
suicidal: no blocked attacker of its own is home for the crack-back, the
defender counts as both attacking with everything and keeping
everything home, a trampler is held only by a blocker that absorbs all
of it, and menace counts as unblockable. A blocked attacker counts
toward next turn only when nothing the defender could put in front of
it kills it (#1527), spare blockers ganging up on it included (#1548,
below). A perfect mirror has no race — nothing is left over for next
turn — and the bot does not invent one.

The entries under this heading are files in [bot/](bot/README.md);
[bot/moved.md](bot/moved.md) lists the older ones in reading order.

## Engineering notes

Rules the bot seat code depends on. AGENTS.md §5 summarises them.

- Runs **in process** with the game server — no separate binary, no socket. One goroutine per bot seat, started by `Lobby.Start` and by the lobby's restore path. User-facing guide: [docs/bot.md](bot.md); architecture: [ADR 0033](decisions/0033-ai-bot-seat.md).
- Endpoints: `GET /bot/options`, `POST /games/{id}/seats/bot`, `DELETE /games/{id}/seats/bot/{player_id}` — see [docs/lobby.md](lobby.md).
- **`aiseat.Start` subscribes before it returns (#938).** The room subscription is taken on the CALLER's goroutine, so "Start returned" means "this seat is listening from now on" — the only ordering a caller can establish, since nobody schedules the runner goroutine. Taking it inside the loop left a window in which a commit reached every other seat and not this one; the first step still reads the live game, so no state was lost, but a seat that DECLINES a window parks until the next commit, and a commit that landed in the window is a wake that is never coming. Anything new that starts a runner keeps that property: do not move the `room.Subscribe()` back onto the runner's goroutine.
- **A wait in these tests must poll a MONOTONE predicate (#634).** A bot table moves on a goroutine the test does not schedule — one turn cycle of the two-seat runner fixture is ~95ms — so any condition the table merely passes through can be missed outright by a test goroutine that loses the processor for a cycle, and then either never comes true again (a 30s `waitFor` timeout) or comes true one turn late against the wrong board. `n == 1 land`, `ActiveSeat == 1` and any `== k` on a counter that keeps climbing are all that shape. Wait for a thing that has HAPPENED and stays happened — a `>=` on a monotone counter, a latch, or a tally over the runner's own decision log (`aiseat.Config.Observer`), which is a complete history rather than a sample. `waitFor` / `waitForRunner` / `waitForChan` in `runner_test.go` are the only wait primitives; the budget is a backstop, never an assertion (#848). `waitForChan` is for the handshakes that are a channel rather than a predicate — a policy reporting that it was asked, a blocking call reporting that it returned — and it exists so that a `select` on a channel against a `time.After` never has to be written here again (#1048). `internal/aiseat` now has no `select` on a channel against a `time.After` at all; what is left is two deliberate short sleeps inside negative assertions (`runner_test.go`'s 300ms block grace, `manager_decisionlog_test.go`'s 50ms after `Shutdown`), which a slow machine makes MORE likely to pass (#876).
- **A test starts runners and managers only through `startBot`, `newManager`, `newTierManager` or `startRunner` (#4219).** Each registers a `t.Cleanup` that cancels the runner and waits for `Done`, so no runner outlives its test. `defer cancel()` is not enough: it only asks, and a runner still inside a step reads process-wide hooks such as `game.CatalogTriggers` through the room's view, which races the next test when that one swaps the hook (`installTriggerLoop`, `withCatalogTriggers`). `TestNoTestStartsARunnerItDoesNotStop` fails a raw `aiseat.Start`, `aiseat.NewManager` or `aiseat.NewManagerWithConfig` in a test file.
- **The bot reads one `Spec`-level signal, and only one (#686).** `protocol.CardView.Unimplemented` — `game.Unimplemented(c)`, i.e. `c.NeedsEffect && !IsAutoCard(CatalogKey(c))`, the same bit behind the deck-upload summary and the stack overlay's `manual` chip — is what tells an `assisted` / `strong` seat that a spell it just cast resolved into silence and is a candidate for ADR 0033 §8 improvisation (`aiseat/model/improvise.go`). Two consequences for anyone changing coverage: a card that stops being flagged stops being improvised, silently; and the bit reaches the bot through the WIRE VIEW, not through the catalog, so `aiseat/` still imports nothing from `internal/game` (`heuristic/imports_test.go` enforces it). Nothing else in `aiseat/` reads a catalog signal at all — the whole point of ADR 0033 §3 is that a policy sees a filtered view and a move list.
- **Pacing is per-decision, not per-seat (ADR 0075 §2.2, sub-PR 6).** `aiseat.Config`'s base pacing is still `MinThink` 700ms, `MaxThink` 2s (5s for `strong`, which `CMDCTRL_BOT_MAX_THINK` can widen for the model tiers) — but that is only the floor now. When `Config.FollowTablePace` is set (true for every production Config: `DefaultConfig`, `ConfigFor`, every tier's `RunnerConfig`), the runner re-reads `g.Settings.BotPace` — a `game.TableSettings` field a host can change mid-game — through `TableSettingsSnapshot()` before EVERY decision and remaps `MinThink`/`MaxThink` to that preset (`fast` 0/2s, `normal` 700ms/2s, `slow` 2s/8s), so a pace change is live on a bot's very next move with no seat restart. `MaxThink` is always the larger of the preset and the Config's own value, so `strong`'s longer deadline is never shortened by a `fast` table. `FollowTablePace` defaults to **off**, which is what keeps a hand-built `Config` — the zero value tests and `NewManagerWithConfig` use to strip `MinThink` to 0 for a fast whole-game test — in charge of its own numbers regardless of what `BotPace` the game carries. Each preset also carries a `StackHold` ([ADR 0119](decisions/0119-a-stack-you-can-follow.md) §2: `fast` 0, `normal` 2s, `slow` 3s): a pass on another seat's top stack item waits until that item has been on the stack that long, measured from the commit at which the runner first saw it. It overlaps `MinThink`, re-reads the stack every 100ms, and re-enumerates if the top item changes (the window is reported as `ForcedStackChanged`). With `FollowTablePace` off, or on a stepped runner, there is no stack hold.
- **The arena lives OUTSIDE `aiseat/`**, at `server/internal/botarena/`, and that is not a style choice: `heuristic/imports_test.go` bans `internal/game` from every subpackage of `aiseat/` — including their `_test.go` files, over Imports, TestImports *and* XTestImports — because a **policy** holding authoritative state could read an opponent's hand. An arena has to hold the `*game.Game` and the `*ws.Room`, so it sits above the ban and hands each policy nothing but the filtered `aiseat.Input` a runner would. `botarena.BattleDeck` is the whole-game tests' deck moved here verbatim; the copy in `heuristic_game_test.go` stays where it is, because those tests may not import this package.

## The entries

How the bot decides is written up one entry per file in
[bot/](bot/README.md). [bot/known-limitations.md](bot/known-limitations.md) is
what it still gets wrong, and [bot/moved.md](bot/moved.md) lists the entries that
were sections of this page.
