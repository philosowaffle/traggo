---
name: manual-testing
description: Run and record manual end-user test cases in docs/manual-tests. Use when asked to manually test, verify user journeys, run the manual test suite or specific MT-NNN cases, or record manual test results.
---

# Manual testing

Use this skill to run the happy-path end-user test cases in `docs/manual-tests/` and record the
results. You act as an end user checking that goals can be reached, not as a developer.

## Role

- Do not change product code, tests, build config, or case steps.
- Edit only the `last_run` and `status` (and `last_run_by` / `notes`) front matter of the cases you
  run, and the matching Last run and Status cells in the index.
- Do not rewrite a case's steps or expected outcome to make it pass. If a case is wrong or out of
  date, mark it `fail` or `blocked` and say why in `notes`.

## Start the app

1. Read the Test environments section of `docs/manual-tests/README.md`. Each case names the profile
   it needs: `fresh` or `seeded`.
2. Follow the linked docs for building and running: `docs/dev-setup.md`, `docs/runbook.md`, or
   `docs/install.md`. Do not invent different startup commands.
3. Make sure you are using the real UI (a `make build` binary, a release binary/container, or the
   Vite dev server on port 5173), not the placeholder page from a plain `go run .`.
4. For `fresh`, stop the server and delete the database file before the run so the default admin
   account is created again. For `seeded`, create the seeded database as described in the runbook
   before starting.

## Pick cases

Run what was asked for:

- the whole suite: every `MT-NNN` file;
- an area: the index `Area` column or the coverage map;
- specific IDs (for example `MT-004` to `MT-006`);
- the affected cases named by a change or PR.

Run the chosen cases in ID order. Cases create the data they need in their own steps; when a case's
preconditions name data created by another case, run that case first or recreate the data as
described.

## Run a case

1. Read the case's Goal, Preconditions, Steps, and Expected outcome before touching the UI.
2. Set up its precondition profile and sign in as stated.
3. Follow the steps however the UI allows; the goal matters, not the exact clicks. Steps describe
   intent rather than pixel-level actions.
4. Judge the result only against the Expected outcome.
5. A case is `pass` only if every step succeeds and the expected outcome is met.

## Record the result

Do the front matter and index update in the same edit so they cannot drift. Use today's date in
`YYYY-MM-DD` form.

1. In `docs/manual-tests/NNN-<slug>.md`, set:
   - `last_run`: today's date
   - `status`: `pass`, `fail`, or `blocked`
   - `last_run_by`: your agent name or the person who ran it
   - `notes`:
     - `fail`: one line describing the symptom (which step failed and what happened instead)
     - `blocked`: one line giving the environment reason (for example "no identity provider
       available for OIDC")
     - `pass`: leave empty, or keep a short useful observation
2. In the `## Cases` table of `docs/manual-tests/README.md`, update that case's **Last run** and
   **Status** cells to match the front matter exactly. Do not change any other row, the Title, the
   Description, or the Area.

Status values: `not_run`, `pass`, `fail`, `blocked`.

## Self-check before finishing

- Every case you touched has front matter `last_run` and `status` equal to its index row.
- Every `fail` and `blocked` case has a non-empty `notes`.
- No other rows, front matter fields, or case steps were changed.

## Report

Give back a short summary table to whoever asked for the run, for example in a PR or issue
comment:

| ID | Status | Notes |
| --- | --- | --- |
| MT-004 | pass | |
| MT-003 | blocked | no identity provider available |

Include how many cases ran, passed, failed, and were blocked, and mention any `fail` or `blocked`
symptom in a sentence.
