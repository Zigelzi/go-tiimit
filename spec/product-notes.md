# Product notes

Reference for agents: dated observations from use, and the ideas list. Agents keep it up to date. The headings are the flows in [`user-flows.md`](user-flows.md).

## Observations

- 2026-11-17: Switched to the agentic workflow. Everything shipped before this date is described in [`legacy/`](legacy/); this file's ideas were extracted from it.
- 2026-12-04: Reviewing the teams after setup (Setting up the practice, step 4) is the most annoying step so far. The organizer moves a player every 2nd or 3rd practice. Uneven games have come from one team getting the good runners while the other got the good ball handlers; the warning sign looked for first is two of the fastest runners on the same team. Updating some players' scores to be more accurate has already made games more even, and the 5/5 default for new players is a good enough guess.

## Ideas

Numbers are stable: a done or dropped idea keeps its number and is ticked, never removed or renumbered. A milestone that takes on an idea names it in its Why section and marks it here when it is done.

### Team player management

- [x] **I1** Where the coach finds a player's MyClub ID when adding one by hand. Assumed they look it up in MyClub; revisit if it proves to be friction. *(legacy/players.md)*
- [x] **I2** Mark a player as goalie or not; archive and unarchive players. Done before the switch to this workflow: goalie editing and setting players inactive or active again. *(legacy/improvements.md)*

### Setting up the practice

