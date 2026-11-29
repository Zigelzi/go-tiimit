# Milestone 05: Import summary on the practice

**Status:** done · **Branch:** feature/import-summary
<!-- Status: draft → red-teamed → in-progress → done -->

## Why
Serves **Setting up the practice, step 3** (importing the report) and **step 4** (reviewing the teams). Takes on **I3** (show attendees who couldn't be distributed) and the review part of **I25**.

Today an attending player who isn't in Tiimit's roster is left out silently; only the server log knows. The organizer finds out on the pitch, when someone has no team, and the teams are uneven. Players skipped for an unreadable row are listed on a separate result page that the organizer has to click past. After this milestone the organizer lands on the new practice and sees at a glance how many attending players made it into the teams, and who was left out and why, so they can add the missing players in Players before the next practice.

Design reference: Option B, frames B2 to B4, in the "Setup flow options" page of the design project (https://claude.ai/artifact/NatFzoXxon4SqGL5qkxxnc).

## Decided
- **Direction B: review after, not before.** The practice is created straight away and the summary is shown on the practice. A check step before creating (Option A) costs a tap at every practice for a rare problem. A player left out tonight is fixed in Players for the next practice; this milestone does not get them into tonight's teams (I4).
- **The summary only informs.** Its actions are a Details / Hide toggle and a close button. No re-upload, no add-to-roster button, no goalie count (the goalie tags in the team lists show that).
- **The summary is shown only right after the import** (Q3 at kickoff). Closing it hides it on that screen; nothing is remembered. Opening the practice later, or reloading the page, shows no summary. This needs no migration and stores no names of people outside the roster.
- **What the count counts** (Q4 at kickoff): "X of Y in the teams", where Y is the attending rows in the report. Rows of people not coming, or who haven't answered, are not counted and never shown as left out. Counting the "no answer" people is a later idea (I35).
- **One practice per date** (Q2 at kickoff): importing a report for a date that already has a practice creates nothing and points to the existing practice. This stops a re-upload, after adding a missing player, from leaving two practices for one date that can't be deleted. It also covers a double tap on the upload.
- **The date still comes from the file name.** MyClub's default export file name carries it (Q5 at kickoff). Reviewing or picking the date is a later idea (I36).
- **No loading state.** The import is quick enough that the organizer wouldn't see one (E6 at kickoff). Idea I37 if that changes.
- **An unrecognised attendance answer** (Q6, R4): the row is listed with its reason but is not counted in "of Y", since nobody can tell whether the person was coming. The left-out list shows whenever any row is listed, even when the count line says everyone attending is in.
- **The date is checked first** (R1, R2): the date from the file name is read and compared with existing practices before the report is read, so a refused import shows no left-out list. The check is in the code, comparing the date part only (`2026-11-30`); there is no database rule, because existing practices may already share a date and a migration adding one would stop the server starting. Two near-simultaneous uploads could still both pass the check; accepted for one organizer uploading.
- **Duplicate rows are removed by MyClub ID** before matching (R6), so a readable attending row listed twice appears in neither the count nor the left-out list. Unreadable rows are not compared with each other (code review, round 1).
- **How the organizer lands on the practice** (Q5, R3): the upload is answered with the practice page itself, and the address bar changes to the practice's address. A reload then loads the practice normally: no file is sent again and no summary shows. No names go in the address. The summary is kept out of htmx's page history, so the left-out names aren't stored on the phone. Milestone 06 must keep the upload an htmx request for this to hold.
- Each left-out row shows the player's name, the reason, and where to find them: the MyClub ID, or the row number in the file when the ID itself is the problem. Footer: "Add missing players in Players before the next practice."

## Scope
- **In:**
  - After a successful import, the organizer lands on the new practice with a summary on top: everyone in (B2), or how many were left out with a Details list (B3, B4).
  - Attending players not in the roster are left out and listed with the reason "Not in your roster" (I3).
  - Rows skipped for an unreadable MyClub ID (milestone 01's rule) are listed in the same summary. The separate result page goes away.
  - A report where no attending player matches the roster creates nothing and lists who was left out, instead of "try again later".
  - The same player listed twice in a report doesn't break the import.
  - A second import for a date that already has a practice is refused, with a way to open the existing one.
- **Out:**
  - The upload flow itself: the Home card opening the file picker, the column help and the "This file can't be used" screen. That is milestone 06 (I38).
  - Getting a left-out player into tonight's practice (I4, I5).
  - Remembering that the summary was closed, or showing it again later.
  - Counting "no answer" people in the summary (I35).
  - Inactive players who sign up are still distributed and counted as in the teams (I24).
  - Choosing the practice date (I36), a loading state (I37).

## Acceptance conditions (BDD)

### S1: Organizer imports a report where every attending player is in the roster
- Given four players are in Tiimit's roster
- And the organizer has an attendance report where all four are attending
- And the report has a fifth person who has answered that they are not coming
- And the report has a sixth person who hasn't answered
- When the organizer imports the report
- Then the organizer sees the new practice
- And the organizer sees that all 4 players are in the teams
- And the organizer sees no list of left-out players
- And the names of the fifth and sixth person are not shown

### S2: Organizer imports a report with an attending player who isn't in the roster
- Given three players are in Tiimit's roster
- And the organizer has an attendance report where four people are attending
- And the fourth person is not in the roster
- When the organizer imports the report
- Then the organizer sees the new practice with the three players
- And the organizer sees that 3 of 4 players are in the teams
- And the organizer sees the fourth person's name
- And the organizer sees that they are not in the roster
- And the organizer sees the fourth person's MyClub ID

### S3: Organizer imports a report with an unreadable MyClub ID
- Given four players are in Tiimit's roster
- And the organizer has an attendance report where all four are attending
- And the fourth player's MyClub ID is not a number
- When the organizer imports the report
- Then the organizer sees the new practice with the other three players
- And the organizer sees that 3 of 4 players are in the teams
- And the organizer sees the fourth player's name
- And the organizer sees that the MyClub ID is not a number
- And the organizer sees the row number of that player in the file

### S4: Organizer imports a report where no attending player is in the roster
- Given two players are in Tiimit's roster
- And the organizer has an attendance report where two other people are attending
- When the organizer imports the report
- Then no practice is created
- And the organizer stays on the set-up page
- And the organizer sees that none of the attending players could be put in the teams
- And the organizer sees the names of both people
- And the organizer sees that they are not in the roster

### S5: Organizer imports a report that lists the same player twice
- Given four players are in Tiimit's roster
- And the organizer has an attendance report where all four are attending
- And one of them is listed twice
- When the organizer imports the report
- Then the organizer sees the new practice
- And that player is in the teams once
- And the organizer sees that all 4 players are in the teams

### S6: Organizer imports a report for a date that already has a practice
- Given a practice already exists for 30 November
- When the organizer imports a report for 30 November
- Then no new practice is created
- And the organizer sees that a practice for that date already exists
- And the organizer can open the existing practice
- And the organizer sees no list of left-out players

### S7: Organizer closes the summary
- Given the organizer has just imported a report and sees the summary
- When the organizer closes the summary
- Then the summary is no longer shown
- And the teams are still shown

Verification: manual (closing happens in the browser). The server's part is covered by S8.

### S8: Organizer reloads or reopens the practice
- Given the organizer has imported a report where one attending player was left out
- When the organizer reloads the page or opens the same practice again later
- Then the organizer sees the teams
- And the organizer sees no summary

## Test notes
- All: acceptance tests in `cmd/web/handlers_practice_test.go`, driving the real handlers through `httptest` with milestone 01's upload helper and reports built in memory from made-up names. Roster players are added with `addPlayer`.
- Exact texts the tests assert (R8). Count line: "All 4 players in the teams" when everyone attending is in, otherwise "3/4 attending players in the teams", with "1 player left out" or "2 players left out". Reasons reuse milestone 01's texts: "No MyClub ID (Jäsennumero) in the report.", "The MyClub ID (Jäsennumero) "x" is not a number.", "The attendance answer (Osallistuu) wasn't recognised."; new: "Not in your roster." Footer: "Add missing players in Players before the next practice." S4: "None of the attending players could be put in the teams." S6: "A practice for this date already exists." with an "Open practice" link.
- Report file names carry a full date, such as `osallistujat-2026-11-30.xlsx`.
- S1 to S3: assert on the response to the import: the practice's teams, the count line, and for S2 and S3 the left-out name, reason and MyClub ID or row number. The response also carries the practice's address for the address bar (R3). S1 asserts that the fifth and sixth made-up names appear nowhere (R7: one "Ei osallistu", one blank answer).
- S4: asserts no practice exists afterwards, both made-up names are on the page with "Not in your roster.", and the response doesn't change the address bar. A second test covers the other route (R5): every attending row has an unreadable MyClub ID, and each name is listed with its own reason. Today's "try again later" path is replaced.
- S5: asserts the practice holds four players and the count line says all 4 (Q1: the second row is ignored silently). Today this fails with "Try again later" (R6).
- S6: creates a practice for 2026-11-30 first, imports a report dated 2026-11-30 again, asserts the practice count is unchanged, the page links to the existing practice and no left-out name is shown. Use a report with an unreadable row, to prove the date is checked first (R2).
- S7: manual: import with one left-out player on a phone, tap Details, then close; the teams stay.
- S8: GET the practice page after an import with a left-out player and assert the summary text is absent. A reload is the same GET (R3).
- Unit tests where a rule lives outside the handler: the count and the left-out list (attending rows only, unrecognised answers listed but not counted, duplicates removed, not-in-roster), table-driven, with the cases no scenario names: no attending rows at all, every row unreadable, a duplicate that is also not in the roster, only an unrecognised answer listed while everyone attending is in. The same-date check gets a test against a date stored the way the app stores it (`2026-11-30 00:00:00 +0000 UTC`), since SQLite's `date()` can't read that format (R1).

## Open questions
None open.

## Decisions log
- **Kickoff Q1** Two milestones: 05 (this, problem 1) then 06 (upload from Home and export guidance, problems 2 and 3). 05 first because left-out players make the teams uneven, while milestone 01 already names missing columns after a failed upload.
- **Kickoff Q2** One practice per date (option b). **Kickoff Q3** Summary only right after the import (option a). **Kickoff Q4** Count attending rows only; "no answer" later (I35). **Kickoff Q5** Date stays from the file name; picking it later (I36). **Kickoff E6** No loading state (I37). All written into Decided.
- **Q1** A player listed twice is ignored silently: counted once, not listed as left out. Human-PM knows of no case where MyClub exports duplicates, so S5 only guards against a crash.
- **Q2** The team never has two practices on the same day, so refusing a second practice by date (S6) blocks no real case.
- **Q3** Accepted: a later export with more sign-ups can't replace a practice that already exists for its date. Replacing teams stays out of scope.
- **Q4** The summary sits on top, above the team tabs. Up to 4 left-out players have been seen so far, so a long Details list isn't expected.
- **R1** Accepted, corrected. The same-date check lives in the code, not a database rule: the local dev database already has 6 dates with several practices, and if the live one has any, a migration adding the rule would stop the server starting. The red-team suggested comparing with SQLite's `date()`; checked at step 3, it returns nothing for the stored format (`2026-02-23 00:00:00 +0000 UTC`), so the check would never fire. Compare the first 10 characters instead.
- **R2** Accepted. The date is checked before the report is read; S6 gains "no list of left-out players".
- **R3** Accepted; resolves Q5. Answer the upload with the practice page and the practice's address, no redirect and nothing stored. Constraint on milestone 06 noted in Decided.
- **R4** Resolved by Q6: an unrecognised answer is listed but not counted (option a).
- **R5** Accepted. S4's wording covers both routes (not in the roster, or every row unreadable) and says the organizer stays on the set-up page.
- **R6** Accepted. A duplicate row fails the import today (two rows for one player in one practice aren't allowed); duplicates are removed by MyClub ID before matching.
- **R7** Accepted. S1 has one "not coming" and one blank answer, and neither name is shown.
- **R8** Accepted. Exact texts in Test notes; S8 covers a reload.
- **R9** No change: 8 scenarios, at the ceiling.
- **Q5** Resolved by R3. **Q6** (from R4) Option a, Human-PM.
- **Code review, round 1** (`/code-review high`): fixed: a database error while matching the roster stops the import with "Try again later" instead of leaving players out silently (blocking); the error panels carry `hx-history="false"`, since S4 lists names of people outside the roster (blocking); the count rule's missing unit cases (every row unreadable, only an unrecognised answer, a duplicate not in the roster) added (blocking); a report with nobody attending and an unrecognised answer gets the plain "no attending players" message; "1 player in the teams" instead of "All 1 players"; ARCHITECTURE.md describes the whole-page reply; a stale doc comment and an em dash removed. Declined: removing duplicate unreadable rows, since MyClub doesn't export duplicates (Q1) and S5 only guards the crash; the Decided line was narrowed instead. The database-error fix has no test: making SQLite fail on purpose would take more code than the fix.
- **Built, slice 3:** the two set-up errors (S4, S6) use the basic look of the design's error banner: red tone, tinted header with an icon, details and one action on white. S4 also links to Players. The full banner component is I39, a later milestone, at Human-PM's request.
- **Built, slice 1:** the layouts' empty error banner is no longer an out-of-band swap. A whole page sent to an htmx request would otherwise hand that element to the page being replaced, and the new page would have nowhere to show later errors.
- **Built, slice 2:** the count line reads "3/4 attending players in the teams" instead of "3 of 4 in the teams", Human-PM's wording after testing slice 1: it says the count is of attending players only.
- **Built, slice 1:** 01/S4's test now expects the organizer to land on the practice with the summary, since the separate result page is gone. What it checks (the practice holds the other three, the skipped name and reason are shown) is kept.

## Slices
1. **Summary replaces the result page.** The import lands on the practice with the summary (everyone in, or the count with Details), using today's skip reasons, with unrecognised answers listed but not counted. The upload is answered with the practice page and its address (R3), so a reload or a later visit shows no summary. Covers S1, S3, S7, S8.
2. **Report players not in the roster.** Not-in-roster attendees join the left-out list and the count; a report with no matches creates nothing and lists the names; a duplicate row doesn't break the import. Covers S2, S4, S5.
3. **One practice per date.** Covers S6.
