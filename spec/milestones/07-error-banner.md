# Milestone 07: One banner for every page

**Status:** done · **Branch:** feature/error-banner
<!-- Status: draft → red-teamed → in-progress → done -->

## Why
When something the organizer does fails (setting a player inactive, moving a player, setting up a practice), Tiumo shows a red strip at the top of the page. On a phone it can be scrolled out of view, so the failure goes unnoticed. Screen readers don't announce it, and the text often says "Contact administrator" to the organizer, who is the administrator. The import summary has its own look, and it shows a red border on a practice that *was* set up. That makes red mean two things.

This milestone makes one banner with three tones (error: nothing happened; warning: done, but not completely; success: done, worth a check) and uses it in both places. A failure is then noticed, says what to do next, and the colour means the same thing on every page. The component is also what I12 (a vest tick that fails to save) will build its retry on.

Serves every flow where an action can fail, most of all **Setting up the practice**, step 3 (the import summary) and **Team player management** (Season changes, step 5; Player details, step 2). Takes on I39, except the parts listed under Out.

## Decided
- The design is the [Error banner page](https://claude.ai/artifact/NatFzoXxon4SqGL5qkxxnc#page-Error-Banner) of the design project: its anatomy (header with icon, title, description and ×; optional details; one optional action), tones, behaviour rules and measurements.
- The retry button ("Try again") is out (kickoff Q1). It needs a way to resend the request that failed, and belongs with I12, its first real use.
- Every error message is reworded to one pattern, written down so later milestones follow it (kickoff Q2). The pattern lives in its own doc, [`../feedback-messages.md`](../feedback-messages.md), linked from `constitution.md` under UI principles and listed in `README.md` (Human-PM).
  Every reworded message lives in one Go file, `cmd/web/messages.go`, as a named title, description and whether it can be closed. That file is what Human-PM reviews before any handler uses it (07/R8, R5). It has no test of its own.
- A file that can't be used keeps its own page ("This file can't be used", milestone 06). It is intentional and does not become a banner (Human-PM, kickoff). The banner is only for failures that aren't about the file's contents, and for the import summary.
- The import banner stays where the summary is today, inside the practice page, not in the slot at the top (07/R1). It is the one exception to "one banner at a time": an error at the top can show beside it, and a later action that works leaves it alone.
- The import summary keeps its list of left-out players hidden until tapped (kickoff Q3). This differs from the design's "first 3 rows, then Show all N": on a phone at the start of practice, the count is what matters, and the names are a detail.

## Scope
- **In:**
  - One banner component in the three tones, with a header, optional details and one optional action link.
  - The top-of-page error strip becomes the error tone, with a title and a description, on every page that shows it today.
  - The import summary becomes the warning tone (someone was left out) or the success tone (everyone is in the teams), in its place on the practice page.
  - The design's behaviour rules: one banner at a time at the top of the page; a new attempt replaces it and an action that works removes it; the page scrolls to an error that appears after an action; errors and warnings are announced to screen readers; nothing fades away by itself; × on warnings, successes, and errors on a page that still works without the fix.
  - Every error message reworded to [`../feedback-messages.md`](../feedback-messages.md), in `cmd/web/messages.go`.
- **Out:**
  - The retry button (I12).
  - A message when the phone gets no reply at all (no signal, the Pi down). Nothing comes back for the server to put in a banner, so the browser would have to show it itself. Goes with I12, which needs to resend the request anyway (07/R6).
  - Announcing the success banner to screen readers (07/R4). The new page is the confirmation.
  - Any change to the "This file can't be used" page (see Decided). Chips are out with it, since nothing else needs them yet.
  - The duplicate-practice wording on that page ("A practice on Monday 30 November already exists.", "Open that practice"). It isn't a banner; it stays in I39.
  - The form errors on the login and sign-up forms (`renderFormError`), which sit inside the form, not at the top of the page.
  - A banner that is stored and shown again after a reload. Banners exist only in the reply to the action that caused them.

## Acceptance conditions (BDD)
Exact texts of the error messages are in `cmd/web/messages.go` once Human-PM has reviewed it (slice 1). The texts below are the ones each scenario's test checks.

### S1: Organizer sets a player inactive and it fails
- Given the organizer is on the Players page
- And Tiumo can't save changes right now
- When the organizer sets a player inactive
- Then the organizer sees a red banner at the top of the page
- And its title is "Player wasn't set inactive"
- And its description is "Try again in a moment."
- And the banner can be closed
- And the list of players is unchanged

### S2: Organizer does something that works after a failure
- Given the organizer sees a red banner after a failed action
- When the organizer does an action that works
- Then the red banner is gone

### S3: Organizer's second action also fails
- Given the organizer sees a red banner after a failed action
- When another action fails
- Then the organizer sees one red banner
- And it is about the second action

### S4: Organizer imports a report where every attending player is in the roster
- Given three attending players in the report, all in the roster
- When the organizer imports the report
- Then the organizer sees a green banner above the teams saying "All 3 players in the teams"
- And the banner can be closed

### S5: Organizer imports a report with players left out
- Given three attending players in the report, two of them not in the roster
- When the organizer imports the report
- Then the organizer sees an amber banner above the teams saying "1 of 3 in the teams"
- And it says "2 players left out."
- And the names of the left-out players are hidden
- And the organizer can tap "Show who" to see them
- And the banner can be closed

### S6: Organizer's action fails further down a long page
- Given the organizer has scrolled down a long page
- When an action fails
- Then the page scrolls so the red banner is in view

Verification: manual (scrolling happens in the browser). The server's part, that the reply asks for the scroll, is a go test.

### S7: Organizer uses a screen reader when something fails or an import leaves players out
- Given the organizer uses a screen reader
- When an action fails, or an import leaves players out
- Then the screen reader reads the banner out straight away

Verification: a go test that red and amber banners are marked to be read out straight away. Human-PM has no screen reader, so the reading itself is not checked by hand (07/R4).

### S8: Organizer ticks a vest while the import banner shows
- Given the organizer has imported a report with players left out
- And sees the amber banner
- When the organizer ticks a player's vest
- Then the vest is ticked
- And the amber banner is still shown

### S9: Organizer opens the other team's tab and it fails
- Given the organizer is on a practice
- And Tiumo can't read the practice right now
- When the organizer opens the other team's tab
- Then the organizer sees a red banner at the top of the page
- And the banner can't be closed

S8 and S9 take the count past the soft cap of 8 (06/Q7): both came from the red-team (07/R1, 07/R5) and each covers a case the other scenarios don't.

## Test notes
- All: acceptance tests in `cmd/web`, through `httptest`, with the existing helpers. A failure is a real one: the test drops the table the action needs, not a hand-made address or a test-only switch (07/R11). Closing the whole database would not do, since the login check reads it too and the request would look logged out (I18). Texts are checked in the reply's visible text.
- S1: `PUT /players/{id}/inactivate` with the players table dropped. The reply leaves the table alone (`HX-Reswap: none`) and carries the banner out of band, with the title, description and a close button.
- S2: the reply to an action that works (the edit row, through `renderOK`) carries the empty slot out of band. Whole-page replies need no test: the new page has an empty slot.
- S3: a second failing request's reply carries exactly one banner, with the second action's title. The out-of-band swap replaces the slot, so the browser never holds two.
- S4, S5: rewrite 05/S1 and 05/S2, keeping what they check. "Show who" is a closed `<details>`, so the names are in the reply but hidden until tapped. The warning banner carries `hx-history="false"`, so the left-out names are not saved in the browser's history storage (07/R9). 05/S8 (a reload shows no summary) is unchanged.
- S6: every page loads `static/banner.js`, which scrolls to the top when a red banner lands in its slot; the test checks the page loads it and it is served. Manual: on a phone, scroll down the Players page, make an action fail, and see the banner come into view.
- S7: red and amber banners have `role="alert"`; green has neither `role="alert"` nor `role="status"`.
- S8: after an import with left-out players, the vest-tick reply does not touch the import banner (it sits outside the slot that `renderOK` empties).
- S9: `GET` the other team with the practice players table dropped; the banner has no close button.
- Closing a banner empties it and leaves the slot in place, so a later error still has somewhere to land (07/R2). Manual: close a red banner, make another action fail, see the new banner.

## Open questions
None open.

## Decisions log
- **Kickoff Q1** Retry button out, Human-PM: belongs with I12.
- **Kickoff Q2** Reword every message and document the rules, Human-PM: consistency now and for later milestones.
- **Kickoff Q3** Left-out list hidden until tapped, Human-PM.
- **Q4** Keep the amber warning tone, Human-PM: players who aren't in Tiumo are the most common problem at import, so the organizer needs a clear signal when someone is missing.
- **Q5** Error tone for "The practice is set up, but couldn't be shown", Human-PM. The organizer has to act (open it from Home) before going on.
- **Q6** The two upload failures about the file's contents stay error banners in this milestone, reworded, Human-PM. Moving them to "This file can't be used" changes milestone 06's page, so it is idea I40.
- **R1** The import banner stays in the practice page, outside the top slot, Human-PM. Every action that works empties the slot (a vest tick, a tab), so in the slot the first tick would wipe the "left out" warning. Showing it beside a top error is the smaller problem. Added S8.
- **R2** Accepted: closing empties the banner, never removes the slot.
- **R3** Accepted: how the page scrolls is settled in slice 4, before its test. First check whether htmx 2 applies a scroll to an out-of-band swap; if not, a few lines in a static script that scroll the banner into view when it arrives.
- **R4** Success banners are not announced, Human-PM: a status message that comes with a whole new page is often not read out, and the new page is the confirmation. Human-PM has no screen reader to check by hand.
- **R5** Accepted, Human-PM: whether an error can be closed is part of each message in `cmd/web/messages.go`. Added S9 for the team tab that can't be shown.
- **R6** Out, Human-PM: no reply at all goes with I12.
- **R7** Accepted: S1 is on the Players page; there is no page for one player.
- **R8** One Go file of messages for Human-PM to review, no wording test, Human-PM. A test could check only the mechanical rules, not whether a message says what to do.
- **R9** Accepted: `hx-history="false"` stays on the element holding the names; the test checks the warning banner.
- **R10** Accepted: S5 has "the banner can be closed".
- **R11** Accepted: tests fail actions through a real database failure. While building: a dropped table, not a closed database, which the login check also reads.
- **R12** Accepted: slices below.
- **Slice 4** htmx 2.0.8 applies no scroll to an out-of-band swap: the `hx-swap-oob` value is read as a swap style and a target, never as modifiers like `show:top` (checked in its source, `oobSwap`). So a few lines in `static/banner.js` listen for `htmx:oobAfterSwap` and scroll to the top, smoothly unless the phone asks for reduced motion.

- **Code review 1** (medium). Fixed, blocking: an upload that fails before Tiumo answers (nginx's size limit, a dropped connection) still showed the old strip from `static/upload.js`. Now the upload form carries both red banners in `<template>`s, rendered from `messages.go`, and the script copies one into the slot and scrolls to it; it works with no connection, which a request to the server would not. New message `msgUploadTooBig`. Fixed, nit: a form that can't be parsed gets "Try again in a moment.", not the broken-address advice. Fixed, nit: test notes say a table is dropped. "Player's status wasn't changed" became "Player wasn't changed", Human-PM, since `feedback-messages.md` avoids "status". No second review round, Human-PM: the fix is small and covered by tests and a manual check.

- **Refusal page wording**, Human-PM, after the review: the page milestone 06 called "This file can't be used" follows `feedback-messages.md` too. Heading "No practice was set up", the same as the red banner; "No teams were made." dropped; each reason reworded to one sentence and what to do next; "Upload another file" and "Open that practice". The duplicate-practice reason stays without a date ("A practice on this date already exists."). This takes back part of the Out item on that page: the page's layout and address are unchanged, only its words. A small wording fix, so it went in with its tests updated (constitution step 6e).

## Slices
1. **Messages for review.** `cmd/web/messages.go` with every error message reworded to `feedback-messages.md`: title, description, and whether it can be closed. Nothing uses it yet. Covers no scenario. Checklist: Human-PM reads the file and marks any message to change.
2. **The banner, error tone.** The banner component, the top slot using it, every `renderError` call using a message from slice 1, × that empties the slot. Covers S1, S2, S3, S7 (red), S9.
3. **The import banner.** The import summary as a warning or success banner in its place on the practice page. Covers S4, S5, S7 (amber), S8.
4. **Scroll to the error.** Covers S6.
