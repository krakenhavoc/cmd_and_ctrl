<script lang="ts">
  // Privacy — what the site stores about a person, why, for how long, who
  // else sees it, and how to delete it (#2983, ADR 0149).
  //
  // Public on purpose (lib/signedInHome.ts): someone deciding whether to
  // sign in has to be able to read it first. It holds no account data.
  //
  // EVERY STATEMENT HERE IS DERIVED FROM THE CODE. The numbers come from
  // lib/privacy.ts, which the Go test server/internal/lobby/
  // privacy_facts_test.go checks against the server constants, and the
  // table of what is stored follows accountdelete.Inventory, which a Go
  // test checks against the live database schema. When you add anything
  // that stores something about a person, update this page in the same
  // change (ADR 0149 §6). The source of each row is cited in its
  // `source` field below; the test does not read it, a reviewer does.
  import Page from "../lib/components/Page.svelte";
  import DeleteAccount from "../lib/components/DeleteAccount.svelte";
  import { CONTACT_TEXT, CONTACT_URL, PRIVACY_FACTS as F } from "../lib/privacy";
  import { OPERATOR_NAME, OPERATOR_STATE } from "../lib/legalNotice";
  import { TERMS_HASH } from "../lib/terms";
  import { SHOP_DISCLOSURE } from "../lib/shopLinks";

  interface Row {
    what: string;
    details: string;
    why: string;
    howLong: string;
    /** Where in the code this is true. Not rendered; for the reviewer. */
    source: string;
  }

  const stored: Row[] = [
    {
      what: "Your Discord sign-in",
      details:
        "Your Discord user id, display name and avatar, and the time you last signed in. We ask Discord for the “identify” permission: no email address and no server list. When sign-up needs the account role in the CMD & CTRL Discord server (Elder Dragon Highlander), we also ask for “guilds.members.read”, which Discord describes as reading your member info (nickname, avatar, roles) in servers you are in. The server uses it only to read your own membership of the CMD & CTRL Discord server, and from it only whether you hold that role: it keeps the answer (admitted, not a member, or no role) and when it was given, and nothing else from that record. It asks again each time your sign-in is renewed, and records the same answer when the CMD & CTRL Discord server tells the bot you were banned, lost the role or left. If Discord turns you away at sign-in, nothing is kept about you. When the server has an encryption key set, Discord’s refresh token is kept, encrypted, and is what lets the server ask again at renewal; otherwise it is thrown away.",
      why: "To make you the same person on every device, put your name and picture on your seat, keep your decks and games with you, and keep accounts to members of the CMD & CTRL Discord.",
      howLong: "Until you delete your account.",
      source:
        "migrations 0003, 0019 users.access_checked_at, users.access_result; discord/oauth.go Scopes; discord/gate.go CheckMember; lobby/access_gate.go; lobby/ban_sync.go",
    },
    {
      what: "Your session",
      details:
        "A signed token, kept in a cookie called cmdctrl_session and in this browser’s local storage. The server keeps no list of sessions; it keeps only the time you last chose “sign out everywhere”.",
      why: "So the server knows who is asking.",
      howLong: `${F.signInDays} days after a Discord sign-in. ${F.guestSessionHours} hours for a guest seat or a spectator link.`,
      source: "auth/http.go SessionCookie; lobby/http.go identityTTL, sessionTTL",
    },
    {
      what: "Your decks",
      details:
        "Each saved deck’s name, the format it is for (Commander or Standard), the list you pasted or the link you imported it from, its commanders, and its estimated power level once an admin rates it (shown with the deck’s name when you seat it at a table).",
      why: "So you can seat a deck without pasting it again.",
      howLong: "Until you delete the deck or your account.",
      source: "migrations 0005, 0008, 0027, 0036",
    },
    {
      what: "Your settings and last table",
      details:
        "Your synced settings (a small document, at most 32 KiB), and the last table you started: its table settings, its bot seats and the other signed-in players who sat at it.",
      why: "To bring your preferences to a new device and set up your next table the same way.",
      howLong: "Until you delete your account.",
      source: "migration 0008 user_settings, table_setups, users.last_deck",
    },
    {
      what: "Your Discord notifications",
      details:
        "Whether each of the five Discord direct-message notifications is on (your turn, table ready, table filled, scheduled games, and friend requests and invites), all off until you turn one on, and the time Discord last refused a message to you, if it has. With friend requests and invites on, the server messages you, while you are not on the site, when someone sends you a friend request, invites you to a table, saves you a seat at a scheduled table, or asks to join or watch you, naming them and the table, with a link to your friends page. While you play, the server also keeps in memory whether your table’s browser tab is in front, when you last acted, and when it last sent you a message; none of that is written down.",
      why: "So the server only messages you when you asked it to, stops when Discord says it cannot reach you, and sends at most one message per table every ten minutes.",
      howLong:
        "Until you delete your account. What is kept in memory is gone when the server restarts.",
      source: "migration 0022 notification_prefs; notify/notifier.go; ws/presence.go",
    },
    {
      what: "Stats settings",
      details:
        "Whether advanced stats are on for you, and whether you or an admin set it. Whether you share your stats with your pods (off until you turn it on). If you make a share link, a fingerprint of it (never the link itself) and when you made it, kept until you revoke it, make a new one or delete your account. Kept until you change it or delete your account. Advanced stats are off unless you turn them on, or until a server admin turns them on for everyone who has not chosen; an admin can also switch them on for you, and you can always switch them off yourself in Settings › Stats.",
      why: "So the Stats page shows the advanced stats only to the people who want them.",
      howLong: "Until you change it or delete your account.",
      source: "migration 0030 stats_prefs; lobby/stats_prefs.go, lobby/stats_share.go",
    },
    {
      // ADR 0213 §10, slice 3: social/social.go, lobby/friends_http.go.
      what: "Friends and blocks",
      details: `Your friends (at most ${F.friendCap}) and when each of you became friends; the friend requests you sent and were sent, with when, and whether you chose Ignore on one (the sender is not told); the people you blocked; and your settings: who can send you friend requests (people you’ve played with, or nobody), who can see what you’re doing on CMD & CTRL (your friends, your friends and people you’ve played with, or nobody), and whether your Discord status is shown to them (off until you turn it on). A request carries no message. If you make a friend link, the server keeps a fingerprint of it (never the link itself) and when you made it, until you make a new one, turn it off or delete your account; anyone you give it to, and anyone in the CMD & CTRL Discord who uses /c2-friend on you, can send you a friend request without having shared a table with you. Your friends see you in their friends list, and the person you sent a request to sees it. A block is never shown to the person you blocked: it ends any friendship and request between you, and keeps each of you out of the other’s lists, requests and invites. The server also counts, in memory only, how many requests you sent in the last hour.`,
      why: "So you can keep a list of the people you play with, answer their requests, and keep away anyone you don’t want to hear from.",
      howLong: `A friendship until either of you removes it. A request until it is answered or cancelled, or ${F.friendRequestDays} days. A block until you lift it. Your settings until you change them. Deleting your account deletes all of it, on both sides: you leave other people’s friends lists, and their blocks of you go too.`,
      source:
        "migration 0032 friendships, friend_requests, user_blocks, social_prefs; social/social.go RequestTTL, MaxFriends",
    },
    {
      // ADR 0220 §12, slice 2: pods/pods.go, lobby/pods_http.go.
      what: "Pods",
      details: `If you make or join a pod, we keep its name, who is in it and who owns it, and the invites you send or get (they expire after ${F.podInviteDays} days). The pod’s members see your display name and avatar, that you are a member, and whether you share your stats with it. The server also counts, in memory only, how many invites you sent in the last hour and how many pods you made lately.`,
      why: "So a group you play with can keep a list of who is in it.",
      howLong: `Until you leave, are removed, or the pod is deleted; an invite until it is answered or cancelled, or ${F.podInviteDays} days. If you leave, are removed, or delete your account, your membership is gone at once. If you owned the pod, it passes to the member who joined first.`,
      source:
        "migration 0033 pods, pod_members, pod_invites, pod_suggestion_dismissals; pods/pods.go InviteTTL, MaxMembers, ForgetAccount",
    },
    {
      // ADR 0222 §9, #5440: drafthistory/drafthistory.go, lobby/draft_matches.go.
      what: "Your drafts",
      details:
        "A draft runs in the server’s memory: your seat, the packs, your picks, the deck you build and your matches are held there while it runs, and are gone when it closes or the server restarts. If you are signed in, we keep a record of a draft once its picks are done, for you to look back at: the draft’s name, the set, the date, the cards you picked, the deck you built from them, and for each round whether you won, lost or drew and the games of the match. For a round against another signed-in person the record points at their account, so the page can show the name they have now; it never stores their name. Only you can open your drafts. If you draft without signing in, nothing about your draft is kept after it closes. A match of a draft is not a table in your history and writes no game statistics.",
      why: "So you can look back at what you drafted and how it went.",
      howLong:
        "A signed-in person’s record is kept until they delete their account. Deleting your account deletes your drafts, and where someone else’s draft names you as their opponent, that round no longer names anyone. A guest’s draft is kept only while it runs.",
      source:
        "migration 0038 draft_history, draft_history_matches; drafthistory/drafthistory.go Save, ForgetAccount; lobby/draft_matches.go recordDraft",
    },
    {
      // ADR 0222 §8, #5441: cubes/store.go, lobby/cubes_http.go.
      what: "Your cubes",
      details: `If you save a cube, a list of cards to draft, we keep the name you gave it, the card list, whether it is singleton, and when you made and last changed it. You can keep up to ${F.cubesPerPerson} cubes of at most ${F.cubeMaxCards} cards each. If you make a cube from a deck link, the server fetches that link to read its cards and does not store the link. Only you can open, change or draft your cubes. When you start a draft from one, the people at that draft see the cube’s name and the cards they are dealt, and a signed-in person’s record of that draft (“Your drafts”) keeps the name. A cube needs an account, so nothing is kept for someone who is not signed in.`,
      why: "So you can draft your own list of cards again without pasting it each time.",
      howLong:
        "Until you delete the cube or your account. Deleting your account deletes every cube you saved. The name of a cube you drafted with other people stays in their records of that draft.",
      source:
        "migration 0039 cubes; cubes/cubes.go MaxCubes, MaxCards; cubes/store.go ForgetAccount; lobby/cubes_http.go",
    },
    {
      // ADR 0215 privacy section, slice 2: schedule/schedule.go, lobby/scheduled_http.go.
      what: "Scheduled tables",
      details: `When you schedule a table or reserve a seat, we keep the plan and the list of people with seats or on the waitlist, in the order they reserved, until ${F.scheduledKeepHours} hours after the start. The host and the people on the list see the names on it; everyone else sees how many seats are open. A plan holds its name, its start (and, if the host moved it, the start it had before and when it was moved), the host’s time zone, the number of players and the host’s table options. If you click Interested on a CMD & CTRL game in the Discord server, we keep your Discord id and when you clicked, to hold your seat, even if you have no account. It is deleted when you remove Interested, leave the server, or ${F.scheduledKeepHours} hours after the game’s start. The Interested list itself is Discord’s, and every member of the server can see it. A weekly series keeps its name, weekday, time and time zone until the host ends it. If you choose Every week on a series, we keep that you did, and how many in a row you missed, until you stop, miss two in a row, or the series ends. If a friend saves you a seat when they schedule a table, we keep that they did, and when, until you take the seat or decline it, they take it back, one of you blocks or unfriends the other, or the doors open; only the host and you see it.`,
      why: "So a group can book a game ahead, and the seats are kept for the people who said yes, in the order they said it.",
      howLong: `Until ${F.scheduledKeepHours} hours after the start, or ${F.scheduledKeepHours} hours after it is cancelled. Leaving the list deletes your place at once. Deleting your account deletes every place of yours, and cancels and deletes the tables you scheduled.`,
      source:
        "migration 0034 scheduled_tables, scheduled_rsvps; migration 0049 scheduled_saved; migration 0050 scheduled_tables.moved_at, moved_from; schedule/schedule.go Keep, ForgetAccount; schedule/saved.go",
    },
    {
      what: "Your own model key for AI opponents",
      details:
        "If you add one in Settings › AI opponents: the API key, stored encrypted, and its last four characters; the provider and model you chose (and the address, for another OpenAI-compatible provider); your games-a-day and calls-per-game limits; how many games used it today; when you added it and last used it; and the last error, as one of CMD & CTRL's own sentences. A bot seat you ran on it records that it was yours and the model it asked for. The key is never shown again, logged, or put in a replay.",
      why: "So the AI seats you add play on your account with the provider, used only for your own seats. Each request goes to the provider you chose, under its own terms and privacy policy, and carries the game the bot is looking at.",
      howLong:
        "Until you remove the key or delete your account. Deleting your account deletes the key; a past bot seat then points at the anonymous “Deleted player”.",
      source: "migration 0025 model_keys, seats.bot_key_user_id, seats.bot_key_model; modelkeys/",
    },
    {
      what: "Your playmats",
      details: `Up to ${F.playmatSlots} images you upload (or fetch once from a link you give), stored as picture files, and which one is active.`,
      why: "So the table can show your playmat to the other players.",
      howLong: "Until you remove them or delete your account.",
      source: "migrations 0011 to 0013; playmat/fit.go MaxSlots",
    },
    {
      what: "Games you played in",
      details:
        "The table’s name, who sat in which seat (the seat’s name, and the account it belongs to), the deck name, bot seats, and when it started and ended and how. For each game the server also keeps files: the saved state of the table, a replay of every move, and the last view of the board. A table vote is part of the replay and the game log: who called it, its question and options, and how each player voted.",
      why: "So a table survives a restart, can be rejoined, and can be looked at and replayed after it ends.",
      howLong: `A game’s record and its replay are kept until a server admin deletes the table; there is no automatic limit. The saved state of an ended table is rebuilt for ${F.endedTableDays} days after it ends and removed after that. Deleting your account turns your seat into “Deleted player” in all of it, the game log included, and takes your name out of the table’s name.`,
      source:
        "migrations 0002, 0004, 0007, 0010; ws/persist.go EndedTableRetention; ws/room.go snapshotPath, replayPath",
    },
    {
      what: "Game statistics",
      details:
        "When a table ends, the server works out numbers about the game from its record: how many turns it took, and for each seat its result and place, when it was knocked out, its life gained and lost, the damage it dealt, the spells it cast and which cards by name, the cards it drew, its attacks, tokens and mulligans, and its commanders. For every game we also work out, from its replay, how each seat used its lands and mana, which cards it held and cast, and how it attacked. For a best-of-three match we also keep, for each game of it, which seat won, why it ended, who went first and how many turns it took. When a table starts, the server reads, for each pair of signed-in people seated at it, how many games one has lost to the other since last beating them, from the games they played together; the counts are kept in the table’s saved state, for the few cards that ask about other games. It is part of the game’s record, kept with the game, and shown only to you. They are stored by game and seat, with no names, and point at your seat through the game record above. The Stats page shows you the numbers for your own seats, and nobody else’s. Server admins can read the numbers for all games, with the display names of the people who sat at them, on an admin page.",
      why: "So you can see how your decks and games go, on your Stats page.",
      howLong:
        "As long as the game’s record is kept. Deleting the table deletes them. Deleting your account turns your seat into “Deleted player”, and these numbers then belong to that seat, as the rest of the game does.",
      source:
        "migration 0023 game_stats, seat_stats, seat_card_stats; migration 0029 seat_turn_stats, seat_target_stats, seat_card_seen; migration 0037 match_games; gamestats/gamestats.go Compute",
    },
    {
      what: "Results post in Discord",
      details:
        "Only if the host of a table turns it on, and only on a server that has a results channel: when the game ends, the bot posts the table’s name, each seat’s name, its commander names and how it placed, the turn count and how long the game ran, in the CMD & CTRL Discord server’s results channel. Seat names are whatever each person set at the table, guests and AI agents included. Nobody is mentioned or pinged. A table’s page shows when this is on.",
      why: "So a finished game can be shown off to the community.",
      howLong:
        "The server keeps only the host’s on or off choice, with the table. The post itself is a Discord message that stays until a Discord moderator deletes it; deleting your account or the table does not remove a post already made.",
      source: "migration 0024 games.results; lobby/results_feed.go; discord/results.go",
    },
    {
      what: "Your stats on your Discord profile",
      details:
        "Only if you link CMD & CTRL on Discord (from a server role’s Links requirement, or User Settings › Connections), and only on a server that offers it: your Discord profile then shows a CMD & CTRL connection with your display name, how many finished games you played, how many you won, and the date your account was made, and servers you are in can give roles that ask for them (for example “played 10 games”). It grants nothing on this site. The server keeps Discord’s refresh token for that link, encrypted, so it can update the numbers when a game you sat in ends; it is a separate permission from your sign-in (Discord’s “role_connections.write”). Linking needs an account: without one nothing is kept.",
      why: "So your CMD & CTRL games show on your Discord profile, and the community server can give roles for playing.",
      howLong:
        "Until you unlink it in Discord (User Settings › Connections), or de-authorize the app there, which the server notices at the next update and then forgets the token; or until you delete your account, when the server first asks Discord to empty the connection.",
      source:
        "migration 0035 identities.role_connection_token; linkedroles/linkedroles.go; discord/linked_roles.go",
    },
    {
      what: "Chat",
      details: `Table chat is not stored. The server holds the last ${F.chatRecentLines} lines of each table in memory, with the seat names they were written under and which player or spectator wrote each, and only so that a player report can attach them. They are gone when the server restarts. A listed slur is replaced with asterisks before anyone sees the line.`,
      why: "So a report about what someone said has the words in it, and so slurs do not reach the table.",
      howLong:
        "In memory only, until the server restarts. A copy is kept only inside a report (see below).",
      source: "ws/chat_recent.go RecentChatLimit; moderation/filter.go",
    },
    {
      what: "Player reports",
      details: `When a player at your table reports another, the server keeps both parties’ names and account ids (a spectator can be reported too), the reporter’s one-line reason, the table’s name, and up to ${F.reportChatLines} recent chat lines (everyone’s, with the seat names they were written under, and a mark on the ones the reported person wrote). Only server admins can read it. On a server with a mod log, the bot also posts the table’s name, the reported player’s name and the reason (never who reported, the chat lines or any id) to a private channel only the CMD & CTRL Discord server’s moderators can read. Nobody is told who reported, and nothing happens to the reported player unless an admin decides it should. One person can file ${F.reportsPerWindow} reports in a burst, then one every ${F.reportEveryMinutes} minutes.`,
      why: "So the operator can see abuse at a public table and act on it.",
      howLong: `${F.reportDays} days after it is filed, or sooner if more than ${F.reportMax} are waiting (the oldest go first), or when an admin dismisses it. Deleting your account removes every report you filed or are the subject of; a report that only quotes one of your chat lines keeps the line until it expires. A mod log post is a Discord message that stays until a Discord moderator deletes it.`,
      source:
        "migration 0016 player_reports; lobby/reports.go ReportRetention, ReportMaxRows; lobby/modlog.go",
    },
    {
      what: "Tables that removed you",
      details:
        "When a table’s host (or an admin) removes someone, seated or watching, and chooses to block them, that table keeps what it needs to refuse them again: for a signed-in person, their account id, Discord id and the display name they had at the table; for a guest, their name folded to lower case without spacing or accents. Removing a spectator also keeps a random id for that one viewing session, and an admin removing a player from a game in progress keeps that seat’s id, neither of which names anyone. It is per table. The host and the creator of an unstarted table, and server admins, can see the list by that name (never a Discord id) and lift a block.",
      why: "So a removed person cannot sit straight back down with the same invite link, and so the host can undo a mistake.",
      howLong:
        "Until the table is deleted, until the host or an admin lifts the block, or until you delete your account, which removes every block entry that names your account along with the display name kept in it (a guest’s folded name names no account and goes with the table).",
      source:
        "migrations 0016 and 0017 table_blocks; lobby/blocks.go, lobby/spectators.go, lobby/seat_remove.go",
    },
    {
      what: "Deck requests",
      details: `When you ask for a deck’s missing cards, a row with your Discord id counts your requests (${F.deckRequestsPerWindow} every ${F.deckRequestWindowHours} hours). The request itself is a GitHub issue that names you by display name (see GitHub below). The server also remembers which cards each deck’s issue listed, with the deck’s link or a hash of its list but not your name, so an updated deck does not ask for the same card twice.`,
      why: "To limit how many requests one person can make, and to ask only for cards an issue does not already list.",
      howLong:
        "The count rows: until you delete your account. The list of cards an issue named stays with the deck’s issue, since it names no one. The GitHub issue: see below.",
      source:
        "migrations 0006 and 0028; lobby/deckcheck.go deckRequestLimit, “Requested by”; lobby/mydecks_update.go requestedSet",
    },
    {
      what: "Bug reports, ideas and questions",
      details: `What you type, your name and role, the table id and turn, and, for a bug or a question, the browser’s recent log. An idea carries a copy of your settings instead (display, sound, animation, accessibility, shortcut and gameplay preferences), unless you untick it; the copy leaves out the hints you have dismissed and the card and prompt text beside your automatic answers, so it names no one. Up to ${F.bugImages} screenshots you attach, which can include a picture of the table if you tick the box for it. Your hand, face-down cards you can look at, library tops and any open prompt are covered in it. A bug report or a question also keeps the table’s public game log, and a bug report a copy of its replay, both readable by server admins only.`,
      why: "So the problem can be understood and fixed.",
      howLong: `The screenshots and the saved copies are removed after ${F.bugArtifactDays} days, or sooner, oldest first, if the store passes ${F.bugArtifactMiB} MiB. They are not tied to your account, so deleting it does not take your name out of them. The GitHub issue stays (see below).`,
      source:
        "lobby/bugreport.go bugKinds, scrubBugSettings; bugstore/store.go DefaultRetention, DefaultMaxStoreBytes",
    },
    {
      what: "Server logs and counts",
      details:
        "Server logs hold internal ids and the network address a connection came from. The counts the operator watches (how many games, how many people) carry no names.",
      why: "To find and fix faults and to see whether the site is healthy.",
      howLong: `Logs: ${F.logDays} days in the monitoring stack, which only the operator can open. The server host also keeps its own system journal under the host’s normal rotation, which this project does not set. Counts: a year.`,
      source: "ADR 0123 decisions 6 and 7; ws/hub.go (remote address in log lines)",
    },
    {
      what: "Backups",
      details:
        "When the operator has switched backups on: a nightly encrypted copy of the database and the game files, stored with Cloudflare.",
      why: "To recover from a lost disk.",
      howLong: `The last ${F.backupDaily} daily, ${F.backupWeekly} weekly and ${F.backupMonthly} monthly copies are kept. Deleting your account does not reach into past backups; they age out, the oldest in about ${F.backupMonthly} months.`,
      source: "scripts/backup-offsite.sh restic forget; docs/environments.md#backups",
    },
  ];

  interface Party {
    who: string;
    what: string;
  }

  const sharedWith: Party[] = [
    {
      who: "The other people at your table",
      what: "Your seat name and avatar, your playmat, the deck name and its commanders, and everything that happens in the game. A spectator link shows the same, and the table’s creator sees the same seats on the Tables page. Anyone else signed in, or seated as a guest at another table, can list the open tables there, with each seat’s name and avatar, its deck’s name and the deck’s power level once rated, but not its commanders. The players at a table can see the names of the spectators watching it (a signed-in spectator’s is their Discord display name), so they can report or ask the host to remove one.",
    },
    {
      // ADR 0213 §1 and §10, slice 2: lobby/tablemates.go (GET
      // /me/tablemates), the header's Played with drawer. Nothing is
      // stored for it: it is read from the seats of the games themselves.
      who: "People you’ve played with",
      what: "Your display name and avatar appear in the Played with list of each signed-in person you have shared a table with, with the name of your latest table together and how many you have shared. They can have the bot send you a table’s invite link as a Discord direct message, or invite you to a table in the app, and so can your friends. Someone you blocked, or who blocked you, is left out of these lists both ways. Deleting your account removes you from these lists.",
    },
    {
      // ADR 0213 §4, §5, §6 and §10, slice 4: lobby/presence.go,
      // presence/presence.go. Nothing is stored: heartbeats are memory.
      who: "What your friends see",
      what: `While you are signed in, your friends see where you are on CMD & CTRL: at a table, with its name and how many seats are taken or its turn (or away from it, when every tab you have it open in is hidden); watching a table, with its name; playing a practice game, with no table named; on the site; on the site but idle; or offline. A friend can join from it a table in the lobby that its host posted to #looking-for-game, whose link is already public there, or whose host lets friends of the players join; and watch it when its host lets friends of the players watch. Otherwise a friend can ask to join or watch you, and you choose whether to answer with an invite. An invite or an ask names who sent it and the table, is held in memory for at most ${F.friendInviteMinutes} minutes (an ask for ten), and is never written down; a restart forgets it, and deleting your account drops it at once. Who sees it is your setting “Who can see what I’m doing on CMD & CTRL”: your friends (the default), your friends and the people you’ve played with, or nobody, which shows you as offline to everyone. Someone you blocked, or who blocked you, never sees it. It never shows your deck, your hand, the voice room or who else is watching. To know you are on the site, the page you have open asks the server every twenty seconds (every two minutes while the tab is hidden); the server keeps only the time of the last ask and whether the tab was visible, in memory, for at most ${F.presenceHeartbeatMinutes} minutes, and never writes it down. Deleting your account drops it at once.`,
    },
    {
      // ADR 0217 §6 and §9, slice 6: lobby/stats_share.go,
      // routes/SharedStats.svelte.
      who: "Sharing your stats",
      what: "If you make a share link, anyone with the link can see your stats pages under your display name, including your deck names, commanders and the cards you cast or held. They never show the other players’ names. You can revoke the link at any time.",
    },
    {
      // ADR 0220 §12, slice 5 (ADR 0217 slice 7): lobby/pod_stats.go,
      // routes/PodStats.svelte.
      who: "Your pods",
      what: "If you switch on Share with my pods, the members of every pod you are in can see your stats and your place on its leaderboard. People you have blocked, or who have blocked you, never see them through a pod. Joining a pod does not share anything by itself.",
    },
    {
      who: "Discord",
      what:
        "Sign-in goes through Discord, which learns that you signed in to this site. After that the server, not your browser, fetches your avatar picture from Discord’s image servers and keeps a copy. When sign-up needs that role, the server also asks Discord whether you hold it, at sign-in and each time your sign-in is renewed. When a table’s host turns on a voice room, the server asks Discord to make a private voice channel in the CMD & CTRL Discord server, named after the table, and lets in the seated players who are members of that server, by the Discord ids it already holds. To do that it asks Discord whether each of them is a member, and whether they are connected to that channel and muted, about every twenty seconds while the room is open; the seated players of that table see who is connected and who is muted, and nobody else does. The channel and its text chat are deleted after the game. The server’s owner and administrators can see every channel there, private ones included. When a table’s host posts it to #looking-for-game, the bot posts the table’s name, the host’s Discord account and the seat count in that channel, where every member of the CMD & CTRL Discord server can see it; the post is deleted when the game starts or the host withdraws it. When you file a bug report, idea or question from outside a table, or from a table whose host posted it to #looking-for-game, and the server has a bug forum, the bot also opens a thread there with what you wrote, links to your screenshots and a link to the GitHub issue, and mentions you if you signed in with Discord. Every member of the CMD & CTRL Discord server who can see the forum can read it. The bot closes the thread when the issue is closed; it stays until a Discord moderator deletes it. Reports from any other table are never posted there. When a player is reported, or an admin ends or deletes a table, removes a seat or a spectator, or signs an account out everywhere, the bot posts a line to a private mod log channel that only the server’s moderators can read: the table’s name, the name the person had at that table (or, for signing out, their display name), the reason for a report, and which admin acted; never who reported, chat lines or any id. It stays until a Discord moderator deletes it. When you ask for an account in the access-request channel, the bot replies with your request for a moderator to approve or decline; approving gives you the role that lets you sign in, and the request then says which moderator answered. When the CMD & CTRL Discord server bans you, takes that role away, or you leave it, Discord tells the bot, which asks the server to sign you out everywhere at once; the mod log then gets your display name and the reason, and no id. If you link CMD & CTRL on Discord, the server sends Discord your display name, your games played, your games won and the date you joined, which your Discord profile shows and the roles of servers you are in can use; it sends them again when a game you sat in ends. If you turn on notifications, the server asks Discord’s bot to send you direct messages naming the table and its turn number, or, for a game about to be closed for inactivity, the time it closes, with a link back to it; Discord holds those messages under its own policy." +
        ` If you turn on Discord status, the bot reads your status in the CMD & CTRL Discord server, and the name of a game you are playing, and shows it to the people your setting allows. It is kept in memory for at most ${F.discordPresenceMinutes} minutes and never written down. Discord already shows your status to that server’s members. The bot forwards nothing about anyone who has not turned it on, and never a custom status, what you listen to or stream, or any other detail.`,
    },
    {
      who: "GitHub",
      what: `Bug reports, ideas, questions and deck requests are filed as issues in this project’s public repository. They carry your display name, what you wrote, the browser log, and for an idea the copy of your settings. A screenshot is hosted by this server and shown through GitHub’s image proxy, so GitHub’s servers fetch it; the link stops working after ${F.bugArtifactDays} days. Anyone can read a public issue.`,
    },
    {
      who: "The model provider, when model bots are on",
      what: "Bot seats at the “assisted” and “strong” tiers send a text description of the game as that seat sees it (its own hand, the public cards, life totals, the stack, its deck list and the legal moves) and the names of the players at the table to a language-model API: Anthropic’s, or an OpenAI-compatible endpoint the operator runs. No Discord ids, avatars, emails, sign-in tokens or chat messages are sent. With no model configured, which is the default, those tiers can’t be chosen and nothing is sent.",
    },
    {
      who: "Cloudflare",
      what: "Traffic reaches the server through a Cloudflare tunnel, so Cloudflare handles every request in transit, including the session cookie. Backups, when on, are stored in Cloudflare R2, encrypted.",
    },
    {
      who: "Scryfall, Moxfield and Archidekt",
      what: "Card data and pictures come from Scryfall through this server’s cache, and a deck imported by link is fetched by the server. They see the server, not you.",
    },
    {
      // ADR 0179: lib/shopLinks.ts (the link is built in the browser from
      // card names), components/ShopLinks.svelte (rel="noopener
      // noreferrer"), settings.ts display.shopLinks. No server route
      // sees the click.
      who: "Card shops, if you follow a shop link",
      what: `Where the site is set up for them, the Decks, Catalog, Tables and Stats pages show links to buy the cards at a shop such as TCGplayer or Card Kingdom. ${SHOP_DISCLOSURE} Following one takes you to the shop’s own site, sometimes through the shop’s partner network on the way, and from there the shop’s own privacy terms and cookies apply. The link holds card names and nothing about you, and it opens without telling the shop which page you came from. CMD & CTRL does not track the click: following a link sends nothing to this server and nothing is recorded. You can hide the links in Settings, under Display. That choice is kept with your settings: with your account if you are signed in, otherwise only in this browser.`,
    },
    {
      // #3558: routes/Funding.svelte. Plain links with rel="noopener
      // noreferrer"; no server route sees the click.
      who: "GitHub Sponsors, Ko-fi or Patreon, if you follow a support link",
      what: "The funding page may link to a place where you can choose to support CMD & CTRL. Following a link takes you to that site, under its own terms, privacy policy and cookies. The link holds nothing about you and opens without telling that site which page you came from. CMD & CTRL does not track the click: following a link sends nothing to this server and nothing is recorded.",
    },
  ];