- [x] **I3** Show the attendees who couldn't be distributed (for example, not in the club's roster). Done in milestone 05: the import summary on the new practice lists them with the reason.
- [ ] **I5** Create and distribute a guest or tryout player.
- [ ] **I6** Notify the other coaches by email about a new practice.
- [ ] **I7** Moving a player updates both teams without a page reload and keeps the coach on the tab they were looking at; both teams' scores, player counts and vest counts are right after the move. *(legacy/practices.md, slice 4, not built)*
- [ ] **I8** Feedback when a player moves to the other, hidden tab: ship without it and see, highlight the other tab, or show who moved where. *(legacy/practices.md, open decision; recommendation there: ship without)*
- [ ] **I9** Show the score difference between the teams.
- [ ] **I10** Re-roll the distribution from the practice page.
- [ ] **I25** A review step after importing the attendance report: before the practice is created, the organizer sees who was imported and which rows failed, and can act on them. Milestone 01 only lists skipped players after the import (01/R8). Overlaps I3. Partly done in milestone 05: the organizer sees who was left out and why, but right after the practice is created (direction B), not before. Acting on the rows from there (adding a player to the roster or to tonight's practice, I4) is not built.
- [ ] **I35** Count the "no answer" people in the import summary, so the organizer sees who might still turn up. Milestone 05 counts attending rows only (05 kickoff Q4).
- [ ] **I36** Review or pick the practice date when setting up, instead of taking it only from the file name (05 kickoff Q5).
- [ ] **I37** A loading state while the attendance report uploads. Deferred: the import is quick enough that the organizer wouldn't see it (05 kickoff E6). Partly done in milestone 06: an "Uploading..." line shows while the file uploads (06/R8); progress or a spinner is not built.
- [ ] **I40** Show the remaining upload failure about the file's contents (a damaged file whose rows can't be read) on the "No practice was set up" page, instead of an error banner. From 07/Q6; the other one it named was dead code, removed in 07.
- [ ] **I39** One banner component for every page, from the design project's "Error banner" page. Mostly done in milestone 07: the error, warning and success tones, the red banner at the top of every page, the import summary as an amber or green banner, scrolling to an error, and the wording rules in `feedback-messages.md`. Left: a retry button (goes with I12), chips for missing columns, and "Show all N" after 3 rows (07 kept the left-out list hidden until tapped instead).
- [x] **I38** Set up from Home with export guidance (Option B, frames B1, B5 and B6 of the design project's "Setup flow options" page). Done in milestone 06: the Home card uploads on pick, a sheet names the three columns, and a file that can't be used gets its own page with the reason, the columns found and missing, and the way on.
- [ ] **I41** Make reviewing the teams quicker (Setting up the practice, step 4). Cause: the split balances one combined score (run power x 1.2 + ball handling), so a team of runners and a team of ball handlers can have equal totals. Run power matters most, and spreading the fastest runners matters more than equal totals. Options, cheapest first:
  - Show run power and ball handling per team (and maybe the top runners), updated after each move. Builds on I9. Prototype the look first.
  - Split the fastest runners first (the top two on different teams), then balance totals.
  - Balance run power and ball handling separately. Trying every split is fast at today's size (20 players: about 185,000 splits); around 30 players or with three teams it needs a smarter method.
  - Suggest a swap when the teams are uneven.
  - Keep: goalies split evenly so they can rotate; team sizes differ by at most one.
- [ ] **I43** Analytics events to measure I41, added before any change to the split so there is a baseline of a few weeks. Sent from the server with a plain HTTP POST to PostHog's capture API (no new dependency). Never a player's name or ID, only scores and totals. Primary metric: the share of practices with at least one balancing move (today roughly 1 in 2 or 3).
  - `practice_created`: `distribution_version` (a constant next to the split code, changed with the algorithm), `player_count`, `goalie_count`, `run_power_diff`, `ball_handling_diff`, `top_runners_split`, `top_runner_count`.
  - `player_moved`: `minutes_since_created` (separates review moves from moves during practice), `move_number`, the moved player's `run_power`, `ball_handling` and `is_goalie`, and `run_power_diff`, `ball_handling_diff` and `top_runners_split`, each `_before` and `_after` the move.
  - Top runners: every player in the practice, goalies included, whose run power is at least the second-highest run power there. Ties are all in, so there can be more than two. `top_runners_split` is true when the teams' numbers of top runners differ by at most one. Fewer than two players: not sent.
  - Optional: `practice_rated` if I44 is built, the only measure of the real outcome; `balance_warning_shown` if I41 adds a warning.
  - At one or two practices a week the numbers show a direction, not proof.
- [ ] **I42** Select the number of teams to create to a practice (2 or 3 teams).
  - [ ] Now we get 22+ players on a small field, so sometimes we play with 3 team tournament, so one practice can have three teams (8v8v8).

### Running the practice

- [ ] **I4** Distribute players who showed up without signing up (Running the practice, step 3).
- [ ] **I11** Show the number of players on the practice card.
- [ ] **I12** A vest tick that fails to save is visible on screen. Open decision: rely on the mismatch with the header count (recommended there), or untick the box automatically. *(legacy/practices.md, slice 2)*
- [x] **I13** Label the team tabs by vest colour, by team number, or both. Check how the coach actually refers to the teams during a session. *(legacy/practices.md, open decision)*
- [ ] **I14** Keep two devices in sync when two coaches hand out vests at once. Only worth it if that starts happening.
- [ ] **I24** Inactive players are still distributed into teams. Found before milestone 00; left alone there because it changes what a coach sees.
- [ ] **I44** Rate how even the games were after the practice: one tap, 1 to 5, by the organizer who ran it. The only measure of what I41 is for (even games, not fewer moves): a split can need no moves and still give lopsided games, for example when the scores are off. Sends `practice_rated` (I43) with the rating and the practice's `distribution_version`. Open: who rates when two organizers were there, and how the organizer is reminded to rate. Free alternative: a note on the phone after each practice.

### User management

- [ ] **I15** Reset password.
- [ ] **I16** Sign-up that an admin initiates or verifies.
- [x] **I17** Deprecate the CLI; needs a safe way to create users first. Done in milestone 03: invitations (milestone 02) plus the first user from settings on an empty database.
- [ ] **I21** Organizer-only rights: the organizer (an admin user) manages users and player details; assistant organizers (basic users) can view practices and tick vests, nothing else.
- [ ] **I26** Change your own password while logged in. Users created with the old CLI have a password cut to its first word and lowercased (tech review #4, skipped in milestone 02), and this is how they would replace it. Nobody has asked for it yet.
- [ ] **I27** Roles for a multi-club Tiimit, if it ever serves more than one team: a Tiimit admin (across all teams), a primary organizer per team, and assistant organizers per team. Builds on I21; not before a milestone asks for multi-club.
- [ ] **I28** Reject common or breached passwords when an account is created or a password changed, as NIST SP 800-63B rev 4 recommends. Needs a password list shipped with the app or an outside service; left out of milestone 02 (02/Q4) as too much for a handful of users.
- [ ] **I29** A show-password toggle on the login and sign-up forms, so a long password typed with one thumb can be checked before sending. From 02/R4.

### Technical

- [ ] **I18** Tell "database unavailable" apart from "not logged in": the auth middleware treats every session lookup error as logged out. *(legacy/improvements.md)*
- [ ] **I22** The login cookie lacks the `Secure` flag and sets no explicit `SameSite` (`cmd/web/handlers_auth.go`). *(00/R12)* Do right after milestone 04, together with removing the username from the failed-login log line (04/R3, 04/R31).
- [ ] **I23** Forms have no CSRF protection. *(00/R12)*
- [ ] **I30** Store login sessions and invitation tokens hashed, so a copy of the database (a backup, a stolen SD card) is not a working login. *(04/R2)*
- [ ] **I31** nginx in front of Tiumo: an HSTS header, so phones stop trying plain http, and a rate limit on the login page. *(04 review)*
- [ ] **I32** Copies of the database backups off the Pi, so a failed SD card does not lose the club's data. The next most valuable step after milestone 04. *(04/R8)*
- [ ] **I33** More systemd hardening for the app: an empty `CapabilityBoundingSet=`, `PrivateDevices`, `ProtectKernelTunables`, `ProtectKernelModules`, `ProtectControlGroups`, `RestrictSUIDSGID`, `LockPersonality` and `RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX`. Would take `systemd-analyze security` from 8.3 to roughly 5 or 6; each needs a test on the Pi, since a wrong one shows only as a failed start. Skipped in milestone 04 by Human-PM. *(04 slice 2)*
- [ ] **I34** Rehearse the restore on the Pi (milestone 04's S6): tick a vest, create an invitation, follow "Restoring a backup" in the deployment guide with a deploy backup taken a minute earlier, and check that the tick is gone, the phone is on the login page and the invitation no longer works. The steps passed on the laptop only; a backup never restored on the Pi is not known to work. Moved out of milestone 04 by Human-PM. *(04/S6)*
- [x] **I20** Deploy like Roundtrip. Done in milestone 04; what it left is in I32, I33 and I34. Roundtrip's milestone 18 (`../roundtrip/spec/milestones/18-pi-deploy.md`, files in `../roundtrip/deploy/`) solved most open items in [`../docs/deployment-guide.md`](../docs/deployment-guide.md#known-gaps--improvement-backlog), on the same Pi. Port it rather than redesign it:
  - [x] A database backup with SQLite's `.backup` before every deploy, plus a weekly systemd timer; each keeps its newest 3. This is the most valuable part, because every deploy migrates the club's only copy of the data. (gaps 6, 12)
  - [x] One root script kept in the repo (`roundtrip-pi`: backup, install, restart) as the only command the deploy user may run with sudo. That removes the wildcard sudo rule and puts the sudoers file in the repo. (gaps 4, 7)
  - [x] Install with `install -o root`, keep one `.previous` binary instead of timestamped backups that pile up. (gaps 3, 4)
  - [x] After the restart, check that the app answers. If it doesn't, say so and print the rollback steps. (gap 5, without the automatic rollback, which Roundtrip left out on purpose)
  - [x] Stamp the build with its commit and log it at startup. Deploy only from a clean `main`. (gap 11)
  - [x] The systemd unit and an env file in the repo, with the address and environment read from it instead of hardcoded in `main.go`. (gap 8)
  - [x] `make deploy` instead of `./deploy.sh`, with the steps a person runs in one doc.

  Different from Roundtrip: Tiimit is public through nginx with login, so the firewall and nginx parts stay as they are. Rehearse a restore once before relying on the backups. Use `/code-review high`: this runs as root on a public server.
