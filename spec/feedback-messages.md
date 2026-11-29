# Feedback messages

How Tiumo tells the organizer what happened after they did something: the banner's tones, and how its text is written. The rules cover the banners and the page an upload goes to when its file can't be used. The one exception is a form's own validation errors (login, sign-up), which sit beside the field they are about. Every milestone that adds or changes a message follows this file. The banner's look and behaviour come from the [Error banner page](https://claude.ai/artifact/NatFzoXxon4SqGL5qkxxnc#page-Error-Banner) of the design project; this file owns the wording. Written in milestone 07.

## Which tone

| Tone | Means | Example |
|---|---|---|
| Error (red) | Nothing happened: nothing was saved or created. Also when it worked but the organizer can't see the result and has to act before going on. | "Player wasn't saved" |
| Warning (amber) | It worked, but not completely. | "15 of 17 in the teams" |
| Success (green) | It worked, and the result is worth a check. Only when there is something to compare, such as a count. | "All 17 players in the teams" |

An action that simply worked shows no banner: the changed page is the confirmation.

A file that can't be used is not a banner. It has its own page (milestone 06), headed "No practice was set up" like the red banner, with one sentence per reason and what to do next.

## Title

- Says what happened, in plain words, as the organizer would say it. ("Player wasn't saved", not "Save failed")
- Past tense for errors: what didn't happen.
- No full stop.
- Short enough to fit on one line on a phone: leave out "The" at the start, and any word the title works without. ("Player wasn't moved", not "The player wasn't moved")
- Never "Error", "Failed" or "Something went wrong" on its own.

## Description

- One sentence, ending in a full stop.
- Says what to do next, or why, when the title alone doesn't.
- Names the specific thing when there is one: the date, the player, the column, the count. ("A practice on Monday 30 November already exists.")
- Optional on warnings and successes, when the title says it all.

## Action

- At most one.
- A link when the fix is on another page ("Go to Players"), named by where it leads or what it does there.

## Words to use and avoid

- Name what the organizer did, in the words the screen uses ("upload", "tap", "move"), not what the system did ("arrive", "status", "update"). When a message and the screen disagree, change both in the same commit so they stay the same.

- Never "Contact administrator": the organizer is the administrator. A failure only a developer can fix, such as a broken address, says "Reload the page and try again."
- "Try again in a moment." for a failure that is likely to pass by itself (the database busy, the Pi restarting).
- The app is "Tiumo" in every message, never "Tiimit".
- Say "vest", never "bib"; "MyClub ID", never "member number"; "invitation", not "link", except for the address itself.
