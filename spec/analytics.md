# Analytics

What Tiumo sends to PostHog, what each event is for, and the rules every event follows. A new or changed event is described here first.

## Rules

- **No player names or IDs.** Send scores, counts and team totals, never who a player is. Scores tied to an ID are still personal data stored with a third party.
- **Domain events are sent from the server**, with a plain HTTP POST to PostHog's [capture API](https://posthog.com/docs/api/capture), not the [Go library](https://posthog.com/docs/libraries/go), to avoid a dependency. The server already knows the scores and totals, and ad blockers can't drop the events.
- **Pages whose address carries a secret load no analytics** (the invitation pages, 02/R3).
- **Numbers show a direction, not proof.** At one or two practices a week, a month is 4 to 8 practices. Analytics catch surprises (such as most moves being about ball handling); the organizer's own judgment stays the main signal.

## Sent today

- PostHog's automatic page views and clicks, from `cmd/web/static/analytics.js` on every page built on `Base`.
- A logged-in user is identified by user ID, with the username as a property.

No custom events yet.

## Proposed: measuring the team review (I43)

Measures whether I41 makes reviewing the teams quicker. Add the events **before** any change to the split, and let them run for a few weeks to get a baseline.

### Metrics

| Metric | Role | Baseline |
|---|---|---|
| Share of practices with at least one balancing move | Primary: did the review get quicker? | Roughly 1 in 2 or 3 (Human-PM's estimate, 2026-12-04) |
| Moves per practice | Secondary | Unknown |
| Share of moves that split two top runners | Checks the cause: is running the problem? | Unknown |
| How even the games felt (I44) | The real goal; guards against splits that need no moves but still give lopsided games | Not measured |

### `practice_created`

Sent when the teams are distributed.

| Property | Example | Why |
|---|---|---|
| `distribution_version` | `"combined_score"` | Which algorithm made the split. A constant next to the split code, changed with the algorithm, so before and after can be compared without guessing dates |
| `player_count` | `18` | Larger practices may be harder to balance |
| `goalie_count` | `2` | |
| `run_power_diff` | `4` | Difference between the teams' run power totals |
| `ball_handling_diff` | `1` | Same, for ball handling |
| `top_runners_split` | `false` | The organizer's warning sign, see [Top runners](#top-runners) |
| `top_runner_count` | `2` | How many top runners there were; tells a meaningful `true` from everyone being tied |

### `player_moved`

Sent when a player is moved to the other team.

| Property | Example | Why |
|---|---|---|
| `minutes_since_created` | `3` | Separates review moves (minutes after setup) from moves during the practice, such as a late arrival (I4) |
| `move_number` | `1` | The first move, or the third tweak |
| `run_power`, `ball_handling` | `9`, `5` | What kind of player was moved |
| `is_goalie` | `false` | |
| `run_power_diff_before` / `_after` | `6` / `2` | Whether the move fixed running |
| `ball_handling_diff_before` / `_after` | `1` / `3` | Whether it traded one problem for another |
| `top_runners_split_before` / `_after` | `false` / `true` | Checks the cause directly |

### Optional events

- `practice_rated`: the organizer's 1 to 5 rating of how even the games were, with `distribution_version`. Only if I44 is built.
- `balance_warning_shown`: with the reason, if I41 adds a warning; shows whether a move followed it.

### Top runners

1. Take every player in the practice, goalies included (goalies rotate onto the field, and team totals already include them).
2. Find the second-highest run power among them: the threshold.
3. Top runners are everyone at or above the threshold. Ties are all in, so there can be more than two.
4. `top_runners_split` is true when the teams' numbers of top runners differ by at most one.
5. With fewer than two players, the property is not sent.

Why relative and not a fixed score such as "8 or more": on a night with no 8s, a fixed score is always true. Why ties are all in: "the top two after sorting" depends on sort order when the 2nd and 3rd are tied, so the same teams could be reported differently. Why "at most one": with three top runners, 2 vs 1 is the best possible split, and the rule works unchanged for three teams (I42).

| Run powers (Team 1 / Team 2) | Threshold | Top runners | Counts | Split |
|---|---|---|---|---|
| 9, 8, 5 / 6, 5, 4 | 8 | 9, 8 | 2 vs 0 | false |
| 9, 5, 4 / 8, 6, 5 | 8 | 9, 8 | 1 vs 1 | true |
| 9, 8, 5 / 8, 6, 4 | 8 | 9, 8, 8 | 2 vs 1 | true |
| 9, 9, 8 / 9, 6, 4 | 9 | 9, 9, 9 | 2 vs 1 | true |
| 5, 5, 5 / 5, 5, 5 | 5 | all six | 3 vs 3 | true, but meaningless (count 6) |

The rule is one function in `internal/practice`, with this table as its tests. The I41 split and any balance warning use the same function, so analytics, the warning and the algorithm share one meaning of "split".

### Open questions

- **Q1** Does 2 vs 1 with three tied top runners match how the organizer judges it on the pitch?
- **Q2** Is the top two the right size? With 22+ players the top three or four may matter; `player_count` will show whether bigger practices need more.
