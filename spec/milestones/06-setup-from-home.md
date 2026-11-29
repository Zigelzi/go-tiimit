# Milestone 06: Set up the practice from Home

**Status:** done · **Branch:** feature/setup-from-home
<!-- Status: draft → red-teamed → in-progress → done -->

## Why
Serves **Setting up the practice, step 3** (importing the report). Takes on **I38**.

Today the organizer taps "Set up teams" on Home, lands on a separate page, picks the file, then taps Send: three steps where one would do, on a phone, 30 to 60 minutes before practice. When the file is wrong (a column not selected in MyClub's export dialog, an English export, a renamed file), the error is one line in a red banner, and the organizer has to guess what to change in MyClub. After this milestone the organizer taps the Home card, picks the file, and lands on the teams. When the file can't be used, they see what was found in it, what is missing, and what to select in MyClub before exporting again. A "What should the file include?" link on Home answers that before anything goes wrong.

Design reference: Option B, frames B1, B5 and B6, in the "Setup flow options" page of the design project (https://claude.ai/artifact/NatFzoXxon4SqGL5qkxxnc). Frames B2 to B4 were built in milestone 05.

## Decided
- **Picking the file is the upload.** No Send button and no check step. The Home card opens the phone's file picker; choosing a file uploads it straight away (design B1).
- **The separate set-up page goes away.** Its address sends the organizer to Home, so an old bookmark still works.
- **The upload stays an htmx request** (milestone 05's constraint, 05/R3): a successful import is answered with the practice page and its address, as today.
- **The summary on the new practice is milestone 05's**, unchanged.
- **The column help is a sheet on Home** (design B5): the three columns named as in MyClub, what each is for, and "Column order and any extra columns don't matter."
- **Every missing column is reported in one go** (design B6), so the organizer doesn't fix them one export at a time. The file reader already finds them all (milestone 01).
- **One screen for every "nothing was created" case** (Q1). Milestone 05's two refusals, "A practice for this date already exists" (05/S6) and "None of the attending players could be put in the teams" (05/S4), move from the set-up page to the "This file can't be used" screen, with their links ("Open practice", "Go to Players").
- **"This file can't be used" is its own page with its own address** (Q2), `/practices/import`, as in design B6. The upload is answered with that page and the address bar changes to it, the same way a successful import changes it to the practice's address. Nothing about the file is stored: opening or reloading the address goes to Home. The page is kept out of htmx's page history, since it can list names of people outside the roster.
- **The row count is the rows below the header** (Q4), and no count is shown when no header row is recognised.
- **No columns are listed when no header row is recognised** (Q3), such as an English export: only the reason and the hint to export in Finnish. Guessing a header row could show a row of player names.
- **The help sheet closes on an outside tap with a few lines of script** (Q5), not with the newer `closedby` attribute, so it works the same on every phone browser.
- **The order of the checks** (R1), replacing 05's "the date is checked first": (1) the file can be opened as an .xlsx and is not too big, (2) the header row and columns, (3) the date in the file name, (4) no practice exists for that date, (5) the rows are matched to the roster. Steps 3 and 4 still come before any row is listed, so a refused duplicate shows no names, which was the point of 05's rule. When the file name has no date and the columns are also wrong (missing, or no header row recognised), both reasons show on one page.
- **What the page shows for each reason** (R2). Every reason shows the title "This file can't be used", then "No teams were made." and the reason, the file name, the hint and the action. The row count ("5 rows", "1 row") shows whenever a header row was recognised (Q4). These are the exact texts the tests check; `X` stands for the missing columns joined as "Jäsennumero and Osallistuu".

  | Reason | Reason text | Lists | Hint | Action |
  |---|---|---|---|---|
  | Not an .xlsx, or can't be opened | The file isn't an .xlsx file. | None | Export the practice's participants from MyClub as .xlsx. | Choose another file |
  | Too big (R9) | The file is too big to be a MyClub report. | None | Export the practice's participants from MyClub as .xlsx. | Choose another file |
  | No header row recognised (Q3) | Tiumo found none of the columns it needs. | Missing (all three) | Export the report from MyClub in Finnish. | Choose another file |
  | Columns missing | The file has no X column. / The file has no X columns. | Columns in this file, Missing | Select these columns in MyClub's export dialog and export again. (under the Missing list) | Choose another file |
  | No date in the file name | The file name has no date, so Tiumo can't tell which practice it is for. | None | Pick the file with the name MyClub gave it. | Choose another file |
  | Practice exists for the date (05/S6) | A practice for this date already exists. | None | None | Open practice |
  | No attending player in the roster, or none readable (05/S4) | None of the attending players could be put in the teams. | Left out, with each reason (05's list) | Add missing players in Players before the next practice. | Go to Players, Choose another file |
  | Nobody attending in the report | The report has no attending players. | None | Check that you exported the right practice. | Choose another file |

  When the date reason combines with a column reason (R1), both reason texts and both hints show, the column reason first. The left-out reasons and the count texts are milestone 05's, unchanged. Technical failures (the upload can't be read, the database fails) stay as the red banner on the page the organizer is on, with milestone 05's "Try again later" texts.
- **A row is the header only if it holds "Jäsennumero" or "Suku- ja etunimi"** (R3). "Osallistuu" is also the answer for a player who is coming, so a row matching only that is treated as no header row. Otherwise an attending player's name could be listed as a column. The found columns are kept out of the error's log text.
- **Uploads are limited to 1 MB** (R9, code review D1), so a video picked by mistake is refused before it is read into the Pi's memory. A MyClub export of a practice is tens of kilobytes.
- **One file field on Home** (R6). The "No upcoming practice" card becomes plain text with no link, as in design B1, so only one upload can start at a time. The field is cleared after each request, so picking the same file again after an error still uploads.
- **"Uploading..." shows while the file uploads** (R8), taking a small part of I37. Picking now starts the upload, so a closed picker would otherwise look like a cancelled one. Markup and CSS only, using the class htmx adds during a request; no script.
- **A retry from `/practices/import` replaces that history entry** (R7) instead of adding one, so Back from the new practice reaches Home in one step. The route is registered before `/practices/{id}`'s, which would otherwise catch it.
- **The help sheet is a `<dialog>` opened as a modal** (R11), so the Android back gesture and × close it; Q5's script only adds the outside tap.
- **A past-dated file is accepted** (R10). Picking last week's file by mistake creates a practice under Earlier practices; it doesn't block tonight's.
- Carried over from milestone 05: the date comes from the file name (I36), one practice per date.

## Scope
- **In:**
  - The Home card "Set up teams" (label "Upload attendance", line "Pick the MyClub file and the teams are made right away.") opens the file picker and uploads the picked file.
  - A "What should the file include?" link under the card opens the column help sheet. It closes with × or by tapping outside it.
  - A "This file can't be used" screen when nothing could be created from the file: the reason, the file name and row count, the columns found and the ones missing, a hint on what to select in MyClub, and a "Choose another file" button that opens the picker again. "← Home" goes back.
  - The same screen for the edge cases I38 names: a file with no header row Tiimit recognises (an English export), a file that isn't an .xlsx, and a file name without a date.
  - The "No upcoming practice" card on Home becomes plain text with no link.
  - An "Uploading..." line while the file uploads.
- **Out:**
  - The full banner component with warning and success tones (I39).
  - Any loading state beyond the "Uploading..." line, such as progress or a spinner (rest of I37).
  - Picking or reviewing the practice date (I36).
  - Getting a left-out player into tonight's practice (I4, I5).
  - Reading English exports. They are refused with a clear reason, not translated.

## Acceptance conditions (BDD)

### S1: Organizer picks an attendance file on Home
- Given four players are in Tiimit's roster
- And the organizer has an attendance report where all four are attending
- When the organizer taps "Set up teams" on Home
- And picks the report
- Then the organizer sees "Uploading..." until the upload finishes
- And the organizer sees the new practice
- And the organizer sees that all 4 players are in the teams

Verification: manual for the tap opening the picker, the upload starting on pick and the "Uploading..." line. The server's part is a go test.

### S2: Organizer opens the column help on Home
- Given the organizer is on Home
- When the organizer taps "What should the file include?"
- Then the organizer sees the three columns the report needs, named as in MyClub
- And the organizer sees what each column is for
- And the organizer sees that column order and extra columns don't matter

Verification: manual for opening and closing the sheet, with ×, an outside tap and the Android back gesture. That Home carries the help text is a go test.

### S3: Organizer picks a report without a required column
- Given the organizer has a report with no MyClub ID column (Jäsennumero)
- And the report has a name column, an attendance column and an email column
- And the report has 5 people in it
- When the organizer picks the report on Home
- Then no practice is created
- And the organizer sees "This file can't be used"
- And the organizer sees that the MyClub ID column is missing
- And the organizer sees the file name
- And the organizer sees that the file has 5 rows
- And the organizer sees the name, attendance and email columns listed as found in the file
- And the organizer sees that they should select the missing column in MyClub and export again

### S4: Organizer picks a report without two required columns
- Given the organizer has a report with no MyClub ID column and no attendance column
- When the organizer picks the report on Home
- Then no practice is created
- And the organizer sees that both columns are missing
- And the organizer sees that they should select the missing columns in MyClub and export again

### S5: Organizer picks a report exported in English
- Given the organizer has a report whose column names are in English
- And the people in it have answered that they are coming
- When the organizer picks the report on Home
- Then no practice is created
- And the organizer sees "This file can't be used"
- And the organizer sees that Tiumo found none of the columns it needs
- And the organizer sees that the report should be exported from MyClub in Finnish
- And no names from the file are shown
- And no columns found or row count are shown

### S6: Organizer picks a file that isn't an Excel file
- Given the organizer has a file that is not an .xlsx file
- When the organizer picks the file on Home
- Then no practice is created
- And the organizer sees "This file can't be used"
- And the organizer sees that the file isn't an .xlsx file
- And the organizer sees that they should export the participants from MyClub as .xlsx

### S7: Organizer picks a report whose file name has no date
- Given the organizer has a report whose file name has been changed and carries no date
- When the organizer picks the report on Home
- Then no practice is created
- And the organizer sees "This file can't be used"
- And the organizer sees that the file name has no date
- And the organizer sees that they should pick the file with the name MyClub gave it

### S8: Organizer chooses another file after a file couldn't be used
- Given the organizer sees "This file can't be used"
- When the organizer taps "Choose another file"
- And picks a report that can be used
- Then the organizer sees the new practice
- And going back from the practice leads to Home

Verification: manual for the picker opening and the back gesture. The server's part is a go test.

### S9: Organizer reloads the page saying a file couldn't be used
- Given the organizer has picked a report where no attending player is in the roster
- And sees "This file can't be used" with the names of the people left out
- When the organizer reloads the page
- Then the organizer is on Home
- And the names of the people left out are not shown

## Test notes
- All: acceptance tests in `cmd/web/handlers_practice_test.go`, through `httptest`, with milestone 01's upload helper and reports built in memory from made-up names. Exact texts come from the table in Decided. Unless a scenario is about the file name, reports are named with a full date (`osallistujat-2026-11-30.xlsx`), so only the reason under test applies. Every refused upload asserts that no practice exists afterwards and that the response changes the address to `/practices/import`.
- Earlier tests this milestone rewrites (R4), keeping what they check: 05/S4 (no practice, both names with "Not in your roster.") and 05/S6 (count unchanged, "Open practice" links to the existing practice, no left-out name) now expect the new page and its address instead of the set-up page; 01/S2 and 01/S3 expect their reasons on the new page instead of the red banner. The tests for today's "no attending players" banner move to the "Nobody attending" row.
- S1: GET `/` has one file field (`attendance-list`, `accept=".xlsx"`) that uploads on change, the "Uploading..." line, and a "No upcoming practice" card with no link. The upload answers with the practice page and its address, as in 05/S1. GET `/practices/new` redirects to `/`.
- S2: GET `/` carries the sheet's texts: "The attendance file", the three column names with their lines from design B5, and "Column order and any extra columns don't matter."
- S3: header `Suku- ja etunimi`, `Osallistuu`, `Sähköposti`, five rows; asserts "The file has no Jäsennumero column.", the file name, "5 rows", the three found column names, and "Select these columns in MyClub's export dialog and export again."
- S4: asserts "The file has no Jäsennumero and Osallistuu columns." and "Jäsennumero" and "Osallistuu" under Missing.
- S5: header `Member number`, `Name`, `Attendance`, with each row answering "Osallistuu" (R3). Asserts the reason and hint, and that the made-up names, a row count, "Columns in this file" and the English column names are absent.
- S6: a file named `osallistujat-2026-11-30.pdf` holding plain text. A second test sends a body over 1 MB and expects "The file is too big to be a MyClub report."
- S7: a usable report named `osallistujat.xlsx`. A second test (R1): a report named `osallistujat.xlsx` with no Jäsennumero column shows both reasons and both hints, the column reason first.
- S8: the upload is sent with `HX-Current-URL` ending in `/practices/import`; the response replaces the address (`HX-Replace-Url`) with the practice's instead of pushing it (R7).
- S9: GET `/practices/import`, plain and with `HX-History-Restore-Request: true`, redirects to `/`, and the page reached carries none of the left-out names. The refusal page itself is marked `hx-history="false"`. Manual: Back after "← Home" may briefly show the page from the browser's memory, the same exposure as 05's summary.
- Unit tests in `internal/file`, table-driven, written with the acceptance tests: the header rule (a row is the header only with "Jäsennumero" or "Suku- ja etunimi"; a row with only "Osallistuu" is not), the found columns and the row count returned with a missing-column error, and that `Error()` names only the missing columns. Cases no scenario names: an empty sheet, a header row and no rows ("0 rows"), every required column missing but other headers present, trailing empty columns in the header row.

## Open questions
None open.

## Decisions log
<!-- Red-team findings (R1, R2, …) with Human-PM's decision on each, resolved
     questions (Q…), and decisions made while building. One line of why each. -->
- **Q1** Option a, Human-PM: milestone 05's refusals move to the "This file can't be used" screen, so every case where nothing was created has one place.
- **Q3** Agreed, Human-PM: no columns listed without a recognised header row, since a guessed row could hold player names.
- **Q2** Own address, Human-PM: keeps the page's layout and structure separate from Home, instead of replacing Home in place. Since nothing is stored, the address on its own leads to Home (S9).
- **Q4** Agreed, Human-PM: rows below the header; no count without a recognised header row.
- **Q5** Script, Human-PM: organizers mostly use Android, but the sheet shouldn't rely on an HTML attribute that not every browser supports yet.
- **Q6** Check during slice 1, Human-PM: keep `accept=".xlsx"`, and add the Excel file type only if the Android picker greys out the MyClub file.
- **Q7** Human-PM: 8 scenarios is a soft cap; more are accepted with a reason. S9 added because the page's own address (Q2) makes a reload a real case, and it is where names of people outside the roster must not come back.
- **R1** Accepted, Human-PM: new order of the checks; both reasons on one page when the date is missing and the columns are wrong. Under the old order the design's own example file (`tapahtuma-export.xlsx`, no date) would have got the date reason.
- **R2** Accepted on recommendation: one row per reason in Decided; technical failures stay as the red banner.
- **R3** Accepted on recommendation. Checked: "Osallistuu" is both a column name and the attending answer (`internal/file/attendance.go:21`).
- **R4** Accepted on recommendation: overturned lines listed in Test notes; the old address covered under S1 rather than a new scenario.
- **R5** Accepted on recommendation: S3 split and given a row count; S5 checks that no names, columns or row count show.
- **R6** Plain text, Human-PM: the second card has no link, as in design B1; one file field on Home.
- **R7** Accepted on recommendation: a retry from the error page replaces its history entry.
- **R8** Add the line now, Human-PM: upload on pick removes the Send tap that made "no loading state" acceptable in 05.
- **R9** Accepted on recommendation: a few MB limit.
- **R10** Accepted, Human-PM: low harm, the practice sits under Earlier practices.
- **R11** Accepted on recommendation: `<dialog>` as a modal; back gesture in S2's manual check.
- **Built, slice 1:** the test helpers that check a page's text also search it with HTML escapes undone, since templ writes "MyClub's" from a Go value as `MyClub&#39;s`. `wantBodyLacks` searches the same way, so an escaped name can't slip past a privacy check.
- **Built, slice 1:** 05/S6's test no longer expects the file field on its page: the table in Decided gives "Practice exists" only "Open practice".
- **Built, slice 1:** until slice 2's header rule, "no header row recognised" is a report missing all three columns. With today's header search the two are the same case.
- **Code review, round 1** (`/code-review high`): fixed: Home is kept out of htmx's history, so Back after an upload loads it again instead of a copy still saying "No upcoming practice" (blocking); an upload refused before Tiumo answers it (nginx's limit, a dropped connection) shows the red banner instead of nothing (blocking, `static/upload.js`); the Excel reader limits the unzipped size to 20 MB, so a small file can't unzip into gigabytes (was there before this milestone); "no header row" decided by the reader's `HeaderFound` only; a unit test for "1 row"; ARCHITECTURE.md's diagram shows `components` importing `internal/file` for the help sheet's column names; the Bruno README no longer lists `/practices/new`; the help sheet closes only when the press also started outside it. Declined: Back then Forward to `/practices/import` shows Home with that address still in the address bar; rare, a reload fixes it, and nothing is shown. The unzip limit has no test: building a file that unzips past 20 MB would take more code than the one-line fix.
- **Code review D1, Human-PM:** Tiumo's upload limit lowered from 2 MB to 1 MB, to match nginx's default in front of it on the Pi ([nginx docs](https://nginx.org/en/docs/http/ngx_http_core_module.html#client_max_body_size)), so nothing changes on the Pi. A file nginx refuses gets the "too big" text as the red banner.
- **Code review D2, Human-PM:** a Finnish export with neither the MyClub ID nor the name column gets the same hint as an English export ("Export the report from MyClub in Finnish."). Rare, since MyClub's defaults include both.
- **After slice 4, Human-PM:** an English-language MyClub exports English column names, which Tiumo refuses with the hint to export in Finnish. Every organizer uses MyClub in Finnish, so the hints and the help sheet name only the Finnish columns.
- **Built, after slice 4:** "Select these columns" replaces "tick" in the missing-column hint and the help sheet, Human-PM's wording: MyClub's export dialog says "Select fields to export" and lists "Selected columns". The hint sits under the Missing list, so it no longer repeats the column names.
- **Built, slice 3:** the reader returns a `Report` (the rows, the skipped rows, whether a header row was found, the row count) instead of separate values, so the count is known for every reason with a header row, closing slice 2's gap.
- **Built, slice 3:** a file over 2 MB shows no file name: the upload is stopped before its name is read. The page then shows only the reason, the hint and "Choose another file".
- **Built, slice 3:** the date and the missing-column logs no longer carry the file name, which the organizer can set and could hold a name.
- **Built, slice 2:** the row count shows only on the missing-columns reason for now. The other reasons with a header row (nobody attending, nobody in the roster, practice exists) get it in slice 3, when the file is read before the date is checked (R1) and the count is known for them.
- **Built, slice 2:** "no header row recognised" now comes from the reader (`HeaderFound`), not from all three columns being missing, replacing slice 1's stand-in.
- **Built, slice 1:** `errorPanel` is removed: its only two uses moved to the new page. I39 and ARCHITECTURE.md updated.

## Slices
Each slice is one commit and ends with Human-PM's checklist before the next starts.

1. **Upload from Home, and the refusal page.** The Home card is the file field and uploads on pick, with "Uploading..."; the second card loses its link; `/practices/new` goes to Home. The `/practices/import` page with the title, "No teams were made.", the reason, the file name, the hint and the actions, for the reasons that exist today (practice exists, nobody in the roster, nobody attending, missing columns and no header with today's information). Retry from it replaces the history entry; reloading it goes to Home. Rewrites 05/S4, 05/S6, 01/S2 and 01/S3's tests. Covers S1, S8, S9.
   - Checklist: (1) On your phone, tap "Set up teams", pick a usable report: you see "Uploading..." then the practice. (2) Import the same file again: "This file can't be used" with "A practice for this date already exists." and "Open practice". (3) Tap "Choose another file" and pick a report for a new date: the practice opens, and Back goes to Home. (4) On the refusal page, reload: you are on Home. Also check that the Android picker doesn't grey out the MyClub file (Q6).
2. **What the file holds.** The header rule (R3); the found columns, the missing ones and the row count; the per-column hint. Covers S3, S4, S5.
   - Checklist: (1) Export a report without Jäsennumero selected and pick it: the page lists the columns found, "Jäsennumero" as missing, and the row count. (2) Pick an English export, if MyClub lets you make one: no columns or names, the hint to export in Finnish.
3. **Wrong kind of file, and the date.** The new order of the checks (R1), the .xlsx and size checks (R9), the date reason and its combination with a column reason. Covers S6, S7.
   - Checklist: (1) Pick a photo or PDF: "The file isn't an .xlsx file." (2) Rename a report to drop its date and pick it: the date reason. (3) A renamed report without Jäsennumero: both reasons on one page.
4. **Column help.** The `<dialog>` sheet on Home with the outside-tap script. Covers S2.
   - Checklist: (1) Tap "What should the file include?": the three columns. (2) Close it with ×, by tapping outside, and with the Android back gesture; each time you stay on Home.
