# Domain model

The entities and how each is stored. The schema itself is the goose migrations in `sql/schema/`; this file says what the tables mean. Code layout is in [`../ARCHITECTURE.md`](../ARCHITECTURE.md).

## The team in real life

Tiimit serves one team: VJS Kuntofutis, a hobby football team in the VJS club. Elsewhere in the specs and code, "the club" means this team. It is implicit: nothing is stored per club or team.

- **People.** One organizer (Human-PM) runs the practices and is the only one with MyClub admin access, so the only one who can download the player and attendance exports. Two assistant organizers, who are players too, hand out the vests. All three are users of Tiimit (see [User and session](#user-and-session)).
- **Seasons.** The year has two similar seasons, winter (Nov–Mar) and summer (Apr–Oct). Tiimit doesn't store seasons and doesn't need to. A season change shows up only as roster turnover: leavers are set inactive, joiners are added by hand.
- **Signing up.** Every player signs up for each practice in MyClub. A player starts at "no answer" and moves to "attends" or "doesn't attend". Only "attends" reaches the teams (see [Practice](#practice)). Some "no answer" players still turn up and need a place on a team that is already split; Tiimit can't do that yet (I4 in [`product-notes.md`](product-notes.md)).

## Player

A member of the club who can be put on a team. Table `players`.

- **Name** and **MyClub ID** (unique): the ID is how attendance rows are matched to players.
- **Scores**: run power and ball handling, whole numbers 0–10 in the UI, stored as `REAL`. A new player added by hand starts at 5/5 so an unknown player doesn't weaken one team (legacy/players.md). The total drives team balancing (`internal/player/scoring.go`).
- **Goalie**: whether the player is willing to play in goal. Each team should get one.
- **Inactive**: `inactivated_at` set means the player has left or paused; inactive players are listed separately on the players page. (Practice creation matches attendees by MyClub ID without checking this, so an inactive player who signs up is still distributed.)

## Practice

One session on one date, split into two teams. Table `practices`; who plays where is `practice_players`.

- A practice is created from an attendance report, dated from the report's file name. There is at most one practice per date: a report for a date that already has one creates nothing (milestone 05). The check is in the code, not the database, and compares the stored date's first 10 characters, since dates are stored as text such as `2026-11-30 00:00:00 +0000 UTC`.
- Rows marked "attends" whose MyClub ID matches a player become the practice's players; a player listed twice is added once. "No answer" and "doesn't attend" rows are ignored. An "attends" row with no matching player, or one that can't be read, is left out and listed to the organizer right after the import; the list is not stored.
- The player list is fixed once the practice is created: players can move between teams but none can be added or removed (I4, I5).
- **Team**: each practice player is on team 1 or 2. Exactly two teams is assumed throughout, including the database check.
- **Vest**: whether the coach has handed this player a vest at this practice.
- Nothing can be deleted in the app yet. The schema declares that deleting a practice or player removes their practice rows (`ON DELETE CASCADE`), but SQLite enforces that only with foreign keys switched on, which `internal/db/config.go` doesn't do. A milestone that adds deleting switches them on first.

## User and session

Someone who can log in: the organizer or an assistant organizer. Tables `users` (username, hashed password) and `user_sessions` (cookie session id, expiry 14 days, soft-deleted on logout). A new user joins with an invite link that a logged-in user creates; there is no open sign-up. The first user of an empty database is created on startup from the `FIRST_USER_USERNAME` and `FIRST_USER_PASSWORD` settings (milestone 03).

- **Username** is stored trimmed and lowercased, and login normalises the typed name the same way. A new username is 5 to 20 letters (a to z, å, ä, ö); older usernames are not checked against that.
- **Password** is stored as a bcrypt hash of exactly what was typed. A new password is 10 to 64 characters and at most 72 bytes.

- **All users have the same rights.** Any logged-in user can add and edit players, create practices, move players and tick vests. Organizer-only rights are not built (I21).
- A user is not linked to a player, even when the person is one.

## Invite

A one-time link for creating an account. Table `user_invites`: a random token (the link's last part), who created it, when, when it expires (2 days later), and once used, when and which account it created. Nothing is shown about who invited whom.

- **One account per invite.** Using it up and creating the account happen in one transaction; a second use gets "already used".
- **Opening the link never uses it up**, because chat apps open links to build a preview.
- Invites are never listed, revoked or deleted; an unused one simply expires.
- Times are written from Go in UTC, cut to whole seconds, and compared in SQL against a "now" passed in (see `ARCHITECTURE.md`, Decisions).
