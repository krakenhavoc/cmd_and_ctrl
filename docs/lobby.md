# Lobby HTTP API (S04)

REST surface for game creation, seat claiming, and admin bootstrap.
All responses are JSON. All errors use a uniform shape:

```json
{ "error": "<human-readable message>" }
```

Authentication transport and the full credential-precedence rules
live in [ADR 0003 — Auth and lobby architecture](decisions/0003-auth-and-lobby.md).

---

## Who is an admin (ADR 0110 §3, ADR 0112 §2)

Two kinds of session are admins, and every "admin only" or "admin" below
means either:

- the **shared token**'s session, from `POST /admin/login`
  (`role: "admin"`); and
- a **signed-in person on the allowlist, in admin mode**: any session
  with a `user_id` (identified, player or spectator) whose Discord ID is
  on `CMDCTRL_DISCORD_ADMIN_USER_IDS`, while that person has admin mode
  on. It is the same list the Discord bot uses for `/c2-end`.

Admin is decided on every request (`Config.isAdmin`) and is never in the
token, so taking an ID off the list takes effect on the next request.
The list is read at boot, so in practice that means at the next deploy.
A session with no `user_id` is never an allowlisted admin. That includes
a reclaim ticket's session for an admin's seat, which carries the seat's
Discord ID but no user. `GET /me` reports the answer as `admin`.

**Player mode** ([ADR 0112](decisions/0112-signed-in-home-player-mode-and-one-decks-page.md)
§2). Being on the list makes a person *able* to be an admin. Each
allowlisted person is in **player mode** until they switch admin mode on
with [`PUT /me/admin-mode`](#put-meadmin-mode-adr-0112-2), and it starts
off: every person on the list was in player mode the first time this
deployed. In player mode every route and gate below answers exactly as it
does for a signed-in person who is not on the list. The only extra things
they have are the switch and `admin_allowed` on `GET /me`.

- **Admin mode lasts 12 hours**, like `sudo`. A request after that sees
  player mode, and a sweep once a minute clears the mode and closes the
  person's admin WebSockets. Switching on again restarts the 12 hours.
- It belongs to the **person**, not the session: a switch reaches every
  tab and device at its next request, and nothing in any token changes.
- A switch, or a lapse, closes each of the person's WebSockets whose
  admin bit is now wrong with close code **4001**, reason `admin mode
  changed`. The client asks `GET /me` and reconnects, and the upgrade
  binds it again with the new answer. In player mode that is their own
  seat or spectator session and nothing else. When the connection it
  held needs admin mode (the seatless view, another seat, a table that
  isn't theirs), the client does not redial; it goes to the Lobby with
  "Player mode is on; this table isn't yours."
- **In the client** the switch is the Admin chip in the header's account
  menu: "Admin · until 23:40" on the accent colour while admin mode is
  on, "Player" in a muted outline while it is off. At a table, which has
  no header, the same switch is in the ⋯ menu. The shared token shows a
  static "Admin token" badge instead.
- [`POST /logout/everywhere`](#post-logouteverywhere) and
  [`POST /admin/users/{id}/revoke-sessions`](#post-adminusersidrevoke-sessions-admin-only)
  also end admin mode.
- A failure fails closed. If the server cannot load the modes at boot, it
  logs an ERROR and starts with everyone in player mode.
- With no database there are no users, so no allowlisted admins and no
  mode.

Player mode is not a defence against a stolen session: whoever holds the
session can switch admin mode back on. Revocation is that defence.

An allowlisted person joins tables the ordinary way, as their own Discord
identity. In admin mode their seat session is an admin at every table: it
can use the admin routes, pass every host-or-admin gate, and open any
table's WebSocket like the token (see `GET /ws` in
[protocol.md](protocol.md)).

Three paths exist for the Discord bot calling on other people's behalf,
and they stay on the **shared token alone** (`isServerCredential`). An
allowlisted person is a person on these paths:

- the bot's own rate buckets on `POST /deck-coverage` and the per-caller
  limits;
- `requester` on `POST /deck-requests`, which files a request in a named
  member's name. The token's own admin status does not lift that
  member's rate limits: only the member's own account, allowlisted and
  in admin mode, does ([#2052](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2052));
- `discord_id` on `POST /games/{id}/invites/dm`, which names a raw
  snowflake.

Every request an admin-only route lets through is logged at Info as
`admin action`, with the method and path and either `admin_user_id` (an
allowlisted person) or `admin_id` (the token). No token is ever logged.

## When the server is full (ADR 0148)

The server holds itself to caps on its load, its WebSocket connections
and the rate tables are created at ([ADR 0148](decisions/0148-capacity-limits-for-a-public-launch.md),
#2977). A request the server will not take because of one is answered
with a **stable code and a friendly sentence**, never a raw error:

```json
HTTP/1.1 503 Service Unavailable
Retry-After: 30

{ "error": "The server is full right now. Please try again in a few minutes.", "code": "server_full" }
```

Clients match `code`, not the sentence. It is returned by `POST /games`,
`POST /games/practice`, `POST /games/{id}/seats/bot` (the table-load cap),
and `POST /games/{id}/join`, `POST /join` and `POST /games/{id}/spectate`
(the connection cap). Everything else about a table that already exists
is outside the caps: a human taking a seat at it, starting it, playing
it, and a seated player reconnecting are never refused. A socket turned
away at the connection cap is told the same thing over the WebSocket
([protocol](protocol.md#server-full)).

| Variable | Default | |
|---|---|---|
| `CMDCTRL_MAX_TABLE_LOAD` | `180` | Weighted load ceiling over unended, unarchived tables; `0` is no cap. |
| `CMDCTRL_LOAD_WEIGHT_TABLE` / `_HUMAN_SEAT` / `_BOT_SEAT` | `2` / `1` / `2` | A table costs the first plus the second per human seat and the third per bot seat: a four-human table is 6 (30 of them, the owner's 120-player target, fill the default cap), a four-bot table 10 (18 fit, under the ~31 prod collapsed at). |
| `CMDCTRL_MAX_WS_CONNECTIONS` | `400` | Live sockets; a seated player and an admin are never refused. `0` is no cap. |
| `CMDCTRL_CREATE_ACCOUNT_BURST` / `_INTERVAL` | `3` / `30s` | Per-account table creation (429 over). |
| `CMDCTRL_CREATE_IP_BURST` / `_INTERVAL` | `6` / `20s` | Per client IP, for `POST /games` and `POST /games/practice` (429 over); the admin token is exempt. |

A malformed value fails the boot naming the variable. The load, the
connections, the caps and the number of refusals are Prometheus metrics
(`cmdctrl_capacity_*`) and are shown on
[`GET /admin/live`](#get-adminlive-admin-only) as `capacity`.

**The boot restore pass respects the load cap.** When a restart would
bring back more tables than the cap allows (the crash-loop #2978
measured), the tables with people at them come back first, then the most
recently active, first-fit by cost. The rest are **deferred**: their
restore points stay on disk untouched and their rows are left as they
were (not ended), so the next boot, or a raised cap, restores them; until
then they read as "game not found". The boot log names each one and
`cmdctrl_boot_restore_deferred_games` counts them. `DELETE
/games/{id}` still removes a deferred table. An admin brings deferred
tables back **without a restart** with
[`POST /admin/capacity/restore-deferred`](#post-admincapacityrestore-deferred-admin-only)
once load has freed up. The `RestoreDeferredGames` alert says when there
are any ([monitoring](monitoring.md#alerts)).

**Idle tables are closed** ([ADR 0211](decisions/0211-closing-idle-tables.md),
#4562), so an abandoned table stops holding the load cap and its
creator's three open tables. A sweep every 5 minutes (`Lobby.RunIdle`,
`lobby/idle.go`) closes:

| Variable | Default | Closes |
|---|---|---|
| `CMDCTRL_IDLE_LOBBY_TABLE_AFTER` | `24h` | an unstarted table with no activity: a seat joining or leaving (a rematch accept included), a deck, a bot added or removed, a setting, the host passing on, voice, #lfg or results switched, an invite rotated or DMed, a seated person's chat line, the start. Not a spectator, a preview, a read, a reconnect or the admin. |
| `CMDCTRL_IDLE_GAME_AFTER` | `48h` | a started game with no move by a person or an agent: an action, a bundle or an undo for their own seat, the opening roll, a mulligan, a table roll, a settings change, an away answer or a take-back. Not a bot's, a stand-in's or the admin's commit, and not chat. Warned 12 hours before (a quarter of the threshold when that is shorter) with a line in the game's log, and never closed within an hour of its warning. |
| `CMDCTRL_IDLE_BOTS_AFTER` | `1h` | a started game left to its bots (every seat still in it is a bot or a stand-in) with no socket on any person's seat, conceded players included. |

`0` switches a cleanup off. Nothing is closed within an hour of the table
coming into the process (a create, the boot restore, a hot restore of a
deferred table), and deferred tables are never touched. The close is an
archive, recorded exactly as an admin's (`archived_at`, no `outcome`, no
winner, `cmdctrl_games_ended_total{outcome="closed"}` once, no statistics,
no result post, no rematch, bots stopped, voice room and #lfg post
removed, sockets evicted), plus `games.closed_reason` (`idle_lobby`,
`idle_game` or `idle_bots`) and one `idle_close` line in the game's log.
The sweep writes `games.last_active_at` when the table's activity moves,
so the clock survives a restart (a row without it starts its clock when
it is loaded). `DELETE /games/{id}/archive` brings a closed table back
with a fresh clock and clears the reason; after **48 hours** an
idle-closed table is unloaded: its room, restore point and snapshot are
removed (the replay is kept) and its row is written `ended`, still
archived and with no outcome.

**Telling people** (ADR 0211 §6). When a started game is warned, its
view carries `idle_close_at` ([protocol.md](protocol.md)) until the next
move by a person, and the table shows one line over the action dock:
"This game closes at 21:14 on Friday unless someone moves". The people
still playing their own seats who have the "Your turn" DM switch on, and
are away, get one Discord DM saying when it closes
(`cmdctrl_dm_notifications_total{kind="idle_warning"}`, see
[notifications](#get-menotifications-and-put-menotifications-adr-0162)).
A table the sweep closed says why in [`GET /me/games`](#get-megames)
and the [admin views](#get-admingames) (`closed_reason`). A game left to
its bots is **played out at the fast bot pace** while nobody is at the
table, so it reaches a real result (owner decision 2): the sweep turns
the play-out on, and off again when a person's seat has a socket, which
also turns it off at once on connecting. The table's own pace setting
is never changed, and the one-hour close stays as the backstop for a
game that stalls. One such game plays out fast at a time (`MaxPlayOuts`); the
others keep their pace and take a turn on a later sweep.

**The Discord join at the connection cap.** `GET /auth/discord/callback`
is a browser navigation, so a JSON 503 would be shown as a blank page. At
the connection cap, an invite-link callback does **not** claim the seat:
it answers **302** to `/#/games/{id}/join?error=server_full&t={invite}`
(no session in the URL), and the join page opens with the same friendly
sentence and its Discord button for the retry. The sign-in itself is
recorded. The login-page flow (no table named) and the link flow are not
affected: they open no socket.

## Public routes (no credential required)

### `POST /admin/login`

Exchange the shared admin token for an admin session.

**In the client, the token's form is on `#/admin` only**
([ADR 0112](decisions/0112-signed-in-home-player-mode-and-one-decks-page.md)
§2 item 8, S57). `#/login` is for signed-out visitors and has no token
form or link to one; operators open `#/admin` directly. What `#/admin`
shows:

| Browser holds | `#/admin` |
|---|---|
| no session | the token form |
| the token's own session | goes to `#/lobby` |
| an allowlisted person, in either mode (once `GET /me` has said `admin_allowed`) | goes to `#/lobby`, where the Admin chip is in the header's account menu |
| any other session (a signed-in person not on the list, a guest seat, a spectator) | the token form, with a note that it replaces this browser's session. A signed-in person's session is set aside and comes back when the token's session ends ([ADR 0110](decisions/0110-remember-me.md) §1 item 6). |

Every session that opens `#/login` goes to `#/lobby`, the signed-in
home, where the "Join a table" card and the header's account menu are
(ADR 0112 §1).

**Request**

```json
{ "token": "<CMDCTRL_ADMIN_TOKEN>" }
```

**Response 200**

```json
{
  "token": "<opaque base64url>",
  "expires_at": "2026-04-14T08:00:00Z",
  "principal": {
    "role": "admin",
    "admin_id": "<uuid>",
    "issued_at": "2026-04-13T20:00:00Z",
    "expires_at": "2026-04-14T08:00:00Z"
  }
}
```

Also sets the `cmdctrl_session` HttpOnly cookie.

**Errors**

| Status | Reason |
|---|---|
| 401 | invalid admin token |
| 503 | admin login disabled (no `CMDCTRL_ADMIN_TOKEN` set) |

### `POST /games/{id}/join`

The invite-link flow. An invite token minted at game creation is
enough to claim a seat and mint a RolePlayer session.

**Request**

```json
{
  "invite_token": "<token from invite URL ?t= param>",
  "name": "Alice"
}
```

**Response 200**

```json
{
  "token": "<session token>",
  "expires_at": "2026-04-14T08:00:00Z",
  "principal": {
    "role": "player",
    "game_id": "<game uuid>",
    "player_id": "<new player uuid>",
    "name": "Alice",
    "issued_at": "2026-04-13T20:00:00Z",
    "expires_at": "2026-04-14T08:00:00Z"
  },
  "game": { "...GameMeta without invite_token..." },
  "player_id": "<new player uuid>"
}
```

Sets the `cmdctrl_session` cookie. Subsequent calls to `/ws?game=<id>`
automatically bind to this seat.

The session is **optional** here too (S34 sub-PR 4,
[ADR 0051](decisions/0051-user-database.md)). When the request carries
a signed-in person's session, that person takes the seat as
themselves: the seat gets the session's Discord name and avatar,
`seats.user_id` is their users row, `name` in the body is ignored, and
the minted principal carries `user_id` and the `discord_*` fields. A
signed-in session is an `identified` one, or a `player` or `spectator`
one with a non-nil `user_id` (the same person at their next table).
Any other session, and a credential that no longer validates, joins by
`name` exactly as before.

**One seat per person.** A signed-in person who already holds a seat at
the table, and a guest whose request carries the session of a seat they
hold there (#8870), get the **409** `you already hold a seat at this
table`, agent joins included. A guest is known only by that session,
so two browsers always get two seats, and a guest whose seat was removed
may join again. The Discord sign-in that carries an invite sends such a
guest back to the join page, which offers the seat they hold.

**A host's personal block** ([ADR 0213](decisions/0213-friends-recently-played-with-and-live-presence.md)
§3). A signed-in person the table's host has blocked
([`PUT /me/blocks/{user_id}`](#get-meblocks-get-put-and-delete-meblocksuser_id))
cannot take a seat at that table, by this route, by
[`POST /join`](#post-join) or by the Discord sign-in that carries an
invite. The refusal is the **401** a wrong or rotated invite gets, same
status and same body, so it never says there is a block. It applies to
the host's block of the joiner only: a joiner who blocked the host is
seated, a guest is not affected, and it follows whoever hosts at that
moment (the host seat, or the signed-in creator while nobody has sat
down). It does not unseat anyone already at the table, who is told they
are seated as before (the host's Remove control is for that), and it
does not reach spectating. `GET /games/{id}/preview?t=<player invite>`
answers the same 401 to a blocked person who sends a signed-in session,
and a seated person still sees their own table there.

**A scheduled table's held seats** ([ADR 0215](decisions/0215-scheduled-games-discord-scheduled-events-and-rsvp-seats.md)
§3). A table opened from a plan holds its seats for the people who
reserved them until 10 minutes after the start, and has the plan's
number of seats. The holder of a seat joins by this route as usual (or
by [`POST /scheduled/{id}/claim`](#post-scheduledidclaim), with no
invite). Anyone else takes a seat nobody holds, or is refused **409**
`{"code": "seats_reserved", "reserved_until": <ms>, "error": "The other
seats are reserved until 19:40 UTC"}`; `reserved_until` is when the last
hold runs out, for the client to show in the viewer's zone. A full table
is the usual **409**.

**Lifetime** ([ADR 0110](decisions/0110-remember-me.md) §1, S55): a
signed-in joiner's seat session expires at the same instant as the
session they joined from, so `expires_at` is that session's, not
12 hours from now. A guest's seat session lasts `CMDCTRL_SESSION_TTL`
(12 hours by default). The same rule holds for every route that mints
a session; see [Session lifetimes](#session-lifetimes-adr-0110-1).

**An agent seat** ([ADR 0122](decisions/0122-an-agent-at-the-table-a-local-mcp-seat.md)
§7, S62). An AI agent's MCP client declares itself with an extra body
field:

```json
{
  "invite_token": "<token>",
  "name": "Claude",
  "agent": { "client": "claude-code" }
}
```

`client` is the MCP client's `clientInfo.name`. The server lower-cases
it, replaces every character outside `[a-z0-9._-]` with `-`, trims
leading and trailing `-` and cuts it to 32 characters. An empty result,
or `"agent": {}`, is `"unknown"`. Any `agent` object makes the seat an
agent seat:

- It is a **guest** seat. A request that carries a signed-in person's
  session (as above: `identified`, or `player` / `spectator` with a
  `user_id`) is refused with **400** `an agent seat joins as a guest`,
  rather than seating the person. So an agent seat never has a
  `user_id` or a Discord identity.
- The seat carries `is_agent: true` and `agent_client` in every seat
  list (`GET /games`, `GET /games/{id}`, the invite preview, the join
  response) and in the game view's `PlayerView`
  ([protocol.md](protocol.md)), for every viewer.
- **The badge never comes off.** It is set in the same commit that
  adds the seat, and no route, action, setting, reclaim, restart or
  admin path clears it. It rides the engine snapshot, so it needs no
  database column.
- It **never hosts** ([The table host](#the-table-host)) and **cannot
  link Discord** ([`GET /auth/discord/link`](#get-authdiscordlink)).
- It is a declaration by a cooperating client. A client that does not
  send `agent` is not marked, and the server cannot tell it from a
  person.

**Errors**

| Status | Reason |
|---|---|
| 400 | empty name; a name on the filter's list (`code: "name_not_allowed"`, see [Moderation](#moderation-2984)); or `agent` with a signed-in session (`an agent seat joins as a guest`) |
| 401 | invite token did not match; also the answer to a person the table's host has blocked (a personal block, above) |
| 403 | the table removed and blocked this person (`code: "blocked_from_table"`, see [Moderation](#moderation-2984)) |
| 404 | game not found |
| 409 | game already started, game full, or the caller already holds a seat at this table; a guest's name is already in use at the table (`code: "name_taken"`, below); or the table has been archived (`code: "game_closed"`) |
| 503 | the connection cap is full: `code: "server_full"`, nothing was seated (see [When the server is full](#when-the-server-is-full-adr-0148)) |

**Names (#8845).** A guest, an agent seat included, is refused a name that
any seat at the table has, a bot's included. Names are compared as a block
on a guest is, so `ana` matches `Ana`, except that the digits and the
letters of other alphabets a block ignores count too
(`moderation.SameName`): `Player 2` and `Player 6` are two names. A signed-in
person keeps their own name whoever else has it, and so do a rematch seat
and a member claiming a held seat at a scheduled table. Someone the
sign-up gate seats as a guest under their Discord name goes back to
`/#/games/{id}/join?error=name_taken&t={invite}` to type another.

---

### `POST /join`

The login-page flow: the same seat claim as above, but the caller has
only an invite **code** and no game id — the shape you get when
somebody pastes a code out of a Discord message rather than clicking a
link. The server resolves the table from the code itself
(`Lobby.FindByInvite`).

Player invites only; a spectator code does not resolve here. Archived
tables are skipped, so a stale code from an old chat message reads as
expired rather than quietly reopening one.

**Request**

```json
{
  "invite_token": "<invite code>",
  "name": "Alice"
}
```

The session is **optional**, and decides where the seat's identity
comes from:

| Session attached | Behaviour |
|---|---|
| `identified` (Discord sign-in, no seat yet) | Name and avatar come from the Discord identity; `name` in the body is ignored |
| `player` or `spectator` with a non-nil `user_id` (a signed-in person already at a table) | The same: they take a seat at the code's table as themselves ([ADR 0110](decisions/0110-remember-me.md) §1 item 3, S55) |
| none, or a credential that no longer validates | Classic manual join — `name` is required |
| `admin`, or a guest's `player` / `spectator` (no `user_id`) | 409 — a guest has no identity to carry to a second table, and the admin token is not a person |

The body takes the same optional `agent` field as
[`POST /games/{id}/join`](#post-gamesidjoin), with the same rules: the
seat is a badged guest seat, and an `agent` join with a signed-in
session (the first two rows) is a **400** `an agent seat joins as a
guest` instead of a seat for that person. With no session it joins as a
guest agent. A guest's or the admin's session is the 409 above, as for
any join here.

**Response 200** — identical to `POST /games/{id}/join`, cookie
included. On the Discord path the principal also carries `discord_id`,
`discord_username`, `discord_global_name` and `discord_avatar_hash`,
and `user_id` is the signed-in person's users row, copied from the
session they joined with (S34, [ADR 0051](decisions/0051-user-database.md)
decision 3). `user_id` is the nil uuid for a guest seat and for
everyone on a deployment with no database. A signed-in joiner's seat
session expires with the session they joined from; a guest's lasts
`CMDCTRL_SESSION_TTL`.

The identity session stays valid afterwards: it is how the same person
joins a second table later without signing in to Discord again. On its
own it can do nothing else — the WS authorizer refuses it outright.

**Errors**

| Status | Reason |
|---|---|
| 400 | empty name on the anonymous path; a name on the filter's list (`code: "name_not_allowed"`); or `agent` with a signed-in session |
| 401 | no live table has that invite code (an archived one reads the same way) |
| 403 | the table removed and blocked this person (`code: "blocked_from_table"`) |
| 409 | game already started, game full, a session that already belongs to a table, or the signed-in person already holds a seat at this table |

Since S34 sub-PR 4 a seat claimed on the Discord path records its
person in `seats.user_id`. One person holds at most one seat per
table, because reclaiming a seat by user
([`POST /me/games/{id}/session`](#post-megamesidsession)) looks up
"the seat whose `user_id` is yours".

---

### `POST /games/{id}/reclaim`

Redeem a **seat-reclaim ticket**: a one-shot, short-lived credential
minted by an admin (see
[`POST /games/{id}/seats/{player_id}/reclaim`](#post-gamesidseatsplayer_idreclaim-admin-only))
that returns one specific player to their own seat in a game that has
already started.

Public by necessity — the caller has lost their session, which is the
whole problem — so the ticket **is** the credential. Rate-limited in
the same bucket as `/join` and `/spectate`.

**Request**

```json
{ "ticket": "<the ?t= value from the reclaim link>" }
```

There is deliberately no `name` field: the seat already has one, and
accepting a label here would make reclaim a way to rename another
player.

**Response 200** — the same `sessionResponse` shape as `/join`: a
RolePlayer session bound to the seat's `(game_id, player_id)`, with
the seat's Discord identity copied onto the principal so the avatar
renders exactly as it did before the disconnect. Both invite tokens
are stripped from the embedded `game`.

The session it mints has **no `user_id`** and lasts
`CMDCTRL_SESSION_TTL`: the ticket is the whole credential, and copying
a seat's Discord fields never makes the holder that person. One
exception ([ADR 0110](decisions/0110-remember-me.md) §1 item 4, S55):
when the request **also** carries a valid signed-in session (cookie or
bearer) whose `user_id` owns this seat, the redemption is the same
thing as [`POST /me/games/{id}/session`](#post-megamesidsession), and
the session carries that `user_id` and expires with the session it
came from. A signed-in session for anyone else changes nothing.

**Errors**

| Status | Reason |
|---|---|
| 401 | unknown, expired, already-redeemed, or wrong-table ticket — all four answer identically, on purpose |
| 403 | the seat left the table between minting and redemption |
| 404 | game not found |
| 409 | the table has been archived |

### `GET /catalog`

The public card catalogue ([ADR 0042](decisions/0042-card-catalog-page.md),
`server/internal/catalog`): every card the engine automates, joined to its
Scryfall printing, with how faithfully it is implemented. The client's
`#/catalog` page renders it. No session is needed, and none is read.
`Cache-Control: public, max-age=300`. The body is computed from the registry
and the loaded Scryfall dump on each request (the dump changes only on a
reload), and with no dump loaded it still lists the cards by name.

**Response 200** (abridged)

```json
{
  "counts": { "total": 3, "full": 2, "caveats": 0, "unreviewed": 1, "missing": 0 },
  "cards": [
    {
      "oracle_id": "…", "scryfall_id": "…", "name": "Sol Ring",
      "type_line": "Artifact", "types": ["artifact"],
      "completeness": "full",
      "sets": ["spm", "ltr", "cmm"]
    }
  ],
  "sets": [
    {
      "code": "spm", "name": "Marvel's Spider-Man", "released": "2026-09-26",
      "total": 188, "full": 118, "caveats": 2, "unreviewed": 0, "unsupported": 68
    }
  ]
}
```

- `cards[].completeness` is `full`, `caveats` or `unreviewed`, never absent;
  `caveats` are the player-facing sentences and are present when it is
  `caveats`. A `full` card built under an owner-adopted reading of Un text
  ([docs/rulings/un-readings.md](rulings/un-readings.md)) also carries one
  sentence naming that reading.
- `cards[].sets` (#4790, additive, omitted when empty) are the codes of the
  sets the card is printed in, newest set first. Each is a `sets[].code`.
- `sets` (#4790, additive, omitted with no dump loaded) is the set picker's
  data, newest set first (by `released`, then `code`). It counts a set's
  **unique cards** (oracle ids), not printings, and leaves out what is not a
  card a player could play: tokens, double-faced tokens, emblems, art-series
  and memorabilia records, planes, schemes and vanguards, digital-only
  printings and basic lands. A set left with no card is not listed.
  `full`, `caveats` and `unreviewed` split the set's catalogued cards by
  `completeness`, and `unsupported` is the rest, so `full + caveats +
  unreviewed + unsupported == total`. `released` is the date most of the
  set's printings carry, and `name` falls back to the upper-cased code when
  the dump has none. Only counts are published for the cards that are not
  supported: no names, no art.

### `GET /roadmap`

The public engine roadmap ([ADR 0092](decisions/0092-public-roadmap-and-site-portal.md)):
every keyword, mechanic and engine gap in `server/internal/roadmap`'s
registry, with a status a player can read. The client's `#/roadmap`
page renders it. No session is needed, and none is read.

It was public before `GET /catalog` was (that one is public too now,
ADR 0156), because of what the body holds (ADR 0092 Decision 1): card **names** and caveat sentences this
repository wrote. It never holds card art, an image URL, a Scryfall
printing ID or oracle text. `roadmap`'s handler tests fail if an
`image`, `oracle_text`, `scryfall_id` or `engine_notes` key appears
anywhere in the body.

The body is fixed for the life of the binary, so the server encodes it
once. `Cache-Control: public, max-age=300`, the same as `/catalog`.
`GET` and `HEAD` only; any other method gets 405.

**Response 200**

```json
{
  "counts": {
    "implemented": 90,
    "partial": 13,
    "missing": 9,
    "cards": { "total": 2378, "full": 2039, "caveats": 282, "unreviewed": 57 }
  },
  "next": ["abilities-granted-to-other-permanents", "extra-combats"],
  "items": [
    {
      "slug": "extra-combats",
      "name": "Extra combat and main phases",
      "kind": "seam",
      "status": "missing",
      "summary": "Spells and abilities that give you an additional combat phase, ...",
      "missing": "The turn's phases are fixed, so nothing can add another combat or main phase yet.",
      "issue": 753,
      "unblocks": 28,
      "waiting": ["Relentless Assault", "Aggravated Assault", "Seize the Day"]
    },
    {
      "slug": "cascade",
      "name": "Cascade",
      "kind": "mechanic",
      "status": "implemented",
      "summary": "When you cast a spell with cascade, reveal cards ...",
      "rules": ["702.85"],
      "examples": [
        {
          "name": "Bloodbraid Elf",
          "oracle_id": "3f0c9466-5ab9-4205-a84f-b4b27b5a678e"
        }
      ]
    }
  ]
}
```

- `counts.implemented` / `partial` / `missing` count registry items.
  `counts.cards` is the card catalogue's own tally by declared
  completeness: the numbers the public `#/catalog` page shows,
  published as bare numbers.
- `next` is the "up next" list, as slugs in order: pinned items first,
  then unfinished items ranked by `unblocks` plus the number of
  `waiting` cards, at most six.
- `kind` is `keyword`, `mechanic` or `seam` (an engine gap). `status`
  is `implemented`, `partial` or `missing`.
- `missing` says what does not work yet; absent on an implemented item.
- `examples` (at most three) are fully automated cards that use the
  item. `partial_examples` (at most three) are cards that work with a
  gap this item explains, each with its first caveat. `waiting` are
  cards known to be blocked on it.
- `issue` is the tracking issue on the public repository and `adr` the
  decision record's file name. Either may be absent, as may `rules`,
  `pin` and `unblocks`.


### `GET /draft/sets`

Which sets can be drafted ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §4, #5437; `server/internal/draftpacks`).
Public, no session, read-only, `Cache-Control: public, max-age=300`. It
generates and opens no pack: drafting is #5438.

```json
{
  "sets": [
    {
      "code": "blb",
      "name": "Bloomburrow",
      "released": "2024-08-02",
      "booster": "play",
      "cards": 266,
      "draftable": false,
      "blockers": ["A Card Name", "Another Card Name"]
    }
  ],
  "draftable": 0
}
```

(The example's numbers are illustrative.)

- `sets` is every set a pack can be made for, newest first: a `core`,
  `expansion`, `masters` or `draft_innovation` set whose booster cards
  include a common, an uncommon, and a rare or mythic. A set's booster
  cards are the printings Scryfall flags with `booster`. Scryfall flags none
  of the printings of some sets (Star Trek, Secrets of Strixhaven and TMNT
  on 2026-11-11, #5689); for a set none of whose printings is flagged, they
  are its main run instead: the printings numbered 1, 2, 3, ... up to the
  first number with no plain-frame, non-promo printing. That leaves out the
  showcase, extended-art and borderless reprints that follow the run, promos,
  lettered numbers and the basic lands past the run, and so gives the same
  cards the flag gives a set that has it. A set with any flagged printing is
  read by the flag alone.
- `booster` is the kind of retail booster the set's packs are modelled on,
  the draftable booster of the set's era, chosen from its `released` date:
  `"play"` for a set released on or after 2024-02-09, `"draft"` for an older
  one. Set and collector boosters were never draft products and are not
  modelled.
- `cards` counts the different cards the set's packs can contain, basic
  lands included when the booster has a basic land slot.
- `draftable` is true only when every one of those cards is in the catalog
  as Full. `blockers` names the ones that are not, sorted; it is empty for a
  draftable set. The check uses the set's own booster, so a slot it does not
  have cannot block (a draft booster from before mythic rares holds no
  mythic). Basic lands never block (the catalog registers none: the
  engine plays them as they are). The verdict is computed from the catalog
  and the dump on the first request after a boot or a dump reload, never
  from a list someone keeps.
- The top-level `draftable` is the number of draftable sets.
- With no dump loaded the body is `{"sets":[],"draftable":0}`.

A pack is an approximation of the retail booster the set was drafted with,
by release date (`draftpacks.Eras`):

| Released | Booster | Cards | Slots |
|---|---|---|---|
| on or after 2024-02-09 | play | 14 | 7 commons, 3 uncommons, 1 rare or mythic (1 mythic in 7), 1 basic land, 1 wildcard, 1 foil (drawn as a plain card) |
| 2008-10-03 to 2024-02-08 | draft | 15 | 10 commons, 3 uncommons, 1 rare or mythic (1 mythic in 8), 1 basic land |
| before 2008-10-03 | draft | 15 | 11 commons, 3 uncommons, 1 rare |

The play and draft shapes, and the wildcard's and foil's rarity splits, are
read from MTGJSON v5's collation of each set's draft product
(`data.booster.play` from MKM on, `data.booster.draft` before it; fetched
2026-11-18). Each constant in `draftpacks/recipe.go` names its source; the
1-in-8 mythic rate of an uncollated draft booster is the rate Wizards
announced with Shards of Alara. `draftpacks/overrides.json` has an entry,
derived from that data and citing it, for each of the 22 collated sets:
WOE, LCI, MKM, OTJ, BLB, DSK, FDN, DFT, TDM, FIN, EOE, SPM, TLA, MOM, ONE,
BRO, DMU, SNC, NEO, VOW, MID and AFR. An entry sets the set's own mythic
rate and wildcard and foil splits, and its bonus slots. A bonus slot takes
the place of another slot (a common unless it says otherwise) 1 time in N,
and draws from a whole set, a collector-number range or a list of
printings:

| Set | Bonus slot | Rate | In place of |
|---|---|---|---|
| WOE | Enchanting Tales (`wot` 1–83) | every pack | a common |
| MOM | Multiverse Legends (`mul` 1–65) | every pack | a common |
| BRO | Retro Artifacts (`brr` 1–126) | every pack | the basic land |
| OTJ | Breaking News (`otp` 1–65) | every pack | a common |
| OTJ | The List (`big` 1–30, `spg` 29–38) | 1 in 5 | a common |
| MKM | The List (40 `plst` printings, `spg` 19–28) | 1 in 8 | a common |
| BLB, FDN | Special Guests (`spg` 54–63, 74–83) | 1 in 67 | a common |
| DSK, DFT, TDM | Special Guests (`spg` 64–73, 84–93, 104–113) | 1 in 64 | a common |
| EOE | Special Guests (`spg` 119–128) | 1 in 56 | a common |
| EOE | Stellar Sights (`eos` 1–45) | 1 in 8, 1 in 80 | the wildcard, the foil |
| FIN | Through the Ages (`fca` 1–64) | 1 in 3 | a common |
| SPM | Source Material (`mar` 1–40) | 1 in 24 | a common |
| TLA | Source Material (`tle` 1–61) | 1 in 26 | a common |

A bonus card counts toward `cards` and can block its set like any other.
LCI's land slot is a full-art Cave, a common of the set, so LCI's entry
has an eleventh common and no basic land. Not modelled: foils (a draft
booster's foil stays a common, a play booster's is a plain card),
DMU's legendary uncommon or rare slot, MOM's battle slot, the double-faced
card slots of LCI, MOM, NEO, VOW and MID (their cards are drawn by rarity),
ONE's prototype praetors, BRO's mech basic land, and the rarity weights
inside a bonus sheet (a bonus card is drawn evenly). A set with no release
date in the data gets the play booster. One printing of each card, no
treatments, no tokens. The client's `#/draft/sets` page renders this list, names each
set's booster and says packs are approximations.

### `GET /draft/sets/{code}/archetypes`

A draftable set's ten colour pairs, with the gold uncommons that name each and
a short written label ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md)
§7, amendment 2026-11-11, #5703; `server/internal/draftpacks/archetypes.go`).
Public, no session, read-only, `Cache-Control: public, max-age=300`, for the
same reason `GET /draft/sets` is: it is card data. A set that is not in that
list or not draftable is a **404** (`{"error":"not a draftable set"}`).

```json
{
  "set": "blb",
  "name": "Bloomburrow",
  "pairs": [
    {
      "colors": "WU",
      "label": "Birds and flyers",
      "signposts": [
        { "id": "<printing id>", "oracle_id": "<oracle id>", "name": "Plumecreed Mentor", "mana_cost": "{1}{W}{U}" }
      ]
    }
  ]
}
```

- `pairs` is always the ten two-colour pairs, allied first (`WU UB BR RG WG`),
  then the enemy pairs (`WB UR BG WR UG`). `colors` is the pair's two letters in
  WUBRG order.
- `signposts` are the set's uncommons whose colours are exactly two, of that
  pair, read from the set's pack pool (a double-faced card by its front face),
  sorted by name. A set with a gold uncommon for only some of its pairs
  (Tarkir: Dragonstorm, The Hobbit, TMNT, Secrets of Strixhaven, Marvel's
  Spider-Man) has an empty list for the rest. `id` is a printing the
  public `GET /draft/image/{id}` serves.
- `label` is a short written label, two to four words, from
  `draftpacks/archetypes.json`: written for this repository from the set's own
  signpost cards and the mechanics printed on its cards in those colours. It is
  absent for a pair with no gold uncommon, because the data supports no name
  there. The owner reviews every label; they are not generated.

The client's `#/draft/sets` page opens a set's pairs on demand, and the draft room
shows the same list in a collapsible panel for the set being drafted.

### Drafts: `POST /draft`, `GET /draft/{id}`, `POST /draft/{id}/join`, `/start`, `/leave`, `/match`

A booster draft ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §5, #5438; `server/internal/draft`, `server/internal/lobby/drafts.go`).
A draft is its own lobby object, not a game: an id, a host, a set, a pick
mode and 2 to 8 seats. It lives in memory only. A restart or a deploy ends
every draft, and nothing about a person is stored (ADR 0222 §9: a finished
draft is first persisted by slice 6, #5440).

All five routes are **public**: none sits behind `auth.Middleware`, so a
visitor can draft against bots with no sign-in, as they can play a practice
game. Who the caller is comes from the session they happen to carry, read
the way `POST /games/{id}/join` reads one.

**The seat token.** Creating or joining a draft answers with a `token`: a
session of role `drafter`, minted by the same authenticator as every other
session, bound to that draft and seat. It is **not** set as the session
cookie, so a signed-in person stays signed in and a guest gets no cookie at
all. Send it as `Authorization: Bearer <token>` on `/start` and `/leave`,
and as `?token=` on the draft socket. On these routes the header and the
query are read before the cookie. A drafter session opens nothing else: the
game socket and every `/games` route refuse it. A signed-in person's seat
token expires with the session it was minted from (ADR 0110 §1); a guest's
lasts the session TTL.

#### `POST /draft`

```json
{ "name": "Friday draft", "set": "blb", "mode": "pick_one", "seats": 8, "pick_seconds": 60,
  "build_seconds": 900, "build_untimed": false, "best_of": 1 }
```

- `set` is a set code from `GET /draft/sets` whose `draftable` is true. Any
  other set is a **422** (`code: "set_not_draftable"`): the check is the
  same one that page shows, computed from the catalog on every create.
- `cube` takes the place of `set`: the id of one of the caller's own
  [cubes](#cubes-get-post-mecubes-get-put-delete-mecubesid) ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md)
  §8, #5441). Send one of the two; both is a 400, neither is a 400. The
  cube is shuffled from the draft's seed and cut into packs of `pack_size`
  cards with no rarity slots, and no card is dealt twice in a draft.
  Everything after the packs is the same draft. Refusals:
  - **403** `cube_needs_sign_in` for a caller who is not a signed-in
    person. A visitor drafts a set.
  - **404** for an id that is not a cube of the caller's, the answer a
    cube that does not exist gets.
  - **422** `cube_not_ready` when the cube's check does not pass (a card
    that is not Full in the catalog, an unknown name, a repeated card in a
    singleton cube, or no cards). The message names the first five cards.
    The check runs against the catalog as it is at the create.
  - **422** `cube_too_small` when the cube holds fewer than
    `seats` x 3 x `pack_size` cards. The message states the sum.
  - **503** with no database, where there are no cubes.
- `pack_size` is the cards in a cube's packs: 9 to 20, default 15. With
  `set` it is a 400: a set's packs have their own size.
- `mode` is `"pick_one"` (the default) or `"pick_two"`. Pick two is allowed
  at any number of seats; the client offers it by default at 4.
- `seats` is 2 to 8 (default 8).
- `pick_seconds` is the pick timer, 15 to 300 (default 60).
- `build_seconds` is the deckbuilding timer that follows the last pick, 120
  to 1800 (default 900).
- `build_untimed` (boolean, default false; #5700) builds with no timer: the
  draft has no build deadline, nobody is built for on time, and the rounds
  begin when the last person has submitted. Bot seats are still built at
  once. Sending it with `build_seconds` is a 400. A person with no socket
  for 10 minutes (counted from when the build began, or from when their
  last socket went if that was later, and from the start again whenever
  they come back) is built for by the server's deck builder, so one person
  who has left cannot hold the rounds back. A person whose page is open is
  never built for. Applies to a set draft and a cube draft alike.
- `best_of` is the length of the draft's matches: 1 (the default) or 3.
- `name` is optional, at most 80 bytes, and goes through the name filter
  (400 `name_not_allowed`, as on `POST /games`). Blank gets a generated
  name, like a table.
- `replace` is optional: the id of the caller's own unfinished draft that
  this one may end although other people are in it (below). It is ignored
  from a visitor. 400 when it is not an id.

Who may create:

- **A signed-in person** gets a draft with an invite link, and is its host.
  They may hold one unfinished draft at a time; a new one closes the old,
  for everyone in it. When a person other than the creator holds a seat in
  the old one (connected or not; a bot is nobody), the create is refused
  first (#9237):

  ```json
  { "error": "you already have a draft going with other people in it, and creating another ends it",
    "code": "draft_running",
    "running": { "id": "...", "name": "Friday draft", "others": 2 } }
  ```

  That is a **409**, and nothing has ended. The page asks the person, and
  confirms by sending the create again with `replace` set to `running.id`.
  Any other id is refused the same way, so an answer given about one draft
  never ends another. A draft nobody else is in is replaced without asking,
  and one whose rounds are over is never touched. A create the server
  refuses for any reason leaves the old draft running.
- **Anyone else** (a visitor) gets a **solo** draft: `solo: true`, no
  invite, and every other seat is a bot. Nobody can join it. This is the
  same line `POST /games` draws: a visitor plays against bots, and a table
  other people join is made by someone signed in.

Limits: the per-address creation bucket of `POST /games`
(`CMDCTRL_CREATE_IP_BURST` / `_INTERVAL`), a visitor's own bucket of 3 per
10 minutes per address, and the load cap (below). **201**:

```json
{ "token": "...", "expires_at": "2026-11-11T20:00:00Z", "draft": { } }
```

`draft` is the caller's [draft view](protocol.md#the-draft-socket-draftidws).
A cube draft's view and preview carry `"cube": true`, an empty `set`, the
cube's name as `set_name` and `"booster": "cube"`. The cube's name is the
only thing about the cube the other drafters are shown, beside the cards
they are dealt, and it is what a signed-in drafter's
[finished-draft record](#get-medrafts-and-get-medraftsid) keeps as `set_name`.

#### `GET /draft/{id}?invite=<code>`

What an invite page shows before joining. Needs the invite (or a seat
token of that draft). 404 for an unknown draft or a wrong invite, the same
answer for both. One 404 says more, and only to a seat token of the draft
asked about that is older than the running server: `code:
"draft_lost_in_restart"` (#9238). A draft is in memory only, so the restart
since then ended it if nothing had before. The page asks this route when its
socket cannot reconnect, because a browser cannot read a refused upgrade.

```json
{ "id": "...", "name": "Friday draft", "set": "blb", "set_name": "Bloomburrow",
  "mode": "pick_one", "seats": 8, "taken": 3, "state": "lobby", "host": "Ian" }
```

#### `POST /draft/{id}/join`

```json
{ "invite": "<code>", "name": "Sam" }
```

Takes a seat while the draft is in its lobby. A signed-in person sits under
their Discord display name and `name` is ignored; anyone else sits under
`name` (at most 40 bytes, through the name filter, default "Player"). A
person who already holds a seat (same user) gets that seat back with a new
token, in any state: this is how someone returns from another device.
**200** with the same body as `POST /draft`.

404 wrong invite or unknown draft (one answer for both, and for a solo
draft, which has no invite), 409 `draft_started` once picking has begun,
409 `draft_full`, 400 `name_not_allowed`, 503 `server_full` at the
connection cap or when one more person does not fit under the load cap.

#### `POST /draft/{id}/start` *(the host's seat token)*

Starts the draft. Every seat no person has taken becomes a bot, packs are
generated from the draft's seed, and the first pick's timer starts. One
person and seven bots is a normal draft. **200** `{ "draft": { } }`. 403
for a seat that is not the host, 409 `draft_started` if it already has.

#### `POST /draft/{id}/leave` *(a seat token)*

**204**. In the lobby the seat is freed; if the host leaves, the next
person hosts, and a draft with no person left closes. Once picking has
begun the seat becomes a bot for the rest of the draft and its token stops
working.

After the picks the seat becomes a bot the same way, and plays on with the
deck it built, or the deck the server builds for it. A person who leaves in
the middle of a match concedes that match. The draft closes when its last
person leaves. What a signed-in person drafted is saved first (see
[`GET /me/drafts`](#get-medrafts-and-get-medraftsid)).

#### After the picks: the build and the rounds (#5440)

When the last pick is made the draft's `state` is `done` and its `phase`
says what follows ([protocol.md](protocol.md#the-draft-socket-draftidws)):

- **`building`.** Each person builds a deck of at least 40 cards from their
  pool and any number of basic lands (CR 100.2b), and submits it with a
  `draft_deck` frame on the draft socket. The server runs the limited deck
  check (`deck.ValidateLimited`); a deck that fails is refused and changes
  nothing. A person may submit again until the rounds begin, which is when
  the last person has submitted or `build_seconds` runs out (an untimed
  build, `build_untimed`, has no timer, only the 10-minute away rule above).
  A person who has not submitted by then gets a deck built from their pool
  by the server's deck builder, as every bot seat does.
- **`rounds`.** Three rounds of one-against-one matches, best of one unless
  the draft asked for `best_of` 3. Each round pairs every seat at random
  from the draft's seed: nobody meets a seat they have already played,
  people are paired with people first, and with an odd number of seats a
  bot sits the round out. A draft of two seats has one possible pairing, so
  its rounds are rematches. A match between two bots is not played: its
  result is a coin tossed from the seed, as the round begins. The next
  round begins when every match of this one has a result.
- **`finished`.** The rounds are over, or every person has left.

A match with a person in it is played at a **limited table** the server
opens: format `limited` (20 life, two seats, no commander), started, with
both seats already at it and each deck's sideboard the rest of its pool
(CR 100.4b). A seat with no person is a bot seat ([ADR 0033](decisions/0033-ai-bot-seat.md))
holding the deck its draft seat built. Like the practice table, it has no
invite, is not in `GET /games`, is never written to the database (so it is
not in `GET /me/games` and writes no statistics record), and ends with its
draft. Its `GameMeta` carries `draft_id`. A table nobody touches for 20
minutes is recorded as a draw and closed, and the draft moves on; if it was
the draft's only match in play and nobody is on the draft's own page
either, the draft is closed instead, after saving what its signed-in
people drafted. A finished table stays up 10 minutes. A `limited` table cannot be made with `POST /games` (400) or
chosen with a settings patch.

#### `POST /draft/{id}/match` *(a seat token)*

Seats the caller at the table of their match in the round in play. **200**
with the body of a join: `{ "token", "expires_at", "principal", "game",
"player_id" }`, and the table seat's session set as the session cookie,
which is what the game page and `GET /ws` read. The session is minted from
the draft seat's, so a signed-in person's carries their account as every
table seat's does. The draft seat token is unchanged and still opens the
draft. **409** when the seat has no match to play now: decks are still
being built, its match is over, or it sits this round out. 401, 403 and
404 as on the other seat-token routes.

#### Limits and closing

- **Capacity (ADR 0148).** A draft counts against the table-load cap as one
  table while it is in its lobby, people are picking or decks are being
  built: `CMDCTRL_LOAD_WEIGHT_TABLE` plus `CMDCTRL_LOAD_WEIGHT_HUMAN_SEAT`
  for each person. Its bots add nothing: a draft bot picks a card and runs
  no game. Once the rounds begin the draft counts nothing itself and **each
  match it opens counts as a table** with its seats, a bot seat at
  `CMDCTRL_LOAD_WEIGHT_BOT_SEAT`, until that match ends. A round's tables
  are opened even at the cap, because the draft was admitted when it was
  made; while they are open they count, so new tables and drafts are
  refused. A match between two bots has no table and costs nothing.
  A finished draft counts nothing. A create the cap refuses is the usual 503
  `server_full`. A draft socket counts against `CMDCTRL_MAX_WS_CONNECTIONS`
  like any other.
- **Idle drafts close (ADR 0211)**, on the idle sweep that closes idle
  tables and by the same three settings. A draft still in its lobby closes
  after `CMDCTRL_IDLE_LOBBY_TABLE_AFTER` with no person doing anything. A
  draft with a match still being played is not idle: its people are at that
  table, which has its own 20-minute limit. Otherwise a
  draft that is picking or finished closes after `CMDCTRL_IDLE_BOTS_AFTER`
  with no person connected (the pick timer drafts on without them, so
  nobody is left waiting), and after `CMDCTRL_IDLE_GAME_AFTER` whoever is
  connected. A visitor's draft still in its lobby closes after 15 minutes
  with its page closed, so an abandoned one does not hold a table's weight
  for a day. A draft nobody is left in closes at once. Its sockets get close
  code 1000, reason `draft idle`. There is no warning first: a draft has
  no chat to post one in.
- **Images.** `GET /draft/image/{scryfall_id}` (`?size=`, `?face=`, as
  `/catalog/image/{id}`) serves the art of the cards a draft hands out. It
  is public, because a visitor's draft has no session cookie for
  `/cards/{id}/image` to read, and it is scoped like `/catalog/image`: it
  answers only for the printings a draftable set's packs can contain (basic
  lands included), and 404s everything else. A cube draft hands out the
  printings its list names, so the route also answers for any printing of a
  card the catalog holds as Full, and for basic lands: still a set fixed by
  the dump and the catalog, of cards the public catalogue shows.
- **Hidden information (CR 905.1c).** A view is built for one seat and
  holds that seat's pack and picks only.
- **Moderation.** Draft names and guest names go through the name filter. A
  revoked sign-in loses its draft seat token and its draft sockets with its
  other sessions. There is no report button on a draft: a draft has no
  chat and shows other people only as a name. Reports work from a match
  table as they do from any table (ADR 0222 §9).
- **What is kept (ADR 0149).** Nothing of a guest's draft. For a signed-in
  person, their own record of it, below.

### `POST /deck-coverage`

The deck coverage checker ([ADR 0095](decisions/0095-deck-coverage-and-deck-requests.md)
§1–§2): how much of a decklist the engine automates. The site's
decks page (`#/decks`, [ADR 0112](decisions/0112-signed-in-home-player-mode-and-one-decks-page.md)
§3, which `#/deck-check` and `#/deck-check?url=` still open, because
the bot links there) and the bot's `/c2-deck-check` both render this
response. No session is needed.

**Request** — exactly one of:

```json
{ "url": "https://moxfield.com/decks/AbC123" }
{ "text": "1 Atraxa, Praetors' Voice *CMDR*\n1 Sol Ring\n..." }
```

`url` must be a Moxfield or Archidekt deck link. The server fetches it
itself, with `deck.FetchFromURL`'s 10-second timeout and 2 MiB cap, and
always fetches the deck's canonical link, never the caller's query
string. `text` is the same plain-text list `POST /games/{id}/decks`
accepts. Nothing else is fetched: an unsupported host is refused before
any outbound request.

**Limits.** The route fetches a third-party URL for anonymous callers,
so it is limited per client IP to about one check every 10 seconds,
with a burst of 3 (429 past that; the key follows
`CMDCTRL_TRUST_FORWARDED`). An **admin** session has its own bucket of
1/s, burst 10, because the bot calls from loopback on behalf of every
guild member at once. Any other session is ignored. A report is cached
for 10 minutes under its deck key, so a second check of the same deck,
however the link is spelled, fetches nothing. A pasted list is cached
under its list key the same way, so the same deck pasted from two
exports is built once.

A pasted list may name at most 2,000 cards in total (400 past that).

**Response 200**

```json
{
  "deck_name": "Needy Deck",
  "source": "moxfield",
  "source_url": "https://moxfield.com/decks/AbC123",
  "deck_key": "moxfield:AbC123",
  "commanders": ["Atraxa, Praetors' Voice"],
  "counts": { "manual": 12, "unreviewed": 1, "caveats": 6, "automated": 40, "no_effect": 29 },
  "cards": [
    { "name": "Doubling Season", "oracle_id": "…", "count": 1, "bucket": "manual" },
    { "name": "Abzan Charm", "oracle_id": "…", "count": 1, "bucket": "caveats",
      "caveats": ["…"] },
    { "name": "Forest", "oracle_id": "…", "count": 7, "bucket": "no_effect" }
  ],
  "unknown": ["Some Misspelled Card"],
  "violations": [
    { "code": "wrong_card_count", "message": "deck has 99 cards; expected 100" }
  ]
}
```

- `bucket` is one of five, decided in one place
  (`server/internal/deckcoverage`):
  - `manual`: prints rules the engine will not run. Exactly
    `game.Unimplemented`, the bit behind the stack's `manual` chip.
    A card C2 has decided not to play (#8353: Little Girl, Mons's Goblin
    Waiters, Mox Lotus and Urza's Fun House, whose mana is a half or
    infinite) is `manual` too, with `out_of_scope: true` and one
    `caveats` sentence saying what it can't do. A deck request never
    lists it.
  - `unreviewed`: catalogued, but not audited against its text.
  - `caveats`: catalogued with declared simplifications. `caveats` is
    the catalogue's player-facing sentences.
  - `automated`: catalogued and complete.
  - `no_effect`: nothing to automate. A vanilla creature, a card whose
    text is only keywords the engine enforces, or a basic land.
- `counts` is by distinct card, and always carries all five keys.
  `copies` (#2220, additive) is the same five keys summed over each
  card's `count`, and `unknown_copies` the copies of the `unknown`
  names, sideboard excluded. `copies` plus `unknown_copies` totals the
  deck's size (100 for a Commander deck); the site and the bot's
  headline "N of M cards play as printed" read it.
  `count` on a card is its copies, summed across the command zone and
  the main deck. Sideboard rows are not in `cards`, `counts` or `copies`.
- `sideboard` ([ADR 0191](decisions/0191-a-sideboard-is-the-outside-the-game-pool.md),
  #3525, omitempty and additive) lists the deck's sideboard, which seats
  outside the game, bucketed like `cards` (same fields, same order) with
  each distinct card's copies. It is the cards a wish, learn or Research
  would bring in, so a `manual` or `unreviewed` row is one the engine
  would not run. A lone companion kept in the sideboard is in `companion`,
  not here. Listing is all it does: a sideboard card is not checked
  against the commander's colour identity or the banlist (ADR 0191,
  decision 3: that waits for game formats, #2352), and it is never a
  reason to file a deck request.
- `cards` is sorted by bucket in the order above, then by name.
- `unknown` is the names the card index could not resolve; they are in
  no bucket. `suggestions`, when there are any, maps one of them to the
  card it was probably meant to be (the first twelve names are looked up).
- `violations` is `deck.Validate`'s answer. It is informational and
  never blocks a report: a 60-card list still gets its buckets.
- `source` is `moxfield`, `archidekt` or `text`. `source_url` is absent
  for `text`.
- `deck_key` is the deck's identity: `moxfield:<id>`, `archidekt:<id>`,
  or, for a pasted list, `list:<16 hex digits>` ([ADR 0095, amendment
  2026-09-25](decisions/0095-deck-coverage-and-deck-requests.md#amendment-2026-09-25-requests-from-a-pasted-list)).
  The list key is the first 16 hex digits of the SHA-256 of the list's
  canonical form: one line per copy, each a card's oracle ID (for a name
  the index cannot resolve, `name:` and the lowercased name), a
  commander's line prefixed `commander:`, sideboard rows left out,
  sorted and joined with `\n`. Set codes, collector numbers, row order,
  split rows and the way the commander is marked do not change it; a
  different commander does.
- `commanders`, `cards`, `unknown` and `violations` are always arrays,
  never `null`.

The body carries names, oracle IDs, buckets and caveat sentences, and
never card art, an image URL or oracle text: the line ADR 0092 drew for
`GET /roadmap`.

**Errors**

A link that cannot be read answers with a sentence a player can act on,
the typed code, and the same `violations[]` shape a deck upload uses:

```json
{
  "error": "That deck is private. Make it public or unlisted on the deck site, or paste the list as text.",
  "code": "deck_private",
  "violations": [{ "code": "deck_private", "card": "<the url>", "message": "…" }]
}
```

| Status | `code` | When |
|---|---|---|
| 400 | `unknown_source` | Not a Moxfield or Archidekt deck link |
| 404 | `deck_not_found` | The deck site answered 404 |
| 422 | `deck_private` | The deck is private |
| 422 | `unreadable_deck` | The deck was fetched but is not a list the importer can read |
| 424 | `upstream_blocked` | The deck site's CDN is blocking this server |
| 424 | `external_api_unavailable` | The deck site did not answer |

The violation's `message` is the same sentence as `error`; the raw fetch
error is never sent. A `text` that is only one deck link, with or without
`https://` or words around it, is read as that link; two links are a 400,
and so is a text with no card in it.

The upstream failures are 424 (Failed Dependency): the caller's link was
fine, and a dependency failed. Not 502: Cloudflare, in front of both
hosts, replaces an origin 502's body with its own "error code: 502"
page, so the player-readable `error` and the `hint` never arrived.

**Moxfield.** Moxfield blocks this server: every Moxfield endpoint
answers it with a Cloudflare 403. So **any** fetch error for a Moxfield
link keeps its status and `code` but carries this sentence as `error`,
and `"hint": "paste_list"`:

```json
{
  "error": "Moxfield blocks our server. On Moxfield, open the deck → Export → Copy plain text, then paste the list here instead.",
  "code": "upstream_blocked",
  "hint": "paste_list",
  "violations": [{ "code": "upstream_blocked", "card": "<the url>", "message": "…" }]
}
```

A client keys its "paste the list instead" affordance on `hint`, not on
`code`. `POST /deck-requests` answers a Moxfield link the same way. Other errors use the uniform `{error}` shape: 400 for a body with
neither or both of `url` and `text`, or an unreadable pasted list; 503
when the card index is not loaded.

## Authenticated routes

### `POST /games` *(signed in, or the admin token)*

Create a new game. Since [ADR 0110](decisions/0110-remember-me.md) §5 item 4
(owner answer 2, Delivery PR 7), any signed-in person may create a table, not
only an admin:

- **A signed-in person** (an identified, player or spectator session that
  carries a user; allowlisted admins included) becomes the table's
  **creator** (`games.created_by`). The creator may rotate its invites, DM
  tablemates its link, and end it with `/c2-end`, and `GET /games` and
  `GET /games/{id}` mark it `is_creator: true` for them. The table also names
  its creator as host, so they host it once they sit down, whoever sat first.
  **They sit down at once** (#3494): the server seats them in seat 1 as
  themselves, exactly as their own invite click would, before the last
  setup's bots, and the response carries that seat's session under `seat`
  (the `POST /games/{id}/join` body: `token`, `expires_at`, `principal`,
  `game`, `player_id`), with the session cookie set to it. Should seating
  fail (the server is at its connection cap, say), the table is still
  created and `seat` is absent. A host who meant only to run the table
  leaves the seat with `DELETE /games/{id}/seats/{player_id}`.
  A person may have at most **3 open tables** (created, unstarted, unarchived)
  and may create **one table per 30 seconds**, with a burst of 3.
- **The shared admin token** is the Discord bot's `/c2-invite` and an
  operator. It is held to neither limit and records no creator, because a
  server credential is not a person.
- **Anyone else** (a guest seat or spectator, with no user) is refused with
  403.

**Request**

```json
{ "name": "Friday Night Magic", "host_discord_id": "123456789012345678", "setup": "last" }
```

`name` is optional (#2630). An empty or whitespace-only name makes the server
pick one: a Magic-flavoured mash-up from a hand-written word list ("Six
Untapped Islands", "The Grumpy Ornithopter Accord"), at most 80 characters.
When the caller is a signed-in person, some of the templates use their display
name ("Krakenhavoc's Questionable Gambit"), when it is short enough; the admin
token and the Discord bot's `/c2-invite` get a purely random one. An explicit
name is trimmed to 80 characters and otherwise kept.
[`GET /games/name-suggestion`](#get-gamesname-suggestion-signed-in-or-the-admin-token)
previews one.

`host_discord_id` is optional, and only the admin token may send it; a signed-in
person's table always names its creator. It names the table host by Discord
user ID ([ADR 0075 §2.1](decisions/0075-table-settings-and-host-controls.md)).
The Discord bot's `/c2-invite` sends the user who ran it. The ID is held on the
table, unserved, until that Discord identity claims a seat through the OAuth
join. That seat then becomes host. See [The table host](#the-table-host).

`setup` is optional. `"last"` applies the caller's last table setup to the new
table, exactly as [`POST /games/{id}/setup`](#post-gamesidsetup-adr-0110-5)
would, and the response carries what that did under `setup`. A caller with no
saved setup still gets the table, with a `setup` that says so. Any other value
is a 400 and creates nothing.

`planechase` is optional. `true` makes the table a Planechase table, with a
communal planar deck and (from ADR 0216's slice 2) the planar die
([ADR 0216](decisions/0216-planechase-as-a-table-option.md) §1). It is applied
through the engine's settings exactly as `PATCH /games/{id}/settings` with
`{"planechase": true}` would, and the host can change it there until the game
starts. Every deployment offers it (ADR 0216 owner answer 3, amended
2026-12-24).

`vanguard` and `ranks` are optional and independent (#8970). `true` deals each
player a random vanguard card, or a random Rank card, when the game starts
([ADR 0232](decisions/0232-vanguard-as-a-table-option.md)). Each is applied and
can be changed as `planechase` is.

`two_headed_giant` is optional. `true` makes the table a Two-Headed Giant
table (#8521, ADR 0248): two teams of two, the first two seats and the last
two, which the host arranges with
[`POST /games/{id}/seats/swap`](#post-gamesidseatsswap-8521). It is applied
through the engine's settings exactly as `PATCH /games/{id}/settings` with
`{"two_headed_giant": true}` would. A refusal deletes the table and answers
with the settings error. `GET /config` reports whether the server offers
it (`features.two_headed_giant`, the lobby's `twoHeadedGiantOffered`, on
since the engine's shared team turns and the client's team readout
landed); a server that does not answers 400 (`two-headed giant is not
offered on this server yet`), and the client does not draw it. It needs a
multiplayer format (400, "two-headed giant needs a multiplayer format") and
can't be on beside `emperor` or `star` (409).

`emperor` is optional. `true` makes the table an Emperor table (#8523,
[ADR 0250](decisions/0250-emperor-as-a-table-option.md)): six seats in two
teams of three, seats 1–3 and 4–6, each with its emperor in the middle seat,
which the host arranges with the same seat swap. It raises the table's
`max_seats` to 6, and is applied through the engine's settings exactly as
`PATCH /games/{id}/settings` with `{"emperor": true}` would. It needs a
multiplayer format (400, `emperor needs a multiplayer format`), can't be
turned off while more seats are taken than the format has (422), and
`start` refuses it without exactly six seats or beside Archenemy or
Two-Headed Giant (409). `GET /config` reports whether the server offers it
(`features.emperor`, `game.EmperorOffered`). It is **on** since the board
draws six seats (#8605, ADR 0250 §7). A server built with the constant false
answers 400 (`emperor is not offered on this server yet`), and its client
does not draw the box. Six seats weigh more under the capacity caps (ADR 0148,
ADR 0250 §10), but no new limit applies.

`star` is optional. `true` makes the table a Star table (#8524,
[ADR 0252](decisions/0252-star-as-a-table-option.md)): five seats, each
player's enemies the two players not beside them, and a player wins once both
have left. It raises the table's `max_seats` to 5 and is applied through the
engine's settings exactly as `PATCH /games/{id}/settings` with
`{"star": true}` would. It needs a multiplayer format (400, `star needs a
multiplayer format`), can't be turned off while more seats are taken than the
format has (422), can't sit beside Emperor (409), and `start` refuses it
without exactly five seats or beside Archenemy, Two-Headed Giant or Emperor
(409). A refused create deletes the table. `GET /config` reports whether the
server offers it (`features.star`, `game.StarOffered`, on). Five seats weigh
`2 + 5 × seat weight` under the capacity caps (ADR 0148, ADR 0252 §7); no new
limit applies.

`casual` is optional. `true` turns on the **Casual: any card** option (seam
S7-32, #8042), applied through the engine's settings exactly as `PATCH
/games/{id}/settings` with `{"casual": true}` would, before any deck is
uploaded. A refusal deletes the table and answers with the settings error.

`format` is optional: `"commander"` (the default, and what a table that names
none is), `"standard"` ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §1) or `"oathbreaker"` ([ADR 0249](decisions/0249-oathbreaker.md), #8522). It is applied through the engine's
settings as soon as the creator has sat down, before any bot or other person
can: a Standard table has two seats and starts at 20 life, and an Oathbreaker
table has up to four seats, starts at 20 life and has no commander damage.
Both are offered on every deployment, plain and Casual. The answer and
every later meta of a table of another format carry `format` and `max_seats`;
a Commander table's carry neither, so its JSON is what it was. A format this
server does not know answers **400** and creates nothing. With
`"setup": "last"` the setup's own format wins: a setup remembers the format
of the table it was captured at, and one saved before formats existed is a
Commander setup.

`best_of` is optional: `1` (the default) or `3`, the length of the table's
match ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §3). Only a format that plays matches takes a `3`: at a
Commander table, which has no match, it answers **400** and creates nothing,
as does any other number. A best-of-three table's answer and every later meta
carry `best_of: 3`; every other table's carry no `best_of`. Once the match has
started, `GET /games` also gives the table `match_game` (the number of the
game it is on) and each seat `match_wins` (its games won), and keeps them
after the match ends. A setup remembers the match length with the format.

**Response 201**

```json
{
  "id": "<game uuid>",
  "name": "Friday Night Magic",
  "created_at": "2026-04-13T20:00:00Z",
  "invite_token": "<16-byte base64url>",
  "spectator_invite": "<16-byte base64url>",
  "players": [],
  "state": "lobby",
  "is_creator": true,
  "setup": { "settings": true, "bots_added": 2, "skipped": [] }
}
```

`setup` is present only when the request asked for one. The meta's fields stay
at the top level, so a client that reads this response as a game is unchanged.

This response is the one reliable place to get the invite links. The
server stores only their hashes, so after a restart it cannot show them
again (see `GET /games/{id}`).

**Errors**

| Status | Reason |
|---|---|
| 401 | unauthenticated |
| 403 | the caller is not a signed-in person and not the admin token |
| 400 | an unknown `setup` (a blank name is not an error: the server names the table); or a `name` on the filter's list (`code: "name_not_allowed"`, see [Moderation](#moderation-2984)) |
| 409 | the caller already has 3 open tables; the message names them. Start one, or end one with `/c2-end` |
| 429 | the caller created tables too quickly (1 per 30 s, burst 3 by default), or this address did (`CMDCTRL_CREATE_IP_*`); `Retry-After: 30` |
| 503 | the server is full: `code: "server_full"` (see [When the server is full](#when-the-server-is-full-adr-0148)) |

### `GET /games/name-suggestion` *(signed in, or the admin token)*

A generated table name, for the create form's dice button (#2630). Nothing is
stored, and the name is not reserved: `POST /games` with a blank name draws its
own. It has the same gate as `POST /games` (a signed-in person or the admin
token; a guest seat or spectator is 403, no credential is 401) and its own
per-caller rate limit (429 when exceeded).

A signed-in caller's suggestions sometimes use their display name; the admin
token's never do.

**Response 200**

```json
{ "name": "Goblins Behaving Badly" }
```

### The table host

Every table has at most one **host**: the seat that may manage the table
(settings, and later spawning) alongside the server admin
([ADR 0075 §2.1](decisions/0075-table-settings-and-host-controls.md)).

- **A named host** (`host_discord_id` on `POST /games`) hosts as soon as that
  Discord identity claims a seat.
- **Otherwise the first human seat to join hosts.** When the named host has
  not arrived yet, the first human hosts in the meantime and hands over when
  they sit down.
- **A bot seat never hosts, and neither does an agent seat**
  ([ADR 0122](decisions/0122-an-agent-at-the-table-a-local-mcp-seat.md)
  §7). A table with only bots and agents has no host. An agent that
  joins before any person does not take the table; the first person
  to sit down does.
- **Transfer**: `POST /games/{id}/host` (below).
- **What hosting lets you do**: change the table's settings, through
  `PATCH /games/{id}/settings` (below) or the `set_table_settings` WebSocket
  action. The deprecated `set_undo_limit` action is gated the same way.
- **The host leaving passes it on.** When the host concedes or loses
  ([ADR 0060](decisions/0060-leaving-the-game.md)), hosting passes to the
  next human seat in turn order, skipping bots, agents and departed seats and
  wrapping around the table. If no human is left, nobody hosts and only the
  admin can manage the table. Losing or drawing a game of a best-of-three
  passes nothing on while the match continues; conceding the match does.
  The pass is permanent: an undo that brings the
  old host back does not hand the table back.

`GameMeta.host_player_id` is the host's player ID. When there is no host it
is the zero UUID (`00000000-0000-0000-0000-000000000000`). Each seat in
`players` carries `is_host: true` on the host's seat, and the game view's
`PlayerView.is_host` matches it ([protocol.md](protocol.md)). Both the host
and a pending named host are stored on the game's `games` row, in the
`host_player_id` and `host_discord_id` columns added by migration 0004. They
survive a restart, and a pass that happened while the server was up is
written to the row as soon as the lobby sees it.

"Host or admin" is one predicate, `lobby.CanManageTable(principal, meta)`.
It is true for `RoleAdmin`, or for a `RolePlayer` session bound to this game
whose `player_id` is `host_player_id`. It is false for spectators, unseated
Discord sign-ins, other seats, and the host of a different table.

**Not the same thing as the game's creator.** `games.created_by` (ADR
0051 decision 2) is whoever called `POST /games` while signed in, and
is a *different* predicate, `lobby.CanRotateInvites` — used only by
`POST /games/{id}/invites/rotate` and the Discord bot's `/c2-end` host
check, below. A table's creator need not ever sit down (no seat, no
`is_host`), and a seated host need not be the creator — the first
human to join hosts by default regardless of who created the table.

### `POST /games/{id}/host`

Transfer hosting to another seat. Host or admin only.

**Request**

```json
{ "player_id": "<uuid of the new host>" }
```

**Response 200**: the updated `GameMeta`, with `host_player_id` and the
`is_host` flags moved. Connected clients get a fresh snapshot with the new
`is_host`.

An explicit transfer also clears a pending named host, so a late `/c2-invite`
claimant does not take the table back.

**Errors**

| Status | Reason |
|---|---|
| 400 | missing or malformed `player_id` |
| 401 | unauthenticated |
| 403 | caller is neither the host of this table nor the admin |
| 404 | game not found |
| 422 | `player_id` is not a seat at this table, is a bot or an agent seat, or has left the game |

### `PUT /games/{id}/voice`

Turn the table's Discord voice room on or off
([ADR 0159](decisions/0159-per-table-discord-voice-rooms.md) §1). **Host or
admin only** (`CanManageTable`). `POST /games` takes the same choice as
`"voice_room": true`, which a server with voice rooms off ignores.

With voice on, the server makes a private voice channel in the community
server once a Discord-signed-in player is seated, lets in the seated players
who are members of the server, and deletes it 10 minutes after the game
ends, when the table is archived or deleted, when the host turns voice off,
or after 2 hours with no game action, no seat change and nobody connected.
The room's state rides the game view as `voice` (status, the viewer's own
access, and the link for a viewer who was let in;
[protocol.md](protocol.md)). Nothing here waits on Discord: the voice
manager does its work in the background and the table sees it on the next
snapshot.

**Request**

```json
{ "enabled": true }
```

**Response 200**: the updated `GameMeta`, with `voice_room`.

**Errors**

| Status | Reason |
|---|---|
| 400 | `enabled` missing |
| 401 | unauthenticated |
| 403 | caller is neither the host of this table nor the admin |
| 404 | game not found |
| 409 | turning it on for a practice table, or one that has ended or been archived (turning it off is always allowed) |
| 503 | voice rooms are off on this server: `CMDCTRL_DISCORD_VOICE_CATEGORY_ID`, `CMDCTRL_DISCORD_COMMUNITY_GUILD_ID` and `CMDCTRL_DISCORD_BOT_TOKEN` must all be set |

### `POST /games/{id}/voice/refresh`

A seated player asks the voice manager to check again whether they are in
the community server (they just joined it), and to reopen a room removed for
idleness ([ADR 0159](decisions/0159-per-table-discord-voice-rooms.md) §3).
Limited per caller: one every ten seconds, burst of three.

**Response 202**: no body. The table sees the result on the game view.

**Errors**

| Status | Reason |
|---|---|
| 401 | unauthenticated |
| 403 | the caller is not seated at this table |
| 409 | the table has no voice room on, or the caller's seat did not sign in with Discord |
| 429 | too many requests |
| 503 | voice rooms are off on this server |

### `PUT /games/{id}/lfg`

Post the table to the community server's **#lfg** channel, or withdraw the
post ([ADR 0161](decisions/0161-an-lfg-board-in-discord.md) §1). **Host or
admin only** (`CanManageTable`). `POST /games` takes the same choice as
`"lfg": true`, which a server without the board ignores, and which a table
with no host to name (the admin token naming nobody) is created without.

Turning it on needs a table in the **lobby** with an **empty seat**, not the
practice table, whose host is **signed in with Discord**: the post names the
host. A named host who has not sat down yet (`host_discord_id`, ADR 0075
§2.1) counts. It also needs the table's invite link in this process's memory,
since the post is a copy of it; a table restored after a restart has only the
hash, exactly the gap `POST /games/{id}/invites/dm` has.

**The post.** One message per table, by the bot: the LFG role's mention in
the content (`CMDCTRL_DISCORD_LFG_ROLE_ID`, `allowed_mentions` naming only
that role), and an embed with the table's name, the host as a Discord
mention, the seat count (`2 of 4`, never the seated names), whether the table
asked for a voice room, the table settings that change how the game plays
when they are not the default (starting life, commander damage, undos, card
spawning), and when the table was opened. One link button, **Join table**,
opens the invite link; the server needs no interactions endpoint.

**The ping.** Only a new post pings, and at most once per host per 30
minutes; a post inside the cooldown goes up silently. An edit never pings.
A post that replaces one deleted on Discord does not ping.

**The post follows the table.** An LFG manager (`lfg_manager.go`) with the
voice manager's shape: lobby hooks mark the table dirty (a seat filled or
freed, an invite rotated, the host's toggle, the voice choice, the lifecycle),
one worker reads the table and posts, edits or deletes, and never holds the
lobby lock across a Discord call. Settings change over the game socket, so
the worker also reads every opted-in table every 30 seconds; a read that
finds nothing new makes no call. Edits are coalesced to one per post per 10
seconds.

| Table event | The post |
|---|---|
| a seat filled or freed | edited: the seat count |
| every seat taken | edited: `· Full`, the button **Table full** and disabled; a freed seat restores it |
| the invite rotated | edited: the button's new link |
| settings changed, voice toggled, host passed to another Discord seat | edited |
| the game starts, the host withdraws it, the table is archived or deleted, the host is now a guest | deleted |

**Failures.** A 429 waits its `retry_after` (capped at 30 s) and retries; a
5xx or a timeout retries with backoff, three tries in all, then the post is
`unavailable`. A 403 (the bot cannot post in the channel) logs once per
table and is `unavailable` at once. The table plays as it would without the
post, and the host's toggle tries again. A 404 on an edit means the post was
deleted on Discord: the id is cleared and the table is posted afresh.

**Durability.** `games.lfg` and `games.lfg_message_id` (migration 0021). At
boot the manager adopts each resident table's message and edits it to the
table as it is now, or deletes it when the table no longer wants it; a
`games` row the restore pass did not bring back has its message deleted and
the column cleared. After a restart the process holds no invite plaintext,
so an edit leaves the button as it was (its link still works) until the
invite is rotated. The manager never lists the channel and never touches a
message no row names: #lfg is shared.

**Request**

```json
{ "enabled": true }
```

**Response 200**: the updated `GameMeta`, with `lfg` and `lfg_status`:
`pending` (not posted yet, or the table cannot be posted right now),
`posted`, or `unavailable`. Both are omitted when the table is not opted in.
`lfg_status` is not persisted; the manager reports it.

**Errors**

| Status | Reason |
|---|---|
| 400 | `enabled` missing |
| 401 | unauthenticated |
| 403 | caller is neither the host of this table nor the admin |
| 404 | game not found |
| 409 | turning it on for a table that is not waiting in the lobby, has no empty seat, has a guest host, or whose invite link this server no longer holds (turning it off is always allowed) |
| 503 | the board is off on this server: `CMDCTRL_DISCORD_LFG_CHANNEL_ID`, `CMDCTRL_DISCORD_COMMUNITY_GUILD_ID` and `CMDCTRL_DISCORD_BOT_TOKEN` must all be set (and `CMDCTRL_PUBLIC_BASE_URL`, which the join link is built on) |

### `PUT /games/{id}/results`

Opt the table in to a **results post** in the community server's
**#game-results** channel, or out of it
([ADR 0174](decisions/0174-a-game-results-feed-in-discord.md) §1). **Host or
admin only** (`CanManageTable`). `POST /games` takes the same choice as
`"results": true`, which a server without the channel ignores. Off by
default. Unlike `lfg` it needs no Discord sign-in: the post names seats, not
accounts, so a guest host may opt in.

Turning it on needs a table whose game has not ended, that is not archived
and is not the practice table. Turning it off is always allowed.

**The post.** Made once, by the server's bot, when the game ends, from the
same moment and the same computed record as the game's statistics (ADR
0165): an embed titled with the table's name, the winner (or the draw), one
line per seat in placing order with its seat name as the table shows it (an
AI agent or a bot seat is marked as one), its commander name(s) and how it
left (conceded or eliminated, and the turn), and the turn count and the
duration. No content line, no mention, and `allowed_mentions: {"parse": []}`,
so no one is pinged, whatever a seat is called. No card images.

**Never posted:** a practice table; a table whose host did not opt in; a game
that ended with no outcome (closed by its host or an admin, not played out);
a game with a concession before turn 3 (`resultsMinTurns`).

**Corrected.** When the admin undoes past the end of the game (ADR 0057), the
recorded result and the statistics are removed and the post is edited to say
the result was withdrawn. The next ending is recorded in full and the same
message is edited to the corrected result; if that ending is not one to post,
it stays withdrawn. A post a moderator deleted is not made again.

**Failures.** The post runs off the lobby lock on the statistics goroutine. A
429 waits its `retry_after` (capped at 30 s) and a 5xx or timeout waits 2 s,
three tries in all; a 403 or 404 is tried once. A dropped post is logged at
WARN and not tried again, and a restart between the end and the post loses
it. The game and its statistics are unaffected.

**Durability.** `games.results` (migration 0024). Nothing else is stored: the
message id is kept in memory only. A restart between an undo and the next
ending leaves the old post withdrawn, and the next result is a new post.

**Request**

```json
{ "enabled": true }
```

**Response 200**: the updated `GameMeta`, with `results` (omitted when off).

**Errors**

| Status | Reason |
|---|---|
| 400 | `enabled` missing |
| 401 | unauthenticated |
| 403 | caller is neither the host of this table nor the admin |
| 404 | game not found |
| 409 | turning it on for a practice table, an ended game or an archived table |
| 503 | the feed is off on this server: `CMDCTRL_DISCORD_RESULTS_CHANNEL_ID`, `CMDCTRL_DISCORD_COMMUNITY_GUILD_ID` and `CMDCTRL_DISCORD_BOT_TOKEN` must all be set |

### `GET /games/{id}/settings`

The table's settings, read-only (#3499), in the same `{"settings": {...}}`
shape as the `PATCH` below answers with. For the lobby's table card, which
shows everyone at the table a one-line summary of the rules before the board
opens. Allowed for an admin, a session bound to this table (a seat or a
spectator), and the signed-in person who created it; anyone else is `403`.
An unknown game is `404`.

### `PATCH /games/{id}/settings`

Change the table's settings
([ADR 0075 §2.3](decisions/0075-table-settings-and-host-controls.md)). **Host
or admin only** — the same `CanManageTable` predicate the transfer route
uses. Valid in the lobby **and** on a live game: a host sitting on the lobby
page of a running table should not have to open the board to turn undos back
on. The WebSocket twin is the `set_table_settings` action
([protocol.md](protocol.md)), which takes the identical body.

**Request** — a *partial*. Only the fields present are applied; a field left
out is untouched, which is why this is a `PATCH` and not a `PUT`.

`format` ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §1) may be patched only while the table is in the lobby and no
seat has a deck: a deck was checked against the format the table had. After
that, or with more seats taken than the new format has, it is a **422**. A
change with no `starting_life` beside it also sets the format's own starting
life. Naming the format the table already has is never a change.

`best_of` ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §3) is `1` or `3` and may be patched only while the table is in
the lobby; after that a change is a **422**. A `3` at a table whose format
plays no matches is a **400**. Changing the format to one that plays none
sets it back to 1.

```json
{
  "undo_limit": 3,
  "undo_scope": "own",
  "starting_life": 40,
  "commander_damage": 21,
  "bot_pace": "normal",
  "allow_spawn": false
}
```

| Field | Range | Effect |
|---|---|---|
| `undo_limit` | `-1` and up | Per-player per-turn undo budget. `-1` is unlimited (never debited, shown as ∞), `0` turns undo off. Takes effect immediately and refreshes every seat's `undos_remaining`. |
| `undo_scope` | `"own"` \| `"host_any"` | Whose entries a seat may take back. |
| `starting_life` | 1..999 | Each seat's life at `start`. In the lobby it also rewrites the already-seated players' totals. At a Two-Headed Giant table it is what each team starts on, and reads 30 (CR 103.4a) until the host sets a number; any number the host sets is kept, 40 included ([ADR 0248](decisions/0248-two-headed-giant-and-the-team-seam.md) §3). **Rejected once the game is active.** |
| `starting_life_chosen` | bool | Only read in a patch, beside `starting_life`. `false` says that number is the table's stored one, not one the host chose; a saved setup and a rematch send it. Left out, the number is the host's. |
| `commander_damage` | 1..99 | Damage from one commander that loses the game. Read at the next state-based action check, so lowering it can lose somebody the game at that check. |
| `bot_pace` | `"fast"` \| `"normal"` \| `"slow"` | The table pace (shown as **Table pace**, formerly "Bot speed"): bot think time, and the stack hold every seat, person or bot, waits before auto-passing another player's spell: fast 0 s, normal 2 s, slow 3 s ([ADR 0143](decisions/0143-gameplay-settings-overhaul.md) §2.6). |
| `allow_spawn` | bool | Whether the host and admin may spawn cards and tokens on a live table. |
| `free_mulligans` | `-1`, or 0..7 | How many of each seat's mulligans are free (#3387; [ADR 0168](decisions/0168-the-london-mulligan.md)'s amendments). `0`, the default, is the rules: one free in a game of three or more (CR 103.5c), none at two players. `N` gives N at any table, never fewer than the rules. `-1` makes every mulligan free. Omitted from the response when 0. **Rejected once the game is active.** |
| `planechase` | bool | Plays the game with a communal planar deck of every plane in the card database, one card per oracle ID, shuffled per game ([ADR 0216](decisions/0216-planechase-as-a-table-option.md)). Default off, and omitted from the response when off. **Rejected once the game is active** (422, "planechase cannot change once the game has started"). Offered on every deployment (ADR 0216 owner answer 3, amended 2026-12-24). A Planechase table refuses `POST /games/{id}/start` with 409 when the server has no card database or the deck breaks CR 901.15a. |
| `vanguard` | bool | Deals each player a vanguard card at random, face up in their command zone, whose hand and life modifiers change their hand size and starting life ([ADR 0232](decisions/0232-vanguard-as-a-table-option.md)). Default off, and omitted from the response when off. **Rejected once the game is active.** |
| `ranks` | bool | Deals each player a Rank card at random into their command zone (ADR 0232's Rank cards amendment). Default off, and omitted from the response when off. **Rejected once the game is active.** |
| `casual` | bool | The **Casual: any card** option (seam S7-32, #6479). The deck check accepts cards Scryfall marks `not_legal` or `banned` in the table's format (Un, acorn, playtest, Alchemy and banned cards); the deck's shape (size, copies, commander, colour identity) is still the format's. Every deck route reads it, a bot seat's included; without it such a card is refused with `not_legal_in_format` and a message naming the option. Default off, and omitted from the response when off. **Rejected once the game is active** (422, "the casual option cannot change once the game has started"). Turning it **off** is rejected with 422 once a seat has a deck ("Casual cannot be turned off once a seat has a deck"); turning it on is always allowed. A saved setup carries it. |
| `away_after` | 0..30 | Minutes a seat the table is waiting on must be offline before the table is offered a way on without it ([ADR 0177](decisions/0177-away-players-and-moving-the-table-on.md) §7). Default 3; `0` never offers. Changeable at any time, and a change applies to the clocks already running. Practice tables never offer. |

The **whole patch is validated first**, so a patch with one bad field changes
nothing — including the good fields beside it.

**Response 200** — the table's settings *after* the patch, whole, so the
client can render its panel from the answer instead of waiting for the
WebSocket broadcast:

```json
{
  "settings": {
    "undo_limit": 3,
    "undo_scope": "own",
    "starting_life": 40,
    "commander_damage": 21,
    "bot_pace": "normal",
    "allow_spawn": false
  }
}
```

Every connected client also gets a fresh snapshot carrying the new
`settings`, and the game log gains one `settings` line per field that
actually changed ("Luke (host) set undos to 3 per turn"). A settings change
is **not undoable** — it pushes no undo entry, and a later `undo` carries the
settings forward rather than rolling them back.

**Errors**

| Status | Reason |
|---|---|
| 400 | malformed body, or a value outside its range (`undo_limit` below `-1`, `starting_life` outside 1..999, `commander_damage` outside 1..99, an unknown `undo_scope` or `bot_pace`), or `two_headed_giant` in a format that seats two |
| 401 | unauthenticated |
| 403 | caller is neither the host of this table nor the admin |
| 404 | game not found |
| 409 | `two_headed_giant` beside `emperor` or `star`: turn the other off first |
| 422 | `starting_life` changed after the game started — the value has already been applied; use the life controls to adjust totals. Likewise `free_mulligans`, because the mulligan window opens at `start` |

### `POST /games/{id}/spawn`

Put cards or tokens onto a **live** table from nowhere
([ADR 0075 §2.4](decisions/0075-table-settings-and-host-controls.md), which amends
[ADR 0023](decisions/0023-develop-environment.md)). This is the production
spawner and is **not** behind the dev-feature gate — the dev route
`POST /games/{id}/dev/spawn` still exists, unchanged, with its own dev-only,
anyone-at-the-table semantics.

Two gates, both required:

1. **`CanManageTable`** — the caller is the table host or the server admin.
2. **`Settings.allow_spawn`** — the table has switched spawning on. It is
   **off by default** and changed through the table-settings surface.

A refusal says **which** gate fired, because they are different problems with
different fixes: "you are not the host" sends the caller to ask the host, and
"this table has spawning off" sends the host to the settings panel.

Every spawn is **announced in the public game log** ("Luke (host) spawned
2 × Treasure onto Ana's battlefield" — see `spawn` in
[protocol.md](protocol.md)) and is **undoable** with the ordinary undo,
attributed to the spawner and flagged free, so repairing a typo does not cost
the host their per-turn take-back. A card spawned onto the battlefield enters
like any other card (#4763): a zone move, so its static abilities apply at once
and it gets a timestamp, then `EventETB`, so enters-the-battlefield triggers
fire and the spawn can put abilities on the stack, then the enters hook, so a
planeswalker gets its starting loyalty. That is the point of the feature.

**Request**

```json
{
  "name": "Sol Ring",
  "player_id": "<uuid of the seat that will own and control the cards>",
  "zone": "battlefield",
  "count": 2,
  "commander": false
}
```

Exactly one of three identifies what to make, checked in this order:

| Field | What it names |
|---|---|
| `token` | a token template key, exactly as `GET /games/{id}/spawn/tokens` lists it (`"Treasure"`, `"1/1 white Soldier"`) |
| `scryfall_id` | an indexed Scryfall printing — what the client pins after a `GET /games/{id}/spawn/cards` search |
| `name` | a card name, resolved against the same index |

`zone` is one of `battlefield`, `hand`, `graveyard`, `exile`, `library`,
`command` (never `stack`). `count` defaults to 1 and is capped at 20.
`commander` stamps the card as a commander and is ignored for a token.

**Tokens may only be spawned onto the battlefield.** CR 704.5d removes a token
from every other zone at the next state-based action check, so spawning one
into a hand would appear to work and then silently undo itself. Tokens go
through the same `CreateToken` primitive the card catalog uses, so a spawned
Treasure taps and sacrifices for mana like a real one.

**A printing of a predefined token spawns the template** (#4738). The card
search lists Scryfall's token printings beside cards, so a `scryfall_id` or
`name` can name, say, a Treasure token printing. A predefined token is defined
by the rules (CR 111.10), not by a printing, so when the printing is one the
catalog has a template for (Treasure, Food, Gold, Shard, Clue, Blood, Powerstone,
Incubator, Map, Junk, Lander, Mutagen, Vibranium, Heartwood; a double-faced token printing is
matched on its front face), the spawn makes that template, exactly as `token`
would, and the response is a token response. Made from the printing instead,
the object had no catalog entry: it did not run its own ability, and the board
flagged it unimplemented. A token printing with no template (a Role) is
still spawned as the printing and flagged. `POST /games/{id}/dev/spawn` does
the same.

**Response 200**

```json
{
  "spawned": ["<instance uuid>", "..."],
  "name": "Treasure",
  "zone": "battlefield",
  "count": 2,
  "token": true
}
```

`scryfall_id` echoes the printing that was resolved, and is absent for a token
(a token has no Scryfall printing — that is why the dev spawner could never
make one).

**Errors**

| Status | Reason |
|---|---|
| 400 | malformed `player_id`; unknown or missing `zone`; `count` outside 1..20; a token into a zone other than the battlefield; no card or token identifier |
| 401 | unauthenticated |
| 403 | caller is neither the host of this table nor the admin |
| 403 | the table has `allow_spawn` off (message: "spawning is switched off for this table") |
| 403 | `player_id` is not a seat at this table |
| 404 | game not found; no such card in the index; no such token template |
| 409 | the game has not started (spawning into a lobby-state game would be erased by `Start` dealing opening hands) |
| 503 | card index not loaded, or the server was built without token templates |

### `GET /games/{id}/spawn/cards`

Search the Scryfall index for the spawn picker: `?q=<text>&limit=<n>` (capped
at 40), same response shape as the dev spawner's `GET /dev/cards`, so one
client component serves both.

It exists as its own route because `/dev/cards` is behind `requireDevFeature`
and 404s in production, which would leave the production spawner with a name
field and no way to find a name. Gated like the spawn itself, and scoped to a
game for the same proxy-prefix reason as the token list below.

**Response 200**

```json
{ "cards": [{ "id": "<scryfall uuid>", "name": "Sol Ring", "type_line": "Artifact", "mana_cost": "{1}", "set": "lea" }] }
```

**Errors**: 401 unauthenticated · 403 not the host or admin · 404 game not
found · 503 card index not loaded.

### `GET /games/{id}/outside/cards`

The search behind an `outside_collection` prompt
([ADR 0198](decisions/0198-outside-the-game-is-the-card-database-without-a-sideboard.md),
[protocol.md](protocol.md)): "a card you own from outside the game" for a seat
whose deck has no sideboard. `?choice=<choice_id>&q=<text>` returns at most 40
cards whose name matches `q` **and** that the open pick's filter accepts (a
Burning Wish's search finds only sorceries), in the spawn search's row shape.

It is not a general card search. It answers only the player seat that owes the
named open pick: no spectator, no admin bypass, and nothing once the pick is
answered. Read-only.

**Response 200**

```json
{ "cards": [{ "id": "<scryfall uuid>", "name": "Wrath of God", "type_line": "Sorcery", "mana_cost": "{2}{W}{W}", "set": "2xm" }] }
```

**Errors**: 400 `choice` is not a uuid · 401 unauthenticated · 403 not a seat
in this game · 404 game not found, or no open outside-the-game pick for this
seat.

### `GET /games/{id}/creature-names`

The search behind a `choose_card_name` prompt with `creature_card_name: true`
(#6097, Psychic Paper's "choose a creature card name", [protocol.md](protocol.md)).
`?choice=<choice_id>&q=<text>` returns at most 20 creature card names from the
card database that contain `q`, best match first (exact, then prefix, then
contains). Each face of a card with several is judged by its own type line, so
an Adventure's spell half is never offered. Empty when `q` is blank or the
server has no card index.

It is not a general card search. It answers only the player seat that owes the
named open prompt: no spectator, no admin bypass, and nothing once the prompt is
answered or for a card-name prompt that takes any name. Read-only.

**Response 200**

```json
{ "names": ["Grizzly Bears", "Runeclaw Bear"] }
```

**Errors**: 400 `choice` is not a uuid · 401 unauthenticated · 403 not a seat
in this game · 404 game not found, or no open creature card name prompt for
this seat.

### `GET /games/{id}/word-options`

The search behind a `choose_word` prompt with `word_vocabulary: "artist"` (S82
seam S8-35, #6479: "choose an artist", [protocol.md](protocol.md)).
`?choice=<choice_id>&q=<text>` returns at most 20 artists the card database
credits whose name contains `q`, best match first (exact, then a prefix of the
name or of one of its words, then contains), leaving out any the prompt rules
out. A credit naming two artists ("A & B") lists each. Empty when `q` is blank
or the server has no card index.

A prompt with `word_vocabulary: "set"` (S82 seam S11-04, Greater Morphling's
"the symbol of your choice") is searched the same way over the Magic sets of the
card database's printings: at most 20 set labels (`"War of the Spark (WAR)"`)
whose code matches or whose name contains `q`, exact code or name first.

On a `word_vocabulary: "card_facts"` prompt (The Fact Checker, S82 S11-15,
#6479) it searches type lines instead: at most 20 type lines the card database
prints (each face's on its own) containing `q`, best match first, shortest
first within each group.

It is not a general search. It answers only the player seat that owes the named
open artist, set or card-facts prompt: no spectator, no admin bypass, and nothing once
the prompt is answered or for a letters-only word prompt. Read-only.

**Response 200**

```json
{ "options": ["Rebecca Guay", "Rebekah Lynn"] }
```

**Errors**: 400 `choice` is not a uuid · 401 unauthenticated · 403 not a seat
in this game · 404 game not found, or no open artist prompt for this seat.

### `GET /games/{id}/spawn/tokens`

The token template keys the `token` field of a spawn request accepts, sorted.
Gated exactly like the spawn itself, so the picker is not offered to a seat
that cannot use it.

The answer is the same for every table; it is scoped to a game only so that it
rides the `/games` prefix, which `deploy/Caddyfile`'s `@api` matcher, the Vite
proxy and the service worker's `API_PATH` already carry. A new top-level prefix
would have to be added to all three or it would 404 in production only.

**Response 200**

```json
{ "tokens": ["0/1 colorless Eldrazi Spawn", "1/1 white Soldier", "Treasure", "..."] }
```

Three families share one list: the plain templates from
`server/internal/cards/effects/tokens_table.go`, keyed the way a card prints
them; the predefined tokens of CR 111.10 that have a template (Treasure, Food,
Gold, Shard, Clue, Blood, Powerstone, Incubator, Map, Junk, Lander, Mutagen, Vibranium, Heartwood),
keyed by name because the rules name them; and the other behaviour tokens
(the Eldrazi Spawn, the Shapeshifters, the Phyrexian Wurms), keyed stat-first
like the table. `tokens_spawn.go` assembles the list.

### `GET /games`

List the **active** games known to the lobby. Invite tokens are
STRIPPED — listing is not proof of ownership.

Archived tables are excluded. `GET /games?archived=1` returns those
instead (same shape, each carrying `archived_at`), so the default
answer to "what tables are there" does not grow without bound as old
games pile up.

A session with no account (a guest seat or a guest spectator) gets only the
table it is at, in both lists ([#8943](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8943)).
A practice table and a draft match are never listed, so a guest there gets an
empty list.

**Response 200**

```json
{
  "games": [
    {
      "id": "<uuid>",
      "name": "FNM",
      "created_at": "2026-04-13T20:00:00Z",
      "players": [{ "player_id": "<uuid>", "name": "Alice", "seat": 0, "is_host": true }],
      "state": "lobby",
      "host_player_id": "<uuid>",
      "is_creator": true
    }
  ]
}
```

`is_creator` ([#1098](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1098))
is computed per **viewer**, not stored: `true` only when the
requesting principal's `UserID` equals this game's `created_by`, and
omitted (`false`) otherwise — including for every other caller
looking at the same game. The raw `created_by` never reaches the
wire. It is what the lobby UI's rotate-invite buttons check (see
`POST /games/{id}/invites/rotate` above); a table's creator need not
even be seated at it, so this can be `true` on a game where `mySeat`
finds nothing.

**A game in play** ([ADR 0158](decisions/0158-signed-in-pages-tables-with-history-decks-and-the-catalog.md)
§1 item 4) carries two more fields, which the Tables page's "Now" cards
show:

```json
{
  "state": "active",
  "turn": 7,
  "players": [{ "player_id": "<uuid>", "name": "Alice", "seat": 0, "life": 31 }]
}
```

- `turn` is the game view's `turn.number`, the number the board shows
  (the round: every seat has reached it). It is omitted while the
  opening roll is still open, before turn 1 has begun.
- `life` on each `players[]` entry is that seat's life total.

Both are public at the table, since every seat and spectator sees them,
and they go to every caller of this list. A table in the lobby or a
game that has ended carries neither. They are read fresh from the
engine on each list and never stored, and `GET /games/{id}` does not
carry them. Additive: an older client ignores them.

**A seat's commanders** ([ADR 0212](decisions/0212-a-new-tables-lobby-card-as-a-character-select.md)
phase B2). Once a deck is seated (pasted, from the library or
pre-built) or a bot is added, its `players[]` entry carries the deck's
commanders, which the lobby card draws as the seat's art and pips:

```json
{
  "player_id": "<uuid>", "name": "Alice", "seat": 0, "deck_uploaded": true, "deck_name": "Blood and Thunder",
  "commander_cards": [
    { "name": "Tymna the Weaver", "scryfall_id": "<uuid>", "color_identity": ["W", "B"] },
    { "name": "Kraum, Ludevic's Opus", "scryfall_id": "<uuid>", "color_identity": ["U", "R"] }
  ],
  "color_identity": ["W", "U", "B", "R"]
}
```

`commander_cards` is the shape `GET /me/decks` gives a saved deck's,
resolved by the same code (`libraryCommanders`), with the printing the
seat holds as the hint: `scryfall_id` is a printing with an image, for
`/cards/{id}/image?size=art_crop`, never an image URL, and is absent
when none resolves; `color_identity` is `[]` for a colourless commander
and `null` for a name the card index does not know. The seat's
`color_identity` is their union in WUBRG order, absent for a colourless
deck. Neither is sent with no card index, or before a deck is in. An
Oathbreaker deck's seat names its Oathbreakers alone, never a signature
spell (#8972).

While any seat's deck lists Command From the Shadows (a conspiracy that
keeps every commander secret until its first cast, S10-03), each seat's
`commander_cards` and `color_identity` go to that seat's own player alone:
not to the other seats, the spectators, the table's creator or the admin.

**Who gets them** (owner decision 3): only the table's own people, its
seats (a player session of this table, or a signed-in person holding a
seat here through another session), its spectators, its creator and the
admin, before the game starts and after. Every other caller of `GET
/games` and `GET /games/{id}` still gets `deck_name` and `deck_power`,
but no commander. A pasted list has no name of its own, so its seat is
named as the deck library names it, after its commanders, or after one
card for a format without them (#9023, `deck_label.go`). That name would
say who the commanders are, so `deck_name` carries it only for the seat's
own player and for a caller who is sent that seat's `commander_cards`;
anyone else sees `deck_uploaded` with no `deck_name`. They go out only through the redaction every listed
meta passes (`redactMetaFor`), so the routes that answer with a table
without it never carry them: the invite preview (`GET
/games/{id}/preview`, read before a session exists), the join, spectate
and session answers, start and archive. The deck and bot routes
(`POST /games/{id}/decks`, `POST /games/{id}/decks/{deck_id}`, `POST`
and `DELETE /games/{id}/seats/bot…`) answer through it, so the seat
sees its own at once. The board's own view of the command zone over
the WebSocket is unchanged.

They survive a restart without a column: the lobby reads them again
from the restored game's commander cards (the command zone in the
lobby, wherever they are once the game is under way), as it reads
`deck_uploaded`. Additive: an older client ignores them.

### `GET /games/{id}`

Full metadata for a single game. The `invite_token` and
`spectator_invite` fields are included only for admins, for players
seated in this specific game, and for the game's creator wherever they are
(ADR 0110 §5 item 4).

**They are also absent after a server restart.** Invites are stored
only as SHA-256 hashes (ADR 0051 decision 4, S34 sub-PR 3). The
plaintext exists only in the process that minted the game. A game that
came back from a restart still accepts every link handed out before
it. The server just cannot show those tokens again. The `POST /games`
response is where a creator gets the link. The lobby UI and the
Discord bot both take it from there, and neither ever read it from
this route.

### `POST /games/{id}/start`

Transition the game from `lobby` → `active`. Only admins and players
seated in the game may call this. The client offers it to the host and the
creator, and to every seat once every deck has been in for a minute (#9527). The
game opens with the **opening roll**
([ADR 0121](decisions/0121-animated-dice.md) §1, since S61): `GameView.opening_roll`
is present, nothing is shuffled or dealt, and each seat rolls its own d20
(`roll_opening`; a bot rolls on its own clock, and the host may `host_roll_remaining`).
Tied leaders roll again until one remains, and that seat chooses who takes the
first turn (`choose_starting_player`, CR 103.1). Only then are libraries
shuffled and hands dealt, and the mulligan proceeds. The rolls and the choice
are public in the view and the game log, and use the game's persisted RNG so
reconnects and replay agree. See [protocol.md](protocol.md) for the three
actions. The practice table rolls too, and its bot hands the first turn to the
player when it wins ([`POST /games/practice`](#post-gamespractice-adr-0076-s54)).

**The start captures a setup** (ADR 0110 §5 item 1). On the transition, the
server writes one person's last setup: the game's creator's, or, for a table
with no creator, the person who pressed start, if they are signed in. The
setup is the table settings as a complete `PATCH /games/{id}/settings` body,
every bot seat as `{tier, deck_id, name}` in seat order, and the user IDs of
the other signed-in people who sat there. A layout is final when the table
starts, so a table that never starts leaves no setup. A failed write is logged
and never fails the start. See [`GET /me/setup`](#get-mesetup-adr-0110-5).

**A scheduled table with seats still held** ([ADR 0215](decisions/0215-scheduled-games-discord-scheduled-events-and-rsvp-seats.md)
§3) answers **409** `{"code": "seats_held", "held": 2, "error": "2 reserved
seats are still empty. Start without them?"}` and does not start. The host
confirms by sending the start again with the optional body
`{"without_held": true}`, which drops the unclaimed holds. A start with no
body, or `{}`, is the plain one. See [Scheduled tables](#scheduled-tables-adr-0215-slice-2).

**Errors**

| Status | Reason |
|---|---|
| 400 | a body that is not JSON |
| 403 | not a seat in this game |
| 404 | game not found |
| 409 | not enough players (min 2), or a Two-Headed Giant table without exactly four seats or with Archenemy on (ADR 0248), or one or more seats haven't uploaded a deck, or a Planechase table whose communal planar deck the server cannot build (no card database, or fewer cards than CR 901.15a's minimum); or the table has been archived (`code: "game_closed"`); or seats are still held (`code: "seats_held"`) |

### Rematch: `POST /games/{id}/rematch`, `/rematch/accept`, `/rematch/leave`, `/rematch/watch` (ADR 0164, #3285)

The host of a finished table offers the same game again. Each route is called
with a **seat session at the finished table** (`Authorization: Bearer`, or the
cookie); the admin token and a spectator are refused (403). `/rematch/watch` is
the other way round: a **spectator session** at the finished table, and nobody else.

| Route | Who | Answers |
|---|---|---|
| `POST /games/{id}/rematch` | the table's host | 201, a seat session at the **new** table |
| `POST /games/{id}/rematch/accept` | another human seat, while the offer is open | 200, a seat session at the new table |
| `POST /games/{id}/rematch/leave` | another human seat | 204 |
| `POST /games/{id}/rematch/watch` | a spectator of the finished table, once a rematch was offered | 200, a spectator session at the new table |

"The host" is the table's host. When every human has lost and the bots won, the
engine has nobody left to host, and the **first human seat** is the host for this
purpose (the client mirrors the rule, `client/src/lib/rematch.ts`).

**Offering** makes a new game: a new id, the old name with ` (rematch)`, created
for the host's account, in the `lobby` state, with the old table's settings, the
host's seat with the deck the host played, and a bot seat for every bot of the
old table with the same name, tier, curated deck and decklist (a bot that cannot
be seated again is skipped). At a Two-Headed Giant or an Emperor table everyone
takes the place they had, in whatever order they accept, so teams and roles come
along (#9353). A place is kept for a person who may still accept: a bot the host
adds takes another one while there is one. The new table is **private**: both of its invites
are revoked as it is made, so no link to it exists. It is started, given a bot
or left short with the routes every table has (`POST /games/{id}/start`,
`POST /games/{id}/seats/bot`); starting opens the opening roll, so the turn order
is random. The old game stays ended, with its replay, in History.

The response is the `sessionResponse` a join returns (`token`, `expires_at`,
`principal`, `game`, `player_id`), bound to the **new** game and seat, and the
session cookie is set to it. A signed-in person's session expires with the one it
came from.

**Accepting** seats the caller at the new table with their own deck, and answers
the same way. **Leaving** records a no; the caller may still accept while the
offer is open, but not after accepting.

**Watching** (#8963) answers with a spectator session at the new table, as
`POST /games/{id}/spectate` does. The new table has no invite, so the session at
the old one is the credential. It works after the offer has closed, and shares the
join and spectate rate limit. A person either table has blocked is refused (403).

The offer is `GameView.rematch` on the old table ([protocol.md](protocol.md)): the
new table's id, the host, whether the offer is `open`, and the viewer's own part.
It is **open** while at least one human seat other than the host has neither
answered nor left the results screen. The server asks the hub which seats still
have a socket on the old table once a second, and a seat missing for 15 seconds
has left. When none is left to ask, the offer closes for good: the new table and
whoever it holds stay, and nobody else is carried over. An MCP agent seat is not
carried over and does not hold the offer open.

The old decks are kept in memory from `Start` (not persisted): until the offer
closes, and for four hours after the game ended if nobody offers. Without them
`GameView.rematch_unavailable` is true and the client shows no Rematch button
(#9637): a table that had started before a restart, or one that ended over four
hours ago.

**Errors**

| Status | Reason |
|---|---|
| 401 | no session |
| 403 | not a seat at this table; or not the host (offer); or the host/an agent/a bot (accept, leave) |
| 404 | game not found; or no offer to answer |
| 409 | the game is not over; a rematch was already offered; the table cannot be rematched any more (a practice or archived table, a restart, or too long ago); the offer is closed or already answered; the new table is full or has started; leaving after accepting |
| 503 | the server is at its capacity |

### Stack position: `PUT` and `DELETE /games/{id}/stack-position` (ADR 0176, #3429)

A seat drags the stack (the docked card or the floating lane, whichever style it plays) somewhere else on its board and the table remembers
where for the rest of the game. Called with a **seat session at the table**; the
seat is the session's, never one named in the request, so nobody can place
another seat's card. The admin token and a spectator are refused (403), and so is
a bot or an agent seat.

| Route | Body | Answers |
|---|---|---|
| `PUT /games/{id}/stack-position` | `{"x": 0..1, "y": 0..1}`, both required | 204 |
| `DELETE /games/{id}/stack-position` | none | 204, also when nothing was saved |

`x` and `y` are the card's top-left corner as fractions of the board's width and
height. The spot is kept on the room, in memory, and rides the game view as
`GameView.stack_positions` ([protocol.md](protocol.md)), reduced to the caller's
own entry; it is not in the snapshot, `undo` does not touch it, it is dropped
when the game ends, and a server restart forgets it. Rate limited per caller.

| Status | Reason |
|---|---|
| 400 | `x` or `y` missing or outside 0..1; an unknown field |
| 401 | no session |
| 403 | not a seat in this game (a spectator, the admin token) |
| 404 | game not found |
| 409 | the game is over |
| 429 | too many requests |

### `POST /games/{id}/setup` (ADR 0110 §5)

Apply the caller's last setup to an unstarted table: its settings through the
same path as `PATCH /games/{id}/settings`, then each bot through the same deck
pipeline as `POST /games/{id}/seats/bot`, up to the free seats. Rides the deck
upload rate bucket, since it seats decks.

**Who:** a signed-in person (the setup is theirs) who is the table's host, its
creator, or an admin.

**Request**

```json
{ "from": "last" }
```

**Response 200**

```json
{
  "game": { "id": "<game uuid>", "players": [ ... ], "state": "lobby" },
  "settings": true,
  "bots_added": 1,
  "skipped": [
    { "name": "Smart", "reason": "the \"strong\" tier is not available on this server" },
    { "name": "Old", "reason": "its deck \"retired-deck\" no longer exists" }
  ]
}
```

What cannot be applied is **skipped and named, never silently downgraded**:
a tier this server does not offer, a curated deck that no longer exists, a bot
that played a pasted list (a setup keeps only curated deck IDs), a deck the
validator now refuses, or no free seat left.

**Errors**

| Status | Reason |
|---|---|
| 401 | unauthenticated |
| 403 | not a signed-in person (a guest, the admin token), or not the table's host, creator or an admin |
| 400 | `from` is not `"last"` |
| 404 | game not found, or the caller has no saved setup |
| 409 | the table has started; or it has been archived (`code: "game_closed"`) |

### `POST /games/{id}/decks`

Install a deck for a seat — either an uploaded decklist or one of the
pre-built decks from `GET /decks`. RolePlayer may only set their own
seat's deck (`player_id` in the body must match the session's bound
player); RoleAdmin may set any seat.

The deck is checked against the **table's format** ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §2). Commander: as
it always was. Standard: at least 60 cards, at most four of a card other than
basic lands counted across deck and sideboard, a sideboard of at most 15, no
commander, and every card `legalities.standard == "legal"` (violation codes
`too_many_copies`, `commander_not_allowed`, `sideboard_over_limit`, and the
shared `wrong_card_count` and `not_legal_in_format`). A pre-built deck built
for another format is a **422** that says so in one sentence. A signed-in
player's saved copy records the table's format.

Oathbreaker ([ADR 0249](decisions/0249-oathbreaker.md), #8522): exactly 60
cards counting the Oathbreaker and its signature spell, singleton except basic
lands, one planeswalker Oathbreaker (two with partner, each with its own spell)
and one instant or sorcery signature spell inside its colour identity, every
card inside that identity and `legalities.oathbreaker == "legal"`. A sideboard
is never used (rule 906.13), and the check says so. The text import reads `Oathbreaker:` and `Signature Spell:`
headings (or both cards under `Commander:`, told apart by type), a Moxfield
`signatureSpells` board and an Archidekt `Signature Spell` category. Violation
codes: `missing_commander`, `too_many_commanders`, `not_a_legal_commander`,
`missing_signature_spell`, `too_many_signature_spells`,
`signature_spell_pairing`, and the shared `wrong_card_count`,
`color_identity_violation` and `not_legal_in_format`. A list of another format pasted
at an Oathbreaker table gets the single `not_an_oathbreaker_deck`, which says
how to list one.

**Request** — exactly one of `deck` and `source`:

```json
{
  "format": "text",   // or "moxfield"; empty → auto-detect
  "source": "Commander:\n1 Atraxa, Praetors' Voice\n\nMainboard:\n...\n",
  "player_id": "<uuid>"
}
```

```json
{
  "deck": "mono-red-aggro",   // a deck id from GET /decks
  "player_id": "<uuid>"
}
```

`deck` is a field on this route rather than a route of its own so that
there is exactly **one** legality path in the server: the deck id is
expanded to that deck's plain-text decklist and run through the same
parse → resolve → validate → install pipeline a pasted list takes. A
pre-built deck cannot be legal by a rule an uploaded one is not held
to. `POST /games/{id}/seats/bot` has taken the same shape since S31,
for the same reason.

Sending both `deck` and `source` is a 400 rather than a precedence
rule; an unknown deck id is a 422 that names the ids this build has.

When `format` is empty, the server auto-detects from the first
non-whitespace bytes of `source`:

| Prefix | Detected format |
|---|---|
| `http://` / `https://`, or one deck link and no list (`archidekt.com/decks/123`, "my deck: https://…") | `url` (S06.5+) |
| `{` | `moxfield` (JSON paste) |
| anything else | `text` |

### `format: "url"` (S06.5+)

When `format` is `"url"`, `source` is a deck URL the server fetches
and parses upstream. No JSON shape to paste; the server handles the
outbound request and reuses the same validation pipeline as the paste-
based importers. Supported hosts at S06.5:

- `moxfield.com` — `/decks/<id>` or `/decks/<id>/<slug>`
- `archidekt.com` — `/decks/<id>` or `/decks/<id>/<slug>`

Private decks (upstream 401/403) and unsupported hosts surface as
`deck_private` / `unknown_source` violations in the 422 response.

**Response 200**

```json
{
  "game": { "...GameMeta with updated seat..." },
  "deck_name": "Atraxa Superfriends",
  "card_count": 100,
  "deck_id": "mono-red-aggro",
  "commanders": ["Atraxa, Praetors' Voice"],
  "warnings": [
    { "code": "sideboard_not_supported_in_commander", "message": "..." }
  ],
  "cards": [
    { "name": "Atraxa, Praetors' Voice", "count": 1, "scryfall_id": "<uuid>",
      "type_line": "Legendary Creature — Phyrexian Angel Horror",
      "mana_cost": "{G}{W}{U}{B}", "commander": true }
  ]
}
```

`cards` (omitempty) is the installed list, commanders first, one row per
card with its count. Only this answer to the caller who installed the deck carries it, so
a pre-built deck taken by id can be read by whoever is about to play it;
the MCP seat's `deck` tool is its reader. Sideboard and companion cards
are not in it.

`deck_id` echoes the pre-built deck that was installed and is absent
for an uploaded list. `sideboard` ([ADR 0191](decisions/0191-a-sideboard-is-the-outside-the-game-pool.md),
omitempty) is how many sideboard cards the deck seats outside the game;
`card_count` never counts them. `companion` ([ADR 0172](decisions/0172-companion-a-card-outside-the-game.md),
omitempty) names the deck's companion, which is seated outside the
game rather than in the library; `card_count` never counts it.

A list declares its companion in a `Companion` section (`Companion`,
`Companion:` or `// Companion`), on Moxfield's `companions` board or in
an Archidekt `Companion` category. A list with no companion declared
whose sideboard is exactly one card with a companion ability reads that
card as the companion, with a `companion_from_sideboard` warning. A
pasted text with no row marked commander reads a last block of one or
two rows after a blank line as its commanders, which is how Moxfield's
and MTGO's text exports end.

**Errors**

| Status | Reason |
|---|---|
| 400 | malformed request (neither `deck` nor `source`, both of them, missing player_id, unknown format) |
| 403 | not your seat (RolePlayer with mismatched player_id) |
| 409 | the game has started; or the table has been archived (`code: "game_closed"`) |
| 413 | body exceeds the 2 MiB deck-source cap |
| 422 | validation failed — body carries `{"error", "violations": [...]}`; may also carry `warnings` |
| 422 | unknown pre-built `deck` id — body names the ids this build offers |
| 429 | too many requests — 2/s refill with 10-burst per IP |
| 503 | server card index not loaded — run `scripts/scryfall-refresh.sh` |

All 422 failure modes (validation, unknown cards, unsupported
mechanics) share the same response shape. A response with fatals in
`violations` may also include non-fatal advisories under `warnings`:

```json
{
  "error": "This deck can't be played here yet. One thing to fix:",
  "violations": [
    { "code": "color_identity_violation", "card": "Lightning Bolt", "message": "..." }
  ],
  "warnings": [
    { "code": "sideboard_not_supported_in_commander", "message": "..." }
  ]
}
```

Each violation is listed once, however many copies of the card earn it, and
its `message` is written for the player: which card, what is wrong, what to
change. It names the card itself, so a client need not put `card` in front.

Violation codes (stable strings, keyable by the client):

- `wrong_card_count` — deck is not 100 cards
- `missing_commander` / `too_many_commanders`
- `not_a_legal_commander` — the commander is not one CR 903.3 allows, read
  from its front face: a legendary creature, Vehicle, or Spacecraft with
  power and toughness, a Background beside the commander that chose it, or
  a card whose text says it can be your commander. The message says why it
  is refused (carries `card`)
- `color_identity_violation` — mainboard card outside commander's
  color identity (carries the offending `card` field)
- `singleton_violation` — a non-basic-land card appears more than once
  in the deck, the commander included (its second copy in the 99 counts),
  unless its own text allows it (CR 113.6n: "A deck can have any number
  of cards named ~" or "up to N cards named ~", read from the oracle
  text, so Nazgûl runs nine and Relentless Rats any number). Past a
  printed limit the message names it, e.g. `"Nazgûl" appears 10 times;
  a deck can have up to 9 cards named Nazgûl`.
- `not_legal_in_format` — card is banned or not legal in Commander
- `deck_choice` — a card's deck-building choice (S82 seam S9-07) is
  missing, malformed, or written on a card that asks for none (carries
  `card`). A choice is written after the card on its text row,
  `1 Cryptic Spires {choice: W, U}`, and the message says what that card
  wants. Fatal
- `unknown_card` — decklist name that did not resolve against the
  Scryfall index (carries `card`); the message suggests the nearest name
- `invalid_partner_pair` — two commanders that no partner ability pairs,
  when at least one has one or is a Background: a "Partner with" card
  naming another card, a Choose a Background commander beside a card
  that is not a Background, two partner—[text] cards with different
  text, and so on (CR 702.124, #2142, #2874). Carries the card at fault.
  Two commanders with no partner ability and no Background are
  `too_many_commanders`, and a Background alone is
  `not_a_legal_commander` (CR 702.124k)
- `unsupported_mechanic` — a companion whose deck condition the server
  does not check yet (carries `card`). Jegantha, the Wellspring is the
  one companion supported so far ([ADR 0172](decisions/0172-companion-a-card-outside-the-game.md)).
  A card that prints companion is an ordinary commander and an ordinary
  card in the deck
- `not_a_companion`, `too_many_companions`, `companion_is_commander`,
  `companion_condition_not_met`, `companion_not_legal`,
  `companion_color_identity` — the companion is judged on its own,
  outside the 100 (ADR 0172 §2): it must print companion, be the only
  one, not be the commander's own card, meet its condition over the
  commanders and the main deck (one `companion_condition_not_met` row
  per offending card, up to ten, each naming it), be legal in
  Commander, and fit the commander's colour identity. All fatal
- `companion_from_sideboard` — **warning only**: a lone companion card
  in the sideboard was read as the companion
- `unknown_source` — URL-based import (S06.5+) whose host is not one
  of the supported deck-builders; carries the URL in `card`
- `deck_not_found` — URL-based import where the upstream returned
  404; the deck was deleted or the ID is wrong
- `deck_private` — URL-based import where the upstream returned
  401/403; only publicly-readable decks are supported at S06.5
- `external_api_unavailable` — URL-based import where the upstream
  timed out or returned 5xx; treat as retry-after-a-bit

  A failed URL import stays a 422 with this violations shape (it is not a
  502, which Cloudflare would replace with its own page, #1644). The body
  also carries `code`, and `error` is the same player sentence
  `POST /deck-coverage` uses. Moxfield blocks this server, so any failed
  Moxfield link says to export the list and paste it, and adds
  `"hint": "paste_list"`.
- `sideboard_not_supported_in_commander` — **warning only**, delivered
  under `warnings` on both success and 422 responses. Commander uses no
  sideboard (CR 903.5e), so its cards are not part of the deck, but they
  are not dropped: they stay outside the game as the player's own pool,
  and only an effect that brings a card in from outside the game (a wish,
  Extrapolate the Impossible) can reach them
  ([ADR 0191](decisions/0191-a-sideboard-is-the-outside-the-game-pool.md)).
  The message says so; the code is unchanged.
- `sideboard_too_large` — **warning only**: more than 15 sideboard cards.
  The deck imports and seats, the sideboard is **not** carried into the
  game (`sideboard` in the upload answer is omitted), and the message names
  the count and the limit. The server never picks which cards to keep.

### The deck library (ADR 0051 decision 7, S34 sub-PR 5)

A signed-in caller — a `player` or `identified` session whose
principal carries a non-zero `user_id` (ADR 0051 decision 3) — gets a
saved copy of every deck they paste, so it can be seated again without
re-pasting.

**`POST /games/{id}/decks` saves or updates a library row.** Unchanged
for a guest (no `user_id`): still installs the deck on the seat and
nothing else. For a signed-in caller it *additionally*:

- Creates or updates a `decks` row for **`format: "text"`,
  `"moxfield"` or `"url"` requests** — not a `deck` (pre-built catalog)
  pick, which has its own id system and is never a library row. A
  **link import** (ADR 0110, owner decision 7) is saved as the list the
  fetcher returned, rendered as plain text (`source_format: "text"`),
  with the canonical link beside it in `decks.source_url`. Re-seating it
  re-parses the stored list and never calls the network; fetching it
  again from the link is a later, explicit action.
- **Saves only a deck the caller seats at their own seat** ([ADR
  0112](decisions/0112-signed-in-home-player-mode-and-one-decks-page.md)
  §3 item 8): the session's game and seat must be the path's game and
  the body's `player_id`, the rule `GET /me/last-deck` already has. An
  admin setting someone else's deck seats it and saves nothing to the
  admin's library. The person whose seat it is can save it from the
  decks page (`POST /me/decks`).
- Sets the seat's `deck_id` to the saved deck. Any other outcome
  (a guest, a catalog pick, someone else's seat, or a failed save)
  leaves the seat's `deck_id` empty, clearing a previous one if there
  was one.
- **The 200-deck cap (ADR 0110 section 6).** A signed-in caller keeps at
  most 200 decks. The 201st *new* deck is not saved (seating one that is
  already saved is never refused), the upload still succeeds and seats the deck,
  and the response carries `library_note`, a player sentence saying the
  library is full and to delete a deck on `#/decks`.

**A deck seated here never replaces a different saved deck** (#8953). Its
name is the parsed deck's name (Moxfield exports carry one). A plain-text
paste has none (`ParseText` has nowhere to put one), so it is named for
its commanders. Among the caller's decks called that, or that with a
number after it ("Kenrith (2)"):

- one with the **same list** is that deck: its row is updated in place
  (same `decks.id`) and it keeps its name and its link;
- else one with the **same link** is that deck, and takes the list the
  link gives now;
- else a new row is inserted, under the first of those names that is
  free. If that is a numbered one, `library_note` tells the player what
  the deck was saved as.

Saving over a deck on purpose is `POST /me/decks`, where the button says
"Replace" first, and `POST /me/decks/{id}/update`.

A save (or setting the seat's `deck_id`) that fails for its own
reasons (a transient store error) is logged and does **not** fail the
upload — the deck is already installed on the seat by that point.

**`GET /games/{id}/decks`'s response is unchanged** by any of this —
`deck_id` in the response still means the pre-built catalog id, per
`uploadDeckResponse` above. The library deck's own id isn't echoed
there; find it via `GET /me/decks`.

### `POST /games/{id}/decks/{deck_id}`

Seat a deck already in the caller's library, without re-pasting it.
`{deck_id}` is one of `GET /me/decks`' ids. No request body.

A saved deck is seated only at a table of the format it was built for
([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §2): otherwise a **422** naming both. `GET /me/decks` gives each
deck's `format` (`"standard"`, or absent for Commander, which every deck
saved before formats is).

Only a `player` session already seated in this game may call it
(`session.game_id` must match the path), for their own seat — there is
no `player_id` field, unlike `POST /games/{id}/decks`, because a
`player` session already names exactly one seat. Admin sessions are
refused outright (403): the check that matters is deck ownership, and
an admin session never has a `user_id` to own a deck with (ADR 0051
decision 2), so admin access here could never do anything but fail
ownership one step later anyway.

The stored `source_text` is re-parsed through the same
parse → resolve → validate pipeline an upload takes, against the
catalog **this server has loaded right now** — not the catalog at save
time — so a card that stopped resolving (a rename, a ban, a dump that
dropped it) surfaces as the same 422 violation list an upload would
give, rather than silently installing something that changed.

**Response 200** — the same shape as `POST /games/{id}/decks`
(`uploadDeckResponse`), with `deck_id` echoing the library deck's id
(not a pre-built catalog id, though the field is the same one).

**Errors**

| Status | Reason |
|---|---|
| 400 | invalid `deck_id` in the path |
| 403 | caller is not a `player` session seated in this game, or the deck belongs to someone else |
| 404 | game not found, or no such deck id |
| 409 | the game has started; or the table has been archived (`code: "game_closed"`) |
| 422 | the stored deck no longer validates against the current catalog — same violation shape as an upload |
| 429 | too many requests — shares `/decks`' rate bucket |
| 503 | card index not loaded, or no deck library configured on this deployment |

### `GET /decks`

The pre-built deck catalog the lobby's deck picker renders from, with
each deck's engine-coverage profile. Game-independent — the same
answer for every table — so the client fetches it once on mount.
Session-gated; there is no seat to install a deck into without one.

The decks of every format are listed ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) slice 1): the Commander decks
first, then the others. A deck of another format carries `format`
(`"standard"`) and has no `commander` and no `commander_cards`; a Commander
deck's row is unchanged. The picker offers the decks of the table's format,
and so does `GET /bot/options`, whose deck rows carry the same `format`.

Served whether or not a Scryfall dump is loaded: the coverage grades
come out of the effect registry and are true regardless. The honest
failure for a deployment with no dump is the 503 on installing a
deck, not an empty picker implying there are none.

**Response 200**

```json
{
  "decks": [
    {
      "id": "mono-red-aggro",
      "name": "Forge and Fury",
      "archetype": "aggro",
      "summary": "...",
      "commander": "Purphoros, God of the Forge",
      "colors": ["R"],
      "commander_cards": [
        { "name": "Purphoros, God of the Forge", "scryfall_id": "<uuid>", "color_identity": ["R"] }
      ],
      "card_count": 100,
      "cards": [{ "name": "Purphoros, God of the Forge", "count": 1 }, { "name": "Mountain", "count": 30 }],
      "coverage": {
        "cards": 88,
        "full": 55,
        "caveats": 22,
        "unreviewed": 11,
        "basics": 2,
        "unregistered": 0,
        "imperfect": [
          { "name": "Farseek", "caveats": ["Only basic lands are found — ..."] },
          { "name": "Thought Vessel", "unreviewed": true }
        ]
      }
    }
  ]
}
```

`commander_cards` ([ADR 0212](decisions/0212-a-new-tables-lobby-card-as-a-character-select.md)
phase B1) is the deck's commander resolved against the card index, in the
shape `GET /me/decks` gives a saved deck's (below) and by the same code
(`libraryCommanders`): `scryfall_id` is a printing with an image, for
`/cards/{id}/image?size=art_crop`, and is absent when the name did not
resolve or no printing has an image; `color_identity` is `[]` for a
colourless commander and `null` when the name did not resolve. A catalog
deck names no printing, so it takes the index's default one. The picker's
Pre-built tiles and the Add bot grid draw the art from it. The field is
absent when the server has no card index, and an older server never sends
it; the client then washes the tile in the deck's `colors`. It is additive:
a client that does not know it ignores it.

The field is a printing id and never an image URL. The art itself is the
image route's, and `GET /cards/{id}/image` wants a session, as does this
route, so a visitor with no session gets neither the id nor the art (ADR
0092 decision 1). The signed-out Decks page does not ask for this route.

`preview: true` marks a preview deck (#8363): one built around spoiled
cards of a set that is not out yet (today *Tides of the Deep*, led by
Xeketh, Revenist Faithful, from Nauctis: The Sunken Realm). Scryfall marks
those cards `not_legal` until release, so the deck seats only at a table
with the Casual option (seam S7-32); at any other table the deck check
refuses each spoiled card saying it is not released yet, when it comes out,
and that a Casual table plays it now. The field is absent for every other
deck. A preview deck is in this list and in `GET /bot/options`, but not in
the bot arena's catalog. The picker shows a line saying so under it.

`cards` is the whole list, commander first, one row per distinct card
with its copies. It feeds the optional "Play this deck in paper" shop
links ([ADR 0179](decisions/0179-shop-links-for-real-cards.md) §7); it
carries no price.

**Reading the coverage block.** Counts are per distinct card, not per
copy, which is why they do not add up to `card_count`: a deck's ten
basic lands are one or two rows in `basics`, and basics are exempt
because the engine synthesises their mana ability from the type line.

- `full` — plays exactly as printed.
- `caveats` — implemented with a declared simplification; the clauses
  the engine skips are in `imperfect[].caveats`, in player-facing
  language. Same strings `GET /catalog` serves, from the same
  computation (`internal/catalog`), so the two surfaces cannot drift.
- `unreviewed` — registered but never graded. Not a known gap and not
  a clean bill of health; listed in `imperfect` with
  `"unreviewed": true` and no caveat text.
- `unregistered` — no implementation at all. Always `0`: a build test
  in `internal/decks` fails the moment a card in a pre-built deck
  stops resolving to a registered effect spec. It is published anyway
  so that a deck which somehow shipped with one is visible in the
  picker rather than silently counted as fine.

"Every card in this deck is registered" and "every card in this deck
works fully" are different claims, and the client is expected to make
only the one that is true — see `client/src/lib/prebuiltDecks.ts`.

The same pre-built decks back this route and `GET /bot/options`; they come
from one registry (`server/internal/decks`), which is the part that
must not fork.

### `GET /bot/options` (S31)

What the lobby's Add-bot picker renders from: the declared policy
tiers and the curated deck catalog. Game-independent — the same
answer for every table — so the client fetches it once.

**Response 200**

```json
{
  "enabled": true,
  "tiers": [
    { "tier": "random", "label": "Random", "description": "…", "available": true },
    { "tier": "heuristic", "label": "Heuristic", "description": "…", "available": true },
    { "tier": "assisted", "label": "Assisted (experimental)", "description": "…", "available": false, "reason": "this server has no AI model for them to use" },
    { "tier": "strong", "label": "Strong (experimental)", "description": "…", "available": false, "reason": "this server has no AI model for them to use" }
  ],
  "decks": [
    { "id": "mono-red-aggro", "name": "Forge and Fury", "description": "aggro — …", "colors": ["R"], "commander": "Purphoros, God of the Forge",
      "roles_at": 1789000000000,
    "commander_cards": [{ "name": "Purphoros, God of the Forge", "scryfall_id": "<uuid>", "color_identity": ["R"] }] },
    { "id": "simic-ramp", "name": "Deep Roots", "description": "ramp-stompy — …", "colors": ["U", "G"], "commander": "Tatyova, Benthic Druid" },
    { "id": "esper-control", "name": "The Long Answer", "description": "control — …", "colors": ["W", "U", "B"], "commander": "Y'shtola, Night's Blessed" },
    { "id": "mono-black-aristocrats", "name": "Body Count", "description": "aristocrats — …", "colors": ["B"], "commander": "Syr Konrad, the Grim" }
  ]
}
```

Each deck's `commander_cards` (shown on the first deck above) is
the same field, resolved by the same code, as on `GET /decks` (ADR 0212
phase B1): the printing the Add bot grid and a bot seat's tile draw as
the commander's art, and its colour identity. It is absent when the
server has no card index. Like the rest of this route it needs a session,
as does the image it is drawn through.

When the model tiers are off because a spend cap is used up or an admin
switched model calls off (#2980), the response also carries `model_note`,
one sentence saying so and, for a cap, when it resets, and each model
tier's `reason` carries the same text. Absent otherwise. See
[bot.md](bot.md#spend-caps-the-kill-switch-and-what-is-never-charged-for-2980).

For a signed-in caller who has saved their own model key (ADR 0182), the
response also carries `own_key`:

```json
"own_key": { "provider_label": "Anthropic", "model": "claude-haiku-4-5", "games_left": true }
```

The picker then offers "Run on my model key", with `assisted` and
`strong` playable on it even where `tiers` says the server has no model.
`games_left` is `false` once today's games-a-day limit is used up. Absent
for a guest, without a key, or while the feature is off.

Every declared tier is listed, including the ones THIS server cannot
play. `available: false` is what the picker greys out — asking for one
is a 422, never a silent downgrade to a weaker tier, because a bot
labelled "strong" that plays at random is worse than no bot.

Availability is a property of the deployment rather than of the build.
`random` and `heuristic` need nothing; `assisted` and `strong` call a
model, and a server with no model endpoint configured reports them
unavailable with a `reason` naming what to set (`CMDCTRL_OPENAI_ENDPOINT`
for a local LLM, `CMDCTRL_ANTHROPIC_API_KEY` for the hosted one — see
the env list in `server/cmd/server/main.go`). `reason` is present only
on an unavailable tier and is safe to render verbatim.

Reporting them unavailable rather than offering them is deliberate: the
model tiers are complete policies without a model — they fall back to
the heuristic on every window — and a seat playing the heuristic under
the "assisted" label tells the player something false about the game
they are in.

`enabled` is `false` on a server with no bot host configured; the
client hides the Add-bot control rather than offering a button that
503s. `decks` is empty when no deck catalog is wired, in which case
only the raw-decklist form of the add request works.

A deck's `description` leads with its archetype — `aggro`,
`ramp-stompy`, `control`, `aristocrats`, `stompy`, `weenie`, `voltron`, `tribal` — because the names are
flavour and the archetype is what the player is actually choosing
between. The catalog is the pre-built decks in
`server/internal/decks` — the same ones `GET /decks` offers a human,
from one registry — every non-basic card of which is build-tested to
resolve to a registered effect spec. `GET /decks` adds the coverage
profile on top; `aiseat.DeckInfo` has no room for one and a bot does
not read disclosures.

### `POST /games/{id}/seats/bot` (S31)

Seat a bot at an unstarted table. Allowed for admins and for any
player already seated at this table — the request was "add to any
unstarted table", not an admin chore. The seat counts toward the
four-player limit exactly like a human, arrives with its deck
installed, and is driven by a server-side runner from the moment the
game starts (ADR 0033).

The deck travels exactly as it does for `POST /games/{id}/decks` —
`format` + `source`, same auto-detection, same parse / resolve /
validate pipeline, same 422 violation shape — so a bot cannot be
seated with a deck a human couldn't upload.

**Request** — exactly one of `deck` and `source`.

The player-facing form names a curated deck from `GET /bot/options`:

```json
{
  "tier": "random",
  "deck": "mono-red-aggro",
  "name": "Bot 1"            // optional; defaults to "Bot N". One already used at the table is changed to a free one
}
```

The escape hatch — the test harness, and trying a list that is not in
the catalog — pastes a decklist instead, in exactly the shape
`POST /games/{id}/decks` takes:

```json
{
  "tier": "random",
  "name": "Bot 1",
  "format": "text",          // as for /decks; empty → auto-detect
  "source": "Commander:\n1 Krenko, Mob Boss\n\nMainboard:\n..."
}
```

A named deck resolves to its decklist text server-side and then runs
the identical parse / resolve / validate pipeline, so there is one
code path and a curated deck that rots (a renamed card, a new ban)
fails exactly where a human's upload would.

**On your own model key (ADR 0182).** `"own_key": true` runs the seat on
the caller's own key from Settings › AI opponents, and `"model"`
optionally names the model it asks for (default: the key's). The key
owner is always the caller, taken from their session; there is no field
to name anyone else's. Refusals: 503 while the feature is off; 403 for a
caller who is not signed in; 422 for a tier other than `assisted` or
`strong`, for a caller with no key, or once the key's games-a-day limit
is used up. `model` without `own_key` is a 400. The seat in the answer
carries `"bot_own_key": true`; whose key it is never leaves the server.

**Response** `201 Created`

```json
{
  "game": { ...GameMeta, "players": [ ..., { "player_id": "<uuid>", "name": "Bot 1", "seat": 1, "deck_name": "...", "deck_uploaded": true, "is_bot": true, "bot_tier": "random", "bot_deck": "mono-red-aggro" } ] },
  "player_id": "<uuid>",
  "deck_name": "...",
  "warnings": [ ... ],       // as for /decks, omitted when empty
  "unimplemented": [ ... ]   // as for /decks, omitted when empty
}
```

`unimplemented` is the same disclosure `POST /games/{id}/decks`
carries: the distinct names of the installed deck's cards whose
printed rules the engine will not carry out. Always empty for a
curated deck — every non-basic card in one is build-tested to resolve
to a registered effect spec — so it only ever appears on the `source`
escape hatch. It is not an error and does not block the seat: a bot is
held to the same catalog the table is, and the honest answer to a gap
is to name it, not to refuse the deck.

**Errors**

| Status | Reason |
|---|---|
| 400 | neither `deck` nor `source`, both of them, bad JSON, unknown `format` |
| 403 | caller is neither admin nor a **seated player** at this game (a spectator's session carries the game ID and is refused here) |
| 404 | game not found |
| 409 | game already started, or the table is full; or the table has been archived (`code: "game_closed"`) |
| 422 | unknown or unavailable `tier`, unknown `deck` ID, or the deck failed validation (violation list, as for `/decks`) |
| 503 | card index not loaded, no deck catalog configured (for a `deck` request), or bot seats are not enabled on this server |

Seat arithmetic worth knowing: bots take real seats and the table
holds four, so a seated human can add at most three. A four-bot table
is reachable only by an admin creating the game and adding four — it
is the engine's fuzz harness, not a player flow. One human plus one
bot is a legal game (`MinPlayers` is 2) and is the solo-practice case.

**Lifecycle.** Bot seats carry real decks, so `Start`'s
"every seat has uploaded a deck" gate needs no special case. `Start`
launches one runner goroutine per bot seat; a runner exits on its own
the moment the game leaves the active state, so the end of a game
needs no explicit stop. Deleting a game and shutting the server down
both cancel the runners and wait for them. A restart restores them:
`is_bot` / `bot_tier` / `bot_deck` ride the engine snapshot, `bot_tier`
is also on the game's `seats` row, and the lobby's restore path relaunches
a runner for every bot seat in a game that came back active. An admin's
undo past the end of a game relaunches them too, stand-ins included.

### `DELETE /games/{id}/seats/bot/{player_id}` (S31)

Unseat a bot from an unstarted table and close the gap in seat
numbers. Same authorisation as adding one. Returns the updated
`GameMeta`.

| Status | Reason |
|---|---|
| 403 | caller is neither admin nor seated at this game; or `player_id` is not seated here |
| 404 | game not found |
| 409 | game already started |
| 422 | the seat is a human, not a bot |

### `POST /games/{id}/seats/swap` (#8521)

Two seats of an unstarted table change places, in the lobby's seat list
and in the engine, and every connected client is sent the new order.
Body: `{"a": "<player_id>", "b": "<player_id>"}`. The same people who may
remove a seat may swap one: the host, the signed-in creator or an admin.
Naming the same seat twice changes nothing. Returns the updated `GameMeta`.

Seat order matters most at a Two-Headed Giant table
([ADR 0248](decisions/0248-two-headed-giant-and-the-team-seam.md)), whose teams come from
the seat: the first two seats are one team and the last two the other. At an
Emperor table ([ADR 0250](decisions/0250-emperor-as-a-table-option.md)) seats 1–3 and
4–6 are the teams, and the middle seat of each, 2 and 5, is its emperor.
At both tables a seat keeps its number when another one is freed (#9353), so
`players[].seat` can have a gap until the next to sit down takes the first
open place; at every other table the numbers close up. A swap exchanges the
two seats' numbers. A bot joins a team by being added (it takes the first open
place) and then swapped.

| Status | Reason |
|---|---|
| 400 | `a` or `b` is not a player id |
| 403 | caller is not the host, the creator or an admin |
| 404 | game not found |
| 409 | game already started |
| 422 | `a` or `b` has no seat at this table |

### `DELETE /games/{id}/seats/{player_id}` (#2785)

Remove a **human or agent (MCP) guest seat** from a table. Returns the
updated `GameMeta` (with the invites, for a caller who may see them).

**`?block=true`** (#2984) also blocks the removed seat from taking a seat
at this table again; see [Moderation](#moderation-2984). It adds nothing to
who may call the route: a caller who may not remove may not block.

- **Unstarted table** (#2785): the seat leaves the table, its place is
  free for the next join, and the stored seats rows are rewritten. The
  seat numbers close up, except at a Two-Headed Giant or an Emperor table,
  where the others keep theirs, and so their teams (#9353).
- **Started game** (#3093): the seat **concedes out of the game**, per CR
  800.4a, through the same path as a player's own concession. Everything
  the seat owns leaves the game, effects that gave it control end, its
  spells and abilities on the stack cease to exist, and the turn and
  priority move on if they were its. If one player is left the game
  ends and that player wins. The log records a concession; there is no
  separate "removed" result. The seat **stays in the seat list** (the
  game is under way and the seat is still part of its record) and shows
  as a player who left. The undo history is cleared, so the removal
  cannot be taken back. A `table_blocks` marker (kind `spectator`, the
  seat's player id) keeps the seat's session from downloading the replay
  once the table has left memory (#9027). See
  [ADR 0060's 2026-10-12 amendment](decisions/0060-leaving-the-game.md).

**Who may call it:** on an unstarted table the table **host**, the
game's **creator** (the signed-in person who made it, seated or not) or
an **admin**; on a started game an **admin only**. This is narrower than
the bot route above, which any seated player may use; no one gains the
ability who did not already manage the table. The host and the creator
are answered `409` on a started game.

**What happens to the removed seat:**

- Its session stops validating. Sessions are signed, not stored, so this
  is a check against the table's seat list, not a revocation entry
  (`auth.WithSeatCheck`): every authenticated route answers `401` with
  `{"error": "removed from table"}`, a reconnect is refused at the
  WebSocket upgrade, and a bot seat route or a reclaim link cannot be
  reached with the old token.
- A **signed-in** person stays signed in (#8859). The one thing their old
  token is still good for is [`POST /me/session`](#post-mesession-adr-0110-1-items-5-and-6-s55),
  which answers it with an identity-only session: no seat, the same
  expiry. The client asks for it as soon as it reads the `401` above. A
  guest has no sign-in behind the seat and is refused there too.
- Its open WebSockets are closed with code **1000** and reason
  `removed from table` (see [protocol.md, close codes](protocol.md#close-codes-which-ones-redial)).
  The client shows "You were removed from this table" rather than a
  silent disconnect.
- The **invite is not touched.** On an unstarted table a removed person
  who still has the invite link can sit down again, as a new seat,
  unless the removal also blocked them (`?block=true`, below). Rotate the
  invite (`POST /games/{id}/invites/rotate`) to keep everyone else out. A started game takes no new players, so this applies to the
  spectator link only: see below.
- **A removed player does not keep spectating.** Their own session is
  refused, in a started game too (a player who merely *conceded* keeps
  theirs). Anyone holding the table's spectator invite can still open
  the table as a spectator; the invite cannot tell who is holding it,
  unless the removal also blocked them (a block reaches the spectator
  link too, #3113).
  Reclaim links and the "my games" rejoin link refuse the seat as well.
- In a started game the refusal is the engine's `Player.Removed` flag
  (snapshot field `seats[].removed`), so it survives a server restart.

The route sits beside `POST /games/{id}/seats/bot` and
`DELETE /games/{id}/seats/bot/{player_id}` because it is the same
resource, a seat at the table, addressed by player id. The two `DELETE`
patterns have different segment counts, so they never collide, and a
bot's id sent here is refused rather than handled under this gate.

| Status | Reason |
|---|---|
| 401 | no session, or an expired / revoked one |
| 403 | caller is not the host, the creator or an admin, and the seat is not their own; or `player_id` is not a seat here |
| 404 | game not found |
| 409 | the game has started and the caller is not an admin; or the game has ended |
| 422 | the seat is the host's and someone else asked (transfer the host first, `POST /games/{id}/host`), or a bot's (use the bot route) |

**Leaving your own seat** (#3494, #9528). On an unstarted table any seat may
remove **itself**, the host's included. It never blocks. The seat goes as above, and the answer adds `session`: for a
signed-in person, an identity-only session (the shape a Discord sign-in
gives, expiring with the seat session it replaces), with the cookie set
to it, since the seat session stops validating. A guest gets no `session`, and the cookie is cleared.

Hosting afterwards: when the leaving host is the table's **creator**, the
table is held for them. No seat hosts, their Discord identity becomes the
named host again (as at create), and they take the table back by sitting
down; meanwhile they manage it as its creator. Any other host's seat passes
hosting to the next human seat, as a concession would.

### `POST /games/{id}/seats/{player_id}/away` and `POST /games/{id}/seats/me/take-back` (ADR 0177)

The table moves on without a player who is gone
([ADR 0177](decisions/0177-away-players-and-moving-the-table-on.md)). A seat
is **movable** when it has been `offline` (no connection bound to it) for the
table's `away_after`, the table is waiting on it (the same answer the DM
notifier uses), and nobody chose to keep waiting through this absence. The
game view marks it, `presence.movable: true`
([protocol.md](protocol.md#who-is-at-the-table-presence-and-stand_in-adr-0177)).
A hidden tab never makes a seat movable.

**`POST /games/{id}/seats/{player_id}/away`** answers the offer for that seat:

```json
{ "action": "stand_in" }
```

| `action` | What happens |
|---|---|
| `stand_in` | A heuristic bot plays the seat from now, with the player's own deck and board and their name; the seat gets `stand_in` and the game is otherwise untouched (the undo ring too). The log says "Ana handed Bo's seat to a bot (offline 3m)". |
| `concede` | The seat concedes (CR 104.3a), as a player who gives up: CR 800.4a runs, and one player left ends the game. The seat is **not** marked removed and the person is not blocked, so they can come back to watch. The undo ring is emptied. The log says "Ana conceded for Bo (offline 3m)". |
| `wait` | Keep waiting: the offer is hidden for another `away_after`, for every decider, for this absence. Nothing is logged. |

**Who may answer:** the table's host while their own seat is present; if the
host is offline, or is the seat itself, any seated, present player still in
the game (agent seats included); the server admin always. It is checked when
the answer arrives. The first answer accepted is the one that happens; any
later one is a 409.

Returns the updated `GameMeta`. A seat a bot plays carries
`"stand_in": "heuristic"` and `"stand_in_since"` in `players` (persisted in
`seats.stand_in` / `stand_in_since`, migration 0026, so a restart brings the
bot back).

| Status | Reason |
|---|---|
| 200 | done |
| 400 | `action` is not one of the three |
| 401 | unauthenticated |
| 403 | not a decider (above); or `player_id` is not a seat here |
| 404 | no such table |
| 409 | the seat is not movable: it came back, someone answered first, it has not been offline long enough, or the table is not waiting on it |
| 503 | `stand_in` on a server with no heuristic bot |

**`POST /games/{id}/seats/me/take-back`** (no body) gives the caller's own
seat back from the bot. The bot stops at its next decision boundary (never
between choosing a move and sending it), and only then does the seat take
the player's actions again; until then an `action` from it is refused with
`stand_in`. The log says "Bo took their seat back". A player who only opens
the table to look does not take over: the client shows a banner with a
**Take it back** button. Returns the updated `GameMeta`; 403 for a caller who
is not a seat at this table, 409 when no bot is playing their seat.

### `POST /games/practice` (ADR 0076, S54)

Open the tutorial's **practice table** for the caller, seated: one
human seat and one `random`-tier bot, each on its fixed tutorial deck
(`server/internal/decks/tutorial.go` — *First Steps* for the player,
*Practice Partner* for the bot). Any session may call it: a guest
seated at another table, a Discord sign-in, the admin. No body.

The table comes back **already started**, with the **opening roll**
open ([ADR 0125](decisions/0125-a-walkthrough-that-keeps-up.md) §5.2,
S65), exactly as at any table started with
[`POST /games/{id}/start`](#post-gamesidstart): nothing is dealt yet,
both seats roll a d20, ties roll again, and the winner chooses who
takes the first turn (CR 103.1). The player is the host, so they may
also `host_roll_remaining`. The tutorial's steps follow the player's
own first turn, so **a practice bot that wins the roll hands the first
turn to the player**: it sends the ordinary `choose_starting_player`
naming the player's seat, which CR 103.1 allows (the winner chooses any
player). A player who wins chooses for themselves, and may hand it to
the bot. A bot at any other table chooses as
[ADR 0121](decisions/0121-animated-dice.md) §4 has it. When the deal
comes, the player's opening seven is **scripted**
([ADR 0076](decisions/0076-tutorial.md) §2.2, amended 2026-10-11): three
Forests, Llanowar Elves, Elvish Mystic, Memnite and Priest of Titania,
taken out of the shuffled library, which stays shuffled. A
mulligan deals a random seven, and the bot's hand is never scripted.
The response is a join's: a
fresh player session for the seat (`token`, `expires_at`,
`principal`), the `game` with `practice: true`, and `player_id`. The
session cookie is set to it. The seat carries the caller's Discord
identity and user, when the session had them.

A practice table is not like other tables:

- It is **never listed** by `GET /games`, to the admin included, and
  has no invite, so nobody else can join or watch it. `GET /games/{id}`
  still answers for it.
- It is **never persisted**: no `games` / `seats` rows (so it is not in
  `GET /me/games`), and its room writes no restore point, replay or
  crash dump. A restart ends it. There is no resume.
- **One per person.** Opening a second abandons the caller's first
  (the person is their user, else their Discord identity, else the
  admin credential, else their seat; a session that is itself a
  practice seat counts as whoever opened that table).
- **At most 8 open at once**, across everyone.
- **Reaped** after 20 minutes without a single commit, or 2 hours in
  all — the bot runner is stopped and any sockets closed.

| Status | Reason |
|---|---|
| 201 | opened; body as above |
| 401 | no session |
| 429 | this caller opened practice tables too quickly (or the IP deck bucket is empty) |
| 503 | no bot host; no card index; the `random` tier is not offered; or all 8 practice tables are in use |

### `POST /games/practice/guest` (ADR 0156 §2, S71)

Public: **no session needed.** For a visitor who has no account (and,
with the Discord gate on, may not get one yet) it mints a guest session
and opens a practice table for it in one step. No body.

The guest is an ordinary guest: name `Player`, no `user_id`, a session
of `CMDCTRL_SESSION_TTL`. It can play its practice table and do
nothing a guest cannot, so `POST /games` still answers it 403. The
response and the cookie are exactly
[`POST /games/practice`](#post-gamespractice-adr-0076-s54)'s: `token`,
`expires_at`, `principal`, `game` (`practice: true`) and `player_id`,
with the session cookie set to the seat. The client installs `token`
as it would a join's. The table is the same one, on the same decks and
bot, through the same code, and is just as unlisted and unpersisted.

- **One live practice table per guest session.** A call that carries
  the guest's session cookie (or bearer token) **replaces** that
  session's table with a fresh one instead of adding a second or
  answering 409; the new response carries the new session. A call
  with no session, or with one that is not a practice seat, is a new
  guest.
- **Per client IP: 3 per 10 minutes** (429 over, with `Retry-After`).
  The limiter honours `CMDCTRL_TRUST_FORWARDED` and
  `CMDCTRL_DEV_RELAX_RATE_LIMITS` like every other. The per-IP table
  creation bucket (`CMDCTRL_CREATE_IP_*`) and the deck bucket apply as
  well.
- **ADR 0148's caps apply**, since the table is opened by the same
  `CreatePractice`: the 8-table practice ceiling answers 503, and the
  weighted table-load cap answers 503 with the stable
  `code: "server_full"` and a `Retry-After`.

| Status | Reason |
|---|---|
| 201 | opened; body as above |
| 429 | this IP asked too often |
| 503 | no bot host; no card index; the `random` tier is not offered; all 8 practice tables are in use; or the server is full (`code: "server_full"`) |

### `POST /games/{id}/practice/leave` (ADR 0076, S54)

Abandon a practice table and put the caller's own session cookie
back. Called from every exit the tutorial has — Leave, a navigation, a
closed tab (as a `keepalive` request), and the next page load if that
one never landed — so it is idempotent and needs no session: the
credentials are in the body.

```json
{"practice_token": "<the practice seat's session>", "restore_token": "<the session to put back>"}
```

- `practice_token` authorises the leave. It must be a player session
  for this game's human seat. Empty, invalid or expired: nothing is
  left (the reaper will have the table) and the call still succeeds.
- `restore_token`, when it validates, becomes the session cookie
  again; otherwise the cookie is cleared. The server reads the cookie
  before the `Authorization` header, so this is the only way a client
  can stop talking as the practice seat.

`Content-Type` must be `application/json` (a cross-site form cannot
send it, so no other site can use this to plant a cookie). Rides the
same per-IP bucket as `POST /games/{id}/join`.

| Status | Reason |
|---|---|
| 204 | done, or there was nothing left to leave |
| 400 | malformed body or game id |
| 403 | `practice_token` is for this game but not its human seat |
| 409 | `{id}` is a real table, not a practice table |
| 415 | not `application/json` |
| 429 | rate-limited |

### `DELETE /games/{id}` *(admin only)*

**Destroys** a table: the lobby entry, the engine snapshot, the
restore point and the replay JSONL, plus any WebSocket clients bound
to it. There is no undo.

Prefer `POST /games/{id}/archive` unless you actually want the
artifacts gone. A bug report filed against this game keeps working —
`bugstore.PinReplay` copies the replay into the report directory
precisely so a later delete cannot orphan the issue — but the live
replay of a game nobody reported is gone for good.

It also works on a **database-only** game: a `games` row the lobby does
not hold because the restore pass never brought its room back (#2987).
That deletes the row with its seats and invites, plus any restore point
or ADR 0041 file left for it. There is no room to evict.

**Response 204** — no body.

### `POST /games/{id}/archive` *(admin only)*

Retire a table. It leaves `GET /games` (appearing under
`?archived=1`), its bot runners are stopped, and connected clients
are evicted — but **nothing on disk is removed**. The engine
snapshot, the replay log, the restore point and both invite tokens
all survive, the room stays registered, and the archived state
persists across a restart (a restored archived game is not
re-listed and its bots are not relaunched).

This is the action for clearing old games off the lobby screen.
`DELETE /games/{id}` is the irreversible one.

**An archived table is closed** (#4564, [ADR 0211](decisions/0211-closing-idle-tables.md)
§4). Every way in refuses it with **409** and `code: "game_closed"`:
`POST /games/{id}/join` (after the invite is checked, so a wrong invite
is still a 401), `POST /games/{id}/spectate`, `POST /games/{id}/start`,
`POST /games/{id}/decks`, `POST /games/{id}/decks/{deck_id}`,
`POST /games/{id}/seats/bot` and `POST /games/{id}/setup`, as well as
the seat-reclaim routes. A seat or spectator session that outlived the
archive cannot reconnect: its `GET /ws` upgrade is refused with 409
([protocol.md](protocol.md#connection-lifecycle-s04)). An admin's
socket is still admitted, so an operator can look at the table.
`POST /join` by code reads an archived table as an unknown code (401).
Unarchiving opens every path again.

`GET /games/{id}` keeps answering such a session, with `archived_at`
set. A browser sees a refused upgrade only as a close 1006, so the
client asks this route after a failed dial (and after the 1000 an
archive closes sockets with) and, when `archived_at` is set, stops
redialling and says "This table was closed." (#5082). The client shows
the same sentence for every `game_closed` refusal above.

The same question settles the other refusals (#8860,
`client/src/lib/tableRefusal.ts`). A 404 stops on "This table isn't
here.", with a Try again, since a table the last boot left on disk
answers the same and can come back. For an open table the client reads
`GET /me`: a signed-in person whose session is bound elsewhere gets their
seat back through its `rejoin` path, once per drop, and anyone else is
told they are not at this table. No answer, or a 5xx, leaves the redial
as it was.

**Response 200** — the updated `GameMeta`, carrying `archived_at`.
Invite tokens are stripped.

A **database-only** game (a row with no room behind it, #2987) can be
archived and unarchived too: only `archived_at` changes, and the
response is built from the stored rows (seats as recorded, no invite
tokens). Such rows are rare: at boot, any game still `lobby` or
`active` in the database whose room the restore pass did not bring back
is marked `ended` (no outcome), so it stops reading as active. The
exception is a restore point left on disk for a roll-forward
(`schema_too_new`, `unknown_effect_key`), whose row is left alone.

**Errors**

| Status | Reason |
|---|---|
| 404 | game not found |

### `DELETE /games/{id}/archive` *(admin only)*

The undo: returns an archived table to the active listing, and
relaunches its bot runners if it was mid-game.

**Response 200** — the updated `GameMeta`, with `archived_at` absent.

### `POST /games/{id}/seats/{player_id}/reclaim` *(admin only)*

Mint a **seat-reclaim ticket** for one seat: a link that puts a
disconnected player back in their own seat at a table that has
already started. `Lobby.JoinWithIdentity` refuses any game past the
lobby state, and `/spectate` is the only state-agnostic path, so
without this a player who lost their session can watch their own game
but not play it ([ADR 0044](decisions/0044-surviving-a-deploy.md)
decision 4).

**This is a bearer credential for one player's seat**, hidden
information included. The shape reflects that:

| Property | What it means |
|---|---|
| Admin-only to mint | same admin gate as `POST /games` (`requireAdmin`). A player seated at the table cannot mint one, not even for their own seat, unless they are an allowlisted admin. |
| Minted, never derived | 32 bytes from `crypto/rand`. Not a function of the game ID, seat index, player ID or invite token. |
| Short TTL | 15 minutes (`lobby.ReclaimTTL`), reported in the response as `expires_at` + `ttl_seconds` so the admin can see what they handed out. |
| Single use | redemption consumes it under the lobby mutex; a second presentation is indistinguishable from a forgery. |
| Returns a seat, never creates one | the seat must already exist in `GameMeta.Players` at mint time **and** again at redemption. `JoinWithIdentity` is not widened. |
| Not stored, not logged | held in memory keyed by the SHA-256 of the token, never written to `GameMeta` or to disk, never logged. |

Because the store is in memory, outstanding tickets die with the
process — a link does not survive a deploy. That needs the durable
HMAC sessions of #517; a 15-minute credential expiring early is the
right failure for now.

Archiving or deleting a table drops its outstanding tickets.

**Response 201**

```json
{
  "ticket": "<32 random bytes, base64url>",
  "game_id": "<uuid>",
  "player_id": "<uuid>",
  "seat": 0,
  "player_name": "Alice",
  "expires_at": "2026-09-14T12:15:00Z",
  "ttl_seconds": 900,
  "single_use": true
}
```

The client turns `ticket` into `#/games/{id}/reclaim?t=<ticket>`.

**Errors**

| Status | Reason |
|---|---|
| 400 | malformed player id |
| 403 | caller is not an admin |
| 404 | game not found |
| 409 | the table has been archived |
| 422 | that seat is a bot, not a disconnected player |
| 429 | too many outstanding tickets |

### `POST /games/{id}/invites/rotate` *(creator or admin)*

Revoke a game's current invite of one **kind** and mint its
replacement, atomically. This is the fix for the gap `GET
/games/{id}` documents above: only the process that minted a game can
show its invite plaintext, so a link lost after a restart could not
be recovered before this route existed — the table just sat there
with an invite nobody could read or reissue (#1038, [ADR
0051](decisions/0051-user-database.md) decision 4).

Rotating needs nothing from the OLD token. `Store.RotateInvite`
revokes every still-live invite of the requested kind for the game by
`(game_id, kind)`, not by hash, and inserts the new one in the same
transaction — which is exactly what makes this work when the old
plaintext is gone from every process's memory, restart or not.

**Creator or admin** ([#1098](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1098),
closing out the `TODO(#1044)` this used to carry, now that
`games.created_by` exists). The route itself is session-gated for any
authenticated role; `lobby.CanRotateInvites(principal, meta)` decides
inside the handler — true for `RoleAdmin`, or for a principal whose
`UserID` equals `meta.CreatedBy`. A guest (no `UserID`), a different
signed-in user, or the creator of a *different* game is refused. This
"creator" is `games.created_by` — whoever called `POST /games` while
signed in — which is a different concept from [the table
host](#the-table-host): the creator need not ever sit down, and a
seated host need not be the creator. The lobby UI's rotate buttons
follow the server's `is_creator` field on `GameMeta` (below), the
same "computed per-viewer, never the raw identity" pattern
`redactMetaFor` already uses for invite tokens.

**Request**

```json
{ "kind": "player" }
```

`kind` is `"player"` or `"spectator"`. Only the invite of that kind is
touched — rotating the player invite leaves the spectator invite (and
vice versa) working exactly as it did before.

**The old link of that kind stops working the instant this returns.**
Anyone still holding it gets the same 401 an unknown or expired token
gets from `/join` or `/spectate`. Send the new one to whoever needs
it; there is no way to see the old one again.

**Response 200**

```json
{ "kind": "player", "token": "<16-byte base64url>" }
```

`token` is the new plaintext, returned **once** — the same rule
`POST /games` and the seat-reclaim ticket follow. The lobby UI turns
it into a link the same way it does for `POST /games`'s
`invite_token` / `spectator_invite`. Also updates `GameMeta` in this
process's memory, so a subsequent `GET /games/{id}` keeps showing a
usable link — until the next restart, same as any other invite.

Rate-limited in the same bucket as `/join`, `/spectate` and
`/games/{id}/preview`: it mints and revokes the exact credential
those routes brute-force, even though the auth gate already keeps a
stranger from calling it at all.

**Errors**

| Status | Reason |
|---|---|
| 400 | `kind` is neither `"player"` nor `"spectator"` |
| 401 | unauthenticated |
| 403 | caller is neither the game's creator nor the admin |
| 404 | game not found |
| 429 | rate-limited |

### `POST /games/{id}/invites/dm`

Send one person this table's invite link as a Discord direct message
([ADR 0051](decisions/0051-user-database.md) decision 5, S34 sub-PR
6). The server opens the DM itself, with a bot token and two plain
REST calls — `POST /users/@me/channels` then `POST
/channels/{id}/messages`. The gateway bot binary is not involved. The
`/c2-invite-dm <user> [game] [name]` slash command ([#613](https://github.com/krakenhavoc/cmd_and_ctrl/issues/613))
is a thin client of this route (it sends `discord_id` with the bot's admin session), so there is exactly one place that
builds and sends an invite DM.

**Nothing is minted.** The DM carries the game's *current* player
invite, the same link `GET /games/{id}` shows. A link already pasted
into a channel keeps working, and sending a DM does not rotate
anything.

**Who may call it:** someone seated at this table, the person who
created it (`games.created_by`), or the admin. Everyone else gets
**403** — a spectator, a player at a different table, and a signed-in
stranger alike. "Seated" is satisfied by a `player` session bound to
this game, or by any session whose `user_id` holds a seat here (the
same person signed in in another tab).

**Request**

```json
{ "user_id": "<uuid from GET /me/tablemates>" }
```

`user_id` is **our** user id, never a Discord snowflake. The server
resolves the Discord account from `identities` itself, so a snowflake
appears on the wire in neither direction.

An ordinary caller may name only a **tablemate or a friend**, with no
personal block between the two in either direction
([ADR 0213](decisions/0213-friends-recently-played-with-and-live-presence.md)
§1 and §3). A tablemate is someone who has shared a table with the
caller, the relation behind
[`GET /me/tablemates`](#get-metablemates-adr-0051-decision-8-s34-sub-pr-6)
(before that list's cap of 50), so the picker and the route agree about
who counts; a friend is one from [`GET /me/friends`](#friends-and-blocks-adr-0213-slice-3).
Anyone else, including a stranger, a deleted account, an id that names
nobody and someone who has blocked the caller, is the same **404** (`no
such tablemate`): a 403 would confirm that the account exists, and a
blocked person is not told. A caller who blocked the person they name
gets **403** saying so, since they are the one who can lift it. The
bot's shared token and an allowlisted person in admin mode skip this
check and may name any account.

`discord_id` is accepted as an alternative — a raw Discord snowflake,
exactly one of the two fields — but **only for an admin session**. It
exists for #613's `/c2-invite-dm @user`, which holds a mention and
nothing else: its target may never have signed in here, so there is no
user id to send. Letting every caller pass one would turn this route
into "DM any Discord user who shares a server with the bot", which is
a spam primitive; restricted to the admin credential the bot already
holds, it is the bot's own path and nothing more. A non-admin who
sends `discord_id` gets **403**.

**Response 200**

```json
{ "sent": true, "user_id": "<uuid>", "display_name": "Bob" }
```

The response carries no snowflake and no invite token: the caller
learns that the DM was sent, not what was in it.

**Rate-limited twice**, and a request has to satisfy both: the client-IP
bucket every invite-adjacent route rides (`/join`, `/spectate`,
`/games/{id}/preview`, `/invites/rotate`), and a **per-caller** bucket
of ~1 DM / 10 s with a burst of 3, keyed on the caller's user (or
their seat, or the admin credential). The per-caller bucket is the one
decision 5 asks for: every accepted call costs two outbound Discord
writes and lands an unsolicited DM in somebody's inbox, and behind a
reverse proxy the IP bucket is shared by the whole table.

**Configuration.** The route needs `CMDCTRL_DISCORD_BOT_TOKEN` on the
**server's** env file (`/etc/cmd_and_ctrl/env`), not only the bot's,
and an origin to build the link against (`CMDCTRL_PUBLIC_BASE_URL`,
falling back to `CMDCTRL_CLIENT_BASE_URL`). Either one missing is a
**503 naming the variable**; it never falls open, every other route is
unaffected, and the server says which state it is in once at boot. CD
writes the token on **production only** — one Discord application, and
a preview box DMing real people from the same identity is the
double-send the bot's prod-only rule already exists to prevent.

**The invite plaintext can be missing.** Only the process that minted
an invite holds its plaintext (see `GET /games/{id}`), so a table
recovered from the database after a restart has a hash and no link.
This route then answers **409** and points at
[`POST /games/{id}/invites/rotate`](#post-gamesidinvitesrotate-creator-or-admin)
rather than rotating by itself: rotating would silently revoke the
link the table has already shared, which is a startling side effect of
"DM this to Alice". Mint the replacement deliberately, then send it.

**Errors**

| Status | Reason |
|---|---|
| 400 | neither or both of `user_id` / `discord_id`, or `user_id` is not a uuid |
| 401 | unauthenticated |
| 403 | not seated here, not the creator, not the admin — or `discord_id` from a non-admin — or the caller blocked the person named |
| 404 | no such game; for an ordinary caller, a `user_id` that is neither a tablemate nor a friend (or names nobody, or a deleted account, or someone who blocked the caller); for an admin, no such user; or Discord has no user with that id |
| 409 | this process no longer holds the table's invite plaintext (rotate first) |
| 422 | the target has no Discord identity here, or Discord refused the DM (no shared server / DMs closed) |
| 429 | rate-limited, by us or by Discord |
| 424 | Discord rejected this server's bot credentials, or failed for another reason (not 502: Cloudflare, in front of both hosts, replaces an origin 502's body with its own "error code: 502" page (#1644)) |
| 503 | `CMDCTRL_DISCORD_BOT_TOKEN` or the invite origin is not configured |

### `GET /games/{id}/creator` *(admin only)*

The Discord bot's `/c2-end` host check ([#1098](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1098)):
does the Discord user named by `?discord_id=<snowflake>` match this
game's creator. The bot calls the server with its own admin
credentials (same as every other bot call — see
[AGENTS.md](../AGENTS.md)), so the server has to tell it *whether*
the Discord user who ran the slash command created the table; this
route answers exactly that and nothing more.

It deliberately never says who the creator actually is — only
whether one named snowflake matches — so an admin token that guesses
wrong (or is compromised) never learns a game's creator identity from
this route, and nobody who isn't already an admin can call it at all.
`GET /games/{id}` does not carry the creator's raw identity either
(see `is_creator` below); this endpoint exists so the bot's one
actual question can be answered without that identity ever leaving
the server.

**Request**: `?discord_id=<snowflake>`, required.

**Response 200**

```json
{ "is_creator": true }
```

A game with no creator (`games.created_by` is `NULL` — admin-created,
or restored from a pre-ADR-0051 file import) always answers
`is_creator: false`, for every `discord_id` — there is nothing to
match, so the bot's `CMDCTRL_DISCORD_ADMIN_USER_IDS` /
`CMDCTRL_DISCORD_ADMIN_ROLE_IDS` allowlists stay the only route for
those games. An unresolvable `discord_id` (no linked `identities` row
— including every deployment with no user database) answers `false`
the same way rather than erroring, for the same "never fail open, and
never fail closed with something other than a clean refusal" reason
the allowlists already follow.

**Errors**

| Status | Reason |
|---|---|
| 400 | missing `discord_id` |
| 401 | unauthenticated |
| 403 | caller is not an admin |
| 404 | game not found |

### `GET /me`

Echo the principal attached to the request. Used by the client for
bootstrap — "am I still logged in, and as what?"

The principal's fields are at the top level, as they always were, plus
computed fields that are not part of the token:

| Field | Meaning |
|---|---|
| `admin` | The effective answer (ADR 0110 §3 item 4): `true` for the shared token's session and for an allowlisted person **in admin mode**, `false` otherwise, player mode included. Every admin control in the client reads this. |
| `admin_allowed` | `true` when this person is on the allowlist and so may switch admin mode on, in either mode ([ADR 0112](decisions/0112-signed-in-home-player-mode-and-one-decks-page.md) §2 item 9). Persons only: `false` for the shared token. |
| `admin_mode` | `true` while this person has admin mode on. |
| `admin_mode_ends_at` | When admin mode lapses, in Unix milliseconds. Present only while `admin_mode` is `true`. |

The client asks once per installed session that has a `user_id`, and
shows admin UI to an admin seated at a table exactly as it does to the
token. It asks again after a 4001 close, when a hidden tab becomes
visible (for an allowlisted person), and when `admin_mode_ends_at`
passes; a switch takes its answer from `PUT /me/admin-mode`. It reads a
mode whose end time has passed as off without waiting for the answer. `/me` tells a person only about themselves: the allowlist itself
is never served.

```json
{ "role": "player", "user_id": "<uuid>", "game_id": "<uuid>", "player_id": "<uuid>",
  "discord_id": "<snowflake>", "issued_at": "…", "expires_at": "…",
  "admin": true, "admin_allowed": true, "admin_mode": true, "admin_mode_ends_at": 1759480800000 }
```

### `PUT /me/admin-mode` (ADR 0112 §2)

Switch the caller's admin mode on or off. **Allowlisted persons only**: a
session with a `user_id` whose Discord ID is on
`CMDCTRL_DISCORD_ADMIN_USER_IDS`, in either mode. See
[Who is an admin](#who-is-an-admin-adr-0110-3-adr-0112-2).

**Request**

```json
{ "on": true }
```

- `{"on": true}` switches admin mode on for 12 hours. Sent while it is
  already on, it restarts the 12 hours, which is how an admin extends it.
- `{"on": false}` switches it off. Sent while it is already off, it is a
  no-op that answers 200.

The switch is written to the database first and then takes effect on the
person's next request, from any session. The person's WebSockets whose
admin bit is now wrong are closed with **4001** `admin mode changed`, so
they reconnect with the new answer.

**Response 200**

```json
{ "admin": true, "admin_mode": true, "admin_mode_ends_at": 1759480800000 }
```

`admin` is the effective answer, as on `GET /me`. `admin_mode_ends_at`
is in Unix milliseconds and present only while admin mode is on.

**Errors**

| Status | Reason |
|---|---|
| 400 | the body is not `{"on": true}` or `{"on": false}` |
| 401 | no session, or an expired or revoked one |
| 403 | `not an admin`: anyone not on the allowlist, a guest, a reclaim ticket's session, and the shared token, which has no mode to switch |
| 404 | the user row no longer exists |
| 429 | more than one switch every 2 seconds per person, after a burst of 5 |
| 500 | the switch could not be saved. A failed switch on leaves player mode; a failed switch off is player mode in this process anyway |
| 503 | the server has no user database |

Every switch is logged at Info as `admin mode on` or `admin mode off`,
with `admin_user_id`; a lapse is logged as `admin mode lapsed`.

### `GET /me/games`

"My games" ([ADR 0051](decisions/0051-user-database.md) decision 4,
S34 sub-PR 4): every seat the caller's user holds, joined with its
game, **newest game first**. Ended and archived games are included,
as is a finished game whose table did not survive a restart; the
`games` and `seats` rows are the record.

Needs a signed-in person: an `identified` session, or a `player` or
`spectator` session with a non-nil `user_id` (a signed-in spectator
keeps their user since S55, [ADR 0110](decisions/0110-remember-me.md)
§1 item 2). A caller with no credential at all gets **401**; an
authenticated caller who is not a person gets **403** — a guest seat's
or guest spectator's session, an admin, and everyone on a deployment
with no database (there are no users).

The split matters to the client, not to the server (#1154): the SPA's
`authFetch` clears the session on **any** 401, so answering 401 to a
valid admin session logged the admin out of any page that happened to
fetch one of these routes. 403 says the true thing — you are
authenticated, you are just not a person.

**Response 200**

```json
{
  "games": [
    {
      "id": "<game uuid>",
      "name": "Friday Night Commander",
      "state": "ended",
      "seat": 1,
      "winner_seat": 1,
      "created_at": 1789820000000,
      "started_at": 1789820300000,
      "ended_at": 1789825000000,
      "archived_at": null,
      "others": [
        { "seat": 0, "name": "Bob" },
        { "seat": 2, "name": "Ghoul", "bot": true }
      ],
      "rejoin": "/me/games/<game uuid>/session"
    }
  ]
}
```

- Every time is **Unix milliseconds** (the unit the tables store), and
  a time that has not happened is `null`. `winner_seat` is `null` until
  the engine reports a winner. `outcome` (`"win"` or `"draw"`) says how
  an ended table finished, which `winner_seat` alone cannot: a draw and
  a table an admin closed are both `winner_seat: null`. It is omitted
  when unknown, for a table that has not ended, one an admin closed,
  and any game that ended before `games.outcome` existed (migration
  0007, [ADR 0057](decisions/0057-win-and-lose-by-effect.md) Decision 7).
- `winner_seats` (omitempty) is every winning seat, lowest first, of a
  game several players won at once: a Two-Headed Giant team's win, or an
  effect that names more than one winner. `outcome` is then `"win"` and
  `winner_seat` is `null` (#9022). It comes from the engine while the
  table is live and from the game's statistics record afterwards, so such
  a game with no record leaves it out and reads as just ended. Tables ›
  History says "You won" to each winner and names the winners to everyone
  else ("Cleo and Dov won"), and shows a draw as "Draw".
- `seat` is the caller's seat. `others` is every other seat in seat
  order. A seat's `name` is its user's current display name when it
  has one, so a friend who renamed themselves on Discord reads
  correctly on old games, and otherwise the name stored on the seat.
  `friend: true` marks a seat held by one of the caller's friends now
  ([ADR 0213](decisions/0213-friends-recently-played-with-and-live-presence.md)
  §9, History's **With friends**); it is absent otherwise, and the seat's
  account id is never sent.
- For a table live in this process, `state`, the times and
  `winner_seat` come from the engine, as `GET /games` reads them.
- `rejoin` is present only while the table is still open: live in this
  process and not archived. It is the path to POST for a seat session.
- `closed_reason` ([ADR 0211](decisions/0211-closing-idle-tables.md)
  owner decision 4, omitempty) is why the server closed the table for
  being idle: `idle_lobby` (a day unstarted with no activity),
  `idle_game` (two days with no move by a person) or `idle_bots` (an
  hour with only bots playing and nobody at the table). It is absent for
  an open table and for an admin's archive, and an unarchive clears it.
  It stays on the row after the closed table is unloaded. Tables ›
  History shows it as the row's result ("Closed: no moves"). A finished
  game keeps its own result there after an admin archives its table, with
  Archived as a separate mark; "finished" is `state: "ended"` with a
  `winner_seat` or an `outcome`, since an unloaded idle close also reads
  `ended`.
- No invite token appears anywhere in the response.

### Cubes: `GET`, `POST /me/cubes`; `GET`, `PUT`, `DELETE /me/cubes/{id}`

A signed-in person's saved cubes ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md)
§8, #5441; `server/internal/cubes`, `server/internal/lobby/cubes_http.go`,
migration 0039). A cube is a named list of cards a draft can deal its packs
from in place of a set's ([`POST /draft`](#post-draft) with `cube`). It is a
list: no commander, no sideboard, and every row of a pasted deck list or a
deck site's deck is a card of the cube, whatever section it sat in.

Same caller rule as `GET /me/games`: 401 with no session, 403 for a session
with no account (a guest, the admin token). Every route reads and writes
only the caller's own cubes; a cube that is not theirs is a 404, the answer
one that does not exist gets. The five routes share a bucket of 1 request a
second, burst 5, per address. With no database `GET /me/cubes` lists none
and the others are a 503.

**The check.** A cube is stored as text and checked against the catalog
every time it is read, never as a stored verdict, so a card that is built
later stops blocking the cube with no edit:

```json
{ "cards": 360, "unknown": [], "not_full": ["Some Card"], "repeated": [],
  "too_large": false, "ready": false, "max_seats": 8 }
```

- `cards` is the size of the list, copies counted.
- `not_full` names the cards the catalog does not hold as Full, `unknown`
  the names the card index does not know, and `repeated` the cards a
  singleton cube holds more than once. Each is sorted by name and names a
  card once. Any entry in any of them blocks the cube.
- Basic lands are exempt from `not_full` (the engine plays them with no
  catalog entry) and from `repeated`.
- `too_large` is true over 1,080 cards. A save refuses such a list, so it
  is only ever true if the cap is lowered later.
- `ready` is true when the list has a card, nothing blocks it and it is
  within the cap. Only a ready cube can be drafted.
- `max_seats` is the largest draft of 15-card packs the list can deal
  (`cards` / 45, at most 8), and 0 when it cannot deal two seats. Whether a
  cube is large enough is otherwise a matter of the draft being made: it
  needs `seats` x 3 packs x `pack_size` cards.

#### `GET /me/cubes`

```json
{ "cubes": [ { "id": "…", "name": "Pauper cube", "singleton": true,
               "check": { }, "updated_at": "2026-11-11T19:02:11Z" } ],
  "max_cubes": 20, "max_cards": 1080, "max_name_length": 60,
  "pack_size": 15, "min_pack_size": 9, "max_pack_size": 20, "packs_per_seat": 3 }
```

The caller's cubes by name, each with its check and without its list, and
the limits the client states.

#### `POST /me/cubes`

```json
{ "name": "Pauper cube", "text": "Lightning Bolt\n2 Llanowar Elves\n…", "singleton": true }
```

- Send `text` or `url`, not both. `text` is a pasted list in the dialect
  the deck importers read, or one card name a line (a row with no count is
  one copy), at most 256 KiB. `url` is a link the deck importers support;
  it is fetched through the deck checker's fetch, so a link its cache
  holds fetches nothing and one that must be fetched spends a token of the
  [`POST /deck-coverage`](#post-deck-coverage) fetch bucket (429 with
  `Retry-After` when it is empty) and fails with the same errors. The link
  is not stored.
- `name` is at most 60 characters and goes through the name filter (400
  `name_not_allowed`). It may be left out with a `url`: the deck's own
  name is used, cut to fit, and filtered the same way. One name once per
  person: a second is a **409** `cube_name_taken`.
- `singleton` is true when left out: one copy of each card, basic lands
  aside. False lifts the limit.

A list with cards that block is saved: the check names them, and the owner
drops them. A list with no cards is a 400, and one over 1,080 cards is a
**400** `cube_too_large`. A person keeps at most 20 cubes; one more is a
**409** `cubes_full`. **201** `{ "cube": { } }`: the cube with its `list`,
the stored text (one `N Name` row a card, with `(SET) number` where the
list named a printing), and its check.

#### `GET /me/cubes/{id}`

**200** `{ "cube": { } }`: one cube with its `list` and its check.

#### `PUT /me/cubes/{id}`

The body of the create, every field optional: a new `name`, a new list
(`text` or `url`), `singleton`, or any of them together. What is left out
stays as it was. The same refusals as the create. **200** `{ "cube": { } }`.

#### `DELETE /me/cubes/{id}`

**204**. A draft already dealt from the cube is not affected: it took its
cards when it was made.

Account deletion deletes a person's cubes (ADR 0149,
`cubes.ForgetAccount`). The client's page is `#/cubes`.

### `GET /me/drafts` and `GET /me/drafts/{id}`

A signed-in person's finished drafts ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md)
§9, #5440; `server/internal/drafthistory`, migration 0038). Same caller
rule as `GET /me/games` (401 with no session, 403 for a session with no
account). A record is written for each signed-in seat when a draft
finishes, when that person leaves it after the picks, and when the server
closes it; a guest's seat writes nothing.

`GET /me/drafts` is the list, newest first, at most 100, without cards:

```json
{ "drafts": [ {
    "id": "…", "name": "Friday draft", "set": "blb", "set_name": "Bloomburrow",
    "mode": "pick_one", "seats": 8, "best_of": 1, "seat": 2,
    "drafted_at": "2026-11-11T19:02:11Z",
    "matches": [
      { "round": 1, "opponent_kind": "person", "opponent_name": "Bea", "result": "win", "games_won": 1, "games_lost": 0 },
      { "round": 2, "opponent_kind": "bot", "result": "loss", "games_won": 0, "games_lost": 1 },
      { "round": 3, "opponent_kind": "bye", "result": "", "games_won": 0, "games_lost": 0 } ],
    "wins": 1, "losses": 1, "draws": 0 } ] }
```

`GET /me/drafts/{id}` is `{ "draft": { } }`, the same record with `picks`
(every card the person picked, in the order taken, each a draft card's
fields plus `in_deck`) and `basics` (the basic lands their deck added, by
name). **404** for a draft that is not the caller's, the same answer as one
that does not exist.

- `opponent_kind` is `person`, `guest`, `bot` or `bye`. `opponent_name` is
  present only for a `person` whose account still exists: it is that
  account's display name now. No name is stored, and no account id is ever
  sent.
- Account deletion deletes a person's records, and clears the pointer where
  someone else's record named them, so that round reads as a `person` with
  no name.

### `GET /me/stats`

The caller's own game statistics ([ADR 0165](decisions/0165-game-statistics-a-record-derived-from-every-finished-game.md)
§7): `seat_stats` joined to `seats` on the caller's `user_id`, so only
seats that person held. Same caller rule as `GET /me/games` (401 with no
credential, 403 for anyone who is not a signed-in person). A person with
no finished games gets an empty record, not an error.

**Response 200**

```json
{
  "games": 12, "wins": 4, "losses": 7, "draws": 1, "avg_place": 2.4,
  "unfinished": 1,
  "by_deck": [{ "name": "Atraxa Superfriends", "games": 8, "wins": 3, "losses": 5, "draws": 0, "avg_place": 2.1 }],
  "by_commander": [{ "name": "Atraxa, Praetors' Voice", "games": 8, "wins": 3, "losses": 5, "draws": 0, "avg_place": 2.1 }],
  "recent": [
    {
      "game_id": "<game uuid>", "name": "Friday Night Commander", "ended_at": 1789825000000,
      "result": "win", "place": 1, "turns": 9, "players": 4,
      "deck": "Atraxa Superfriends", "commanders": ["Atraxa, Praetors' Voice"]
    }
  ],
  "top_cards": [{ "name": "Sol Ring", "casts": 31 }]
}
```

`top_cards` is the caller's most-cast cards (at most 10, most casts
first, then by name) over the same counted human seats; a bot's or an
agent's seat and an unfinished table add nothing
([ADR 0179](decisions/0179-shop-links-for-real-cards.md) §7).

- A game counts when the seat's result is `win`, `loss` or `draw`; a
  table that ended with no outcome is only `unfinished`.
- `avg_place` is the mean over counted seats that have a place, and
  `null` when none do. `place` is `null` when unknown.
- `by_deck` groups by the seat's saved deck id (its name when none),
  `by_commander` by the commander names joined with ` / `. Both list the
  most-played first. `recent` is the latest 20, newest first.

`advanced` is whether advanced stats are on for the caller
([ADR 0217](decisions/0217-advanced-player-stats-per-deck-and-overall.md)
§2): their own switch, else the server's default (see `GET
/me/stats/prefs`). A failure to read the setting reads as `false`, and
the basic record above is served either way.

### `GET /me/stats/prefs` and `PUT /me/stats/prefs`

The caller's advanced-stats setting
([ADR 0217](decisions/0217-advanced-player-stats-per-deck-and-overall.md)
§2 and owner answer 1; migration 0030's `stats_prefs`). Same caller rule
as `GET /me/stats`: 401 with no credential, 403 for a guest, the admin
token or anyone else who is not a signed-in person. Guests get no stats.

**Response 200** (both routes)

```json
{ "available": true, "advanced": false, "choice": "default", "default": false }
```

- `advanced` is the answer now: `choice` when it is `on` or `off`, else
  `default`.
- `choice` is `on`, `off` or `default`. `default` means the person never
  switched it (nor did an admin for them), so it follows the server's
  default, which an admin stores with
  [`PUT /admin/stats/advanced-default`](#put-adminstatsadvanced-default-admin-only).
  With no stored default it is `gamestats.AdvancedDefault`: **off**.
- `set_by` is `self` or `admin`, present when `choice` is not `default`.
- `available` is `false` on a server with no database: everyone follows
  `gamestats.AdvancedDefault` and `PUT` answers 503.
- `share_link_at` is when the caller's share link was made (Unix ms),
  absent while they have none. The link itself is never in it: only its
  hash is stored. See [`POST /me/stats/share-link`](#post-mestatsshare-link-and-delete-mestatsshare-link).

- `share_pods` is the pod-sharing switch
  ([ADR 0220](decisions/0220-pods-groups-of-players-for-shared-stats.md)
  §7, `stats_prefs.share_pods`): `true` while the caller shares their
  stats with the members of every pod they are in. One switch for all
  pods, **off** until they turn it on; joining a pod never turns it on.

`PUT` takes `{"advanced": true|false}`, `{"share_pods": true|false}` or
both (a body with neither is a 400). `advanced` is stored as set by
`self`. It overrides an admin's switch and the default from then on, so
someone who switched it off stays off when the default flips.
`share_pods` touches only its own column: the advanced switch (and its
"follow the default") and the share link are left alone. A per-person
bucket of 1 a second, burst 5.
Nothing is computed or queued: the switch only decides what the Stats
page shows.

### `GET /me/stats/advanced`

The caller's advanced stats overview
([ADR 0217](decisions/0217-advanced-player-stats-per-deck-and-overall.md)
§3, §4 and §8, slice 5): the version-2 record of their own counted
seats, as `GET /me/stats` counts them (a win, loss or draw; never a bot
or agent seat), plus what is read from their saved deck lists.

- 401 with no credential; 403 for a guest, the admin token or anyone
  else who is not a signed-in person (guests get no stats).
- **403 while the caller's advanced stats are off**: their own switch,
  else the server's default (see `GET /me/stats/prefs`).
- 503 on a server with no database. A per-person bucket of 2 a second,
  burst 10, shared with the deck route.

**Query**

| Parameter | Values | Default |
|---|---|---|
| `makeup` | `all`; `people` (every other seat a person, guests count); `with_bots` (at least one other seat a bot and one a person); `bots` (every other seat a bot). A bot is a seat with a bot tier or an agent client. | `all` |
| `range` | `all`, `90d`, `30d`, by the game's end | `all` |

Anything else is a 400.

**Response 200** (abridged; every list is present, never `null`)

```json
{
  "makeup": "all", "range": "all",
  "coverage": { "games": 14, "v2": 14, "frames": 12, "stand_in": 1 },
  "record": { "games": 14, "wins": 5, "losses": 9, "draws": 0, "avg_place": 2.3 },
  "win_rate": { "n": 5, "of": 14, "rate": 0.357 },
  "places": [{ "players": 4, "games": 14, "places": [5, 4, 3, 2] }],
  "win_kinds": [{ "kind": "combat", "games": 3 }],
  "combo_rules": [], "out_kinds": [{ "kind": "combat", "games": 6 }],
  "turn_order": [{ "position": 1, "wins": { "n": 2, "of": 4, "rate": 0.5 }, "avg_place": 1.9 }],
  "length": { "turns": { "median": 11, "p25": 9, "p75": 13 }, "rounds": {}, "minutes": {}, "by_turns": [{ "value": 11, "games": 3 }] },
  "mulligans": { "per_game": 0.4, "rows": [{ "mulligans": "0", "wins": {} }, { "mulligans": "1", "wins": {} }, { "mulligans": "2+", "wins": {} }] },
  "commander": { "casts_per_game": 1.8, "first_cast_turn": {}, "by_turn_5": {}, "later": {}, "by_commander": [{ "name": "Atraxa, Praetors' Voice", "record": {}, "win_kinds": [] }] },
  "aggression": { "own_turns": 120, "attacks_per_turn": 1.6, "damage_per_turn": 4.1, "attack_share": 0.55,
                  "most_hit_share": 0.52, "evenness": 0.71, "spread_games": 11, "over_turns": [{ "own_turn": 1, "turns": 12, "attacks_per_turn": 0, "damage_per_turn": 0 }] },
  "mana": { "land_drops_hit": 98, "land_drops_missed": 22, "missed_by_land": [{ "land": 1, "missed": 0 }],
            "screw": {}, "flood": {}, "colour_screw": {}, "trend": [{ "screw": false, "flood": true, "colour_screw": false }],
            "land_curve": [{ "n": 1, "hit": {}, "controlled": {} }] },
  "most_cast": [{ "name": "Sol Ring", "games": 12, "casts": 12 }],
  "most_played_deck": { "deck_id": "<deck uuid>", "name": "Atraxa Superfriends", "games": 9 },
  "decks": [{ "deck_id": "<deck uuid>", "name": "Atraxa Superfriends", "record": {}, "last": ["win", "loss"] }],
  "colours": [{ "colour": "W", "games": { "n": 9, "of": 14, "rate": 0.64 } }],
  "library": { "card_index": true, "decks": 4, "cards_in_most_decks": [{ "name": "Sol Ring", "scryfall_id": "<printing uuid>", "decks": 4 }],
               "avg_mana_value": 3.1, "avg_mana_value_games": 14, "roles_available": false }
}
```

- **A rate** is `{"n", "of", "rate"}`. `rate` is `null` when `of` is
  below 3 (ADR 0217 §3's small-sample rule), so a page shows "Not enough
  games yet" with the count.
- **`coverage`** says what each kind of stat stands on: `games` every
  counted seat, `v2` the version-2 records (win kinds, turn order, the
  commander), `frames` the games whose replay was read whole (aggression,
  land drops, screw, flood, colour screw, the land curve), `stand_in` the
  games a stand-in bot played part of. A stat counts only the seats that
  have its columns.
- `places` is one row per table size, never mixed; `places[0]` is the
  games finished 1st. `turn_order` is four-seat games only.
- `win_kinds` is how the caller's own wins came (§3's order), with the
  combo rule that fired in `combo_rules`; `out_kinds` is how their seat
  left.
- `length` gives the median and quartiles of turns, rounds and minutes
  (from `games.started_at`), and `by_turns` a histogram of turns.
- `aggression`: per-turn numbers are over own turns; `attack_share` is
  creatures that attacked over creatures that could have;
  `most_hit_share` and `evenness` (0 all at one opponent, 1 even) are
  means over games of three or more seats where the caller dealt damage.
  Opponents are never named. `over_turns` runs to own turn 12, which pools
  12 and later.
- `mana`: `missed_by_land` is land numbers 1–6, 6 pooling 6 and up;
  `screw`, `flood` and `colour_screw` are §4's game thresholds; `trend` is
  the last 20 games with frames, newest first. `land_curve` is N = 1–7, 7
  pooling 7 and up (a game counts once for each N it reached): `hit` is
  N land drops by own turn N, `controlled` N lands on the battlefield by
  then (ramp included).
- `most_cast` is at most 10, by games cast in, then casts, then name.
  `scryfall_id` is a printing the card index has for the name, to draw
  its image; absent when the index does not know it.
- `decks` groups by saved deck id, or by name for a seat with none (an
  upload, or a deck since deleted), most played first; only a row with a
  `deck_id` has a deck page. `last` is its last 20 results, newest first.
- `colours` is, per colour, the games whose commanders' colour identity
  has it, out of the games whose commanders the card index knows. A
  five-colour deck counts for all five, so the shares do not add to 1.
- `library` is read from the caller's saved decks at request time, never
  from games: `cards_in_most_decks` counts decks per card, basic lands left
  out, cards in two or more decks only (at most 20); `avg_mana_value` is
  each deck's average mana value weighted by the games it played in the
  filter. `card_index` is `false` with no card index, and these are then
  empty. `roles_available` is `false` until card roles ship (ADR 0217 §7,
  slice 4).

### `GET /me/stats/decks/{deck_id}`

One saved deck's advanced stats (ADR 0217 §3–§5 and §8). Same caller
rule, setting check, 503 and bucket as `GET /me/stats/advanced`, and the
same `makeup` and `range`. `{deck_id}` must be a deck in the caller's
library: anyone else's deck, a deck that does not exist and an id that
does not parse are the same 404. A deleted deck's seats lose their deck
id, so its games group by name on the overview and have no page.

`version` picks the games:

- `current` (the default), **since last edit**: the seats whose deck hash
  (§5, `gamestats.DeckHash` over the main deck and commanders by oracle
  id) equals the saved list's. A rename or a new printing is not a new
  version.
- `all`: every seat with this deck id, version-1 records included.
- a 16-character hex hash from `versions`.

Anything else is a 400. A deck whose list resolves no card, or a server
with no card index, has no current version, and `current` reads as
`all`.

**Response 200** (abridged)

```json
{
  "deck": {
    "id": "<deck uuid>", "name": "Atraxa Superfriends", "updated_at": 1789825000000,
    "commanders": ["Atraxa, Praetors' Voice"],
    "commander_cards": [{ "name": "Atraxa, Praetors' Voice", "scryfall_id": "<printing>", "color_identity": ["W", "U", "B", "G"] }],
    "facts": {
      "hash": "1f0c9a7d2b3e4f50", "cards": 100, "unresolved": 0,
      "types": [{ "type": "land", "cards": 37 }, { "type": "creature", "cards": 21 }],
      "roles_available": true, "roles": [{ "role": "removal", "cards": 8 }, { "role": "ramp", "cards": 11 }],
      "mana_curve": [1, 9, 14, 16, 10, 6, 4, 3], "nonland": 63, "avg_mana_value": 3.2,
      "colour_share": [{ "colour": "W", "symbols": 18.5, "share": 0.27 }],
      "colour_identity": ["W", "U", "B", "G"]
    }
  },
  "version": "current", "no_games_since_edit": false,
  "versions": [{ "hash": "1f0c9a7d2b3e4f50", "current": true, "first": 1789000000000, "last": 1789825000000, "games": 6 }],
  "makeup": "all", "range": "all",
  "record": {}, "win_rate": {},
  "dead_cards": [{ "name": "Craterhoof Behemoth", "dead": { "n": 4, "of": 5, "rate": 0.8 }, "could_afford": false, "scryfall_id": "<printing>" }],
  "other_decks": { "decks": 3, "types": [{ "type": "land", "average": 36.3 }], "roles": [{ "role": "removal", "average": 7.5 }] }
}
```

- The stats fields between `makeup`/`range` and `dead_cards` are the
  overview's (`coverage` through `most_cast`), for the selected games.
  The overview's `most_played_deck`, `decks`, `colours`, `library` and
  `commander.by_commander` are not on the deck route.
- `facts` is computed from the saved list (the parse a seat takes) and
  the card index, and cached in memory by `(deck_id, updated_at)`. It
  is `null` when the list no longer parses or there is no card index.
  `cards` is the main deck and commanders (not the sideboard, companion,
  Attractions or sticker sheets); `unresolved` the copies the index does
  not know, which no other number includes. `types` counts each card under
  every type of its front face. `mana_curve` counts non-land cards at mana
  value 0–6 and 7+ (X is 0; a split card is the total of its halves; a
  modal double-faced card with a land back is a spell). `colour_share` is
  each colour's share of the coloured symbols in non-land costs: a hybrid
  counts half to each colour, a Phyrexian or `{2/W}` symbol as its colour.
- `versions` is every hash the caller has played this deck with, last
  played first, with the saved list's marked `current`. A version-1 record
  has no hash and is in no version.
- `no_games_since_edit` is `true` when `version` is `current` and no game
  at all, in any makeup or range, has the current hash: the page says so
  and offers All time.
- `dead_cards` (§3): non-land cards that sat in hand in a game and were
  never cast in it. `dead` is games dead out of games in hand; at most 24,
  most games dead first. `could_afford` is `true` when the card was
  castable on some turn in at least half of its dead games. `scryfall_id`
  names a printing with an image, for `/cards/{id}/image`; absent when the
  index does not know the card.
- `commander_cards` is the deck's commanders with a printing to draw, as
  `GET /me/decks` gives them; omitted without a card index.
- `roles_at` is when the roles file was fetched, for the credit line
  "Card roles from Scryfall Tagger, updated <date>"; absent without one.
- `facts.roles` (§7) is the copies of the deck with each role, in
  `cards.AllRoles` order, zeros included, when the server loaded
  `card-roles.json` (`roles_available`); `null` otherwise, and the page
  then shows card types alone. A card counts under every role it has. The
  roles are read at request time and cached with the facts (keyed also by
  the roles file's fetch time), never stored.
- `other_decks` is the mean count of each card type over the caller's
  other saved decks, for composition's comparison, and `null` with none.
  `roles` is the same for card roles, present when every one of those
  decks has them.

### `POST /me/stats/share-link` and `DELETE /me/stats/share-link`

The caller's stats share link
([ADR 0217](decisions/0217-advanced-player-stats-per-deck-and-overall.md)
§6, slice 6). Same caller rule as `GET /me/stats/prefs` (401 signed out,
403 for a guest or the admin token), 503 with no database, and the
setting's per-person bucket of 1 a second, burst 5. Neither needs
advanced stats to be on.

`POST` mints a token of 128 random bits in unpadded base64url (22
characters) and stores only its SHA-256 in `stats_prefs.share_link_hash`,
with the time in `share_link_at`. Any earlier link stops working: minting
again rotates it. **Response 201**, the one time the token is shown:

```json
{ "token": "q3V9…22 characters", "path": "#/stats/shared/q3V9…", "created_at": 1789825000000 }
```

`DELETE` clears both columns: the link answers 404 from then on.
**Response 204**, whether or not there was a link. Deleting the account
deletes the row, so the link stops working in the same transaction
(ADR 0149).

### `GET /stats/shared/{token}`

A shared view, behind `#/stats/shared/<token>` (ADR 0217 §6, owner answer
6). **No session**: it is a link made to be posted in Discord. Limited
per address, 1 a second with a burst of 10. `makeup` and `range` are
`GET /me/stats/advanced`'s (a bad value is a 400), so the viewer can
change the filters. An unknown, rotated-out, revoked or malformed token,
an account that is gone, and a server with no database are all one
**404**. `Cache-Control: no-store` and `X-Robots-Tag: noindex`.

**Response 200**

```json
{
  "display_name": "Bea",
  "advanced": true,
  "basic": { "games": 14, "wins": 5, "losses": 9, "draws": 0, "avg_place": 2.2, "unfinished": 0,
             "by_deck": [], "by_commander": [], "top_cards": [] },
  "overview": { "makeup": "all", "range": "all" }
}
```

- `display_name` is the owner's. `basic` is `GET /me/stats`'s record
  **without `recent`**, which names tables and carries game ids.
- `overview` is `GET /me/stats/advanced`'s body while the owner's advanced
  stats are on, else `null` (`advanced` says which). Its `deck_id`s stay,
  because the shared deck pages (below) are reached by them; an id opens
  nothing without the token, since every read checks the owner.
- It never names another player or seat, a table, a game or a replay.
  The owner's own deck names, commanders and cards are in it, which shows
  much of their decklists; the share dialog says so.

### `GET /stats/shared/{token}/decks/{deck_id}`

One of the owner's deck pages in a shared view, behind
`#/stats/shared/<token>/deck/<deck_id>` (ADR 0217 §6 and §8). The same
limits, `makeup`, `range` and `version` as `GET /me/stats/decks/{deck_id}`,
and **the same body** plus the owner's `display_name`. It is a **404**,
the one answer of the shared view, for a dead link, a deck that is not
the owner's, and an owner whose advanced stats are off. A bad `makeup`,
`range` or `version` is a 400. It never names another player or seat.

### `GET /me/games/{id}/cards`

The commanders and the cards the caller's **opponents** cast in a game
that has ended, from `seat_card_stats`
([ADR 0165](decisions/0165-game-statistics-a-record-derived-from-every-finished-game.md),
[ADR 0179](decisions/0179-shop-links-for-real-cards.md) §7), for the
optional shop links in History. Same caller rule as `GET /me/games`
(401 with no credential, 403 for anyone who is not a signed-in person,
and 403 when the person held no seat at that game). **409 while the
game has not ended**: nothing is ever returned during play. The
caller's own seat is left out and no opponent is named.

```json
{
  "ready": true,
  "opponents": [
    { "commanders": ["Atraxa, Praetors' Voice"], "cards": [{ "name": "Sol Ring", "casts": 2 }] }
  ]
}
```

`ready` is false (and `opponents` empty) while the game's record is not
written yet, or on a server that keeps none.

### `POST /me/games/{id}/session`

Seat reclaim by user ([ADR 0051](decisions/0051-user-database.md)
decision 3). A signed-in person gets a fresh `player` session for
**their own** seat at a live table, without the invite link and
without an admin-minted ticket. `seats.user_id` is the proof, and only
a Discord sign-in writes it. The ticket route
([`POST /games/{id}/reclaim`](#post-gamesidreclaim)) stays the backstop
for guests, who have no identity to prove.

Same caller rule as `GET /me/games`. No body.

**Response 200**: the `sessionResponse` shape `/join` returns, cookie
included. The principal is bound to the seat's `(game_id, player_id)`
and carries the caller's `user_id` and the seat's Discord identity.
It expires with the caller's session, not 12 hours from now
([ADR 0110](decisions/0110-remember-me.md) §1). Both invite tokens are
stripped from the embedded `game`.

**Errors**

| Status | Reason |
|---|---|
| 401 | no session at all |
| 403 | authenticated but not a signed-in person (see `GET /me/games`) |
| 403 | the caller holds no seat at this table |
| 404 | the table is not live in this process |
| 409 | the table has been archived |

---

### `POST /me/session` (ADR 0110 §1 items 5 and 6, S55)

Renewal on use, and the reinstall of a saved identity
([ADR 0110](decisions/0110-remember-me.md), owner answer 1). It sets the
session cookie to the caller's own credential and returns that session.
When the session is **more than half spent** (more than half of the time
from its `issued_at` to its `expires_at` has passed), the server first
re-issues it for a fresh `CMDCTRL_IDENTITY_TTL`, and the cookie and the
response carry the new token.

**Caller:** a signed-in person: an `identified`, `player` or `spectator`
session with a `user_id`, the same rule as `GET /me/games`. Only those
sessions can be revoked, so nothing else is renewed or reinstalled.

**Credential:** the session cookie, else `Authorization: Bearer`. A
`?token=` query parameter is **never** read here, unlike every other
route. This route sets the cookie from the credential it reads, and a
cross-site form can put a token in a URL but cannot set a header (and
`SameSite=Lax` keeps the cookie off a cross-site POST), so the query
fallback would let another site plant its own session in this one. The
client's reinstall sends the saved token as a bearer once the session
that replaced it has expired, when the browser has already dropped that
cookie.

No body.

**Response 200**: the `sessionResponse` shape (`token`, `expires_at`,
`principal`, `player_id`), with no embedded `game`, and a `Set-Cookie` for
`token`.

- **A removed seat or spectator** (#8859): a session every other route
  refuses with `removed from table`. The answer is a new `identified`
  session for the same person, with no game and no seat, that expires when
  the old one would have. It is never renewed on the way.
- **Not yet half spent:** the same token and expiry the caller sent. This
  is the reinstall.
- **Renewed:** a new token for the **same principal**. Its role, `user_id`,
  `game_id`, `player_id`, `name` and `discord_*` fields are unchanged, so a
  seat session is still that seat and a spectator session still watches
  that table. Only `issued_at` and `expires_at` are new, and the new
  session lasts the full `CMDCTRL_IDENTITY_TTL`. The old token is **not**
  revoked: another tab may still hold it, and it runs out at its own
  expiry.

**The sign-up gate** ([ADR 0156](decisions/0156-a-front-door-site-shell-front-page-and-a-discord-gate.md)
§1 item 5). With the gate on, a half-spent session is re-checked before
it is re-issued: the stored refresh token (`identities.refresh_token`)
is exchanged with Discord for an access token, the rotated refresh token
is stored in its place, and the person's member record in the community
server is read again. An allowlisted admin
(`CMDCTRL_DISCORD_ADMIN_USER_IDS`) is exempt and asks nothing.

- **Admitted:** renewed as above, and the answer recorded on the account.
- **Refused** (left the server, or no longer holds the admitting role):
  **401**, not renewed, and the person's `sessions_invalid_before` moves
  to now, so every session they hold ends and their sockets close, as
  with an admin's revoke. The answer is recorded on the account.
- **No refresh token** (none was stored because `CMDCTRL_IDENTITY_KEY`
  was unset, or Discord rejects it): **200** with the same token, not
  renewed. The session runs to its expiry and the next sign-in is the
  check.
- **Discord did not answer** (a 5xx, a timeout, a 429 after one retry):
  renewed anyway, and logged at WARN. Nothing is recorded.

Below half-life the route asks Discord nothing, gate or no gate.

Renewal is how a signed-in session outlives its first 30 days. Revocation
is still the way to end one: a token issued before
`users.sessions_invalid_before` fails before the handler runs, and a
revocation that lands while a renewal is being minted refuses the
renewal rather than handing out a token the revocation missed.

**Rate limit:** a per-person bucket, one call every 6 seconds with a
burst of 10. The client calls the route at page load, at a session's
half-life, an hour after a renewal that renewed nothing or failed, and
when it reinstalls a saved identity.

**Errors**

| Status | Reason |
|---|---|
| 401 | no credential (a `?token=` alone counts as none), or one that is invalid, expired or revoked, including a revocation during the renewal; or the sign-up gate's re-check refused the person, which revokes every session they hold |
| 403 | authenticated but not a signed-in person: the admin token, a guest seat or spectator, a reclaim ticket's session, or any session on a server with no database |
| 429 | the per-person bucket is spent |

**The client** (`client/src/lib/session.ts`):

- **Renewal.** A session with a `user_id` that is past half its life is
  renewed at page load and when a timer armed for its half-life fires.
  A failed renewal is quiet. There is no notice and no sign-out, the
  session lasts until it expires, and the client asks again an hour
  later.
- **The saved identity.** Installing a session with no `user_id` (the
  admin token, a reclaim ticket for someone else's seat) over a live
  signed-in session first copies that session to
  `localStorage["cmdctrl.identity"]`, which only this origin can read.
  When the session on top ends (its expiry timer, or a 401 for it), the
  client sends the saved token to this route as its bearer and installs
  the answer, so the person is still signed in rather than sent to
  `#/login`. A refused reinstall drops the saved copy and goes to
  `#/login` as before. Leaving a practice table whose replaced session
  has run out restores the saved identity through
  [`POST /games/{id}/practice/leave`](#post-gamesidpracticeleave-adr-0076-s54)'s
  `restore_token`. Signing out, signing out everywhere, and installing
  any session with a user clear the saved copy.
- **The cookie.** Both calls set the cookie when their answer arrives,
  so a request that mints a session (a join, a reclaim, a sign-out)
  waits for one in flight rather than race it. An answer for a
  different principal than the one sent (the cookie, read first, held
  another tab's seat) is not adopted.

---

### `GET /me/tablemates` (ADR 0051 decision 8, S34 sub-PR 6)

The people the caller has shared a table with, **most recently shared
table first** — the list the invite picker offers, and the **Played
with** list in the header's drawer ([ADR 0213](decisions/0213-friends-recently-played-with-and-live-presence.md)
§1, slice 2). Decision 8's whole design: a self-join of `seats`, not a
`friendships` table. Nothing is stored for it.

Same caller rule as `GET /me/games` and `GET /me/decks`: a signed-in
person — an `identified` session, or a `player` or `spectator` session
with a non-nil `user_id`. No credential is **401**; every other caller is
**403**, including a guest's seat session, an admin (a credential, not
a person) and everyone on a deployment with no database.

Excluded, always: the caller themselves, any seat with no user — a
guest, a bot, an agent seat or a Discord seat still waiting on its
`users` row — and a deleted account (its seats stay, as "Deleted
player", but there is no one left to invite; the query leaves the
tombstone out). A table counts if both people sat at it, including a
lobby that never started; a practice table has no `seats` rows, so it
never does. The list is capped at the **50 most recent people**.

**Response 200**

```json
{
  "tablemates": [
    {
      "user_id": "<uuid>",
      "display_name": "Bob",
      "avatar_url": "/avatars/<snowflake>/<hash>.png",
      "last_played_at": 1789820000000,
      "games_together": 3,
      "last_table": "FNM"
    }
  ]
}
```

- `user_id` is **our** id. A Discord snowflake is never an identifier
  here: `POST /games/{id}/invites/dm` takes this id and resolves the
  Discord account server-side.
- `display_name` is the tablemate's *current* name, so a friend who
  renamed themselves on Discord reads correctly on old games too.
- `avatar_url` is the same-origin path the client already loads every
  seat's avatar from, and is absent for an account with no avatar.
- `last_played_at` is Unix milliseconds (the unit the tables store, as
  `GET /me/games` uses): when the most recent shared table was
  **created**. Deliberately `created_at` rather than `started_at` or
  `ended_at` — those are null on a table that never started, and a
  lobby you both sat in yesterday is a better suggestion than a game
  you finished a year ago.
- `games_together` is how many tables the two of you have shared (at
  least 1).
- `last_table` is the name of the most recent one — the table
  `last_played_at` dates, and one that is already in both people's
  History.

The cap is on this list only. `POST /games/{id}/invites/dm` checks the
whole relation, so someone beyond the 50 is still a tablemate for that
route.

**Friends and blocks** (ADR 0213 slice 3). Anyone with a personal block
between them and the caller, in either direction, is left out, before
the cap, so a blocked person takes none of the 50 places. Two more
fields, each absent when it does not apply:

- `friend`: `true` when the two of you are friends.
- `request`: a pending friend request between you, `"incoming"` (they
  asked you and you have not chosen Ignore) or `"outgoing"` (you asked
  them).

## Friends and blocks (ADR 0213 slice 3)

Friends are mutual and by request ([ADR 0213](decisions/0213-friends-recently-played-with-and-live-presence.md)
§2); a personal block is one person's, against one other (§3). Stored in
migration 0032's `friendships`, `friend_requests`, `user_blocks` and
`social_prefs` (`server/internal/social`), and deleted on both sides
with the account.

Every route has the `/me/*` caller rule: a signed-in person. No
credential is **401**; a guest's seat session and the admin token are
**403**. With no database every route is **503** (`friends are not
available on this server`). Ids are **our** user ids, never Discord
snowflakes. Times are Unix milliseconds.

The reads are not rate-limited, like `GET /me/tablemates`. Every write
shares one per-person bucket of one call a second with a burst of 10. A
new request also counts against **10 an hour** per sender, held in
memory (`social.RequestsPerHour`); answering, cancelling, a request
already pending and a request that makes two people friends do not.

### `GET /me/friends`

`GET /me/friends?visible=1|0` (slice 4) is also the caller's heartbeat.

```json
{
  "friends":  [{ "user_id": "<uuid>", "display_name": "Bob", "avatar_url": "/avatars/…", "since": 1789820000000,
                 "presence": { "state": "in_game", "table": { "name": "FNM", "state": "lobby", "seated": 2, "seats": 4 }, "join": true } }],
  "incoming": [{ "user_id": "<uuid>", "display_name": "Cara", "since": 1789820000000 }],
  "outgoing": [{ "user_id": "<uuid>", "display_name": "Dev", "since": 1789820000000 }],
  "played_with": [{ "user_id": "<uuid>", "display_name": "Eve", "last_played_at": 1789820000000,
                    "games_together": 3, "last_table": "FNM", "presence": { "state": "on_site" } }],
  "online": 1,
  "max_friends": 200,
  "max_outgoing": 20,
  "invites": [{ "game_id": "<uuid>", "kind": "seat", "from": { "user_id": "<uuid>", "display_name": "Bob", "since": 1789820000000 },
                "table": { "name": "FNM", "state": "lobby", "seated": 2, "seats": 4 }, "since": 1789820000000, "expires": 1789821800000 }],
  "asks": [{ "user_id": "<uuid>", "display_name": "Cara", "kind": "watch",
             "table": { "name": "FNM", "state": "lobby", "seated": 2, "seats": 4 }, "since": 1789820000000 }],
  "scheduled_invites": [{ "schedule_id": "<uuid>", "name": "Friday pod", "starts_at": 1793998800000,
                          "host_zone": "America/New_York", "players": 4,
                          "from": { "user_id": "<uuid>", "display_name": "Bob", "since": 0 } }]
}
```

- `friends`, in name order; `since` is when you became friends.
- `incoming`, newest first: requests waiting on you. A request you chose
  Ignore on is not here.
- `outgoing`, newest first: requests you sent that are still pending,
  **including** one its receiver ignored (the sender is not told).
- A request lasts **30 days** (`social.RequestTTL`), then it is deleted.
- A deleted account is never listed.

- `played_with` is [`GET /me/tablemates`](#get-metablemates-adr-0051-decision-8-s34-sub-pr-6)'s list,
  so the poll is one call.
- `online` counts the friends who are not `offline`: the header's count.
- `invites` (slice 5), newest first: the in-app invites you hold, `kind`
  `seat` or `watch`. One whose table has started, filled (for a seat) or
  gone, or from someone with a block between you, is left off.
- `asks` (slice 5), newest first: friends asking to join (`seat`) or
  watch (`watch`) you at the table you sit at. Both are always present,
  `[]` when empty. See [In-app invites and asks](#in-app-invites-and-asks-adr-0213-slice-5).
- `scheduled_invites` (ADR 0215 slice 9), by start: the seats friends
  saved for you on scheduled tables still waiting for their doors, always
  present. Take one with `PUT /scheduled/{id}/rsvp`, decline it with
  `DELETE /scheduled/{id}/rsvp`. See
  [Seats saved for friends](#seats-saved-for-friends-slice-9).

#### Presence (slice 4)

[ADR 0213](decisions/0213-friends-recently-played-with-and-live-presence.md)
§4 to §6, `lobby/presence.go`. Nothing is stored.

- **The heartbeat.** `?visible=1` (or `true`) records, in memory only
  (`internal/presence`), that the caller's tab polled while visible;
  `?visible=0` (or `false`) while hidden. Without `visible` nothing is
  recorded; any other value is **400**. The client polls every 20 s while
  visible, at once on focus, and every 2 minutes while hidden. A visible
  beat counts for 60 s (`presence.VisibleFor`), a hidden one for
  3 minutes (`presence.HiddenFor`). Account deletion drops them.
- **`presence.state`**, the first that applies:
  `in_game` (a visible seat socket of the person's own at a lobby or
  active table), `away` (seat sockets there, every one hidden),
  `watching` (a spectator socket), `practice` (a seat at a practice
  table; no table is named), `on_site` (a visible beat within 60 s, or
  any other live socket), `idle` (a hidden beat within 3 minutes),
  `offline`. An admin's socket, at a seat or watching, counts as
  `on_site`. A seat a stand-in bot plays is not the person there.
- **`presence.table`** (`in_game`, `away` and `watching`): `name`,
  `state` (`lobby` or `active`), `turn` (a game in play, from turn 1),
  `seated` and `seats`. Nothing else about the table, and never the deck,
  the voice room or who else is watching.
- **`presence.join`**: the table is in the lobby, posted to #lfg, with an
  empty seat and its link held (see below); or, for a friend, the table's
  host turned on `friends_join` and it has an empty seat (slice 5).
- **`presence.watch`**, **`presence.ask_join`** and **`presence.ask_watch`**
  (slice 5, friends only, `in_game` and `away` only): the host turned on
  `friends_watch`; or neither `join` nor `watch` opens it, so the friend
  may ask (a lobby table with an empty seat for `ask_join`, a lobby or
  active table for `ask_watch`). Never for a practice table.
- **Who sees it** is the person's setting `presence` on
  [`/me/social`](#get-mesocial-and-put-mesocial): `friends` (the default),
  `played_with` or `nobody`. A friend who may not see it reads
  `offline`. A `played_with` entry carries `presence` only when that
  person chose `played_with`. There is no reciprocity rule. A block,
  either way, keeps each person off the other's lists, so off their
  presence too.
- **Sources.** The hub's live sockets (copied at most once a second and
  shared), the lobby's tables, then the heartbeats, one lock at a time.

### `POST /me/friends/{user_id}/join`

Join from a friend's presence (§8, slice 4). **200**
`{"game_id": "<uuid>", "invite_token": "<token>"}`: the invite of the
table that person is at, which is already public in the #lfg post; the
client opens `#/games/{game_id}/join?t=…`, and the join itself applies
every usual rule (a host's personal block, a full table). Re-checked
here: you may see their presence, they are seated at a lobby table
posted to #lfg (`lfg_status` `posted`) with an empty seat, and this
process holds the link. Slice 5: where the table is not posted but its
host turned on `friends_join` and you are that person's friend, the
answer is **200** `{"game_id": "<uuid>", "via": "friend"}` and a seat
grant from them; the client then calls `POST /games/{id}/join` with
`"via": "friend"`. Anything else is **409** `that table can't be
joined from here`, the same words for a hidden presence, a block and a
table that filled. Shares the writes' bucket.

### In-app invites and asks (ADR 0213 slice 5)

[ADR 0213](decisions/0213-friends-recently-played-with-and-live-presence.md)
§8, `lobby/friend_invites.go` and `lobby/friend_grants.go`. A **grant** is
an in-app invite: "this person may take a seat at (or watch) this table",
from the person who sent it. It is the credential `POST /games/{id}/join`
and `POST /games/{id}/spectate` take with `"via": "friend"` in place of an
invite token, so it needs no invite plaintext and works on a table
restored after a restart. Grants and asks are held **in memory only**: a
grant lasts **30 minutes** (`lobby.GrantTTL`), and a seat grant ends early
when the table starts or fills; an ask lasts **10 minutes**
(`lobby.AskTTL`). A restart forgets them. Account deletion drops every one
that names the person; a block, or unfriending, drops the ones between the
two. One person may have 40 invites and 10 asks out at once; past that is
**429**. Never for a practice table. Every route needs a signed-in person
and the database (**503** without it) and shares the social writes'
bucket.

- **`POST /games/{id}/invites/friend`** `{"user_id": "<uuid>", "kind":
  "seat"|"watch"}` (`kind` defaults to `seat`). Who may send: someone
  seated at the table, or its creator (the DM invite's rule), as a
  signed-in person. Who may receive: a friend or someone you have played
  with, no block either way. **200** `{"sent": true, "user_id",
  "display_name", "kind"}`. Refusals: **403** not seated (or you blocked
  them: the words say so), **404** a stranger, someone who blocked you or
  nobody (one answer), **409** a seat invite to a table not in the lobby,
  full, or where they already sit, or a watch invite to a table that has
  ended. A repeat renews the 30 minutes.
- **`POST /games/{id}/join`** `{"via": "friend"}`: takes the seat grant you
  hold there. No grant (or one that ran out) is the **401** a wrong
  invite gets; every other join rule applies. The grant is used up.
- **`POST /games/{id}/spectate`** `{"via": "friend"}`: the same, for a
  watch grant.
- **`DELETE /me/friends/invites/{game_id}`**: Dismiss. **204**, and
  whoever invited you is not told.
- **`POST /me/friends/{user_id}/ask`** `{"kind": "seat"|"watch"}`: ask a
  friend at a table to let you join or watch, where their presence offers
  `ask_join` or `ask_watch`. **200** `{"outcome": "sent"|"pending"}`
  (`pending`: the same ask was already waiting). Anything else is **409**
  `you can't ask that from here`.
- **`POST /me/friends/asks/{user_id}/accept`**: answer an ask with an
  in-app invite (a seat, or watching) to the table you sit at. **200**
  like the invite route; **404** no such ask, **409** you no longer sit
  there or the table cannot take it.
- **`POST /me/friends/asks/{user_id}/ignore`**: **204**, silently.
- **`POST /me/friends/{user_id}/watch`**: where the friend's table has
  `friends_watch` on, a watch grant from them and **200** `{"game_id",
  "via": "friend"}` to spectate with. Anything else is **409**.
- **`PUT /games/{id}/friends`** `{"join": bool, "watch": bool}` (either or
  both): the host's "Friends of the players can join" and "can watch",
  both off by default. Host or admin (**403** otherwise); a practice
  table, or turning one on at an ended or archived table, is **409**.
  Answers the table's meta, which carries `friends_join` and
  `friends_watch` when on. Stored on `games` (migration 0046).

With the fourth notification switch on (`friends`, below), a friend
request, an in-app invite and an ask also send the person a Discord DM,
once they have been away from the site for the 30-second grace.

### `POST /me/friends/requests`

Ask someone to be your friend. The body names them one of two ways:

```json
{ "user_id": "<uuid from GET /me/tablemates>" }
{ "game_id": "<uuid>", "player_id": "<uuid>" }
```

The second is a seat at a table **you sit at**: the lobby view carries no
account ids, so the server resolves the seat, and its answer does not
echo the account id. A seat with no account (a guest, a bot, an agent) is
**422**; a table you do not sit at is **403**.

Who you can ask: someone you have **played with** (the whole tablemate
relation, not the capped list). There is no search by name and a request
carries no text.

**Response 200**

```json
{ "outcome": "sent", "user_id": "<uuid>", "display_name": "Bob" }
```

| `outcome` | Meaning |
|---|---|
| `sent` | a new request is pending |
| `pending` | one already was; nothing changed |
| `friends` | they had asked you, so you are friends now |
| `already_friends` | you were friends already |

**Errors**

| Status | Reason |
|---|---|
| 400 | neither or both ways of naming someone, a bad id, or yourself |
| 403 | they blocked you, or they take requests from nobody (the same words for both: `can't send a friend request to that person`); or you blocked them (`you blocked this person…`); or a seat at a table you do not sit at |
| 404 | not someone you have played with (the same words for an id that names nobody); or no such table or seat |
| 409 | your friends list is full (200), the other person's is (when their request would make you friends), or you have 20 requests pending |
| 422 | the seat has no account |
| 429 | 10 new requests in the last hour, or the write bucket |

### `POST /me/friends/requests/{user_id}/accept` and `/ignore`

Answer the request **from** `{user_id}`. Accept makes you friends
(**200**, `{"outcome": "friends", …}`), or **409** when either list is
full. Ignore takes it off your list silently (**204**); the sender still
sees it pending until it expires, and asking them back still makes you
friends. A request that does not exist, has expired or was cancelled is
**404**.

### `DELETE /me/friends/requests/{user_id}`

Cancel your own request **to** `{user_id}`: **204**, or **404** with none
pending.

### `DELETE /me/friends/{user_id}`

End a friendship, from either side, silently: **204**, whether or not you
were friends.

### `GET /me/blocks`, `GET`, `PUT` and `DELETE /me/blocks/{user_id}`

`GET /me/blocks` lists the people you blocked, newest first, in the
`FriendEntry` shape (`since` is when). `GET /me/blocks/{user_id}` is
`{"blocked": true|false}`: whether **you** blocked them, never whether
they blocked you.

`PUT /me/blocks/{user_id}` blocks someone with an account (**404**
otherwise; **400** for yourself) and answers `{"blocked": true}`. In the
same transaction it ends any friendship and every request between the
two, in either direction. From then on, both ways:

- each is left out of the other's `GET /me/tablemates`;
- friend requests are refused;
- `POST /games/{id}/invites/dm` is refused;
- a person you block cannot take a seat at a table **you host**: the
  join, the join by code and the invite preview answer as a wrong
  invite does (see [`POST /games/{id}/join`](#post-gamesidjoin)). It
  checks whoever hosts when the person tries, leaves anyone already
  seated in their seat, and does not stop them watching. Your block does
  not keep you out of a table somebody else hosts.

Nobody is told, and nothing reaches #mod-log (ADR 0213 §3).
`DELETE /me/blocks/{user_id}` unblocks (**204**). It brings back nothing
the block ended.

Pods ([ADR 0220](decisions/0220-pods-groups-of-players-for-shared-stats.md)
§6) read the same table through `social.Store.Blocked`,
`BlockedWith` and `BlockedWithAny`.

### `GET /me/social` and `PUT /me/social`

```json
{ "presence": "friends", "requests": "played_with", "discord_status": false }
```

- `requests`, "Who can send me friend requests": `played_with`
  (default) or `nobody`.
- `presence`, "Who can see what I'm doing on CMD & CTRL": `friends`
  (default), `played_with` or `nobody`. Stored now; slice 4's presence
  reads it.
- `discord_status` (slice 6), "Show my Discord status": `false` (default)
  or `true`. Turning it on where the server does not read Discord presence
  (`CMDCTRL_DISCORD_PRESENCE` unset) is **409**.

`PUT` takes any of them; one left out keeps its value. A value that is
not one of these, or a body naming none, is **400**.

### Friend link and `/c2-friend` (ADR 0213 slice 7)

[ADR 0213](decisions/0213-friends-recently-played-with-and-live-presence.md)
§2 and owner decision 11a, `lobby/friend_link.go`. Two ways to send a
friend request to someone you have **not** shared a table with. Each is a
request like any other: a block either way, the other person's
`requests: nobody` and the sender's limits all still apply, and the other
person still chooses whether to accept. Needs the database (**503**
without).

- **`GET /me/friends/link`**: **200** `{"link": true|false, "created_at"}`.
  Never the token.
- **`POST /me/friends/link`**: make a link, replacing any other (the old
  one stops working at once). **200** `{"link": true, "created_at",
  "token", "path": "/#/friends/add/<token>"}`. The token is in this
  answer only; the server keeps its SHA-256 (`friend_codes`, migration
  0048).
- **`DELETE /me/friends/link`**: turn it off. **204**.
- **`GET /friends/add/{token}`** (signed in): **200** `{"user_id",
  "display_name", "avatar_url", "state": "none"|"outgoing"|"incoming"|"friend"}`.
- **`POST /friends/add/{token}`** (signed in): a friend request to the
  link's owner, answered like `POST /me/friends/requests`.
- Both `/friends/add` routes: an unknown, replaced or turned-off link, a
  deleted owner, and an owner with a block either way are one **404**;
  your own link is **400**.
- **`POST /admin/discord-friend-requests`** (admin; the bot's `/c2-friend
  @user`): `{"from_discord_id", "to_discord_id"}`. **200**
  `{"outcome", "display_name", "reason"}`, where `outcome` is a request's
  (`sent`, `pending`, `friends`, `already_friends`), or `no_account_from`,
  `no_account_to`, `self`, or `refused` with the reason in words. A
  malformed id is **400**.

### Discord status (ADR 0213 slice 6)

[ADR 0213](decisions/0213-friends-recently-played-with-and-live-presence.md)
§7, `lobby/discord_presence.go`, `presence/discord.go`, the bot's
`bot/presence.go`. **Off unless `CMDCTRL_DISCORD_PRESENCE=1`** (server
and bot) and there is a database; `GET /community` then says
`"discord_presence": true` and the client offers the switch on
`#/friends`.

- **`presence.discord`** on `GET /me/friends`: `{"status": "online"|"idle"|"dnd",
  "playing": "Balatro"}`, a second line beside any C2 state, for a person
  who turned `discord_status` on, whose presence the caller may see (§5's
  setting, blocks included), and whose forwarded status is not
  `offline`. `playing` is a Playing activity's name only, at most 64
  characters. The header's `online` count stays C2's.
- **`GET /admin/discord-presence/subjects`** (admin; the bot): **200**
  `{"discord_ids": ["…"]}`, the Discord ids of accounts with
  `discord_status` on. **503** while off.
- **`POST /admin/discord-presence`** (admin; the bot): `{"full": bool,
  "presences": [{"discord_id", "status", "playing"}]}`, at most 5,000.
  `full` is the whole set and drops every member it does not name.
  Entries for an id that has not opted in, or with a status other than
  `online`, `idle`, `dnd` or `offline`, are dropped. **200**
  `{"stored": n}`. **503** while off.
- **Kept** in memory only, by Discord id, for at most 15 minutes without a
  refresh (`presence.DiscordFor`); never written down, never logged by
  person, never in a metric. Account deletion drops it.

### `GET /me/setup` (ADR 0110 §5)

The caller's last table setup, for the create form's "Use my last setup".
Signed-in only: a guest and the admin token get 403 (never 401, #1154).

```json
{
  "setup": {
    "settings": { "undo_limit": 3, "undo_scope": "own", "starting_life": 40,
                  "commander_damage": 21, "bot_pace": "normal", "allow_spawn": false },
    "bots": [ { "tier": "heuristic", "deck_id": "raid-and-ransack", "name": "Bot 1" } ],
    "tablemates": [ "<user uuid>" ]
  },
  "game_id": "<the table it came from>",
  "updated_at": 1790000000000
}
```

`setup` is `null` (and the other fields absent) when the caller has none yet.
The body is written by the server when a table starts (see
[`POST /games/{id}/start`](#post-gamesidstart)), never by a client. A setup
lists the user IDs of the caller's own tablemates, the same class of data
`GET /me/tablemates` already returns to the same caller; the create flow
offers those people first, marked "at your last table".

### `GET /me/last-deck` (ADR 0110 §5)

The deck the caller last seated, for the deck panel to **preselect**. It is
never seated automatically: a seated deck is visible to the table.

```json
{ "last_deck": { "kind": "library", "id": "<deck uuid>" } }
```

`kind` is `library` (a `GET /me/decks` row) or `prebuilt` (a `GET /decks` ID).
`last_deck` is `null` when none is recorded. It is written whenever a signed-in
person seats a deck at their own seat: a library deck, an upload saved to the
library, or a pre-built deck. An admin installing somebody else's deck records
nothing. A deck that has since gone is simply not preselected. Signed-in only
(403 otherwise). A guest's last pre-built deck is kept in the browser instead
(`localStorage["cmdctrl.lastDeck"]`), and a guest's last typed name in
`localStorage["cmdctrl.guestName"]` (owner answer 8: a signed-in seat keeps its
Discord name and is never asked).

### `GET /me/decks` (ADR 0051 decision 7, S34 sub-PR 5)

The caller's deck library — see "The deck library" under
`POST /games/{id}/decks` above for how a row gets there and the update
rule. Newest updated first.

Same caller rule as `GET /me/games`. No credential is **401**; every
caller that is not a signed-in person is **403** — a guest's `player`
session, an admin session, or an `identified` session on a deployment
with no database. Before S55 this was a 401, which the client reads as
an expired session and signs the browser out
([ADR 0110](decisions/0110-remember-me.md) §1 item 7, #1154). There is
nothing partial to show: a `user_id`-less principal owns no decks by
construction.

**Response 200**

```json
{
  "decks": [
    {
      "id": "<uuid>",
      "name": "Atraxa Superfriends",
      "commanders": ["Atraxa, Praetors' Voice"],
      "card_count": 100,
      "updated_at": "2026-09-19T08:00:00Z",
      "source_url": "https://moxfield.com/decks/abc",
      "coverage": {
        "counts": { "manual": 3, "unreviewed": 5, "caveats": 4, "automated": 40, "no_effect": 38 },
        "unknown": 0,
        "as_printed": 78,
        "resolved": 90
      },
      "commander_cards": [
        { "name": "Atraxa, Praetors' Voice", "scryfall_id": "<uuid>", "color_identity": ["W", "U", "B", "G"] }
      ],
      "color_identity": ["W", "U", "B", "G"]
    }
  ]
}
```

`source_text` and `source_format` are not included here — this is the
picker's list, not the re-seat payload; seating reads them server-side
via `POST /games/{id}/decks/{deck_id}`. `source_url` is absent for a
pasted deck.

**`coverage` is computed on read, never stored** (ADR 0110 section 6).
`counts` are [ADR 0095](decisions/0095-deck-coverage-and-deck-requests.md)'s
five buckets by distinct card. `as_printed` is `automated` plus
`no_effect`, `resolved` is every distinct card bucketed. Since #2220
the same block carries the copies form: `copies` (the buckets summed
over each card's copies), `unknown_copies`, `as_printed_copies`
(`automated` plus `no_effect` copies) and `deck_size` (every copy,
unresolved ones included). The page says "N of M cards play as
printed" from `as_printed_copies` and `deck_size`. The list builds the catalogue verdicts
once per request and reuses them for every deck. `coverage` is absent
when the server has no card index or a stored list no longer parses.
**`commander_cards` and `color_identity`** ([ADR 0158](decisions/0158-signed-in-pages-tables-with-history-decks-and-the-catalog.md) §2)
are what the Decks page's grid draws: one entry per name in
`commanders`, in the same order, resolved against the card index by
name. `scryfall_id` is a printing with an image, for
`/cards/{id}/image?size=art_crop`; it is absent when the name did not
resolve or no printing has an image, and the page then draws a plain
band. A commander's `color_identity` is `[]` when it is colourless and
`null` when its name did not resolve. `color_identity` on the deck is the union of its commanders'
identities in WUBRG order, absent when that is empty (colourless, or
nothing resolved). Both are absent with no card index. `PATCH`'s answer
does not carry them.
These reads, and the four routes below, share a per-client bucket of 1
request per second with a burst of 5 (429 past it).

### `POST /me/decks` (ADR 0112 §3 item 4)

Save a checked deck to the caller's library, from the decks page. A
check writes nothing; saving is always this explicit call, and it never
files a request (`POST /deck-requests` is its own button with its own
limit).

**Request**

```json
{ "url": "https://archidekt.com/decks/424242", "name": "Weekend deck" }
{ "text": "1 Atraxa, Praetors' Voice *CMDR*\n1 Sol Ring\n..." }
```

Exactly one of `url` and `text` (400 for neither or both); `name` is
optional.

- **A pasted list** is read the way `POST /deck-coverage` reads one and
  saved as pasted (`source_format: "text"`, no `source_url`).
- **A link** is saved as the list the server fetched, rendered as plain
  text, with the canonical link in `source_url`: the same row an import
  at a table writes. Seating it or requesting its cards later re-reads
  the stored list and never calls the network. The deck check's
  ten-minute cache keeps the fetched list beside the report, so a save
  after a check fetches nothing. A link the cache does not hold first
  spends one token from `POST /deck-coverage`'s per-IP bucket (1 per
  10 s, burst 3), then fetches, so saving cannot get around the fetch
  limit. With the bucket empty the answer is **429**
  `{"error": "…"}` with `Retry-After: 10`, and nothing is fetched. A
  fetch failure answers with `POST /deck-coverage`'s error table,
  including the Moxfield `paste_list` hint.
- **The name** is `name`, trimmed, at most 100 characters (400 past
  it). Without one: the deck site's name for a link, then the first
  commander, then "Untitled deck".
- **Nothing is validated against Commander rules here**, and names the
  card index cannot resolve are kept: the check showed both, the
  library's `coverage.unknown` counts the names, and seating the deck
  runs the full parse, resolve and validate pipeline as it always does
  (`POST /games/{id}/decks/{deck_id}`, 422 with the violations).
- **The update rule is the library's own:** a deck the caller already
  has by that name is replaced in place (same `id`), and the answer
  says so. A pasted list saved over a link deck clears the link.

**Response:** **201** for a new deck, **200** for a replaced one:

```json
{
  "deck": { "id": "<uuid>", "name": "Weekend deck", "commanders": ["…"], "card_count": 100,
            "updated_at": "…", "source_url": "https://archidekt.com/decks/424242",
            "coverage": { "counts": { "manual": 1, "…": 0 }, "unknown": 0, "as_printed": 78, "resolved": 90 } },
  "replaced": false
}
```

`deck` is the `GET /me/decks` entry, coverage included.

**Errors**

- **401** with no credential. **403** for any caller that is not a
  signed-in person: a guest seat or spectator, the admin token, or an
  `identified` session with no database (never 401, which would sign
  the browser out).
- **409** `{"error": "Your deck library is full (200 decks). Delete one
  below to save this one.", "code": "library_full"}` for a new name
  past the 200-deck cap. Replacing a deck is never refused.
- **400** for a body that is not one of the shapes above, a list over
  the length cap, or a link that is not a Moxfield or Archidekt deck.
- **503** with no card index.

The route rides the `/me/decks*` bucket (1 request per second, burst 5,
per client).

### `PUT /admin/decks/{id}/power` (#3671)

Admin only (`requireAdmin`). Rates any saved deck's estimated power
level on the Commander Bracket scale: 1 to 5 in half steps, where a
half step is the strong end of a bracket (3.5 is a high 3). An admin
makes the rating by hand, on demand; the server never computes one.

```json
{ "power_level": 3.5 }
```

`0` or `null` clears it. Answers `{"deck_id", "name", "power_level"}`;
**400** for a value off the scale, **404** for an unknown deck, **503**
with no database. It does not touch `updated_at`. Seats already holding
the deck show the new rating on their next listing.

The rating lives in `decks.power_level` (migration 0027). Saving the
deck again with a changed list clears it, since it described the old
list; saving the same list keeps it. A seat holding a rated library
deck carries it as `SeatInfo.deck_power`, and the table's seat line
shows it as a `PWR 3.5` badge ahead of the deck name, which never
shrinks: on a narrow seat the deck name is what gets cut off.

### `GET /me/decks/{id}/printings` and `PUT /me/decks/{id}/printings` (#4124)

The saved-deck **Choose printings** panel reads the caller's deck as rows
(`entry`, `name`, `count`, `board`, `printing_id`, `set`,
`collector_number`) and a `revision` of its stored source. Unresolved
cards stay in the list with an empty printing UUID. Both routes require
a signed-in person and share the library's rate bucket; another owner's
id is a 404, a guest or admin token a 403.

Save explicitly with:

```json
{"revision":"<revision from GET>","choices":[{"entry":0,"printing_id":"<Scryfall UUID>"}]}
```

Only available English playable printings of the same oracle identity
are accepted (400 for a wrong identity, unavailable printing or invalid
row). A changed source is 409: reopen the picker. All choices are
validated before an atomic save. The source is rendered as text with
`(SET) number` suffixes, keeping every row, count and board, including
unresolved cards. Name, commander summary, card count, source link and
power rating are preserved. The response is the updated `GET /me/decks`
entry. Choices apply on the next seating; ongoing games keep their art.

### `POST /me/decks/{id}/update` and `POST /me/decks/{id}/update/confirm` (#2036)

Update a saved deck's list from its own link, a new link or a pasted
list, with a preview first. The deck keeps its id, name, creation time
and (for cards that carry over) its printing choices; the list, the
link, the commander summary and the card count are replaced, and the
power rating is cleared if the list changed. Both routes need a signed-in
person and ride the `/me/decks*` rate bucket (1 per second, burst 5);
another owner's deck is a 404, a guest or admin token a 403.

**Preview.** `POST /me/decks/{id}/update` takes exactly one of
`{"source":"relink"}` (re-pull from the link the deck was saved with),
`{"url":"…"}` (a Moxfield or Archidekt link) or `{"list":"…"}` (a pasted
list). It writes nothing to the library and files nothing. A link is
parsed by the same allowlist the checker uses (`deck.ParseDeckURL`, so
only the supported deck sites, fetched from their canonical URL), is
never served from the checker's cache (the point is what changed since
the last pull), and spends one `POST /deck-coverage` token each time:
past that bucket it is a 429 with `Retry-After`.
Input is bounded: the 64 KiB JSON body, a 2048-character link, and the
checker's 2000-copy list bound. A bad link is the checker's 400 / 404 /
422 / 424 (with the Moxfield `hint: "paste_list"`), a list that does not
parse a 400, a deck with no cards a 422, `relink` on a deck with no link
a 400.

The answer carries `preview_id` (one use, 15 minutes), `expires_at`,
`source`, `source_url` (the link after the update; absent for a pasted
list, with `link_cleared` true when the deck had one), `diff`
(`added`, `removed`, `changed`, `unchanged`, `commanders_before`,
`commanders_after`, `commander_changed`; sideboard rows carry
`sideboard: true`), `no_change`, `printings_kept`, `coverage_before` and
`coverage_after` (the library headline numbers), `report` (the new
version's full ADR 0095 report, Commander `violations` included — they
are listed and never block the update, as for a save), `live_tables`
(tables that have not ended and are seated with the deck) and `request`:

```json
{"available": true, "reason": "", "new_cards": ["…"], "already_requested": 2}
```

`new_cards` are the new version's `manual` and `unreviewed` cards that
the deck's earlier requests do not already list: the cards recorded for the
old or the new deck key (`deck_request_cards`, migration 0028, filled when a
request is filed or extended and carried to the new key at every update,
asked for or not). A request filed before that migration has no recorded
cards and is read by the older rule: the old version's missing cards, or,
for a pasted list with a request row of its own, all of its. `available` is false, with a
`reason`, when this server files no requests or the caller has no Discord
identity.

**Confirm.** `POST /me/decks/{id}/update/confirm` takes
`{"preview_id":"…","request_missing":false}` and commits the previewed
list, not a second fetch. An unknown, used, expired or foreign preview is
a 410 (a 404 for another person's deck); a deck that changed after the
preview is a 409. The answer is `{deck, diff, request?}`, `deck` being
the `GET /me/decks` entry. With `request_missing` true it then files or
extends the deck request for `new_cards`: a comment on the deck's open
issue (under the new deck key, else the old one) listing only those
cards, or, with no open issue, a new issue whose checklists hold only
them. The new deck key is pointed at that issue. This is one ask against
the requester's 3 per 24 hours, and its outcome rides `request.status`:
`filed`, `joined`, `nothing_new`, `unavailable`, `rate_limited`
(`retry_after`) or `failed` (`message`). A request that cannot be made
never undoes the update.

**A seated deck is not touched.** A seat keeps the cards it was seated
with and nothing re-reads the library row once the game exists, so a
table already holding the deck plays the old list; the next game seats
the new one.

Previews are held in memory only (128 at most, one per person and deck)
and a restart drops them. Nothing about a preview is stored.

### `GET /cards/{id}/printings` (#4124)

Public, no session required: printing metadata stays outside the Discord
sign-in gate, like `/catalog`. Returns
`{"printings":[{"id":"…","name":"…","flavor_name":"…","set":"…","collector_number":"…"}]}`.
The list contains the loaded English playable printings of the same
oracle identity, newest release first, then set and collector number.
Alternate titles are included for filtering; previews use the existing
`/cards/{id}/image` route. Unknown id: 404. No index: 503. No external
API requests or database writes occur when browsing.

### `GET /me/decks/{id}/coverage` (ADR 0110 section 6)

The full ADR 0095 coverage report for one saved deck (the same body as
`POST /deck-coverage`), so the library can show the cards behind each
bucket and offer "Request these cards" through `POST /deck-requests`.
`403` for a session that is not a signed-in person (never 401, which would sign the browser out); `404` for a deck that is not the caller's or
does not exist (an id reveals nothing); `422` if the stored list no
longer parses; `503` with no card index.

### `PATCH /me/decks/{id}` (ADR 0110 section 6)

Body `{"name": "..."}`. Renames the caller's deck without touching its
`updated_at`. Returns the deck (`myDeckInfo` without coverage). `400`
for a blank name or one over 100 characters, `403` for a caller with no
`user_id`, `404` for a deck that is not theirs, `409` when they already
have another deck by that name (the update rule keys on the name).

### `DELETE /me/decks/{id}` (ADR 0110 section 6)

Removes the caller's deck. In the same transaction every seat that
pointed at it has `seats.deck_id` set to NULL; the seat keeps its
`deck_name`. `204` on success; `403` for a caller with no `user_id`;
`404` for a deck that is not theirs or already gone.

### `GET /me/settings` and `PUT /me/settings` (ADR 0110 §4)

The caller's **account copy of their settings**: the per-person half of
the client's `Settings`, so they follow a signed-in person to every
browser they sign in on
([ADR 0110](decisions/0110-remember-me.md) §4, owner answers 5 and 6).
Which fields that is is decided in one place, `SYNCED_FIELDS` in
`client/src/lib/settings.ts`. The per-device fields (volumes and mute,
card size, hand and table layout, opponent detail, the two expansion
settings, text scale, and the two that follow the OS reduced-motion
signal) never leave the browser.

The server checks the body's shape only — a JSON object of at most
32 KiB and depth 4. It never reads the fields. The client's `migrate`
is the one schema validator, so a server copy of the schema cannot
drift from it.

Same caller rule as the rest of `/me/*`: a signed-in person. No
credential is **401**. Every other caller is **403**, never 401 (#1154):
a guest's seat or spectator session, the admin token, and everyone on a
deployment with no database. The client reads 403 as "keep settings in
this browser". Each caller reads and writes only their own row.

**`GET /me/settings` → 200**

```json
{
  "version": 15,
  "revision": 4,
  "settings": { "display": { "theme": "dark" }, "gameplay": { "strictMana": false } },
  "updated_at": 1790000000000
}
```

- `version` is the client `SETTINGS_VERSION` that wrote the copy.
- `revision` goes up by one on every write. It is what `If-Match` names.
- `updated_at` is Unix milliseconds.
- A person with no copy yet gets `{"revision": 0}` and nothing else.

Responses carry `Cache-Control: no-store`.

**`PUT /me/settings`**

```
If-Match: 4
```

```json
{ "version": 15, "settings": { "display": { "theme": "light" } } }
```

`If-Match` is the revision the client last read, or `0` for the first
copy. A bare integer and a quoted entity tag (`"4"`) are both accepted.
The body replaces the whole copy. Unknown top-level fields are refused.

| Status | When | Body |
|---|---|---|
| 200 | Saved | The new copy, as `GET` returns it |
| 400 | `If-Match` is not a revision. Or the body is malformed: `settings` missing or not an object, nested deeper than 4, or `version` outside 1–1000 | `{error}` |
| 409 | `version` is **below** the stored copy's: a stale tab must not stamp an older schema over a newer client's copy | `{error, …}` with the current copy. The error says to reload |
| 412 | The revision has moved (another tab or device wrote first), or `If-Match: 0` when a copy exists | `{error, …}` with the current copy |
| 413 | `settings` is over 32 KiB | `{error}` |
| 428 | No `If-Match` | `{error}` |
| 429 | Over the per-person bucket: 1 write a second, a burst of 5, shared by all of that person's sessions. Only a write that passed the checks above spends a token. `Retry-After` is set | `{error}` |
| 503 | The server has no settings store | `{error}` |

The revision is checked before the version, so a stale revision is
always a 412.

**How the client uses it** (`client/src/lib/settingsSync.ts`):

- It downloads at sign-in and at page load while signed in.
- It uploads the synced fields one second after the last change.
- At sign-in the **account's copy wins**. If this browser's values
  differ, a toast offers "Keep this browser's instead" for the rest of
  the visit, which uploads them.
- On a 412 it merges field by field against the copy both sides last
  agreed on, and then uploads over the new revision. A field only this
  browser changed keeps this browser's value. Every other field takes
  the account's.
- A copy written by a newer client, or a 409, is applied and then this
  tab stops writing until it reloads.
- While the tutorial's practice table is open, the four settings it
  forces are uploaded as the player's own values
  (`withSettings(current, record.saved)`), never as the forced ones.
- A failed write never blocks the UI. It is retried with a backoff, and
  again when the browser comes back online.

### `GET /me/notifications` and `PUT /me/notifications` (ADR 0162)

The caller's **Discord DM notification switches**
([ADR 0162](decisions/0162-discord-dm-notifications.md)). Five, every
one **off** until the person turns it on:

| Switch | A DM is sent when |
|---|---|
| `turn` | the game has waited on you for **2 minutes** while you are away; and, once, when a game you are still playing has had no move for 36 hours and will be closed ([ADR 0211](decisions/0211-closing-idle-tables.md) §6, owner decision 3: no switch of its own) |
| `table_ready` | a table you sit at has filled (every seat taken) or started while you are away |
| `table_filled` | a table you host has filled while you are away |
| `scheduled` | a scheduled table you reserved gives you a seat, opens, moves or is cancelled ([ADR 0215](decisions/0215-scheduled-games-discord-scheduled-events-and-rsvp-seats.md) §9) |
| `friends` | someone sent you a friend request, invited you to a table in the app, or asked to join or watch you, while you are not on the site ([ADR 0213](decisions/0213-friends-recently-played-with-and-live-presence.md) §8, slice 5); at most one such DM per person per 10 minutes |

**Away** means no open game socket for your seat, or every one reports
its tab hidden (the `visibility` frame, [protocol.md](protocol.md)). At
most **one DM per player per table per 10 minutes**, across all three; a
`turn` DM held back by that goes when the 10 minutes are up, if the table
is still waiting on you and you are still away.
Never to a bot, an agent seat, a guest or a spectator, and never about a
practice table. The message is one line naming the table (and the turn,
for `turn`) and a link to `/#/games/{id}`, which rejoins a signed-in
player's seat the usual way (`POST /me/games/{id}/session`), after signing
in first if need be. The idle
warning also skips a seat that is out of the game or played by a
stand-in, names the closing time as a Discord timestamp (each reader
sees their own time zone), is dropped if a move takes the warning back
first, and, held back by the 10-minute window, is sent once the window
has passed rather than dropped.

Same caller rule as the rest of `/me/*`: a signed-in person. No
credential is **401**; a guest's seat, a spectator link and the admin
token are **403**.

**`GET /me/notifications` → 200**

```json
{ "available": true, "turn": true, "table_ready": false, "table_filled": false, "scheduled": false, "friends": false, "dm_failed": false }
```

- `available` is whether this server sends notifications at all. It
  needs `CMDCTRL_DISCORD_BOT_TOKEN` (production only),
  `CMDCTRL_PUBLIC_BASE_URL` and the database. Without them both routes
  answer **503** with `{"error": "…", "available": false}`, and the
  client hides the section.
- `scheduled` is the fourth switch, **Scheduled games** (ADR 0215 §9,
  migration 0044), off by default. It sends a DM, whether or not the
  person is away, when a scheduled table they reserved gives them a seat
  ("You have a seat at «FNM», <t:…:F>."), takes them off the waitlist,
  opens (with when their seat is held until), moves, or is cancelled.
  One DM per person per plan per 10 minutes, the same window. A member
  with no account has no switches and gets none. The plan's page offers
  it once, in one line, after a reservation.
- `dm_failed` is true when Discord refused the last DM (its code 50007:
  DMs from server members switched off, the bot blocked, or the person
  left the server). Nothing is sent while it is set. Turning any switch
  on that was off clears it.

Responses carry `Cache-Control: no-store`.

**`PUT /me/notifications`**

```json
{ "turn": true }
```

Any of the five booleans; a switch left out keeps its value. The body
must name at least one, and unknown fields are refused.

| Status | When | Body |
|---|---|---|
| 200 | Saved | The new switches, as `GET` returns them |
| 400 | The body is malformed, names no switch, or names an unknown field | `{error}` |
| 429 | Over the per-person bucket: 1 write a second, a burst of 5 | `{error}` |
| 503 | Notifications are off on this server | `{error, available: false}` |

The switches live in `notification_prefs` (migration 0022), not in the
synced settings body, which the server never reads (ADR 0110 §4).
Account deletion deletes the row. The rate window and the two-minute
clocks are in memory: a restart forgets them, which at worst sends one
extra DM. Every attempt is counted in
`cmdctrl_dm_notifications_total{kind, result}` (`kind` the three
switches and `idle_warning`), `result` being `sent`,
`refused` (50007) or `error`. A 429 from Discord waits once, up to five
seconds; anything else is logged and dropped, never retried late.

**How the client uses it** (`client/src/lib/notifications.ts`):

- **Settings → Notifications** asks `GET` each time the panel opens and
  shows the tab only when `available` is true: three switches, and the
  "Discord refused the last message" hint while `dm_failed` is set. Each
  switch is its own `PUT` naming only that switch.
- **The nudge.** At a real table (not the practice table, not as a
  spectator), a signed-in player with every switch off sees one line,
  "Get a Discord DM when it's your turn?", with **Turn on** (`PUT
  {"turn": true}`) and **Not now**. Either answer is stored as
  `notify.dm-nudge` in `help.seen`, the synced settings map of things
  dismissed (ADR 0110 §4, ADR 0125 §4), so it never shows again on any
  browser the person signs in on.
- The game socket sends `visibility` once on connect and on every
  `visibilitychange` ([protocol.md](protocol.md)).

### `/me/model-key` (ADR 0182)

A signed-in person's own model API key for the AI seats they add. Every
route is signed-in only (a guest or the admin token gets 403) and answers
503 with `"available": false` while the feature is off: no database, or no
`CMDCTRL_IDENTITY_KEY` to seal keys with. The key is never in an answer.

**`GET /me/model-key` → 200**

```json
{
  "available": true,
  "key": {
    "provider": "anthropic", "provider_label": "Anthropic", "model": "claude-haiku-4-5",
    "last4": "cdef", "games_per_day": 10, "calls_per_game": 500, "games_today": 1,
    "created_at": "…", "updated_at": "…", "last_used_at": "…",
    "last_error": "The provider refused the key. Check it, or paste a new one.", "last_error_at": "…"
  },
  "providers": [ { "id": "anthropic", "label": "Anthropic", "transport": "anthropic", "base_url": "https://api.anthropic.com/v1/messages", "model_hint": "claude-haiku-4-5" }, … , { "id": "custom", "label": "Other (OpenAI-compatible)", "transport": "openai" } ],
  "limits": { "min_games_per_day": 1, "max_games_per_day": 100, "default_games_per_day": 10, "min_calls_per_game": 1, "max_calls_per_game": 5000, "default_calls_per_game": 500 }
}
```

`key` is `null` when none is saved. `base_url` appears on a `custom` key.

**`PUT /me/model-key`** — add, replace, or change the model and limits.

```json
{ "provider": "custom", "base_url": "https://api.example.com/v1", "model": "my-model",
  "key": "sk-…", "games_per_day": 10, "calls_per_game": 500 }
```

`key` may be left out to keep the saved key, only while the provider (and
a custom `base_url`) is unchanged. Answers 200 with the `GET` body. A
refusal of what was typed is a 422 with a sentence to show (a custom
address that is not https on port 443, has a user name, a query, or is an
IP address or a local name; a key of the wrong shape; limits out of
range); a body that does not decode is a 400 "invalid body", never quoted
back. One bucket per person, 1 a second.

**`DELETE /me/model-key`** → 200 with `"key": null`, whether or not one
was saved.

**`POST /me/model-key/test`** → 200 `{"ok": true|false, "message": "…", "key": {…}}`:
one small call to the provider with the saved key, through the same guard
a seat's calls take (https only, a public address checked at connect time,
no redirects, a 15 s timeout, a 256 KiB reply cap). `message` is one of
the server's fixed sentences, never the provider's text; a failure is
also stored as the key's `last_error`. 404 with no key saved; its own
bucket, one per ten seconds with a burst of 3.

### Playmats (ADR 0128)

A signed-in person can keep up to **three playmats** and show one of
them: an image every player at the table sees behind *their*
battlefield, as with a mat on a paper table. Bots, guests and agent
seats have none. The reasons for every choice here are in
[ADR 0128](decisions/0128-playmats.md); §11 is the three-slot design
and the best-size fit.

A person's mats live in **slots 1 to 3**, and **at most one is
active**: the one the table shows. "None" is allowed, so a person can
keep saved mats and show none. Switching the active mat never deletes a
file; removing or replacing a slot deletes its file.

| Route | Who | What |
|---|---|---|
| `GET /me/playmats` | a signed-in person | the saved slots, which one is active, the wash |
| `PUT /me/playmats/{slot}` | a signed-in person | upload into a slot: `multipart/form-data`, part `file` |
| `POST /me/playmats/{slot}/link` | a signed-in person | `{"url": "https://…"}`: the server fetches it once and stores it in the slot |
| `POST /me/playmats/{slot}/fit` | a signed-in person | `{"x": n, "y": n}`: crop the slot's image to the best size, the crop's top-left corner in the stored image's pixels |
| `DELETE /me/playmats/{slot}` | a signed-in person | remove the slot's playmat |
| `PUT /me/playmats/active` | a signed-in person | `{"slot": n \| null}`: which slot the table shows; `null` shows none |
| `PATCH /me/playmats` | a signed-in person | `{"wash": 30..90}`: how dark the active playmat is under the cards (ADR 0128 §10) |
| `GET /playmats/{id}` | any session | the image |
| `DELETE /admin/users/{id}/playmats/{slot}` | admin | remove one of anyone's playmats (moderation) |
| `DELETE /admin/users/{id}/playmat` | admin | remove all of anyone's playmats |

The v1 singular routes (`/me/playmat`, `/me/playmat/link`) are gone:
nothing but the client called them, and the client moved with the server.

Same caller rule as the rest of `/me/*`: no credential is **401**; a
guest's seat or spectator session, the admin token and every session on
a deployment with no database are **403**, never 401 (#1154). A server
with a database but no `CMDCTRL_DATA_DIR` has nowhere to store an
image: `GET /me/playmats` answers `{"enabled": false}` and the writes
are **503**. The client hides the Settings section in both cases.

A `{slot}` outside 1 to 3, or not a whole number, is **400** on every
route that takes one (the table also has a `CHECK`). Uploading into an
**empty slot while no mat is active** makes it active; any other write
leaves the active mat alone, except that replacing or fitting the
**active** slot moves the active pointer to the new image.

**The body of every `/me/playmats` route**, with `Cache-Control:
no-store`:

```json
{
  "enabled": true,
  "max_slots": 3,
  "ideal_width": 2400,
  "ideal_height": 1400,
  "slots": [
    { "slot": 1, "url": "/playmats/6f1c2a9e-1b2c-4d3e-8f40-0123456789ab", "width": 2400, "height": 1400, "fits": true },
    {
      "slot": 3, "url": "/playmats/0d1e2f30-4a5b-4c6d-8e7f-8091a2b3c4d5", "width": 2560, "height": 1800, "fits": false,
      "suggestion": {
        "target_width": 2400, "target_height": 1400,
        "crop": { "x": 0, "y": 153, "width": 2560, "height": 1493 },
        "smaller": false
      }
    }
  ],
  "active": 1,
  "slot": 3,
  "wash": 58
}
```

`slots` holds the occupied slots in slot order and is absent for none;
`active` is absent when none is on show; `slot` is present only on the
answer to an upload, link or fit, and names the slot it wrote, so a
client can open the best-size prompt on that slot's `suggestion`;
`wash` is sent while the feature is enabled. Every `url` is this
server's own route, never a link that was pasted.

**What is stored.** The bytes sent are never stored. They are decoded
(PNG, JPEG or WebP, by content, never by `Content-Type` or file name;
anything else, including GIF and SVG, is **415**), refused over 10 MB
(**413**) or over 40 megapixels (**413**, judged from the header before
any pixel buffer exists), downscaled so the long edge is at most 2560 px,
and re-encoded as a JPEG at quality 85. That strips EXIF (a phone photo
carries the location), XMP and anything appended to the original; the
EXIF orientation is applied first, so a portrait photo is not stored
sideways. Transparency is flattened onto white. The file is
`<data dir>/playmats/<uuid>.jpg`, a `user_playmats` row (migration
0013) names it for its slot, and `users.playmat_id` points at the
active one. A replacement is a new uuid, the old file is deleted, and
the old URL is a 404 from then on. Removing deletes the file.

**`POST /me/playmats/{slot}/link`.** The server makes the request, once,
and stores the result exactly like an upload; the link is never kept or
shown to anyone, and no other player's browser ever contacts that host.
The fetch is guarded against SSRF (ADR 0128 §3): `https` only (an
`http` link is refused); the address is checked **where it is
dialled**, on the resolved IP, so a name that resolves to a private
address, or rebinds to one, is refused; loopback, private, link-local
(including `169.254.169.254`), carrier-grade NAT, multicast,
unspecified, unique-local and reserved ranges are all refused, and an
IPv4 address written as IPv6 (`::ffff:`, NAT64, 6to4) is judged by the
IPv4 address inside it; every redirect is checked the same way, at most
3, and a redirect to `http` is refused; 10 seconds for the whole
request; the body is capped at 10 MB; no proxy, cookies, credentials or
`Referer`. A refusal is **422** `{error}` that says what to do and never
echoes what the guard saw.

**The best size, `fits` and `suggestion`** (ADR 0128 §11). Playmats look
best at `ideal_width` x `ideal_height`, **2400 x 1400**, the shape of a
paper playmat (24 x 14 in, 12:7). A stored image **fits** when its
aspect ratio is within 5% of 12:7 and its long edge is at least 1600 px.
An image that fits has `"fits": true` and no `suggestion`. When the
shape is off, `suggestion` carries the target size, the **centred crop**
rectangle in the stored image's own pixels (the largest 12:7 rectangle
that fits), and `smaller`: true when the result will be smaller than the
ideal, because **the server never upscales**; a small image is cropped
to the shape at its own resolution and the client warns it may look soft
at the table. A right-shaped image that is merely small has `"fits":
false` and no `suggestion`: a crop would change nothing, and the fix is
a bigger image.

**`POST /me/playmats/{slot}/fit`** takes `{"x": n, "y": n}`, the crop's
top-left corner. The crop's size is the server's (`suggestion.crop`'s
width and height); the client only chooses where the window sits along
the axis being cropped. The server validates that the rectangle lies
inside the stored image (**400** otherwise), crops the stored image,
scales the crop down to the target (never up), re-encodes it through the
same JPEG path, writes a **new file under a new uuid** (so a cache never
serves the old image), moves the slot's pointer, and the active pointer
if that slot was active, and deletes the old file. If the slot has no
`suggestion` (the image is already the best shape) it is a **409**; an
empty slot is a **404**; a slot that changed while the fit was being
made is a **409** to ask again. The answer is the same body as above.
A fit works from the stored image, which is already normalised to a
long edge of at most 2560 px: a portrait source has lost resolution
before the fit sees it, because the server keeps no original (disk use,
and EXIF never reaches disk).

| Status | When |
|---|---|
| 200 | Stored, activated, fitted or removed (removing an empty slot is a 200) |
| 400 | A slot outside 1 to 3; not multipart, or no `file` part; a link or fit body that is malformed; a crop outside the image; an activation body that is not `{"slot": 1..3 \| null}` |
| 401 / 403 | See the caller rule above |
| 404 | `PUT /me/playmats/active` or a fit names an empty slot |
| 409 | A fit of an image that is already the best shape, or one that lost a race with a replacement |
| 413 | Over 10 MB, or over 40 megapixels |
| 415 | Not a PNG, JPEG or WebP |
| 422 | The link was refused or could not be fetched |
| 429 | Upload, link, fit and remove: over the per-person bucket (a burst of 5, then one every 6 seconds, shared by all four) or, for the three that decode, the per-IP one (1 a second, a burst of 10). Activate and the wash share a cheaper bucket (one a second, a burst of 5). `Retry-After` is set |
| 503 | No data directory; or too many images are being decoded at once (`Retry-After: 5`: at most 2 at a time) |

**`GET /playmats/{id}`** needs a session, like `/avatars` and `/cards`,
and any session may fetch any id: every player must see every other
player's mat. There is no listing route. The `<img>` carries the session
as `?token=`, as an avatar's does. Served as `image/jpeg` with
`X-Content-Type-Options: nosniff`, `Content-Security-Policy:
default-src 'none'; sandbox`, `Referrer-Policy: no-referrer` and
`Cache-Control: private, max-age=31536000, immutable` (the bytes at a
URL never change). A malformed or unknown id is **404**, the same
answer for both.

**On the wire.** The seat's owner's **active** playmat is
`PlayerView.playmat_url` ([docs/protocol.md](protocol.md)), stamped by
the room on every capture, so a change reaches everyone on the next
state broadcast. Activating, removing or fitting the active mat, or
replacing the active slot, is pushed to every live seat the person holds
the way an upload was in v1; saving into an inactive slot costs the
table nothing, because nothing it shows changed.

**The wash** (ADR 0128 §10) is the owner's, one per account and not per
mat: how strongly their active playmat is darkened under the cards, a
whole percentage from 30 to 90, 58 until they set one. Every
`/me/playmats` answer carries it as `wash` while the feature is
enabled. `PATCH /me/playmats` with `{"wash": n}` sets it, image or not;
out of range, a non-number or any other field is **400**. The table sees
it as `PlayerView.playmat_wash` beside the URL. It is stored in
`users.playmat_wash` (migration 0012).

**`DELETE /admin/users/{id}/playmats/{slot}`** and **`DELETE
/admin/users/{id}/playmat`** are `requireAdmin`, so admin mode off gets
a non-admin's 403. The first removes one saved playmat, the second all
of them. **204**, also for a person with none; **404** for an unknown
user; **400** for a malformed id or a slot outside 1 to 3. The person
can upload again; this removes images and does not ban the feature. The
admin account view calls the per-slot route, one Remove per thumbnail.

### `POST /deck-requests`

Ask for a deck's missing cards to be added to the engine
([ADR 0095](decisions/0095-deck-coverage-and-deck-requests.md) §3).
The server files a GitHub issue that is a checklist of the deck's
`manual` and `unreviewed` cards, or joins the open issue already filed
for that deck. The site's "Request these cards" button and the bot's
`/c2-deck-req` both call it.

**Who may call it:**

- **The bot**, with the admin session, naming the Discord member it is
  asking for: `requester: {discord_id, display_name}`. Required for an
  admin session (400 without it, or with a `discord_id` that is not a
  Discord user id).
- **A signed-in user whose account has a Discord identity.** The
  requester comes from the session and the users table; sending
  `requester` is 403.

No session is 401. A guest or spectator seat, or a signed-in account
with no Discord identity, is 403.

**Request**

```json
{ "url": "https://moxfield.com/decks/AbC123" }
{ "text": "1 Atraxa, Praetors' Voice *CMDR*\n1 Sol Ring\n..." }
{ "deck_id": "<uuid>" }
{ "url": "https://moxfield.com/decks/AbC123",
  "requester": { "discord_id": "123456789012345678", "display_name": "Alice" } }
```

Exactly one of `url`, `text` and `deck_id` (400 for none or more than
one). A pasted list
is deduplicated by its list key (`deck_key`, see `POST /deck-coverage`),
so the same deck pasted from two exports joins one issue, and the same
cards under another commander file another. Since the [2026-09-25
amendment](decisions/0095-deck-coverage-and-deck-requests.md#amendment-2026-09-25-requests-from-a-pasted-list):
Moxfield blocks this server, so pasting is a Moxfield player's only
route.

**`deck_id`** ([ADR
0112](decisions/0112-signed-in-home-player-mode-and-one-decks-page.md)
§3 item 5) is one of the caller's own saved decks (`GET /me/decks`),
so every library deck can ask for its missing cards. A deck that is not
theirs, or does not exist, is **404**, as on the other `/me/decks`
routes. The stored list is re-read, never fetched, and keyed the way
the original would have been: a deck with a `source_url` keys as that
link (`moxfield:<id>`, `archidekt:<id>`), so it joins the issue a
request from the link filed, and any other deck keys as its list
(`list:<hash>`). The admin token's `requester` path does not take
`deck_id` (**400**): the bot has no library. Everything below (the
limit, the outcomes, the issue) is the same whichever input named the
deck.

**What it does**, in order:

1. **Rate limit.** Three asks per requester per rolling 24 hours, keyed
   `discord:<snowflake>` whether the ask came from the site or the bot,
   and counted in the database (`deck_request_asks`) so a deploy does
   not reset it. Over the limit is **429** `rate_limited`, decided
   before the deck is fetched. Only an ask that reaches GitHub (an
   issue filed, or a comment added) counts. The route also rides the
   ordinary per-IP bucket (1/s, burst 5); the bot's calls spend it in
   the handler, for the member they name.

   **An admin is not rate-limited** ([#2052](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2052)):
   when the requester is an admin by the rule in [Who is an admin](#who-is-an-admin-adr-0110-3-adr-0112-2)
   (allowlisted and in admin mode), neither limit applies. A person in
   player mode is limited like everyone else. Through the bot, the
   **named member** decides: they are exempt only if their own account
   (looked up by Discord ID) is allowlisted and in admin mode. The
   bot's admin session exempts nobody it speaks for. An admin's asks
   are still recorded, and deduplication is unchanged: the same deck
   still joins the same issue.
2. **The report.** The deck is fetched (or the list parsed, or the
   saved deck's stored list read) and
   bucketed exactly as `POST /deck-coverage` does it, from the same
   10-minute cache (a saved deck with a link is built from its stored
   list instead, so the cache never holds a stale copy under the
   link's key). A fetch failure answers with that route's error
   table, the Moxfield hint included.
3. **Nothing to add.** No `manual` and no `unreviewed` card: no issue,
   **200** `nothing_to_add`, with the report (its caveated cards
   included).
4. **An open issue for the deck.** A comment, "Also requested by
   *name*", with the current counts: **200** `joined`. If this
   requester already asked on that issue, no comment is added, and the
   answer is `joined` with `already_requested: true`.
5. **A closed or deleted issue, or none.** A new issue, and the
   deck's row repointed at it: **201** `filed`.

The issue's title is `[deck-request] <deck name>` (the commander's name
when the deck has none, which a pasted list never does), with labels
`enhancement` and `deck-request`.
If GitHub refuses the labels, the issue is filed without them, as
`POST /bugreport` does. The body holds the deck link, the requester's
display name (never the snowflake), the counts, `## Cards to add` and
`## Cards to review` checklists (`- [ ] Name (oracle id)`),
`## Automated with caveats`, any names the index could not resolve, and
a footer naming the surface that filed it. For a pasted list the deck
line reads "Pasted list" instead of a link, and the list itself follows
in a collapsed `<details>` block: `N Name` lines, commanders first and
marked `*CMDR*`, rendered from the card index's names and never from
the raw paste. The deck name, the display name and any unresolved name
went through ADR 0017's redaction before they are published, and an `@`
in them cannot ping anyone.

**Response**

```json
{
  "status": "filed",
  "issue_url": "https://github.com/krakenhavoc/cmd_and_ctrl/issues/1700",
  "issue_number": 1700,
  "report": { "deck_name": "…", "counts": { "manual": 12, "…": 0 }, "cards": [] }
}
```

| `status` | HTTP | Fields |
|---|---|---|
| `filed` | 201 | `issue_url`, `issue_number`, `report` |
| `joined` | 200 | `issue_url`, `issue_number`, `report`; `already_requested: true` when no comment was added |
| `nothing_to_add` | 200 | `report` |
| `rate_limited` | 429 | `retry_after`: whole seconds until the next ask is allowed (also sent as `Retry-After`) |

`report` is the `POST /deck-coverage` body. A 429 from the IP limiter
(`{"error": "too many requests"}`) has no `status` field; tell the two
apart by it.

**Other errors**

- **503** when the feature is off: `CMDCTRL_GITHUB_TOKEN` is not set
  (the message names it), or the server has no database
  (`CMDCTRL_DATA_DIR`). Never a silent success.
- **424** when GitHub fails while reading the deck's issue, commenting
  or filing (not 502, which Cloudflare replaces with its own page).

## Pods (ADR 0220 slice 2)

A pod is a named set of accounts with one owner ([ADR 0220](decisions/0220-pods-groups-of-players-for-shared-stats.md)).
It has no other content. Stored in migration 0033's `pods`, `pod_members`,
`pod_invites` and `pod_suggestion_dismissals` (`server/internal/pods`);
account deletion passes a pod the person owns to the member who joined
first, or deletes it if they were the last, and deletes their rows.

Every route needs a signed-in person. No credential is **401**; a guest's
seat or spectator session and the admin token are **403** (`pods need an
account…`). With no database every route is **503** (`pods are not
available on this server`). Ids are **our** user ids. Times are Unix
milliseconds.

**A pod is private.** Every route answers **404** (`no such pod`) to
someone who is not a member, whether or not the pod exists. There is no
pod search and no public list.

**Limits** (§5): 12 members a pod, 10 pods a person (owned or not), 20
pending invites a pod, 10 new invites an hour a person and a burst of 3
new pods then 1 an hour (both in memory), invites last 30 days, a link 7.
The writes share a per-person bucket of 1 a second with a burst of 5, the
reads one of 2 a second with a burst of 10.

**Roles** (§2). Any member may read the pod, invite one of their own
friends and leave. Only the owner may make, rotate or turn off the link,
rename, remove a member, hand the pod over and delete it; a member trying
gets **403** (`only the pod's owner can do that`). When the owner leaves or
deletes their account, the member who joined first becomes the owner;
when the last member leaves, the pod is deleted.

**Blocks** (§6, read through `social.Store`). A person with a block with
any member, either way, cannot get in: an invite to them is **403**
(`can't invite that person to this pod`, naming nobody), an invite to
them already pending leaves their list and cannot be accepted, and a link
join answers as a dead link. A block between two members made after both
joined removes neither: each is left out of the other's member list, the
pending invites and the member count, and the owner is left out of the
pod's `owner` for a member they have a block with. The one exception is
the owner's own list, which keeps a member the owner blocked as one row,
`{"user_id", "display_name", "blocked": true}`, for Remove.

**One pattern for two routes.** `/pods/join/{token}` and `/pods/{id}/link`
both match `/pods/join/link`, which Go's `ServeMux` refuses to register
together, so `GET` and `POST /pods/{id}/{action}` are registered and
dispatch: an `{id}` of `join` is the link, anything else a pod (a pod id is
a UUID). A route added under `/pods/{id}/` for `GET` or `POST` goes in that
dispatcher (`podRead`, `podAction` in `lobby/pods_http.go`; the stats routes are
`GET /pods/{id}/stats` and `/leaderboard`, in `lobby/pod_stats.go`).

### `GET /me/pods`

```json
{
  "pods": [{ "id": "<uuid>", "name": "Thursday", "member_count": 4, "role": "owner" }],
  "invites": [{ "pod_id": "<uuid>", "pod_name": "Friday", "invited_by": { "display_name": "Bea", "avatar_url": "/avatars/…" }, "since": 1789820000000 }],
  "suggestions": [],
  "max_pods": 10,
  "max_members": 12
}
```

- `pods`, by name. `role` is `owner` or `member`.
- `invites`, newest first: invites waiting on you. One you declined is
  not here, nor one to a pod with a member you have a block with.
- `suggestions` ([ADR 0220](decisions/0220-pods-groups-of-players-for-shared-stats.md)
  §4, slice 4), worked out on every read and stored nowhere:

  ```json
  { "key": "<64 hex>", "people": [{ "display_name": "Bea", "avatar_url": "/avatars/…" }], "games": 4, "last_at": 1789820000000, "days": 30 }
  ```

  The same 3 or 4 signed-in people (guests, bots and agent seats are never
  in the set and do not stop a game counting) at 3 or more **ended** games
  in the last 30 days, most games first. `key` is the SHA-256 of the set's
  sorted account ids, and `people` are the others, by name and avatar: no
  account id. Left out: a set with a block between any two of them (either
  direction), anyone who takes friend requests from nobody, anyone with a
  deleted account, a set one pod already holds all of, and a set you
  dismissed in the last 180 days. A pair is never suggested.

### `POST /pods`

`{"name": "Thursday"}` makes a pod with you as its owner and only member:
**201** with the `pods` row shape. The name is trimmed, 1 to 40
characters, one line, no control characters (**400**, `a pod's name is 1
to 40 characters on one line`), and goes through the name filter: a
listed word is **400** with `"code": "name_not_allowed"`, without saying
which. **409** in 10 pods already (`You're in 10 pods. Leave one to join
another.`), **429** past the new-pod allowance. `{"name", "suggestion":
"<key>"}` makes the pod from one of your current suggestions: you are the
owner, and every other person in the set gets an ordinary pending invite
in the same transaction, friends or not (the one way to invite someone who
is not your friend). A `suggestion` that is not one of yours now (not in
the set, a block since, a pod holds them all) is **404** (`no such
suggestion`). A dismissed one can still be made.

### `GET /pods/{id}`

```json
{
  "id": "<uuid>", "name": "Thursday", "role": "owner",
  "owner": { "user_id": "<uuid>", "display_name": "Ann", "avatar_url": "/avatars/…" },
  "member_count": 3, "max_members": 12,
  "members": [
    { "user_id": "<uuid>", "display_name": "Ann", "joined_at": 1789820000000, "sharing": false, "owner": true },
    { "user_id": "<uuid>", "display_name": "Bea", "joined_at": 1789830000000, "sharing": true }
  ],
  "invites": [{ "user_id": "<uuid>", "display_name": "Cal", "invited_by": { "display_name": "Ann" }, "since": 1789840000000, "mine": true, "can_cancel": true }],
  "link": { "live": true, "expires_at": 1790420000000 }
}
```

- `members`, the member who joined first first. `sharing` is the
  person's `stats_prefs.share_pods`, the one switch for every pod they
  are in (ADR 0217 §6); joining shares nothing.
- `invites`, newest first, pending to the whole pod, including one its
  invitee declined (the decline is silent). The invitee's `user_id` and
  `can_cancel` are there only for whoever sent it and for the owner.
- `link` is the owner's only: whether one is live and when it stops. The
  token itself is never shown again.

### `PATCH /pods/{id}` and `DELETE /pods/{id}`

The owner renames (`{"name": …}`, the same rules as `POST /pods`; **200**
`{"id", "name"}`) or deletes the pod with its members and invites
(**204**).

### `PUT /pods/{id}/owner`

`{"user_id": "<a member>"}`: the owner hands the pod over and stays a
member (**204**). **404** (`no such member`) for someone not in the pod or
a member with a block with the owner; **400** for yourself.

### `POST /pods/{id}/invites` and `DELETE /pods/{id}/invites/{user_id}`

`{"user_id": "<a friend>"}` invites one of **your own** friends (from
`GET /me/friends`). **200** `{"outcome": "sent"|"pending", "user_id",
"display_name"}`: `pending` when one already was, including one they
declined. An invite carries no text.

| Status | Reason |
|---|---|
| 400 | a bad id, or yourself |
| 403 | they have a block with a member (`can't invite that person to this pod`) |
| 404 | not your friend (`no such friend…`), or not your pod |
| 409 | already in the pod, the pod is full (`This pod is full`), or 20 invites are pending |
| 429 | 10 new invites in the last hour, or the write bucket |

`DELETE …/invites/{user_id}` cancels one: whoever sent it, or the owner
(**204**; **403** for another member, **404** with none pending).

### `POST /me/pod-invites/{pod_id}/accept` and `/decline`

Accept makes you a member: **200** with the `pods` row shape. **404**
(`no such pod invite`) when there is none, it expired, or you have a block
with a member; **409** when the pod is full (`This pod is full`) or you are
in 10 pods. An invite you declined can still be accepted. Decline takes it
off your list silently (**204**): the pod still sees it pending until it
expires.

### `POST /me/pod-suggestions/{group_key}/dismiss`

Not now: stores a dismissal keyed by you and the key, which hides that
suggestion from you for 180 days (then it may return if the group still
meets the signal) and from nobody else. **204**, and again **204** on a
repeat; **404** (`no such suggestion`) for a key that is not one of your
suggestions.

### `POST /pods/{id}/link` and `DELETE /pods/{id}/link`

The owner mints the invite link, or rotates it (the old one stops at
once): **201**

```json
{ "token": "<22 characters>", "path": "#/pods/join/<token>", "expires_at": 1790420000000 }
```

The token is 128 bits in base64url, shown this once; only its SHA-256 is
kept. It lasts 7 days and has no use count. `DELETE` turns it off
(**204**).

### `GET /pods/join/{token}` and `POST /pods/join/{token}`

The preview a signed-in person sees before joining, and the join itself.
Nothing about a pod is shown to anyone signed out.

```json
{ "name": "Thursday", "owner_name": "Ann", "member_count": 3, "member": false }
```

`member` is true, with `pod_id`, for someone already in it. `POST` joins
(**200** with the `pods` row shape; already a member answers the same);
**409** for someone in 10 pods.

An unknown, malformed, rotated, expired or turned-off link, a full pod,
and a join refused for a block, either way, all answer the same **404**:
`{"error": "This invite link can't be used."}`. A probe learns nothing.

### `DELETE /pods/{id}/members/{user_id}`

`me`, or your own id, leaves (any member, **204**). Any other id is the
owner removing a member (**204**; **403** for a member, **404** for someone
not in it). Leaving and removal are silent and store nothing about the
person. `?new_link=1` on a removal also replaces a **live** link in the
same transaction, for the Remove dialog's "Also make a new invite link":
**200** `{"link": {"token", "path", "expires_at"}}`. With no live link
nothing is made and the answer is **204**.

### `GET /pods/{id}/stats` and `GET /pods/{id}/leaderboard`

A pod's numbers
([ADR 0220](decisions/0220-pods-groups-of-players-for-shared-stats.md) §6
and §7, slice 5 = [ADR 0217](decisions/0217-advanced-player-stats-per-deck-and-overall.md)
slice 7). Both are members only: **404** for a pod that does not exist
and for a caller who is not in it, **403** for a guest or the admin
token, **401** signed out, **503** with no database. `?range=all|90d|30d`
(default `all`; anything else **400**), by the game's end. Dispatched by
`podRead` (`lobby/pod_stats.go`), per-caller limited like the other pod
reads. Neither needs a switch of the *viewer's* own: the switch decides
what a member shows to others.

A **pod game** is an ended game where two or more *sharing* members sat
(a seat with a bot tier or an agent client is never a member's seat; a
deleted account never appears). Pod games include games from before the
pod was made.

**`/stats` response 200**

```json
{
  "id": "<uuid>", "name": "Thursday", "range": "all", "games": 7, "min_games": 5,
  "members": [
    { "user_id": "<uuid>", "display_name": "Ann", "you": true, "owner": true, "sharing": true,
      "pod_games": { "games": 7, "wins": 4, "losses": 3, "draws": 0, "avg_place": 2.1 },
      "overall":   { "games": 9, "wins": 5, "losses": 4, "draws": 0, "avg_place": 2.2 } },
    { "user_id": "<uuid>", "display_name": "Cal", "sharing": false }
  ],
  "win_kinds": [{ "kind": "combat", "games": 5 }],
  "turn_order": [{ "position": 1, "wins": { "n": 3, "of": 5, "rate": 0.6 }, "avg_place": 2 }],
  "head_to_head": [{ "a": { "user_id": "…", "display_name": "Ann" }, "b": { "user_id": "…", "display_name": "Bea" },
                     "games": 7, "a_wins": 4, "b_wins": 3, "others": 0 }]
}
```

- `members` is every member the caller may see, the caller included. A
  member who is not sharing has **no** `pod_games` or `overall`.
  `overall` is the member's record over every game in the range.
- `win_kinds` counts pod games by how they were won, once per game, most
  first. `turn_order` is the first-turn effect over sharing members' seats
  at four-seat pod games (a rate needs 3 games, `Rate`'s rule).
- `head_to_head` has one row per pair of **visible, sharing** members who
  sat together: how often each won a game the other did not; `others` are
  the rest, which a third seat won, nobody won, or the two won together as
  a team (#9022).

**`/leaderboard` response 200**

```json
{
  "id": "<uuid>", "name": "Thursday", "range": "all", "games": 7, "min_games": 5,
  "rows": [{ "user_id": "…", "display_name": "Ann", "you": true, "rank": 1, "win_rate": 0.571,
             "games": 7, "wins": 4, "losses": 3, "draws": 0, "avg_place": 2.1 }],
  "unranked": [{ "user_id": "…", "display_name": "Cal", "needs": 3, "win_rate": 0.5, "games": 2, "wins": 1, "losses": 1, "draws": 0, "avg_place": 2 }]
}
```

- `rows` are sharing members with at least **5** counted pod games,
  ranked by win rate, then average place (lower first), then games (more
  first). Equal rows share a rank. Every row carries its `games`.
  **Pod games only**: there is no all-games board (owner answer 7).
- `unranked` are sharing members under the minimum, closest first, with
  how many more games they `need`.

**Blocks (§6).** A member with a block with the caller, in either
direction, is not in the caller's `members`, `rows`, `unranked` or
`head_to_head`; the other rows keep their numbers and the ranks close up.
The pod's own numbers (`games`, `win_kinds`, `turn_order`) are counted over
**every** sharing member, hidden ones too, so a block hides a person and
does not rewrite the group's history.

### `PUT /admin/pods/{id}/name` and `DELETE /admin/pods/{id}` *(admin only)*

For a bad name that gets through the filter (ADR 0220 §8), behind
`requireAdmin`, which writes the `admin action` audit line. `PUT` takes
`{"name": …}` with the same rules as a member's rename (**200**
`{"id", "name"}`); `DELETE` deletes the pod (**204**). **404** for no such
pod. There is no pod list and no membership graph for admins.

## Scheduled tables (ADR 0215 slice 2)

A scheduled table is a table booked for a start time ([ADR 0215](decisions/0215-scheduled-games-discord-scheduled-events-and-rsvp-seats.md)).
It is a **plan**, a row in migration 0034's `scheduled_tables` with its
list in `scheduled_rsvps` (`server/internal/schedule`), until its **doors
open, 15 minutes before the start**. Then the scheduler
(`Lobby.RunSchedule`, `lobby/schedule.go`, every minute) makes an ordinary
lobby table from it and holds its seats. Slice 2 is the server; the
Discord event is slices 4 and 5, reminders slice 6.

**The site** (slice 3, `client/src/lib/scheduled.ts`): **Schedule a
table** beside New table opens the form at `#/scheduled/new` (date, time
and an IANA zone, the browser's own by default; players; length; the
create options), which sends `POST /scheduled`. Tables lists `GET
/scheduled` in a **Scheduled** section above Now. A plan's page,
`#/scheduled/{id}`, is public like its route: it shows the time in the
viewer's zone, with the host's when their clock differs, the counts, and
for a signed-in person Reserve a seat (or Join the waitlist), Leave and,
once the doors open, Take your seat (`POST …/claim`, then the table). The
host and the people on the list see the names; the host has Remove
reservation and Cancel table. A signed-out visitor's Sign in comes back to
the page. **Change table** (`PATCH`) edits the name, start and zone, players
and length before the doors open, and sends only what changed. After a move,
the people who reserved or were saved a seat before it see "Time changed. It
was …" on the page, and a shorter form on the row on Tables, until the doors
open (`moved_from` below).

Scheduling, reserving and claiming need a signed-in person. No credential
is **401**; a guest's seat or spectator session and the admin token are
**403** (`scheduled tables need an account…`). With no database every
route is **503**. Times are Unix milliseconds, UTC.

**The list** (§3). The host has a row of their own and holds seat 1; a
plan has `players` seats, 2 to 4, the host included. Before doors-open the
first `players` people in the order they reserved have a seat (`seat`),
and the rest are on the waitlist (`waiting`), in order. Leaving, a removal
or fewer players deals the seats again, so the first on the waitlist moves
up at once and a cut seat goes to the front of the waitlist. Reserving
again keeps your place; leaving and reserving again is the back. The host
may remove a reservation (`removed`): that person cannot reserve this
occurrence again. A person the host has blocked (ADR 0213 §3) is refused
with the same answer, `This table can't take your reservation` (**403**).

**Doors-open** (§1). The table is created as the host's (its creator, and
its named host until they sit down), with the plan's name and create
options: Planechase, Vanguard, Rank cards, Casual, the last setup's settings (not its bots: the
seats are held; the setup is read now, and one of a format other than Commander is
skipped, since a scheduled table is a Commander table), the voice room, #lfg and results. Nobody is seated, the host
included. Opening skips the open-table cap and the create rate limit but
not the load cap: a full server is tried every minute until the grace
ends, and then the plan is `missed`. After a restart, a plan more than an
hour past its start is `missed` instead of opened.

**Holds** (§3). At doors-open every `seat` becomes `held` until **10
minutes after the start** (the grace). A held seat counts as taken for
everyone but its holder: a join by the invite link (**409**
`seats_reserved`, [above](#post-gamesidjoin)), a bot (the same), the #lfg
post (holds count as seated, and a table whose every free seat is held
posts nothing) and the start (**409** `seats_held` until the host confirms,
[above](#post-gamesidstart)). The table has the plan's number of seats.
Its meta says so in `max_seats` when that isn't four, with `held_seats`, how
many are held, and `held_until`, when the last hold runs out (Unix ms); both
are absent with none held, and who the seats are for is never there.
The holder takes the seat with [`POST /scheduled/{id}/claim`](#post-scheduledidclaim)
or the invite link, and becomes `seated`. A seat nobody holds or sits in
(someone left, or a hold lapsed) goes to the first on the waitlist, held
until the grace ends or for **10 more minutes**, whichever is later. When
the grace has ended and no hold is left, the plan is `settled`; if the host
chose `fill_bots`, every seat still empty gets a bot: the host's last
setup's bots first, then the heuristic tier on the catalog's decks. A
table that starts, closes or goes away settles its plan at once, and the
holds lapse.

**Nobody came** (§7, ADR 0211's amendment). A scheduled table with no
person seated **an hour after its start** is closed as `idle_lobby` by the
idle sweep.

**Limits** (§12): 3 upcoming plans a host, 50 on the server (`The
calendar is full`), at least 30 minutes and at most 30 days ahead, 3 moves
a plan, nothing changed after doors-open. A new plan and a move spend the
create bucket `POST /games` spends (1 per 30 s, burst 3). The other writes
share a per-person bucket of 1 a second, burst 5; `GET /scheduled` one of
2 a second, burst 10; `GET /scheduled/{id}` one of 2 a second, burst 10,
per client address.

**Kept** until 24 hours after the start, or 24 hours after a cancel
(`schedule.Keep`), then deleted with its list. Account deletion deletes the
plans the person hosts (cancelling the upcoming ones) and every RSVP of
theirs, by account and by Discord id.

### The plan

Every route but `GET /scheduled` answers a plan:

```json
{
  "id": "<uuid>", "name": "Friday pod", "host": "Ann", "host_zone": "America/New_York",
  "starts_at": 1793998800000, "ends_at": 1794009600000,
  "doors_open_at": 1793997900000, "held_until": 1793999400000,
  "length_minutes": 180, "players": 4, "status": "scheduled",
  "open_seats": 1, "waitlist": 2,
  "options": { "voice_room": true, "lfg": true, "fill_bots": true },
  "is_host": true, "moves_left": 3, "discord_event": "posted",
  "game_id": "<uuid, once the doors opened>",
  "you": { "state": "seat", "position": 1 },
  "list": [
    { "display_name": "Ann", "state": "seat", "host": true, "you": true, "discord_id": "…" },
    { "display_name": "Bea", "state": "waiting" }
  ]
}
```

- `status`: `scheduled`, `open` (the table exists and its holds run),
  `settled`, `cancelled` or `missed`.
- `state`: `seat`, `waiting`, `held` (with `held_until`), `seated`,
  `lapsed` or `removed`.
- `open_seats` and `waitlist` are for everyone. `list` and `game_id` are
  for the host and the people on the list (§11); `discord_id` on each row,
  `moves_left` and the removed rows are the host's only.
- `moved_from` is the start before the plan's last move (#8877, migration
  0050), on this answer and on `GET /scheduled`, only while the plan is
  `scheduled` and only for a caller whose reservation, or whose saved seat,
  is older than the move. The host, a stranger and someone who reserved since
  never get it. Only a new `starts_at` is a move, and moving straight back to
  the start before the last move clears it.
- `source` on a row is `discord` when that person's latest action was
  Interested on the Discord event (slice 5); the page shows "Reserved in
  Discord". A member with no account has an empty `display_name`.
- `discord_event` is the host's only, and only where the Discord event
  mirror is on (`CMDCTRL_DISCORD_SCHEDULED_EVENTS`, slice 4): `pending`
  until the event is made, `posted` once it is, `unavailable` when Discord
  refused it (the bot's role lacks Create Events, or Discord kept failing).
  A plan whose doors have opened keeps its event; a settled, cancelled or
  missed plan has none to report. How the event follows the plan:
  [discord-bot.md](discord-bot.md#scheduled-events-adr-0215). `you` is the
  caller's own row, with `position` counted from 1 within the seats or
  within the waitlist.

### `POST /admin/scheduled-events/{event_id}/rsvps` (admin only)

The bot forwards an Interested added or removed on a scheduled table's
Discord event (ADR 0215 §5, slice 5): `{"discord_id": "…", "interested":
true, "at": <Unix ms the bot heard it>}`. Answers `{"outcome": …}`:
`reserved` (on the list, or kept their place), `left`, `unchanged` (not on
the list, the host, or a newer site action of theirs stands) or `refused`
(the host removed or blocked them; nothing says so to them). `404` when no
plan owns the event. One RSVP per person, keyed by Discord id, with source
`discord`; a member with no account is stored with no `user_id`, until 24
hours after the start, sooner when they remove Interested, leave or are
banned.

### `POST /admin/scheduled-events/{event_id}/discord-change` (admin only)

The bot forwards an edit (`{"status": <Discord's status>}`) or a delete
(`{"deleted": true}`) of our event. A delete or a cancel of a plan still
waiting for its doors cancels it, with a #mod-log line: `{"outcome":
"cancelled"}`. Any other edit is put back by the mirror's next pass:
`put_back`. `ignored` otherwise; `404` when no plan owns the event.

### Series and regulars (slice 8)

`POST /scheduled` takes `every_weeks` (1 weekly, 2 every other week)
to make the plan the first occurrence of a series (migration 0045,
`schedule/series.go`). The series keeps the weekday and the local time
in the host's zone, so the start stays put across a daylight-saving
change. Moving one occurrence leaves the series where it was: the next
is on the series' own weekday and time. A moved plan's first slot is not
stored, so after a move of four days or more the next one can land a
week off. The next occurrence is made when the current one opens, is
cancelled on its own, or is missed; a series so has one upcoming
occurrence, the only one counted against the host's three. A plan's view
carries `series: {every_weeks, regular, regulars}` (`regulars` is the
host's only).

- `PUT /scheduled/{id}/regular` is **Every week**: a standing
  reservation, put in first on each new occurrence's list in the order
  people became regulars, and a reservation on this one too. Two missed
  occurrences in a row (a hold that lapsed) drop it; an occurrence
  already made keeps the place as a plain reservation.
  `DELETE /scheduled/{id}/regular` withdraws it and keeps this
  occurrence's place. The host gets **409** (`ErrIsHost`), a one-off
  **409** "this table does not repeat".
- `DELETE /scheduled/{id}/series` (host) ends the series: its upcoming
  occurrence is cancelled, and the series and its regulars are deleted.

### Acting for a Discord member (`/c2-schedule`, slice 7)

`GET /scheduled`, `POST /scheduled` and `DELETE /scheduled/{id}` take
`?as_discord_id=<snowflake>` from the admin credential (the bot's
session) only: the route then runs as that member's account, exactly as
if they had used the site, with their caps and their create bucket. No
account, or an account whose last sign-up gate answer was not
"admitted" while the gate is on: **403**. `GET /scheduled` answers
`last_zone`, the zone of the member's most recent plan, which
`/c2-schedule` uses when no zone is given. The admin credential with no
`as_discord_id` may read `GET /scheduled` (counts only, for
`/c2-games`).

### `GET /scheduled`

Signed in. `{"plans": [...], "max_upcoming_per_host": 3}`: the plans that
are scheduled, open, or cancelled or missed and not yet deleted, with
counts and `you` but no `list`, your own plans and reservations first, each
part by start.

### `POST /scheduled`

```json
{
  "name": "Friday pod", "starts_at": 1793998800000, "zone": "America/New_York",
  "players": 4, "length_minutes": 180,
  "voice_room": true, "lfg": true, "results": false, "planechase": false,
  "vanguard": false, "ranks": false,
  "casual": false,
  "setup": "last", "fill_bots": true,
  "friends": ["<user uuid>"]
}
```

**201** with the plan. `starts_at` and `zone` (an IANA name) are required;
`players` defaults to 4, `length_minutes` (120, 180 or 240) to 180; a
blank `name` is a generated one. **400** for a start too soon or too far,
a bad zone, length, players or setup, or a name the filter refuses (`code:
"name_not_allowed"`); **409**
for a fourth upcoming plan or a full calendar; **429** past the create bucket.
`friends` (slice 9) saves a seat for each, at most `players` − 1: **400**
for more, or for yourself; **404** for anyone who is not your friend or
who blocked you, **403** for someone you blocked.

### `GET /scheduled/{id}`

**Public by id**: it is the Discord event's link. A session, when there is
one, says who is asking. **404** for no such plan.

### `PATCH /scheduled/{id}`

The host, before doors-open. Any of `name`, `starts_at`, `zone`,
`players`, `length_minutes` and the options (each option on its own).
A new `starts_at` is a move: **409** after three, **400** into the next 30
minutes, **429** past the create bucket. **403** for anyone else; **409**
once the doors are open (`…this is a table now…`) or the plan is closed.

### `DELETE /scheduled/{id}`

Cancel: the host, or an admin, who can cancel any plan (an `admin action`
line and a #mod-log entry). **200** with the plan, `status: "cancelled"`.
**409** once the doors are open: it is a table, closed with the table's own
controls.

### `PUT /scheduled/{id}/rsvp` and `DELETE /scheduled/{id}/rsvp`

Reserve a seat, and leave. **200** with the plan. Reserving an open plan
puts you on the waitlist, and a free seat is held for you at once. **409**
for the host (`You're the host: you hold seat 1.`) and a closed plan;
**403** for a removed or blocked person; **404** leaving a list you are
not on. Leaving after doors-open passes your seat down the waitlist at
once.

### `DELETE /scheduled/{id}/rsvps/{discord_id}`

The host removes a reservation (`discord_id` from the host's `list`).
**200** with the plan; **403** for anyone else; **404** for someone not on
the list; **409** for the host's own row.

### `POST /scheduled/{id}/claim`

Take your seat, with no invite token: the hold is the credential. **200**
with a seat session, as [`POST /games/{id}/join`](#post-gamesidjoin)
answers. **409** before the doors open, for a closed plan, for someone who
holds no seat (`you don't hold a seat at this table`) or who is already
seated; **503** at the connection cap.

### Seats saved for friends (slice 9)

[ADR 0215](decisions/0215-scheduled-games-discord-scheduled-events-and-rsvp-seats.md)
slice 9 and owner decision 16, `lobby/scheduled_friends.go`,
`schedule/saved.go`, `scheduled_saved` (migration 0049). The host saves a
seat for a friend, at scheduling (`friends` on `POST /scheduled`) or later:

- `POST /scheduled/{id}/saved` `{"user_id": "<uuid>"}`: the host, before
  the doors open, while a seat is free. **200** with the plan; saving it
  again changes nothing. **403** for anyone else, or for someone you
  blocked; **404** for someone who is not your friend or who blocked you;
  **409** when every seat is taken or saved (`every seat is taken or
  saved`), for someone already on the list, and once the doors are open.
- `DELETE /scheduled/{id}/saved/{user_id}`: the host takes it back; the
  friend is not told. **200** with the plan; **404** when none is saved
  for them.

A saved seat counts as taken (`open_seats`, the Discord event's counts)
ahead of the list. The friend sees it on
[`GET /me/friends`](#get-mefriends) as `scheduled_invites` and on the plan
as `you.state: "saved"`, and gets a "Friend requests and invites" DM where
they turned that on. They answer with the plan's own routes:
`PUT /scheduled/{id}/rsvp` takes it, dated when it was saved, so ahead of
everyone who reserved since (Interested on the Discord event does the
same); `DELETE /scheduled/{id}/rsvp` declines it, and the seat passes
down the list. The host's view carries `saved`:
`[{"user_id", "display_name", "since"}]`. At doors-open every seat still
unanswered goes back to the list. A block or an unfriend between the host
and the friend drops it, and so does deleting either account. `PATCH` to
fewer players than the host and the saved seats is **409** (`take back a
saved seat before making the table smaller`).

## Session lifetimes (ADR 0110 §1)

One rule for every route that mints a session
([ADR 0110](decisions/0110-remember-me.md) §1, S55, reversing
[ADR 0051](decisions/0051-user-database.md) sub-PR 7's "seat sessions
keep `CMDCTRL_SESSION_TTL`"). It lives in one function, `issueFor`
(`server/internal/lobby/session_ttl.go`):

| The new session | Lifetime | Routes |
|---|---|---|
| has a `user_id`, and came from a Discord sign-in | `CMDCTRL_IDENTITY_TTL` (30 days by default) | `GET /auth/discord/callback`, all three branches: the login page's identity session, the invite link's seat, and linking Discord to a seat |
| has a `user_id`, and renews one more than half spent | `CMDCTRL_IDENTITY_TTL` from now, same principal | [`POST /me/session`](#post-mesession-adr-0110-1-items-5-and-6-s55) |
| has a `user_id`, and came from a signed-in session | **the source session's own `expires_at`**, to the millisecond | `POST /games/{id}/join`, `POST /join`, `POST /games/{id}/spectate`, `POST /me/games/{id}/session`, `POST /games/practice`, and `POST /games/{id}/reclaim` redeemed by the seat's own user |
| has no `user_id` | `CMDCTRL_SESSION_TTL` (12 hours by default) | guest seats and spectators, `POST /admin/login`, a reclaim ticket on its own |

So joining, watching, practising or reclaiming a seat never shortens a
sign-in and never extends one. Only a new Discord sign-in, or the
renewal on use behind `POST /me/session`, extends it. Every session with a `user_id` can be
revoked (`POST /logout/everywhere`, below), which is what makes the
long lifetime safe. The `identified` session on a deployment with no
database has no `user_id` and still lasts `CMDCTRL_IDENTITY_TTL`, as it
did before.

**A signed-in spectator keeps their user** (§1 item 2):
`POST /games/{id}/spectate` with a signed-in session (cookie or bearer)
mints a `spectator` session that carries the caller's `user_id` and
`discord_*` fields, labelled with their Discord display name (a typed
`name` is for guests). `/me/*` keeps answering for it, the WebSocket
binding carries the user, and signing out everywhere closes it. A
guest spectator is unchanged.

## Signing out

### `POST /logout`

No credential required. Clears the session cookie and asks the
authenticator to revoke the presented token. Under HMAC sessions that
revoke is advisory ([ADR 0044](decisions/0044-surviving-a-deploy.md)
decision 3): a copy of the token held elsewhere stays valid until it
expires. Always **204**.

### `POST /logout/everywhere`

Requires a session **with a user**: a Discord sign-in, or a seat
claimed from one. Withdraws every session that user holds, in every
browser, including the caller's. It sets `users.sessions_invalid_before`
to now, ends their admin mode if it was on (in the same statement, ADR
0112 §2 item 7), closes the user's open game WebSockets, and clears the
cookie ([ADR 0051](decisions/0051-user-database.md) decision 6). From then on,
any token of theirs issued at or before that instant fails with
`401 {"error":"session revoked"}`, on every route and on the WS upgrade.
A new Discord sign-in works straight away.

The route only acts on the caller's own user. There is no way to name
another one.

**Response 204**, with a `Set-Cookie` that evicts the session cookie.

**Errors**

| Status | Reason |
|---|---|
| 401 | no session, or one that is already expired or revoked |
| 403 | the session has no user: admin, guest seat or guest spectator, or any session on a server with no database. `POST /logout` is their sign-out |
| 404 | the user row no longer exists |
| 503 | the server has a user session but no revocation list (not a production configuration) |

### `DELETE /me/account` (ADR 0149, #2983)

Self-serve account deletion: the caller deletes their own account. Body
`{"confirm": "delete my account"}`; the server checks the phrase, case-
and space-insensitively. The route names no account (the user id is the
session's), so only the caller's own can be deleted, and an admin gets
no extra reach.

It removes the person's decks, deck-request history, playmats (rows and
image files), synced settings, last table setup, notification switches,
and the Discord
identity (id, name, avatar hash, encrypted refresh token); turns every
seat they held into `"Deleted player"` in the lobby, the live room, the
games' files on disk (crash dump, replay, restore point; the game log's
lines and any prompt or label that names them included) and the
database; scrubs the `users` row to a tombstone (`deleted_at` set, name
`"Deleted player"`, session watermark stamped); revokes every session
and closes open sockets; and clears the cookie. It does not delete the
`users` row, the games, or anything the other players keep. GitHub
issues already filed are public and stay.

**Response 204**, with a `Set-Cookie` that evicts the session cookie.

| Status | Reason |
|---|---|
| 400 | the confirmation phrase is missing or wrong |
| 401 | no session, or one that is expired or revoked |
| 403 | the session has no user: a guest seat, a spectator link, the admin token, or any session on a server with no database |
| 404 | the account no longer exists |
| 409 | the person holds a seat at a table that has not ended; the message names it. Nothing was changed |
| 410 | the account was already deleted |
| 429 | one try every ten seconds, burst three, per caller |
| 503 | the server has no user database |

The audit line `account deleted` carries the user id and counts, never a
name or a Discord id. The client's deletion dialog (the account menu)
and the privacy page (`#/privacy`) both call this route.

### `POST /admin/users/{id}/revoke-sessions` *(admin only)*

ADR 0051's "admin remove-user". It does what the name says and nothing
more: the same revocation as `/logout/everywhere`, for the user `{id}`,
including the end of their admin mode. Every row stays: the user, identities, seats, games and decks. The
person can sign in with Discord again. Admin sessions have no user and
are unaffected, including the caller's.

**Response 200**

```json
{
  "user_id": "<uuid>",
  "sessions_invalid_before": "2026-09-19T12:00:00.123Z",
  "sockets_closed": 2
}
```

**Errors**

| Status | Reason |
|---|---|
| 400 | `{id}` is not a uuid, or is the zero uuid |
| 401 | no session |
| 403 | caller is not an admin |
| 404 | no such user |
| 503 | no user database (`CMDCTRL_DATA_DIR` empty) |

### `POST /admin/discord-members/{discord_id}/revoke-sessions` *(admin only)*

Ban sync ([ADR 0156](decisions/0156-a-front-door-site-shell-front-page-and-a-discord-gate.md),
amendment 2026-10-29, #3325). The gateway bot calls it, with its admin
session, when the C2 server bans a member, takes the player role away
or sees them leave (with `CMDCTRL_DISCORD_BAN_SYNC=1` in the bot's
environment; see [docs/discord-bot.md](discord-bot.md)). It looks the
account up by Discord id and runs the same revocation as
`POST /admin/users/{id}/revoke-sessions`, then records the refusal as
the account's last gate answer (`not_member` for a ban or a leave,
`no_role` for the role) and posts a "Sessions revoked by ban sync" line
to the mod log when it is set. Rows stay, as for the other route.

**Request**

```json
{ "reason": "banned" }
```

`reason` is `banned`, `role_removed` or `left`.

**Response 200**

```json
{ "outcome": "revoked", "sockets_closed": 1 }
```

`outcome` is one of:

| Outcome | Meaning |
|---|---|
| `revoked` | sessions ended, the answer recorded, the mod log told |
| `no_account` | no account has that Discord id; nothing done |
| `exempt` | an allowlisted admin (`CMDCTRL_DISCORD_ADMIN_USER_IDS`) or an account on `CMDCTRL_DISCORD_GATE_EXEMPT_USER_IDS`; nothing done |
| `gate_off` | the sign-up gate is off on this server, so the role admits no one; nothing done |
| `already_out` | the account's last gate answer is already a refusal and it has not signed in since; nothing done, so a ban followed by its member-remove revokes and logs once |

Calls are serialized, so two events for one person cannot both revoke.
The answer names no account.

**Errors**

| Status | Reason |
|---|---|
| 400 | `{discord_id}` is not a Discord id, or `reason` is not one of the three |
| 401 | no session |
| 403 | caller is not an admin |
| 503 | no user database, for an account that exists (cannot happen in practice) |

---

## Moderation (#2984)

Basic tools for tables strangers share
([ADR 0075 §2.6](decisions/0075-table-settings-and-host-controls.md)): a
name and chat filter, remove-and-block, and report a player. There is no
external service, no account ban and no automatic action against anyone:
the filter stops the casual, the block is per table, and a report is a tip
to the person who runs the server.

### The name and chat filter

A small hand-kept denylist of slurs and a few direct abuse phrases
(`server/internal/moderation/denylist.txt`; its header says what it covers
and how to add to it), with normalisation: case, diacritics, look-alike
letters, leetspeak (`n1gg3r`), zero-width characters, stretched letters
and letters spaced out one or two at a time. It is **not** a profanity
filter: ordinary swearing and trash talk pass. A test holds it clear of
every Magic card name, in the Scryfall dump (`CMDCTRL_SCRYFALL_DUMP`) and
in the catalog.

- **Display names** (a guest's typed name, or the Discord display name
  shown on a seat): a name on the list is refused with **400**
  `{"error": "that name isn't allowed here; pick another", "code":
  "name_not_allowed"}` and nothing is seated. For a Discord seat the
  global name is tried first; if only it is listed the username stands in,
  and if both are the join is refused with `your Discord display name
  isn't allowed here; change it on Discord and sign in again` (same code).
- **Table names** (`POST /games` with an explicit `name`): the same 400.
  The generated names are hand-written and checked, and a creator's own
  display name is left out of the personal templates if it is listed.
- **Chat**: a listed word is **masked** with asterisks before anyone sees
  the line, the sender included, and the rest of the message goes out.
  Masking rather than refusing: a false positive costs one word, not the
  message, and the sender is not told which word to rephrase around. Bot
  lines are not filtered. See [protocol.md, chat](protocol.md#chat-both-directions--added-in-s07).

### Remove and block

`DELETE /games/{id}/seats/{player_id}?block=true` removes the seat (the
routes and authority are those above: the host, creator or an admin on an
unstarted table; an admin alone on a started game) **and** blocks it from
this table. A blocked person who tries again, through the invite link or
the Discord sign-in flow, is refused **403** `{"error": "you were removed
from this table and can't take a seat here again", "code":
"blocked_from_table"}`. The refusal comes after the invite is checked, so
only someone holding a valid invite sees it, and it does not say who
blocked them.

What a block keys on, and so what it holds against:

| The removed seat was | Blocked by | A person gets back in by |
|---|---|---|
| signed in with Discord | their account and their Discord id | nothing short of a different Discord account; **or** signing out and joining as a guest under another name |
| a guest | their name, folded (case, spacing, accents, leetspeak: `Bob`, `b0b` and `B O B` are one guest; `Player 2` and `Player 6` are two, except to a block saved before #8920, which still matches the old, looser way) | typing a different name |

A guest has no account, no stable id and no address the server keeps, so
a name is all there is; the block is a speed bump for them, not a wall. A
name block never touches a signed-in joiner: two people called "Alex" on
Discord are two people. **Rotating the invite is the wall**
([`POST /games/{id}/invites/rotate`](#post-gamesidinvitesrotate-creator-or-admin)),
and the Remove control says so.

A block is **per table**, stored with it (`table_blocks`, migrations
0016 and 0017) so a restart does not lift it, and it is deleted with the
table. It is **listed and can be lifted** (below, #3113). A block made
against a spectator also stops that person taking a seat, and a block made
against a seat also stops them watching: the keys are the table's, whatever
the person was doing when they were made. Deleting an account removes
every block *entry* that names that account or its Discord id, with the
display name kept in it.

### `GET /games/{id}/blocks` and `DELETE /games/{id}/blocks/{block_id}`

Who this table has blocked, and lifting one (#3113).

**Who may call them: the same split as removing a seat.** The table host,
the game's creator or an admin on a table that has **not started**; an
admin alone on a started or ended one. The host and the creator are
answered **409** there (as `DELETE /games/{id}/seats/{player}` answers
them), another seat or a spectator or a signed-in stranger **403**,
anonymous **401**, an unknown table **404**.

```json
{ "blocks": [
  { "id": "<opaque>", "label": "Dave", "kind": "account", "created_at": 1791868000000 },
  { "id": "<opaque>", "label": "bob",   "kind": "guest",   "created_at": 1791868100000 }
] }
```

One line per **removal**, not per identity: a signed-in person's account
and Discord id are two rows and one line. `label` is the account's display
name as the table knew it, or a guest's **folded** name (`Bob`, `b0b` and
`B O B` list as `bob`); it is never a Discord id and never a user id.
`kind` is `account` or `guest`, so the list can say what the block holds
against (an account; or only a name). A spectator removed *without* "also
block", and a guest spectator who gave no name, are not lines: there is
nothing to lift.

`DELETE` removes every row of the entry and answers **200** with the list
as it now stands; **404** when the table has no such entry. The person can
take a seat or watch again, if they still hold an invite. Lifting an entry
also lifts the spectator-session marker written with it, so a spectator
session the table killed with "remove and block" works again.

Both are in the client: the host and the creator see the list on their
waiting table's card, and an admin on any table's card in the lobby and on
the Games view's table page.

### `POST /games/{id}/reports`

A seated player reports another human seat at the same table, or a
**spectator** watching it (#3113). The session must be the seat's own (an
admin token, a spectator and a seat at another table get **403**).

```json
{ "player_id": "<the reported seat's player id>", "reason": "slurs in chat" }
{ "spectator_id": "<a spectator's id from GET /games/{id}/spectators>", "reason": "slurs in chat" }
```

Name exactly one (**400** for both). A spectator must have a socket open at
the table when the report is filed (**404** otherwise); the report is the
same record in the same list, with the reported line reading `<name>
(spectator)`.

**Response 201** `{"id": "<report id>"}`. The report keeps both seats'
names and account ids, the table's name, the reason (at most 300
characters), and up to 10 recent chat lines (everyone's, with the seat
names they were written under, already masked, and whether the reported
player wrote each). Nobody is notified, the
reported player is not told, and nothing happens to them automatically.

**Rate limit:** per reporter (their account, or their seat for a guest),
a burst of **3** then one every **5 minutes**. A refused attempt still
spends a token. Over it: **429**.

| Status | Reason |
|---|---|
| 400 | no reason, a malformed `player_id` / `spectator_id`, or both named |
| 401 | no session |
| 403 | not a seat at this table (an admin token, a spectator, another table's player, or a removed seat) |
| 404 | no such table, or the spectator is not watching it |
| 422 | your own seat, a bot, or a player who is not at this table |
| 429 | too many reports |

Chat is not stored anywhere else. The last 20 lines of each table are
held in memory (`ws.RecentChatLimit`) only so a report can attach them,
and are gone when the server restarts.

### Spectators: `GET /games/{id}/spectators`, `DELETE /games/{id}/spectators/{spectator_id}`

A spectator holds no seat, so until #3113 nothing could be done about one
short of rotating the spectator invite. Each spectator session now carries
a random **spectator id** (`Principal.SpectatorID`, minted at
`POST /games/{id}/spectate`, signed into the token), and the hub knows
which sessions have a socket open at a table. Both routes work from that:
"who is watching" is a session with a live socket, one line however many
tabs it has open. A session minted before this existed has no id and
cannot be listed, reported or removed until it expires.

`GET` lists them, for a **seat of that table** or its host, creator or an
admin (**403** otherwise):

```json
{ "spectators": [{ "id": "<session id>", "name": "Eve", "signed_in": true, "since": 1791868000000 }] }
```

`name` is what the spectator typed, or their Discord display name when
signed in, put through the name filter; `"Spectator"` when there is none
or it is refused. No user id and no Discord id is served. An admin's own
socket is never listed.

`DELETE ...?block=true` removes one (**404** when they are not watching):
the **host, the creator or an admin**, in **any game state**. The owner's
rule that a started game's *seats* are the admin's alone (#3093) protects
the game: removing a seat concedes a player out of it. A spectator is not
in the game, so removing one changes nothing a player can see or lose, and
making the host wait for an admin to silence a chat-spammer mid-game would
defeat the point.

It ends that session at this table (`auth.WithSeatCheck` refuses it on
every request and upgrade, with the same `removed from table` 401 a
removed seat gets) and closes its sockets with code 1000 and reason
`removed from table`, which the client shows as "You were removed from
this table." The session marker is a `table_blocks` row (kind
`spectator`, migration 0017), so a restart does not bring it back. With
`?block=true` the spectator's identities are blocked too, exactly as a
seat's: account and Discord id for a signed-in spectator, the folded name
for a guest who gave one. A block on an account, made here or with its
seat, also ends every spectator session that account has at the table, in
any browser; a block on a guest's name is checked only when someone joins
or starts watching. The answer is **200**
`{"blocked": bool, "spectators": [...]}`; `blocked` is **false** when a
block was asked of a guest who gave no name, who has no identity a block
can hold: they can come back with a new session while the spectator link
works, so rotate it
([`POST /games/{id}/invites/rotate`](#post-gamesidinvitesrotate-creator-or-admin)).

A blocked person who tries to watch is refused **403**
`{"error": "you were removed from this table and can't watch it again",
"code": "blocked_from_table"}`.

### `GET /admin/stats` *(admin only)*

Game statistics across every game, for the admin **Stats** tab
(`#/admin/stats`; [ADR 0165](decisions/0165-game-statistics-a-record-derived-from-every-finished-game.md)
§8). `requireAdmin`, so an allowlisted person in player mode gets a
non-admin's 403 and a signed-out caller a 401. Read-only. With no stats
store it answers an empty overview.

```json
{
  "totals": { "games": 40, "live": 38, "replay": 2, "log_complete": 39, "log_incomplete": 1, "unrecorded": 3 },
  "coverage": [
    { "version": 1, "games": 4, "frames_complete": 0, "frames_incomplete": 0 },
    { "version": 2, "games": 36, "frames_complete": 34, "frames_incomplete": 2 }
  ],
  "win_kinds": [{ "kind": "combat", "games": 21 }, { "kind": "combo", "games": 6 }, { "kind": "concession", "games": 5 }],
  "combo_rules": [{ "kind": "loop", "games": 2 }, { "kind": "repeats", "games": 4 }],
  "makeup": { "people_only": 22, "with_bots": 15, "bots_only": 3 },
  "recent": [{ "game_id": "<uuid>", "name": "Friday night", "ended_at": 1791868000000, "turns": 21, "rounds": 6, "source": "live" }],
  "people": [{ "name": "Alice", "kind": "account", "games": 12, "wins": 4, "losses": 7, "draws": 1, "avg_place": 2.4 }],
  "commanders_by_games": [{ "name": "Atraxa, Praetors' Voice", "games": 8, "wins": 3, "losses": 5, "draws": 0, "avg_place": 2.1 }],
  "commanders_by_wins": [],
  "cards": [{ "name": "Sol Ring", "casts": 61, "games": 30 }]
}
```

- `totals.unrecorded` counts ended games with a `games` row and no
  record: run `statsbackfill` to fill them in.
- `coverage` is the version-2 coverage ([ADR 0217](decisions/0217-advanced-player-stats-per-deck-and-overall.md)
  §9): one entry per `stats_version` in use, oldest first, with how many
  of its records read the game's replay whole (`frames_complete`) and how
  many did not (a replay missing or cut short). A version-1 record counts
  in neither. Records below the current `gamestats.Version` are what one
  `statsbackfill` run brings up to date.
- `win_kinds` counts games by how they were won (ADR 0217 §3: `combo`,
  `concession`, `win_effect`, `poison`, `commander_damage`, `combat`,
  `noncombat`, `decking`), in that order, leaving out kinds with no
  games. `combo_rules` counts the combo wins by the rule that fired
  (`loop`, `repeats`, `actions`, `combats`). `makeup` counts recorded
  games by their seats: every seat a person (guests count), people and
  bots, or every seat a bot or agent. All three are aggregates and name
  no game or person.
- `people` is keyed by account (its display name), else a guest's seat
  name (`kind: "guest"`), else a bot tier (`"bot"`). The counting rules
  are `GET /me/stats`'s: only a win, loss or draw counts, and
  `avg_place` is over seats that have a place.
- Commanders are the seat's commander names joined with ` / `. Every list
  is capped at 25 rows (`gamestats.AdminListMax`): `recent` newest first,
  `people` and `commanders_by_games` most games first,
  `commanders_by_wins` most wins first, `cards` most casts first.

### `GET /admin/stats/advanced` *(admin only)*

The advanced-stats setting's admin listing
([ADR 0217](decisions/0217-advanced-player-stats-per-deck-and-overall.md)
owner answer 1), for the admin **Accounts** tab. `requireAdmin`, so an
allowlisted person in player mode gets a non-admin's 403 and a
signed-out caller a 401. Read-only; it reads no one's stats. 503 with no
database.

```json
{
  "default": { "on": false, "stored": false },
  "accounts": [
    { "user_id": "<uuid>", "choice": "on", "set_by": "admin", "advanced": true, "updated_at": 1793800000000 }
  ]
}
```

- `default.on` is the server's default; `stored` is `false` while no
  admin has set one, and `on` is then `gamestats.AdvancedDefault`
  (off). `updated_at` is present once stored.
- `accounts` is every account whose switch is set (`choice` `on` or
  `off`), newest change first, with `set_by` `self` or `admin`. Every
  account not listed follows the default. At most 1,000 rows, then
  `"truncated": true`.

### `PUT /admin/stats/advanced-default` *(admin only)*

Stores the server's advanced-stats default, `{"on": true}` or `{"on":
false}` (anything else is a 400), for everyone whose switch is unset.
Anyone who switched it themselves, on or off, keeps their answer.
Answers the stored `default` object above. `requireAdmin`; besides its
`admin action` line for the route, it logs `admin action` with `action="advanced
stats default set"`, `on` and the admin's id. 503 with no database.

### `PUT /admin/users/{id}/advanced-stats` *(admin only)*

An admin switches advanced stats on or off for one person, `{"on":
true}` or `{"on": false}` (ADR 0217 §2). It is stored as set by
`admin`, and the person can still switch it off at `PUT
/me/stats/prefs`. It reads no stats. Answers that person's line of the
listing above. 400 for a bad id or body, 404 for an unknown or deleted
account, 503 with no database. `requireAdmin`; it logs `admin action`
with `action="advanced stats set"`, the person's `user_id`, `on` and
the admin's id.

### `GET /admin/reports` *(admin only)*

The reports, newest first, for the admin **Reports** tab (`#/admin/reports`).
`requireAdmin`, so an allowlisted person in player mode gets a non-admin's
403. Works with or without the user database.

```json
{
  "retention_days": 90,
  "reports": [{
    "id": "<uuid>", "created_at": 1791868000000,
    "game_id": "<uuid>", "game_name": "Friday night",
    "reporter": { "player_id": "<uuid>", "user_id": "<uuid, signed-in only>", "name": "Alice" },
    "reported": { "player_id": "<uuid>", "name": "Bob" },
    "reason": "slurs in chat",
    "excerpt": [{ "author": "Bob", "text": "you are ********", "at": "2026-10-13T11:51:00Z", "reported": true }]
  }]
}
```

`reported` on a chat line says whether the reported player or spectator
wrote it, decided when the report is filed by seat or spectator session,
never by name: two guests can share one. It is absent on every line of a
report filed before the server kept it (#8862), and the tab then marks
none.

A report is removed **90 days** after it is filed (`lobby.ReportRetention`,
swept every 6 hours and on every filing and read), or sooner, oldest
first, past 500 (`lobby.ReportMaxRows`). It outlives its table.
Deleting an account removes the reports that person filed or is the
subject of. The privacy page states all of this.

### `DELETE /admin/reports/{id}` *(admin only)*

Dismiss a report: **204**, **404** if there is none, **400** for a
malformed id. It removes the report from the list and does nothing else
to anyone.

## Admin views (ADR 0124)

Read-only views of accounts and tables for an admin: the shared token,
or an allowlisted person in admin mode. They are what the Grafana
Overview's tiles link to, through the client's `#/admin/…` pages
([ADR 0124](decisions/0124-admin-views-accounts-games-and-who-is-on-now.md)).

- **Who may call them:** `requireAdmin`, like every admin route. No
  session is a 401. Any other session is a 403 `{"error":"admin only"}`,
  and an allowlisted person in player mode gets that same 403.
- **No database:** each of the four answers 503 `admin views need the
  user database, and this server has none`.
- **Times** are Unix milliseconds, absent when unknown. Every answer has
  `generated_at`.
- **Filters:** a missing or empty parameter means "any". An unknown value
  is a 400 whose error names the parameter.
- **What is never served:** Discord snowflakes as a field (an
  `avatar_url` path contains one, as it does everywhere the site shows an
  avatar), refresh tokens, scopes, invite tokens and hashes, reclaim
  tickets, deck lists, deck-request requesters, synced settings, table
  setups, admin mode and allowlist membership.
  `TestAdminViewsServeOnlyTheirFields` pins each route's fields.
- **The database is the record and memory the overlay.** History comes
  from SQL. A table's room in memory (`loaded`) gives its fresher state,
  its seats' kinds, agent clients and host, and practice tables, which
  have no row.
- **Logging:** each request is one `admin action` line with the method
  and path, never the query string, so a filter is never logged.
- **No rate limit** of their own: only admins reach them, and every query
  is bounded.

### `GET /admin/users`

Every account, one row each, at most 1,000; past that `truncated` is
`true`. Sorted playing now first, then by the latest play, then by the
latest sign-in, newest first.

| Parameter | Values |
|---|---|
| `played` | `1d`, `7d` or `30d`: an account seated at a started table whose end (`ended_at`, else `archived_at`) is in the window, or seated at a running table now. Exactly the accounts `cmdctrl_users_played{window}` counts. |

```json
{
  "generated_at": 1791206364278,
  "truncated": false,
  "accounts": [
    {
      "id": "<user uuid>",
      "name": "Ann",
      "avatar_url": "/avatars/<snowflake>/<hash>.png",
      "first_seen_at": 1791000000000,
      "last_sign_in_at": 1791200000000,
      "games_played": 12,
      "last_played_at": 1791100000000,
      "playing_now": false
    }
  ]
}
```

`first_seen_at` is the first Discord sign-in and `last_sign_in_at` the
latest. `games_played` counts distinct tables the account holds a seat at
that have started, in any state, and `last_played_at` is the latest end
of those. `playing_now` is a seat at a running, non-archived, non-practice
table in memory.

### `GET /admin/users/{id}`

One account: its row as above, its sign-in state, its tables (at most
500, newest first, then `games_truncated`), its saved decks, and its deck
requests (at most 100, newest first, then `deck_requests_truncated`).

```json
{
  "generated_at": 1791206364278,
  "account": { "id": "<uuid>", "name": "Ann", "games_played": 12, "playing_now": false },
  "playmats": [
    { "slot": 1, "url": "/playmats/<uuid>", "active": true },
    { "slot": 3, "url": "/playmats/<uuid>" }
  ],
  "sign_in": {
    "last_sign_in_at": 1791200000000,
    "discord_linked_at": 1790000000000,
    "sessions_invalid_before": 1791150000000,
    "revoke_path": "/admin/users/<uuid>/revoke-sessions",
    "access_checked_at": 1791190000000,
    "access_result": "admitted"
  },
  "games": [ { "id": "<game uuid>", "their_seat": 0, "…": "a table row, below" } ],
  "games_truncated": false,
  "decks": [
    {
      "id": "<deck uuid>",
      "name": "Atraxa superfriends",
      "format": "moxfield",
      "source_url": "https://moxfield.com/decks/…",
      "commanders": ["Atraxa, Praetors' Voice"],
      "card_count": 100,
      "created_at": 1790500000000,
      "updated_at": 1790600000000
    }
  ],
  "deck_requests": [
    { "deck_key": "moxfield:abc", "asked_at": 1791000000000, "issue_number": 1234, "issue_url": "https://github.com/…/issues/1234" }
  ],
  "deck_requests_truncated": false
}
```

Sessions are HMAC tokens with no row ([ADR 0044](decisions/0044-surviving-a-deploy.md)
decision 3), so there is no list of them. `sessions_invalid_before`,
absent while unset, is the only per-person session state: a session
issued at or before it is refused. `revoke_path` is
[`POST /admin/users/{id}/revoke-sessions`](#post-adminusersidrevoke-sessions-admin-only).
`access_result` is the sign-up gate's last answer for the account
([ADR 0156](decisions/0156-a-front-door-site-shell-front-page-and-a-discord-gate.md)
§1 item 7): `admitted`, `not_member`, `no_role`, or `unchecked` when
there has been none (the gate was off, or the account is an exempt
admin); `access_checked_at`, absent for never, is when it was given. A
refused sign-in writes nothing, so a refusal is only ever recorded by
the re-check at renewal.
A deck has no list and no coverage report. A deck request is matched to
the account through its Discord identity in SQL. `playmats` are the
account's saved playmats in slot order, absent for none, each with its
slot, its `/playmats/<uuid>` path and `active` on the one on show; the
account view's Remove button on each thumbnail calls `DELETE
/admin/users/{id}/playmats/{slot}` ([ADR 0124](decisions/0124-admin-views-accounts-games-and-who-is-on-now.md) amendment, [ADR 0128](decisions/0128-playmats.md) §11).

| Status | Reason |
|---|---|
| 400 | `{id}` is not a uuid |
| 404 | no such account |

### `GET /admin/games`

Tables, newest first, keyset-paginated.

| Parameter | Values |
|---|---|
| `state` | `lobby`, `active` or `ended` |
| `archived` | `true` or `false` |
| `practice` | `exclude` (the default), `include` or `only`. Practice tables have no row and come from memory: `include` puts them first on the first page, `only` lists just them, unpaginated. |
| `user` | an account id: the tables it holds a seat at |
| `limit` | 1 to 200, default 50; larger is capped at 200 |
| `cursor` | a `next_cursor` from the page before |

```json
{
  "generated_at": 1791206364278,
  "games": [
    {
      "id": "<game uuid>",
      "name": "Friday Night Commander",
      "state": "ended",
      "created_at": 1791200000000,
      "started_at": 1791200100000,
      "ended_at": 1791203000000,
      "archived_at": 1791204000000,
      "outcome": "win",
      "winner_seat": 2,
      "creator": { "id": "<user uuid>", "name": "Ann" },
      "practice": false,
      "loaded": false,
      "seats": [
        { "seat": 0, "kind": "human", "account": { "id": "<uuid>", "name": "Ann", "avatar_url": "/avatars/…" }, "deck_name": "Atraxa", "host": true },
        { "seat": 1, "kind": "human", "guest_name": "Gus", "host": false },
        { "seat": 2, "kind": "human", "guest_name": "Dee", "discord_pending": true, "host": false },
        { "seat": 3, "kind": "bot", "guest_name": "Bot 1", "bot_tier": "heuristic", "host": false },
        { "seat": 4, "kind": "agent", "guest_name": "Claude", "agent_client": "claude-code", "host": false }
      ]
    }
  ],
  "next_cursor": "<opaque>"
}
```

A table row:

- `state` is the lobby's cached state for a loaded table, which is
  fresher than the row.
- `outcome` is `win` or `draw` as recorded; `closed` for a table that
  ended, or was archived after it started, with none recorded (as
  `cmdctrl_games_ended_total{outcome="closed"}` counts it); absent for a
  table that has not ended.
- `closed_reason` ([ADR 0211](decisions/0211-closing-idle-tables.md)
  §5, omitempty) is why the idle sweep closed the table, `idle_lobby`,
  `idle_game` or `idle_bots`, as in [`GET /me/games`](#get-megames);
  absent for an admin's archive and once the table is unarchived (memory
  answers for a loaded table). The views show it as the outcome.
  `last_active_at` (omitempty) is the table's last activity as the sweep
  last wrote it (`games.last_active_at`, at most one sweep stale), absent
  for a row the sweep has never seen.
- `creator` is absent for a table the token created.
- `loaded` is whether the table's room is in memory now. A row in state
  `lobby` or `active` that is not loaded did not come back after a
  restart.
- Each seat's `kind` is `human`, `bot` or `agent`, as `cmdctrl_seats`
  counts them. `account` is set for a signed-in seat, `guest_name`
  otherwise. `discord_pending` marks a Discord seat whose person has not
  signed in again; the snowflake is not served. `agent_client` comes from
  memory for a loaded table, else from `seats.agent_client` (migration
  0010), and a row written before that migration has none.
- `spectators_connected` and each seat's `connected` are the live sockets
  at a loaded table, counted as [`GET /admin/live`](#get-adminlive-admin-only)
  counts them: every socket bound to a seat is that seat's, an admin's
  included, and a spectator is a read-only socket that is not an admin's.
  They are absent for a table that is not loaded, and on a server with no
  WebSocket hub; absent never means zero.

### `GET /admin/games/{id}`

One table: the row above, flattened beside `generated_at`, plus its live
`connections`, earliest first. A practice table is served from memory.

```json
{
  "generated_at": 1791206364278,
  "id": "<game uuid>",
  "…": "the table row",
  "connections": [
    { "kind": "seat", "seat": 0, "account": { "id": "<uuid>", "name": "Ann", "avatar_url": "/avatars/…" }, "since": 1791206300000 },
    { "kind": "spectator", "since": 1791206310000 },
    { "kind": "admin", "since": 1791206320000 }
  ]
}
```

Each connection's `kind` is `seat`, `spectator` or `admin`; an admin
bound to a seat is an `admin` with that `seat`. `account` is absent for a
guest and for the shared token. `since` is when the hub admitted the
socket. A table that is not loaded has `connections: []`; the field is
absent only on a server with no WebSocket hub.

| Status | Reason |
|---|---|
| 400 | `{id}` is not a uuid |
| 404 | no such table in the database or in memory |

---

## Live now (ADR 0124 §3.4)

### `GET /admin/live` *(admin only)*

Who is connected now, to which table, as a seat, a spectator or an
admin, plus the bot and agent seats of every running table: the
drill-down behind the Overview's Players connected, Spectators and Bot
seats tiles ([ADR 0124](decisions/0124-admin-views-accounts-games-and-who-is-on-now.md)).
Read-only. It reads memory: the hub's sockets, then the lobby's tables,
one lock at a time and never a room's, and then, for names, one query of
the `users` table. With no database it still answers, with the names the
seats carry.

**Response 200**

```json
{
  "generated_at": 1759665600000,
  "tables": [
    {
      "id": "<uuid>",
      "name": "Friday night",
      "state": "active",
      "practice": false,
      "archived": false,
      "seats": [
        { "seat": 0, "kind": "human", "guest_name": "Alice", "deck_name": "Mono Red",
          "host": true, "connected": 2, "since": 1759665000000 },
        { "seat": 1, "kind": "human",
          "account": { "id": "<uuid>", "name": "Bobby", "avatar_url": "/avatars/<snowflake>/<hash>.png" },
          "host": false, "connected": 1, "since": 1759665100000 },
        { "seat": 2, "kind": "human", "guest_name": "Dave", "discord_pending": true,
          "host": false, "connected": 0 },
        { "seat": 3, "kind": "bot", "guest_name": "Bot 1", "bot_tier": "heuristic", "host": false, "connected": 0 }
      ],
      "spectators": [
        { "account": { "id": "<uuid>", "name": "Carol" }, "since": 1759665200000 },
        { "since": 1759665300000 }
      ],
      "admins": [
        { "as_seat": 0, "since": 1759665400000 }
      ]
    }
  ],
  "unbound_sockets": 0,
  "totals": {
    "players_connected": 2,
    "spectators": 2,
    "bot_seats": 1,
    "practice_tables": 0,
    "admin_views": 1
  },
  "capacity": {
    "load": 14,
    "load_limit": 180,
    "connections": 9,
    "connection_limit": 400
  }
}
```

- **`capacity`** is the weighted table load and the live sockets against
  their caps ([ADR 0148](decisions/0148-capacity-limits-for-a-public-launch.md)),
  the numbers `cmdctrl_capacity_used` and `cmdctrl_capacity_limit` report.
  A limit of `0` means that cap is off.
- **`tables`** lists every table with a live socket, and every running
  table that is not archived (a bots-only table has none). Running tables
  come first, then waiting ones, then ended ones, each by name. Practice
  tables are listed, with `practice: true`.
- **A seat** is as in the games view (ADR 0124 §3.3): `kind` is `human`,
  `bot` or `agent`; `account` when a signed-in person holds it, else
  `guest_name`; `discord_pending` for a Discord seat whose person has not
  signed in again (the snowflake is never served); `bot_tier`,
  `agent_client` and `deck_name` when set; `host`; `removed: true` for a
  seat an admin took out of a game under way (#3093; `game.Player.Removed`),
  which the pages read as "removed" and not as a player who left or
  dropped off (#3113). `removed` is absent on a table that is not in
  memory, since the flag lives in the engine's snapshot, and on every
  seat of a table that has not started. `connected` is the
  number of live sockets bound to the seat, an admin's included, and
  `since` the earliest of their connection times, absent when there is
  none. A seat's account takes its name from the seat and its avatar from
  the database.
- **`spectators`**: one entry per read-only socket. `account` is absent
  for a guest spectator; a signed-in one is named from the database.
- **`admins`**: one entry per admin socket. `account` is absent for the
  shared token; `as_seat` is the seat number an admin is bound to.
- **`unbound_sockets`** counts the sockets whose game the lobby does not
  hold. It should be 0.
- **`totals`**: `players_connected`, `spectators`, `bot_seats` and
  `practice_tables` are computed by the function the Overview's tiles are
  reported from (`metrics.Tally`), over the same copies, so they match
  `cmdctrl_seats_connected` (summed), `cmdctrl_spectators_connected`,
  `cmdctrl_seats{kind="bot"}` and `cmdctrl_practice_games` up to the time
  between a scrape and a load. Players connected counts running,
  unarchived, non-practice tables only, as the tile does; the people
  waiting at a lobby table are listed but not counted. `admin_views` is
  the number of `admins` entries listed.
- Times are Unix milliseconds. Nothing else is served: no snowflake
  except inside an `avatar_url`, no player ID, no token, no address.

**Errors**

| Status | Reason |
|---|---|
| 401 | no session |
| 403 | caller is not an admin, including an allowlisted person in player mode |
| 503 | the server wired no WebSocket hub (not a production configuration) |

---

## Capacity (#3103)

### `POST /admin/capacity/restore-deferred` *(admin only)*

Restores the tables the boot left on disk because the table-load cap was
full ([ADR 0148](decisions/0148-capacity-limits-for-a-public-launch.md),
2026-10-13 amendment), as many as fit under the cap **now**. No body.

It runs the boot pass's own code over the restore points on disk:
tables with people first, then the most recently active, first-fit by
cost. A restore point whose table already has a room is skipped, so it
never touches a live table. The admitted cost is held against the cap
while the rooms are rebuilt, so a table created at the same moment
cannot push the load past it. Rows are never closed by this call. Two
calls at once run one after the other.

```json
{ "restored": 1, "still_deferred": 1, "quarantined": 0, "failed": 0, "load": 10, "load_limit": 180 }
```

- `restored`: tables brought back and registered.
- `still_deferred`: tables still on disk because the cap has no room yet.
  Their restore points and rows are exactly as they were.
- `quarantined`: tables left alone because they were busy in recent
  crashes ([below](#post-admingamesidrelease-quarantine-admin-only)).
- `failed`: restore points that could not be rebuilt (a newer schema, an
  unreadable file, a table with no rows, or one whose rows the database
  could not read just then). They are logged as at boot and are not counted
  as deferred. In the last case the restore point stays on disk, so calling
  this again brings the table back. A restore directory that cannot be listed
  counts as one failure, with every file kept.
- `load`, `load_limit`: the table load after the call, against the cap
  (`0` is no cap, and then every deferred table comes back).

A table that was closed after a server error
([ADR 0244](decisions/0244-a-panic-costs-one-table.md)) comes back this way
too, from its last restore point.

Also sets `cmdctrl_boot_restore_deferred_games` to `still_deferred`, so the
`RestoreDeferredGames` alert clears when the last one is back. The gauge
keeps its value when the restore directory cannot be listed. It answers
**200** with zeros when nothing was waiting.

**Errors**

| Status | Reason |
|---|---|
| 401 | no session |
| 403 | caller is not an admin, including an allowlisted person in player mode |

---

### `POST /admin/games/{id}/release-quarantine` *(admin only)*

Lets a quarantined table back
([ADR 0244](decisions/0244-a-panic-costs-one-table.md) decision 6): one the
boot left on disk because it was busy at the moment the server died in two
of its last three crashes. No body. It clears the table's crash record and
runs the hot restore above, whose body it answers with, so the table comes
back at once if the load cap has room. Fix the crash first: released, the
table can cause it again.

**Errors**

| Status | Reason |
|---|---|
| 400 | malformed game id |
| 401 | no session |
| 403 | caller is not an admin, including an allowlisted person in player mode |
| 404 | the table is not quarantined |

---

## Bot model spend (#2980)

### `GET` and `PUT /admin/bot/model` *(admin only)*

The hosted-model spend guard ([ADR 0033](decisions/0033-ai-bot-seat.md),
amendment 2026-10-12): the daily and monthly token counters and the kill
switch. Both verbs answer with the same body.

`PUT` takes `{"enabled": false}` to turn every model call off at once, for
every table, without a redeploy, and `{"enabled": true}` to turn them back
on (a spent cap still applies). `enabled` is required: a missing field is
a 400, never a silent off. The setting survives a restart.

**Response 200**

```json
{
  "state": "daily_cap",
  "enabled": true,
  "note": "Bots on the assisted and strong tiers are unavailable, and any already seated play like the heuristic tier. This server's daily model budget is used up; it resets 2026-10-13 00:00 UTC.",
  "daily_tokens": 1004211,
  "daily_limit": 1000000,
  "monthly_tokens": 3120440,
  "monthly_limit": 10000000,
  "table_limit": 1250000,
  "tables_at_share": 1,
  "day_resets_at": "2026-10-13T00:00:00Z",
  "month_resets_at": "2026-11-01T00:00:00Z"
}
```

`state` is `ok`, `disabled` (the switch), `monthly_cap` or `daily_cap`;
`note` is empty when it is `ok`. A limit of `0` means that cap is off.
The counts are weighted tokens (micro-dollars at list price,
[ADR 0184](decisions/0184-weighted-model-budget-and-a-share-per-table.md)).
`table_limit` is what one table may use in a UTC day (`0`: no
per-table limit) and `tables_at_share` how many tables have reached it;
those tables' model seats play the heuristic, and `state` stays `ok`.

| Status | Reason |
|---|---|
| 400 | `enabled` missing or not a boolean, or an unknown field |
| 401 | no session |
| 403 | caller is not an admin |
| 500 | the switch could not be saved |
| 503 | no model transport is configured, so there is nothing to cap |

---

## Discord sign-in (S12.5, ADR 0004 / 0050 / 0051)

`GET /auth/discord/start` and `GET /auth/discord/callback` are the
OAuth round-trip ([ADR 0004](decisions/0004-discord-identity.md),
[ADR 0050](decisions/0050-discord-login-identity.md)). Since S34 the
callback also:

- records the person in `users` / `identities`
  ([ADR 0051](decisions/0051-user-database.md) decision 2), and puts
  `user_id` in the `#/oauth-complete?…` fragment when it did (absent
  on a deployment with no database);
- links every seat waiting on this Discord account's snowflake
  (`seats.pending_discord_id`, set on seats imported from
  `lobby/*.json` and on seats claimed while there was no database) to
  that user, and clears the pending id. One transaction, idempotent,
  on every sign-in. A failure is logged and the sign-in goes ahead;
  the next sign-in tries again.

### The sign-up gate (ADR 0156 §1)

[ADR 0156](decisions/0156-a-front-door-site-shell-front-page-and-a-discord-gate.md)
§1. With `CMDCTRL_DISCORD_COMMUNITY_GUILD_ID` and
`CMDCTRL_DISCORD_PLAYER_ROLE_ID` both set, an account needs that role in
that Discord server (on the C2 server, Elder Dragon Highlander, which a
mod grants; the role everyone gets on joining gives no account). With
both unset the gate is off and everything below is skipped: sign-in is
exactly as described above.

- **Scope.** `start` asks Discord for `identify guilds.members.read`
  instead of `identify`.
- **The check.** After `/users/@me`, the callback reads
  `GET /users/@me/guilds/{guild}/member` with the person's access token.
  Admitted when it answers 200 and `roles` contains the role. A 404 (not
  a member) or a member without the role is refused. Anything else (a
  5xx, a timeout, a 429 after one retry) is an outage.
- **Admins are exempt:** a Discord id on `CMDCTRL_DISCORD_ADMIN_USER_IDS`
  is admitted without the call.
- **Listed accounts are exempt:** so is a Discord id on
  `CMDCTRL_DISCORD_GATE_EXEMPT_USER_IDS` (comma-separated). These are the
  accounts from before the gate, kept in by hand. They are exempt at
  renewal too.
- **Admitted:** unchanged, and the answer is stored on the account
  (`users.access_checked_at`, `users.access_result`).
- **Refused, login page** (and linking Discord to a guest seat): **302**
  to `/#/request-access`. No session is issued, and no `users` or
  `identities` row is created or touched; a linked seat stays the guest's.
- **Refused, invite link:** the person takes the seat as a **guest**
  named from their Discord display name, with no `user_id` and no Discord
  identity on the seat or the session, exactly as if they had typed that
  name. The fragment is the invite flow's, with `name` and no `user_id`.
  The session lasts `CMDCTRL_SESSION_TTL`.
- **Outage:** **302** to `/#/request-access?retry=1`, in either flow,
  and nothing is written. A sign-in fails closed.

The re-check at renewal is under
[`POST /me/session`](#post-mesession-adr-0110-1-items-5-and-6-s55).

### `GET /community` (ADR 0156 §6)

Public, no credential. The client's source for every Discord placement:

```json
{ "invite_url": "https://discord.gg/…", "gate": true, "voice": true, "lfg": true, "results": true, "dm_invites": true, "linked_roles": false, "scheduled_events": false, "discord_presence": false }
```

`invite_url` is `CMDCTRL_DISCORD_INVITE_URL`, `""` when unset (the client
then hides every Discord link). `gate` is whether sign-up needs the
admitting role. `voice` is whether a host may give a table a voice room
(ADR 0159), and `lfg` whether a host may post a table to #lfg (ADR 0161,
[`PUT /games/{id}/lfg`](#put-gamesidlfg)), and `results` whether a host may opt a table in to a results post in #game-results (ADR 0174, [`PUT /games/{id}/results`](#put-gamesidresults)), and `dm_invites` whether this server can DM a table's invite link through the bot (`POST /games/{id}/invites/dm`: the bot token and a public origin, so production only); where it is false the Played with list offers Copy invite instead (ADR 0213 §1). `linked_roles` is whether Discord Linked Roles is on ([`GET /auth/discord/linked-role`](#get-authdiscordlinked-role-adr-0163)). `discord_presence` is whether friends can see a person's Discord status where they turn it on ([Discord status](#discord-status-adr-0213-slice-6)). `scheduled_events` is whether scheduled tables are mirrored as Discord Scheduled Events (ADR 0215 §4, [Scheduled tables](#scheduled-tables-adr-0215-slice-2)). No guild, role or user id is ever in it. Answered with
`Cache-Control: public, max-age=300`; it changes only on a deploy.

### `GET /auth/discord/config`

Unauthenticated probe. Always registered; answers `200 {"enabled": bool}`.
`enabled` is false when `CMDCTRL_DISCORD_CLIENT_ID` / `_CLIENT_SECRET` /
`_REDIRECT_URI` are not all set, and the client hides its "Sign in with
Discord" button.

### `GET /auth/discord/start` and `GET /auth/discord/callback`

Both are registered on every deployment and both answer **503** when
Discord sign-in is not configured, rather than 404, so a misconfigured
deploy is visible. They are per-IP rate-limited.

`start` takes either `?game=<uuid>&t=<invite>` (the invite-link flow) or
no query at all (the login-page flow, which mints an identity-only
session). One of the pair without the other is a 400. It builds the
Discord authorize URL with PKCE (S256) and a `state` value, and parks the
`state`, the PKCE verifier and, in the invite flow, the game and invite in
an in-memory state store with a **5-minute TTL**. `callback` consumes the
state once, exchanges the code, reads `/users/@me` and either claims the
seat bound to the invite or mints the identity session, then redirects the
browser to the SPA's `#/oauth-complete?…` fragment.
Each of the two Discord calls gets 10 seconds; one that fails or does not
answer in time is a **424**, and nothing is claimed or recorded.

**`prompt`** ([ADR 0110](decisions/0110-remember-me.md) §2, S55). Both
flows send Discord `prompt=none`, so a repeat sign-in with the same
`identify` scope skips Discord's screen. `?prompt=consent` on `start`
asks for the screen instead: it is the header account menu's "Sign in with a
different Discord account", because `prompt=none` silently uses
whichever account the browser is signed in to, and Discord's consent
screen has an account switcher. Any other `prompt` value is a **400**.

**The one retry.** What Discord does with `prompt=none` for someone who
has never authorized the app is undocumented. If the callback comes
back with `error=…` (for example `consent_required`,
`interaction_required` or `access_denied`) on a `prompt=none` round, it
is not shown: the callback consumes that round's state, parks a new
one for the same flow (the same game and invite, or neither) marked
`consent`, and answers **302** to Discord with `prompt=consent`. An
error on a `consent` round, the retry included, is a real refusal and
answers **400** with Discord's reason, as before. So a sign-in is
retried at most once and cannot loop. An error with a missing or
expired state is shown, since there is no flow to repeat.

### `GET /avatars/{discord_id}/{hash}`

A session is required (any role). The image is served from the server-side
avatar cache (`$CMDCTRL_DATA_DIR/avatars/<discord_id>/<hash>`), fetched
from Discord's CDN on the first miss and keyed on id plus hash, so a
changed avatar is a new key. The client appends `.png`; the server strips
it. 400 for a malformed id or hash, 503 when the cache is not configured
or `CMDCTRL_DATA_DIR` is empty. There is no `avatar_url` field anywhere in
the API: clients build this URL from `discord_id` and `discord_avatar_hash`.

### `SeatInfo` Discord fields

Each entry in a game's `players` (and the lobby's `GET /games`) may carry:

| Field | Meaning |
|---|---|
| `display_name` | The name to show. Discord global name, then Discord username, then the name the player typed. |
| `discord_id` | Discord snowflake, present only for a seat claimed through Discord. |
| `discord_avatar_hash` | Avatar hash, present only when the account has one. |

### `SeatInfo` agent fields

| Field | Meaning |
|---|---|
| `is_agent` | `true` on a seat an AI agent's MCP client claimed with `agent` in its join body ([ADR 0122](decisions/0122-an-agent-at-the-table-a-local-mcp-seat.md) §7). Absent on every other seat. Never cleared. |
| `agent_client` | The client's declared name, normalised (`"claude-code"`, `"codex"`, `"unknown"`). Present only with `is_agent`. |

### `GET /auth/discord/link`

Link Discord to a seat you already hold (S34 sub-PR 4, carried over
from S12.5 [#59](https://github.com/krakenhavoc/cmd_and_ctrl/issues/59)).
A navigation from the in-game menu, or, for a guest seat, from Tables or
the site header's account menu (#8942): the server answers **302** to
Discord's consent screen, always with `prompt=consent` (ADR 0110 §2
item 4: it attaches an account to a seat, so the person sees which
account it is), and the callback comes back to the same seat. Works
in any game state. A guest who signs in mid-game becomes that seat's
user, and a seat already linked to one Discord account can be moved
to another. The client does not offer it at a practice table (#8941):
leaving that page ends the game and its session, so there is no seat
to come back to.

Needs a `player` session (401 without a session, 403 for any other
role). Optional `?game=<uuid>`: when present it must be the session's
own game (409 otherwise), so a browser whose cookie was replaced by a
join in another tab cannot link the wrong seat.

What the callback then does:

1. **Checks the browser.** The state parks `(game, player)`, and the
   callback requires the request's session **cookie** to be the player
   session for that same seat before it exchanges the code. Anything
   else is a **403**. This is the CSRF binding: without it, a link
   started by one person could be finished by another who is sent the
   consent URL, and their Discord account would end up on your seat.
2. Records the person and links pending seats, as for every sign-in.
3. Puts the identity on the seat: `display_name`, `discord_id` and
   `discord_avatar_hash` on the seat and on the engine's player, and
   `seats.user_id`. The seat's typed `name` is kept. The change goes
   through the room, so every client at the table gets a state
   broadcast carrying the new name and avatar straight away.
4. Mints a new `player` session for the same seat, now carrying
   `user_id` and the `discord_*` fields and lasting
   `CMDCTRL_IDENTITY_TTL` (it is a sign-in), sets the cookie, and
   redirects to `/#/oauth-complete?token=…&game=…&player_id=…&user_id=…`.

**Errors** (as JSON, like the other callback errors)

| Status | Reason |
|---|---|
| 401 | no session on `/link` |
| 403 | not a player session on `/link`; on the callback, the cookie is not the seat's own session |
| 404 | the table is not live in this process |
| 409 | `?game=` names another table; the table is archived; or the Discord account already holds a different seat at this table |
| 422 | the seat is a bot, or an agent seat ([ADR 0122](decisions/0122-an-agent-at-the-table-a-local-mcp-seat.md) §7: it stays a guest) |
| 503 | Discord is not configured on this server |

### `GET /auth/discord/linked-role` (ADR 0163)

Discord Linked Roles' **verification URL**, set in the Developer Portal
([ADR 0163](decisions/0163-discord-linked-roles.md) §3). Discord sends a
person here when they link CMD & CTRL from a server role's Links
requirement or from User Settings → Connections. Public, no session,
rate-limited with `/start`.

- **Off** (see `CMDCTRL_DISCORD_LINKED_ROLES` in [env.md](env.md)):
  **302** to `/#/linked-role?status=unavailable`. No state is parked.
- **On:** **302** to Discord's authorize URL with
  `scope=identify role_connections.write`, `prompt=consent`, PKCE, and the
  sign-in **redirect URI**, so the portal needs no new redirect. The state
  is a fourth purpose, `RoleConnection`, with no game and no seat.

The callback's branch for that state comes before the sign-up gate and
anything a sign-in writes, and it **mints no session** (linking is not
signing in):

1. Exchanges the code and reads `/users/@me`.
2. Finds the account by Discord id. **None:** **302** to
   `/#/linked-role?status=signin`; nothing is written.
3. Refuses a grant without `role_connections.write` or without a refresh
   token.
4. Stores the grant's refresh token, sealed, in
   `identities.role_connection_token` (migration 0035), apart from the
   sign-in grant, and pushes the numbers with the grant's access token:
   `PUT /users/@me/applications/{app}/role-connection` with
   `platform_name` "CMD & CTRL", `platform_username` the display name, and
   `games_played`, `games_won`, `joined`. A 429 waits once, at most 2 s.
5. **302** to `/#/linked-role?status=linked`; on any failure in 3 or 4
   the token is cleared and the answer is `?status=failed`, as it is when
   Discord comes back with `error` (the person said no).

**After a game ends** with a win or a draw (not an abandoned or practice
table), the lobby queues a push for every seated account; one worker
pushes them one at a time, 250 ms apart, a person queued twice is pushed
once, and the queue holds at most 1,024. Each push recomputes the numbers
from the database (`state = ended`, `outcome` win or draw; won when the
`winner_seat` is theirs; bot and agent seats count for nobody), exchanges
the stored refresh token for a fresh access token and stores the rotated
one. Discord refusing the token (`invalid_grant`: the connection was
removed or the app de-authorized) clears it, which unlinks the person. A
429 waits `retry_after` once, at most 30 s; a 5xx or a timeout is logged
at WARN and left for the next game. There is no periodic sweep.

**Account deletion** reads the sealed token inside its transaction, and
afterwards, in the background and best effort, refreshes it and sends an
empty connection (`platform_name` and `platform_username` null, no
metadata), so the profile stops showing the numbers.

**At boot**, with the feature on, the server registers the three
metadata fields with the bot token
(`PUT /applications/{app}/role-connections/metadata`; idempotent):
`games_played` and `games_won` (integer, at least) and `joined` (a date,
"at least N days ago").

---

## Bug reports

In-app "report a bug" button → GitHub issue, server-proxied so the
GitHub token never reaches the browser. See
[ADR 0017](decisions/0017-bug-report-button.md).

### `GET /bugreport/config`

Unauthenticated probe (mirrors `GET /auth/discord/config`): reports
whether the server can file issues, so the client knows whether to
render the report button.

**Response 200**

```json
{ "enabled": true, "attachments": true, "max_images": 4, "max_bytes": 4194304 }
```

`enabled` is `false` when `CMDCTRL_GITHUB_TOKEN` is unset.

`attachments` is reported separately because the two halves fail
independently: a server with a GitHub token but no `CMDCTRL_DATA_DIR`
or no `CMDCTRL_PUBLIC_BASE_URL` files text reports perfectly well and
cannot host screenshots. The client hides its file picker in that case
rather than offering an upload that would 503. `max_images` and
`max_bytes` are the server's caps, echoed so the modal can refuse an
oversized file before uploading it.

### `POST /bugreport`

File a bug report. Requires any authenticated session (player,
spectator, or admin — spectators hit bugs too). Rate-limited to a
burst of 3, then ~1 report / 30 s per client IP.

**Request**

```json
{
  "title": "cast dialog eats X value",
  "kind": "bug",
  "description": "set X=4, dialog sent X=0",
  "context": {
    "game_id": "<uuid>",
    "turn": 5,
    "phase": "main1",
    "step": "main",
    "seq": 731,
    "connection": "connected"
  }
}
```

`kind`, `description`, `context`, `log` and `settings` (and every field inside
them) are optional. `title` is capped at 200 characters,
`description` at 5000. Context strings are clipped server-side and
never trusted; the server adds the reporter identity, server time,
and `User-Agent` itself.

**Report kinds.** `kind` is what the reporter is telling us. It picks
the GitHub label and which artifacts the report collects:

| `kind` | label | client log | pinned replay | pinned game log | settings copy |
|---|---|---|---|---|---|
| `bug` (default) | `bug` | yes | yes | yes | no |
| `idea` | `enhancement` | no | no | no | yes |
| `question` | `question` | yes | no | yes | no |

Screenshots are attached for every kind. The client names a **kind**,
never a label: the mapping lives in the server so a session with a
report button can't attach (or create) arbitrary labels on the
tracker. An omitted or empty `kind` means `bug` — that is what every
client built before the field existed sends, and refusing those would
break the button mid-game. Any other value is a 400 listing the
accepted kinds. A `log` or `settings` sent with a kind that doesn't
take one is dropped, not refused.

`settings` is the client's settings object (`client/src/lib/settings.ts`,
#4103). It is inlined in a collapsed block of the issue, which is public,
so the server keeps preferences only. It keeps the groups `__version`,
`audio`, `animations`, `display`, `gameplay`, `shortcuts`,
`accessibility` and `help`, and drops anything else. It drops
`help.seen`, and drops `card` and `prompt` from each
`gameplay.autoAnswers` rule. It redacts every key and string, replaces
backticks, and clips each string to 256 bytes. A copy that is not a JSON
object, or is over 32 KiB or more than four levels deep (the account
copy's rule), is left out. So is one whose rendered form is over 24 KiB.
In either case the footer says `Settings: not attached (…)`. A bad copy
never costs the report.

The title prefix is `[in-app] ` for every kind. The kind lives in the
label (and in a `Kind:` row in the issue body), not in the title, so
the convention every existing in-app issue follows keeps working and
retagging in triage doesn't leave a title that disagrees.

**A label never costs the report.** If GitHub refuses the create
because of the label — the repo doesn't have it, or the token may not
apply it (403/422) — the server re-files the issue **unlabelled** and
logs the failure at error level. Delivery failures (a timeout, a 5xx)
are *not* retried: GitHub may have created the issue already, and a
duplicate is worse than the 424 the reporter can act on.

`log` is the reporter's client-side activity ring buffer — up to 200
entries, kept from the tail:

```json
{
  "log": [
    { "at": 1789223415250, "kind": "sent", "text": "action cast_spell id=8f2a1b3c" },
    { "at": 1789223415310, "kind": "received", "text": "snapshot seq=731 turn=5" },
    { "at": 1789223415340, "kind": "console", "text": "TypeError: x is undefined" }
  ]
}
```

`at` is epoch milliseconds **from the reporter's clock** — the server
formats it and labels it as such rather than passing off a client
timestamp as server time. `kind` is one of `sent`, `received`,
`error`, `info`, `console`; anything else renders as `info`. Text is
clipped to 240 bytes and stripped of backticks and control characters
(it lands inside a fenced code block, and log lines can contain chat
other players typed).

The log holds only what the reporter's own browser already saw. Game
state — hands, libraries, decklists, any `GameView` content — is still
never embedded in an issue; see the replay handling below and
[ADR 0017 §7](decisions/0017-bug-report-button.md).

**Request — `multipart/form-data`**

To attach screenshots, send the same JSON as a `report` field plus up
to 4 `image` file parts:

```
POST /bugreport
Content-Type: multipart/form-data; boundary=…

--…
Content-Disposition: form-data; name="report"

{"title":"board rendered wrong","description":"see shots","context":{…}}
--…
Content-Disposition: form-data; name="image"; filename="shot.png"
Content-Type: image/png

<PNG bytes>
--…--
```

Images must be PNG, JPEG, GIF, or WebP — decided by **sniffing the
bytes**, not by the declared `Content-Type`. SVG is refused (it is a
script carrier, and the route that serves these is unauthenticated).
Limits: 4 images, 4 MiB each, 10 MiB per report, 12 MiB for the whole
request.

**Replay pinning.** When the report carries a `context.game_id` whose
game the caller is entitled to (admins anywhere; everyone else only
their own game), the server snapshots that game's replay JSONL
alongside the report and puts the report ID in the issue. The snapshot
is why this exists: the live `/games/{id}/replay` file keeps growing
after the report is filed and disappears when the game is evicted.

**Response 201**

```json
{
  "status": "filed",
  "url": "https://github.com/krakenhavoc/cmd_and_ctrl/issues/123",
  "number": 123,
  "label": "bug",
  "report_id": "6f1c0b7e-9a2d-4c31-8f55-1b2d3e4f5a60"
}
```

**Three successes** (ADR 0017 §10). The body's `status` says which:

| Status | `status` | Meaning |
|---|---|---|
| 201 | `filed` | a new issue was opened (body above) |
| 200 | `commented` | the same normalised title, or the same client error line, was filed inside the last 24 h, so a `+1` comment went on that issue instead. Body: `status`, `url`, `number` of the existing issue, `comment` (the comment's URL), `note`. Screenshots on a duplicate are not kept |
| 202 | `queued` | over a limit, or filing is paused: the report was **kept for the admin and not filed**. Body: `status`, `report_id`, `note` (a sentence for the reporter that says so). No `url` or `number` |

The limits are 5 reports per account per hour and 50 issues per UTC
day across everyone, on top of the per-IP bucket below. A server with
no `CMDCTRL_DATA_DIR` has nowhere to queue, so there those cases are
`429` (a limit) and `503` (paused) instead of `202`.

Every issue filed carries the `player-report` label as well as the
kind's label; `label` in the body is still the kind's. The label must
exist on the repo (ADR 0017 §10.4).

`report_id` is present only when the report stored artifacts (images,
a pinned replay, or both), and always on a `queued` response. It is the
key for the routes below.

`label` is the label the issue actually landed with, and is absent
when none did — so a client can say "filed as enhancement" only when
that is true.

**Errors**

| Status | Reason |
|---|---|
| 400 | missing/oversized title or description, unknown `kind`, unknown field, non-image attachment, missing `report` part |
| 401 | no valid session |
| 413 | an image over 4 MiB, attachments over 10 MiB, or a request over 12 MiB |
| 429 | rate-limited |
| 424 | GitHub rejected or timed out; retry later (not 502: Cloudflare, in front of both hosts, replaces an origin 502's body with its own "error code: 502" page (#1644)) |
| 503 | bug reporting not configured (`CMDCTRL_GITHUB_TOKEN` unset), or attachments sent to a server with no artifact storage |

A rejected attachment fails the whole report — no issue is filed — and
a report whose GitHub call fails has its stored artifacts deleted, so
an outage never leaves orphaned images at live URLs.

**Discord mirror** ([ADR 0196](decisions/0196-bug-reports-mirrored-to-a-discord-forum.md)).
With `CMDCTRL_DISCORD_BUG_FORUM_ID` set, a `201 filed` report also opens a
thread in that forum, in the background, after the response is decided:
nothing about the response changes, and a Discord failure is only logged.
A `200 commented` and a `202 queued` report open no thread. A report whose
context or session names a table is mirrored only if the host posted that
table to #lfg. The thread is archived, with a note, when the issue closes.

### `GET /admin/bugreport`

**Admin only.** The state of the throttle (ADR 0017 §10) and the
reports kept instead of filed, newest first, at most 100.

**Response 200**

```json
{
  "paused": false,
  "filed_today": 12,
  "daily_cap": 50,
  "account_max": 5,
  "account_window_seconds": 3600,
  "queue_enabled": true,
  "queued": [
    {
      "report_id": "6f1c0b7e-9a2d-4c31-8f55-1b2d3e4f5a60",
      "created_at": "2026-10-12T16:00:00Z",
      "reason": "account limit",
      "kind": "bug",
      "label": "bug",
      "reporter": "Alice",
      "game_id": "…",
      "title": "[in-app] cast dialog eats X value",
      "body": "…the markdown body it would have been filed with…"
    }
  ]
}
```

`reason` is `paused`, `account limit` or `daily cap`. `paused_at` is
present while paused. `queue_enabled` is false on a server with no data
dir, where `queued` is always empty. A queued report's pinned replay and
game log are fetched with the routes below, by `report_id`.

| Status | Reason |
|---|---|
| 401 | no valid session |
| 403 | not an admin |

### `PUT /admin/bugreport/paused`

**Admin only.** The kill switch: `{"paused": true}` stops every GitHub
write (issues and `+1` comments) without a redeploy and queues each
report instead; `{"paused": false}` resumes. The flag survives a
restart. Answers `{"paused": <bool>}`.

| Status | Reason |
|---|---|
| 400 | `paused` missing |
| 401 | no valid session |
| 403 | not an admin |

### `GET /bugreport/att/{report_id}/{name}`

Serves one stored screenshot. **Unauthenticated**, by necessity:
GitHub renders an issue image by fetching it through its Camo proxy,
which presents no session and follows no login.

The `report_id` is the capability — a v4 uuid that appears only inside
a private-repo issue body. There is no listing endpoint, and an
unknown id is indistinguishable from a pruned one. `name` must match
`att-N.{png,jpg,gif,webp}`; the pinned replay and the manifest sitting
in the same directory are not reachable here.

Responses carry `X-Content-Type-Options: nosniff`, an allowlisted
`Content-Type` re-sniffed from the bytes on the way out,
`Content-Disposition: inline`, and
`Content-Security-Policy: default-src 'none'; sandbox`.

Artifacts are pruned after 90 days.

| Status | Reason |
|---|---|
| 404 | unknown report, malformed id or name, pruned, or not an allowlisted image |
| 429 | rate-limited (loose: 5/s, burst 60 — Camo plus readers) |
| 503 | artifact storage not configured |

### `GET /bugreport/{report_id}/replay`

Streams the replay JSONL pinned when the report was filed, as
`application/x-ndjson`.

**Admin only** — and unlike `GET /games/{id}/replay` there is no
"once the game has ended" relaxation for players. The pinned copy is
the UNFILTERED view (opponents' hands, full library order) and has no
live game whose state could justify loosening the rule. This is what
keeps a filed issue from being a hidden-information side channel for a
reporter who is also a repo collaborator.

| Status | Reason |
|---|---|
| 401 | no valid session |
| 403 | not an admin |
| 404 | unknown report, or the report pinned no replay |
| 503 | artifact storage not configured |

---

### `GET /bugreport/{report_id}/gamelog`

Streams the public game log pinned when the report was filed, as
`text/plain`. One line per entry: sequence number, turn, kind, and the
rendered sentence.

**Admin only**, the same gate as the pinned replay. The contents are
public information by construction — the log is built from what a
player at the table could observe — but the pinned copy is the
UNFILTERED projection, and this route has no seat to filter it for.

Where the replay says what the state *was* at every frame, the log says
what *happened*, which is usually the question a bug report is asking.
Added in S31 ([ADR 0033](decisions/0033-ai-bot-seat.md) §4).

| Status | Reason |
|---|---|
| 401 | no valid session |
| 403 | not an admin |
| 404 | unknown report, or the report pinned no game log |
| 503 | artifact storage not configured |

---

## Card routes (authenticated)

Served by the `cards` package. Both routes require authentication.

### `GET /cards/{id}`

Card metadata from the Scryfall bulk index. 404 if the card is
unknown or the index has not been loaded yet.

`artist` (#2982, additive, omitted when Scryfall prints none) is the
illustrator's name, and each entry of `card_faces` carries its own
`artist` for a double-faced card. The client credits it ("Illus.
<artist>") wherever Scryfall's `art_crop` image, which drops the artist
line, is the main view of a card: the board's art tiles and the stack
lane's tiles. Full card images print the line themselves.

`multiverse_ids` (#3831, additive, omitted when Gatherer lists none) are
the printing's Gatherer ids, one per printed face of a double-faced card.
With `set` and `collector_number` they build the card menu's "Rulings"
link: Gatherer (`Details.aspx?multiverseid=`, which redirects to the
card's page) when the printing has an id, otherwise the Scryfall card
page at `#rulings`. The client never fetches either site.

`released_at`, `promo`, `full_art`, `digital`, `oversized` and
`frame_effects` (#3605, [ADR 0192](decisions/0192-a-deck-names-its-printing.md),
additive, each omitted when empty) are Scryfall's own words for how a
printing looks. The server reads them to choose the printing that stands
for a card name when a deck names none; nothing at the table does.

**Alternate printing names.** Deck imports and coverage checks also match
Scryfall `flavor_name` titles, including face titles. For example,
`Raph's Jitte` resolves to Umezawa's Jitte with the alternate printing's
art and the same oracle identity and coverage. This applies when
re-reading existing saved decks too. Canonical names take precedence
if an alternate title collides with another card's real name.

**Which printing a deck shows.** A deck's source may name the printing of
a card: an Archidekt `uid` / `editioncode` / `collectorNumber`, a
Moxfield `scryfall_id` / `set` / `cn`, or a text row's trailing
`(SET) number` (`1 Raffine, Scheming Seer (SNC) 213`). The seat's card
then carries that printing's id, so the board, the stack and the Decks
page draw it. A printing of a different card, one the index lacks, or a
malformed id is ignored and the card keeps the default printing for its
name; it can never change which card the deck holds. The default is the
newest printing from the most ordinary kind of set (expansion, core,
commander), not a Secret Lair, promo or showcase reprint. A deck saved
from a link stores its list as text with `(SET) number` on each row, so
a re-seated deck keeps its art; a deck saved before that has no suffix
and shows the default.

### `GET /cards/{id}/image?size=<name>`

Serves the card image bytes. On cache miss, downloads from Scryfall's
CDN and writes to `$CMDCTRL_DATA_DIR/images/<aa>/<id>.<size>.jpg`.

`size` defaults to `normal`; valid values: `small`, `normal`, `large`,
`png`, `art_crop`, `border_crop`. Response carries `Cache-Control:
public, max-age=604800, immutable` — Scryfall card UUIDs are immutable.

A failed CDN download is not retried server-side: it answers `424`
(Failed Dependency; not 502: Cloudflare, in front of both hosts, replaces an origin 502's body with its own "error code: 502" page (#1644)) with a JSON error body and **no** cache headers, and writes nothing to
the disk cache, so the same URL re-attempts the CDN on the next
request. The client relies on that — every card-art `<img>` retries
the plain URL once after ~2 s, then shows a click-to-retry marker
(`client/src/lib/cardArt.ts`, #33). A cache-busting query parameter
would be wrong here: the service worker keys card art on the full
query string.

## Endpoint index

The routes the lobby and the server serve, with the API reference above.

- Endpoints: `GET /healthz`, `GET /ws` (protocol v0, see [docs/protocol.md](protocol.md)), `POST /admin/login`, `/games*` lobby routes (see [docs/lobby.md](lobby.md)) — including `POST /games` (any signed-in person or the admin token; a person is the table's creator and is held to 3 open tables and 1 creation per 30 s, the token to neither; `"setup": "last"` applies their last setup — [ADR 0110](decisions/0110-remember-me.md) §5), `POST /games/{id}/setup` (the caller's last setup on an unstarted table: host, creator or admin; skipped bots are named, never downgraded), `POST /games/{id}/seats/{player_id}/away` + `POST /games/{id}/seats/me/take-back` (moving the table on without a player who has been offline for the table's `away_after`: hand the seat to a heuristic bot, concede it for them or keep waiting, decided by the host, else any present player, else the admin; and the player taking their seat back from the bot — [ADR 0177](decisions/0177-away-players-and-moving-the-table-on.md), [docs/lobby.md](lobby.md)), `POST /games/{id}/rematch` + `/rematch/accept` + `/rematch/leave` (a seat at a finished table: the host offers the same game again as a new private lobby table with the old settings, decks and bots, the other humans accept or leave until all have left the results screen; the offer rides `GameView.rematch`; [ADR 0164](decisions/0164-rematch-the-host-offers-the-same-game-again.md), [docs/lobby.md](lobby.md)), `POST /games/practice/guest` (public, no session: mints a guest session named "Player" and opens a practice table for it in one step; the same table, decks, caps and response as `POST /games/practice`; one live table per guest session, a repeat call replaces it; 3 per 10 minutes per IP; ADR 0156 §2, [docs/lobby.md](lobby.md)), and `POST /games/practice` + `POST /games/{id}/practice/leave`, the tutorial's practice table (any session; unlisted, never persisted, reaped when idle; [ADR 0076](decisions/0076-tutorial.md)) — `GET /me/setup` + `GET /me/last-deck` (the setup captured when a table you created starts, and the deck you last seated, for the create form and the deck panel to pre-fill; ADR 0110 §5), `GET /me/games` + `POST /me/games/{id}/session` (a signed-in user's games and seat reclaim, ADR 0051 sub-PR 4), `GET /me/stats/advanced` + `GET /me/stats/decks/{deck_id}` (the advanced-stats read routes: the overview and one saved deck, filtered by `makeup` and `range`, the deck by `version`; 403 while the caller's advanced stats are off — [ADR 0217](decisions/0217-advanced-player-stats-per-deck-and-overall.md) slice 5), `POST` + `DELETE /me/stats/share-link`, `GET /stats/shared/{token}` and `GET /stats/shared/{token}/decks/{deck_id}` (the stats share link: mint or rotate, revoke, and the read-only shared view and its deck pages, public and limited per address, which never names another player — [ADR 0217](decisions/0217-advanced-player-stats-per-deck-and-overall.md) §6), `GET` + `PUT /me/stats/prefs`, `GET /admin/stats/advanced`, `PUT /admin/stats/advanced-default` and `PUT /admin/users/{id}/advanced-stats` (the advanced-stats switch: a person's own, an admin's for a person, and the server's default, off unless an admin stores one; `GET /me/stats` reports `advanced` — [ADR 0217](decisions/0217-advanced-player-stats-per-deck-and-overall.md) §2), `PUT /me/admin-mode` (an allowlisted person switches admin mode on for 12 hours, or off; everyone else 403; `GET /me` adds `admin_allowed`, `admin_mode` and `admin_mode_ends_at` — [ADR 0112](decisions/0112-signed-in-home-player-mode-and-one-decks-page.md) §2), `GET /admin/users` (`?played=1d|7d|30d`) + `GET /admin/users/{id}` and `GET /admin/games` (`?state=`, `?archived=`, `?practice=exclude|include|only`, default `exclude`, `?user=`, `?limit=`, `?cursor=`) + `GET /admin/games/{id}` (the admin views of accounts and games: read-only, behind `requireAdmin`, so player mode gets a non-admin's 403; 503 with no database; an unknown filter value is a 400 naming it; every field pinned by `TestAdminViewsServeOnlyTheirFields` — [ADR 0124](decisions/0124-admin-views-accounts-games-and-who-is-on-now.md), [docs/lobby.md](lobby.md#admin-views-adr-0124)), `POST /me/session` (a signed-in session's cookie reinstall and renewal on use, ADR 0110 §1 items 5 and 6), `GET /me/decks` (+ `/{id}/coverage`, `PATCH`, `DELETE`: the saved deck library with coverage computed on read, ADR 0110 §6), `POST /me/decks` (a signed-in person saves a checked link or pasted list to that library: a link the check's cache holds fetches nothing, one that must be fetched spends a `POST /deck-coverage` token, a name already used replaces that deck (`replaced`), and a new deck past 200 is a 409; [ADR 0112](decisions/0112-signed-in-home-player-mode-and-one-decks-page.md) §3), `POST /me/decks/{id}/update` + `POST /me/decks/{id}/update/confirm` (the owner previews, then commits, an update of a saved deck from its own link, a new link or a pasted list: a diff, the new coverage, and optionally a deck request for only the cards the deck's earlier request did not list; a table already seated with the deck keeps its list; [ADR 0095](decisions/0095-deck-coverage-and-deck-requests.md) amendment 2026-10-19, #2036), `GET /me/tablemates` + `POST /games/{id}/invites/dm` (the people you have played with, and DMing one of them this table's existing invite link — ADR 0051 decisions 8 and 5, S34 sub-PR 6; a tablemate or a friend, with no block either way — ADR 0213 slice 3), `GET /me/friends` (with `?visible=1|0` also the heartbeat, and each friend's presence: in a game, away, watching, practice, on the site, idle or offline, shown as the person's setting allows — ADR 0213 slice 4), `POST /me/friends/{user_id}/join` (the link of the #lfg table a friend is at, or a seat grant where its host lets friends in), `POST /games/{id}/invites/friend`, `PUT /games/{id}/friends`, `POST /me/friends/{user_id}/watch` + `/ask`, `POST /me/friends/asks/{user_id}/accept` + `/ignore` and `DELETE /me/friends/invites/{game_id}` (in-app invites, asks to join or watch, and the host's friends settings: grants held 30 minutes in memory, taken by `POST /games/{id}/join` and `/spectate` with `"via": "friend"` — ADR 0213 slice 5), `GET` + `POST` + `DELETE /me/friends/link`, `GET` + `POST /friends/add/{token}` and `POST /admin/discord-friend-requests` (the friend link and the bot's `/c2-friend`: a friend request to someone you have not played with; the token shown once and kept hashed — ADR 0213 slice 7), `GET /admin/discord-presence/subjects` + `POST /admin/discord-presence` (the bot's Discord status forwarding, off unless `CMDCTRL_DISCORD_PRESENCE=1`; friends see the status of a person who turned it on — ADR 0213 slice 6), `POST /me/friends/requests` (by `user_id`, or by `game_id` + `player_id` for a seat at your table), `POST /me/friends/requests/{user_id}/accept` + `/ignore`, `DELETE /me/friends/requests/{user_id}`, `DELETE /me/friends/{user_id}`, `GET /me/blocks`, `GET` + `PUT` + `DELETE /me/blocks/{user_id}` and `GET` + `PUT /me/social` (friends, requests, personal blocks and the two social settings: mutual by request, someone you have played with, 200 friends, 20 pending, 10 new an hour, 30-day expiry, a block ends both sides' ties and refuses requests and DM invites — [ADR 0213](decisions/0213-friends-recently-played-with-and-live-presence.md) §2, §3, [docs/lobby.md](lobby.md#friends-and-blocks-adr-0213-slice-3)), `GET /me/pods`, `POST /pods`, `GET` + `PATCH` + `DELETE /pods/{id}`, `PUT /pods/{id}/owner`, `POST /pods/{id}/invites` + `DELETE /pods/{id}/invites/{user_id}`, `POST /me/pod-invites/{pod_id}/accept` + `/decline`, `POST /me/pod-suggestions/{group_key}/dismiss` (Not now on a suggested pod; the suggestions ride `GET /me/pods`), `POST` + `DELETE /pods/{id}/link`, `GET` + `POST /pods/join/{token}`, `GET /pods/{id}/stats` + `GET /pods/{id}/leaderboard` (a pod's numbers: only members who switched on `share_pods`, pod games only, a 5-game minimum to rank, a block hides a person and not the group's history — [ADR 0220](decisions/0220-pods-groups-of-players-for-shared-stats.md) §6, §7, [docs/lobby.md](lobby.md#get-podsidstats-and-get-podsidleaderboard)), `DELETE /pods/{id}/members/{user_id}` and `PUT /admin/pods/{id}/name` + `DELETE /admin/pods/{id}` (pods: a named group with one owner who passes on to the member who joined first; in by a friend invite or the owner's 7-day link; members only, 404 to anyone else; 12 members, 10 pods each, 20 pending invites, 10 invites an hour, 3 new pods then 1 an hour, 30-day invites; one answer for every dead link; a block keeps a person out and hides two members from each other — [ADR 0220](decisions/0220-pods-groups-of-players-for-shared-stats.md), [docs/lobby.md](lobby.md#pods-adr-0220-slice-2)), `GET` + `POST /scheduled`, `GET` + `PATCH` + `DELETE /scheduled/{id}`, `PUT` + `DELETE /scheduled/{id}/rsvp`, `DELETE /scheduled/{id}/rsvps/{discord_id}`, `POST /scheduled/{id}/claim` and `POST /scheduled/{id}/saved` + `DELETE /scheduled/{id}/saved/{user_id}` (scheduled tables: a plan until its doors open 15 minutes before the start, then an ordinary table whose seats are held for the first N reservations until 10 minutes after the start and then passed down the waitlist; `GET /scheduled/{id}` is public by id, names go to the host and the list only; 3 upcoming a host, 50 on the server, 30 minutes to 30 days ahead, 3 moves; the host saves seats for friends, each taken with Reserve or declined with Leave (slice 9) — [ADR 0215](decisions/0215-scheduled-games-discord-scheduled-events-and-rsvp-seats.md), [docs/lobby.md](lobby.md#scheduled-tables-adr-0215-slice-2)), `GET` + `PUT /me/settings` (a signed-in user's per-person settings on their account, `If-Match` revision, 32 KiB, 1 write/s per person; 403 for everyone else, who keep browser-only settings — [ADR 0110](decisions/0110-remember-me.md) §4), `GET /me/playmats`, `PUT /me/playmats/{slot}`, `POST /me/playmats/{slot}/link`, `POST /me/playmats/{slot}/fit`, `DELETE /me/playmats/{slot}`, `PUT /me/playmats/active` and `PATCH /me/playmats` (a signed-in person's up to three saved playmat images, slots 1 to 3, one of them active and drawn behind their battlefield for the whole table: the server decodes and re-encodes whatever is sent and fetches a pasted `https` link itself, once, behind an SSRF guard on the resolved address; an image that is not the best shape, 2400x1400, comes back with a `suggestion` and `POST …/fit` crops it, never upscaling; 403 for a guest, the admin token and a server with no database, `enabled:false` with no data dir; `PATCH` sets the owner-chosen darkness, `{"wash": 30..90}`, one per account, that the whole table sees), `GET /playmats/{id}` (the image; any session, uuid-keyed, immutable), `DELETE /admin/users/{id}/playmats/{slot}` and `DELETE /admin/users/{id}/playmat` (admin moderation: one slot, or all) — [ADR 0128](decisions/0128-playmats.md) §11, [docs/lobby.md](lobby.md#playmats-adr-0128), `GET /admin/live` (admin only, read-only: who is connected now, by table, as seat, spectator or admin, plus bot and agent seats; read from `Hub.LiveSockets` then `Lobby.LiveTables`, one lock at a time, with names from one `users` query and none needed without a database; its totals come from `metrics.Tally`, the function the Overview's tiles are reported from, so they match Grafana — [ADR 0124](decisions/0124-admin-views-accounts-games-and-who-is-on-now.md) §3.4), `GET /auth/discord/link` (link Discord to a held seat), `GET /auth/discord/linked-role` (Discord Linked Roles' verification URL: public, mints no session, pushes the person's games played, games won and join date to their Discord profile — [ADR 0163](decisions/0163-discord-linked-roles.md), [docs/lobby.md](lobby.md#get-authdiscordlinked-role-adr-0163)), `/cards/*` image + metadata routes (`GET /cards/{id}` and `GET /cards/{id}/image` need a session; `GET /cards/{id}/printings` is public, like the catalogue), `GET /catalog` + `GET /catalog/image/{id}` (public, no session — the card catalogue, [ADR 0042](decisions/0042-card-catalog-page.md); the image route serves catalogue cards only, and `main.go` says why a Discord-gated session must not guard it), `GET /community` (public, no session, cached 5 minutes — the C2 Discord invite and whether sign-up is gated, [ADR 0156](decisions/0156-a-front-door-site-shell-front-page-and-a-discord-gate.md) §6), `GET /roadmap` (public, no session — the engine roadmap: card names and caveats only, never art or oracle text, [ADR 0092](decisions/0092-public-roadmap-and-site-portal.md)), `POST /draft`, `GET /draft/{id}`, `POST /draft/{id}/join`, `/start`, `/leave` and `/match` (a booster draft: its own lobby object, in memory only, 2 to 8 seats, pick one or pick two, bots in every seat no person takes; public, so a visitor drafts against bots with no sign-in; the seat token is a `drafter` session returned in the body, never set as the cookie; one table against the load cap while people are picking or building; after the picks a timed build, then three rounds of 1v1 matches at `limited` tables the draft opens, each a table against the cap, with `POST /draft/{id}/match` seating the caller at theirs; the picks and the deck ride `GET /draft/{id}/ws` — [ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §5, #5438, [docs/lobby.md](lobby.md#drafts-post-draft-get-draftid-post-draftidjoin-start-leave-match), [docs/protocol.md](protocol.md#the-draft-socket-draftidws)), `GET /me/drafts` + `GET /me/drafts/{id}` (a signed-in person's finished drafts: the set, the date, their picks and deck, and each round's result; their own only, deleted with the account; a guest's draft keeps nothing — [ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §9, #5440, [docs/lobby.md](lobby.md#get-medrafts-and-get-medraftsid)), `GET` + `POST /me/cubes` and `GET` + `PUT` + `DELETE /me/cubes/{id}` (a signed-in person's saved cubes: a named card list read by the deck importers, checked against the catalog on every read so that every card must be Full, singleton unless its owner says otherwise, at most 1,080 cards and 20 cubes; `POST /draft` takes one as `cube` with a `pack_size` in place of a set, for its owner only; deleted with the account — [ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §8, #5441, [docs/lobby.md](lobby.md#cubes-get-post-mecubes-get-put-delete-mecubesid)), `GET /draft/sets` (public, no session, read-only — which sets can be drafted: a set is draftable only when every card its packs can contain is Full in the catalog, and each set that is not names the cards that block it; [ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §4, #5437, [docs/lobby.md](lobby.md#get-draftsets)), `GET /draft/sets/{code}/archetypes` (public, no session, read-only — a draftable set's ten colour pairs with the gold uncommons that name each and a short written label; 404 for a set that is not draftable; [ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §7, #5703, [docs/lobby.md](lobby.md#get-draftsetscodearchetypes)), `POST /deck-coverage` (public, no session, per-IP limited — a Moxfield/Archidekt link or pasted list bucketed into `manual` / `unreviewed` / `caveats` / `automated` / `no_effect`; names, oracle IDs and caveats only) and `POST /deck-requests` (a Discord-signed-in user, or the bot's admin session naming the member — files or joins a GitHub issue listing the deck's missing cards, 3 asks per person per 24 h, none for an admin (allowlisted and in admin mode; through the bot, only when the named member's own account is one), #2052; a person may name one of their saved decks as `deck_id` instead of a link or a list, ADR 0112 §3 item 5; [ADR 0095](decisions/0095-deck-coverage-and-deck-requests.md), [docs/lobby.md](lobby.md))
- Also served and documented above, but not named in the list: the table routes `POST /join`, `POST /games/{id}/join`, `GET /games`, `GET /games/{id}`, `GET /games/name-suggestion`, `POST /games/{id}/start`, `POST /games/{id}/seats/swap`, `POST /games/{id}/host`, `PUT /games/{id}/voice` + `POST /games/{id}/voice/refresh`, `PUT /games/{id}/lfg`, `PUT /games/{id}/results`, `GET` + `PATCH /games/{id}/settings`, `PUT` + `DELETE /games/{id}/stack-position`, `POST /games/{id}/decks` + `POST /games/{id}/decks/{deck_id}`, `POST /games/{id}/seats/bot` + `DELETE /games/{id}/seats/bot/{player_id}`, `DELETE /games/{id}/seats/{player_id}`, `POST /games/{id}/spawn` + `GET /games/{id}/spawn/cards` + `GET /games/{id}/spawn/tokens`, `GET /games/{id}/outside/cards`, `GET /games/{id}/creature-names`, `POST /games/{id}/invites/rotate` (creator or admin), `POST /games/{id}/reclaim` and the admin-only `POST /games/{id}/seats/{player_id}/reclaim`, `DELETE /games/{id}`, `POST` + `DELETE /games/{id}/archive` and `GET /games/{id}/creator`; `GET /decks`, `GET /admin/stats`, `POST /logout` + `/logout/everywhere`, `DELETE /me/account`, `GET` + `PUT` + `DELETE /me/model-key` and `POST /me/model-key/test`, `GET` + `PUT /me/notifications`, `GET` + `PUT /me/decks/{id}/printings`, `GET /me/games/{id}/cards`, `POST /games/{id}/spectate`, `GET /games/{id}/spectators` and `DELETE /games/{id}/spectators/{spectator_id}`, `GET /games/{id}/blocks` + `DELETE /games/{id}/blocks/{block_id}`, `POST /games/{id}/reports` with `GET /admin/reports` + `DELETE /admin/reports/{id}`, `GET /games/{id}/preview`, `GET /games/{id}/replay`, `POST /bugreport` with `GET /bugreport/config`, `/bugreport/{id}/gamelog`, `/bugreport/{id}/replay`, `/bugreport/att/{id}/{name}`, `GET /admin/bugreport` and `PUT /admin/bugreport/paused`, `GET /config`, `GET /bot/options`, `GET` + `PUT /admin/bot/model`, `PUT /admin/decks/{id}/power`, `POST /admin/users/{id}/revoke-sessions` and `POST /admin/discord-members/{discord_id}/revoke-sessions`, `POST /admin/capacity/restore-deferred`, `POST /admin/scheduled-events/{event_id}/rsvps` + `/discord-change` (the Discord bot forwarding a scheduled event's RSVPs and edits), `PUT` + `DELETE /scheduled/{id}/regular` and `DELETE /scheduled/{id}/series` (a scheduled table's weekly regulars and series), `POST /games/{id}/rematch/watch`, `POST /admin/games/{id}/release-quarantine`, `GET /auth/discord/start`, `/callback` and `/config`, `GET /avatars/{id}/{hash}`, `GET /draft/image/{id}`, and the dev-only `GET /dev/cards` and `POST /games/{id}/dev/spawn`.
- Documented elsewhere: `GET /games/{id}/auto-tap-preview` in [protocol.md](protocol.md), `GET /games/{id}/bot/stats` (admin only: each bot seat's latency percentiles and model-policy counters, #505) in [monitoring.md](monitoring.md) and `server/internal/lobby/botstats.go`, and `GET /metrics`, on its own loopback listener, in [monitoring.md](monitoring.md).