</script>

<Page
  title="What is stored about you, and how to delete it"
  lede="cmd_and_ctrl is a hobby Magic: The Gathering Commander table. This page says what it stores, why, for how long, who else sees it, and how to delete it. We do not sell data, show ads or run analytics. The only cookie is the session cookie. If this page and the code ever disagree, that is a bug."
  width="prose"
>
  {#snippet meta()}
    <!-- The operator and its contact (#3358) come from lib/legalNotice.ts,
         the same constants the terms of service use. -->
    <p class="contact" id="contact">
      Run by {OPERATOR_NAME}, a {OPERATOR_STATE} limited liability company. Contact:
      <a href={CONTACT_URL}>{CONTACT_TEXT}</a>. See also the
      <a href={TERMS_HASH}>terms of service</a>.
    </p>
  {/snippet}
  <div class="stack">
    <section aria-labelledby="stored-title">
      <h2 id="stored-title">What is stored, and why</h2>
      <ul class="rows">
        {#each stored as r (r.what)}
          <li class="row">
            <h3>{r.what}</h3>
            <dl>
              <dt>What</dt>
              <dd>{r.details}</dd>
              <dt>Why</dt>
              <dd>{r.why}</dd>
              <dt>How long</dt>
              <dd>{r.howLong}</dd>
            </dl>
          </li>
        {/each}
      </ul>
      <p class="help">
        A guest seat has no account. The name you typed is stored with the game like any other seat.
      </p>
    </section>

    <section aria-labelledby="shared-title">
      <h2 id="shared-title">Who it is shared with</h2>
      <ul class="rows">
        {#each sharedWith as p (p.who)}
          <li class="row">
            <h3>{p.who}</h3>
            <p>{p.what}</p>
          </li>
        {/each}
      </ul>
    </section>

    <section aria-labelledby="delete-info-title">
      <h2 id="delete-info-title">Deleting your account</h2>
      <p class="help">
        A signed-in Discord account can be deleted from the account menu, or here. It removes your
        decks, drafts, cubes, deck-request history, playmats, friends and blocks, pod memberships,
        AI model key, settings, last table setup, notification settings, stats settings and Discord
        sign-in, cancels the scheduled tables you host, signs you out everywhere, and turns your
        seat in every table that has ended into “Deleted player”, so the other players keep their
        games. It is refused while you hold a seat at a table that has not ended.
      </p>
      <p class="help">
        Some things are not ours to delete. Issues already filed on GitHub are public; ask through
        the contact above and the owner will edit or remove one. Backups roll off on the schedule
        above. If you sign in with Discord again afterwards you get a new, empty account.
      </p>
      <div class="del">
        <DeleteAccount />
      </div>
    </section>

    <p class="help">
      Contact: <a href={CONTACT_URL}>{CONTACT_TEXT}</a>. Questions about what is stored are welcome.
    </p>
  </div>
</Page>

<style>
  .stack {
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 26px;
  }
  /* The shared section head (the display face), as About's and the roadmap's. */
  h2 {
    margin: 0 0 10px;
    font-family: var(--font-display);
    font-size: 19px;
    font-weight: 800;
    letter-spacing: -0.005em;
    text-transform: none;
    color: var(--fg);
  }
  h3 {
    margin: 0 0 6px;
    font-size: 14px;
    font-weight: 700;
    color: var(--fg);
  }
  .contact {
    margin: 8px 0 0;
    font-size: 14px;
  }
  .contact a,
  .help a {
    color: var(--accent);
  }
  .help {
    margin: 10px 0 0;
    max-width: 72ch;
    color: var(--fg-muted);
    font-size: 13px;
    line-height: 1.6;
  }
  .rows {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
  .row {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    padding: 12px 14px;
  }
  .row p {
    margin: 0;
    color: var(--fg-muted);
    font-size: 13px;
    line-height: 1.55;
  }
  dl {
    margin: 0;
    display: grid;
    grid-template-columns: 5.5rem minmax(0, 1fr);
    gap: 4px 12px;
    font-size: 13px;
    line-height: 1.55;
  }
  dt {
    color: var(--fg-muted);
    font-family: var(--font-mono);
    font-size: 10.5px;
    letter-spacing: 0.12em;
    text-transform: uppercase;
    padding-top: 2px;
  }
  dd {
    margin: 0;
    color: var(--fg-muted);
  }
  .del {
    margin-top: 14px;
    background: var(--surface);
    border: 1px solid var(--danger-line);
    border-radius: var(--radius-lg);
    padding: 14px 16px;
    max-width: 640px;
  }
  @media (max-width: 560px) {
    dl {
      grid-template-columns: minmax(0, 1fr);
    }
    dt {
      padding-top: 6px;
    }
  }
</style>
