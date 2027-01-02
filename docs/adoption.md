# Who CraftRail is for, and how to adopt it

This guide helps you decide whether CraftRail fits your project, then walks through setting it up in a [new project](#adopt-it-in-a-new-project) or an [existing one](#adopt-it-in-an-existing-project). It describes v0.3.0. Anything not built yet is marked as planned, with its [roadmap](roadmap.md) milestone.

## What CraftRail does

You write down what a change must achieve as **acceptance criteria**, and link each one to the tests that prove it. Your test runner produces a JUnit XML report. `craftrail status` reads both and decides, for each criterion at the current commit, whether the evidence proves it. In CI, that verdict can block a merge.

A green test run says the tests that exist passed. CraftRail also shows which criteria have no test, which have only a test of the wrong kind, and which depend on a link nobody has approved.

CraftRail doesn't run your app or your tests, write specifications, or ask a model for an opinion. After v0.3.0, `craftrail run` starts the one test command you give it, so it can record which commit was tested; `craftrail status` still runs nothing.

## Who it is for

| You are | The problem | What CraftRail gives you today |
|---|---|---|
| A solo builder working with coding agents | The agent says "done", and you have to work out whether it is | A verdict per criterion, with a reason code to hand back to the agent |
| A tech lead or reviewer | Pull requests arrive faster than you can check them against what was agreed | A short list of links, waivers and criteria that need your decision, separate from the code |
| A team using several agents or tools | Each tool has its own idea of finished | One gate that judges evidence, whoever or whatever wrote the code |
| Someone running an agent pipeline | Nothing deterministic stands between the agent's claim and the merge | Exit codes and versioned JSON to build on, and a GitHub Action for the merge gate |

### When it fits

- Agents write a meaningful share of your code.
- You can state what a change must do as outcomes that pass or fail.
- You have automated tests, or will write them, and your runner can produce JUnit XML.
- Your code is in git, and changes reach a protected branch through pull requests.

### When to wait, or use something else

- **You want help planning or writing specifications.** Use a workflow tool such as Spec Kit, OpenSpec, Compound Engineering or Matt Pocock's skills. CraftRail works alongside them.
- **Most of your checking is manual.** CraftRail reads JUnit XML only. A criterion checked by hand needs a waiver.
- **You need a stable interface.** CraftRail is pre-alpha. Before 1.0, a minor version can change the command line and the JSON output, so pin a release.
- **The project is a throwaway experiment.** Writing criteria and links won't pay for itself.

### What it can't tell you

CraftRail checks that an accepted test ran and passed. It can't tell whether that test really exercises the criterion, or whether you wrote the right criteria. A person judges that when accepting a link. Editing a linked test without changing its link isn't flagged as an acceptance change either, so keep reviewing test changes as usual.

## Before you start

You need a git repository with at least one commit, a test runner that writes JUnit XML, and the `craftrail` binary. With Go 1.26 or later:

```bash
go install github.com/KshitijV97/craft-rail/cmd/craftrail@v0.3.0
```

Or download a binary from the [releases page](https://github.com/KshitijV97/craft-rail/releases) and check it against `checksums.txt`. Then confirm it runs:

```bash
craftrail --version
```

Setup is manual today. A setup file that lets an agent do most of it is planned (M3).

## Adopt it in a new project

The example uses Python and pytest. Only the test command and the check names differ in other languages.

### 1. Write the criteria

Create one folder per feature under `specs/`, named with a number and a short name. Put the criteria in `specs/001-account-recovery/spec.md`:

```markdown
# Account recovery

## Acceptance criteria

- `AC-001` (required level: `unit`) Given a reset token older than 30 minutes, when it is used, then the request is rejected.
- `AC-002` (required level: `integration`) Given a registered email address, when a reset is requested, then one reset email is queued.
```

Give each criterion one outcome that can pass or fail on its own. The **required level** is the kind of check that can prove it:

- `unit`, `component`, `integration` and `acceptance` form a chain, lowest first. A check at or above the required level counts, so a unit test can't prove an `integration` criterion.
- `contract`, `architecture` and `non-functional` are separate kinds. Only a check of exactly that kind counts.

### 2. Write the tests and link them

Link each criterion to its checks in `specs/001-account-recovery/verification.md`:

```markdown
# Verification: account recovery

## Verification links

| Criterion | Check | Level | Dependencies |
|---|---|---|---|
| `AC-001` | `tests.test_reset::test_expired_token_is_rejected` | `unit` | - |

## Waivers

| Criterion | Approver | Reason | Scope |
|---|---|---|---|
| `AC-002` | Priya Shah | The mail service has no test environment yet | Until the staging mail service is available |
```

- A **check** is named `<classname>::<name>`, exactly as those two attributes appear on the `testcase` element in the JUnit report. Run the tests once and copy the names from the report.
- If a criterion has several links, all of their checks must pass.
- **Dependencies** says what the check runs against, such as a real database or a simulated mail provider. An `integration` link must say this, or the file is rejected with exit `2`. At any other level, use `-` for none.
- A **waiver** records that a named person accepts a criterion going unproven. It doesn't hide a failure: if a linked check fails, the criterion is still `failing`.

An agent can draft all of this. Its links and waivers only count in the merge gate once a person has accepted them.

You can write the same content as one `feature.yaml` or `feature.json` instead. Use one form per feature; `craftrail convert` moves between them.

### 3. Get a first verdict

Ignore the report folder in git. Commit your work, run the tests, then run CraftRail:

```bash
pytest --junit-xml=reports/junit.xml
```

```bash
craftrail status --junit reports/junit.xml
```

```text
CRITERION                    STATUS     REQUIRED LEVEL  REASON           CHECKS
001-account-recovery:AC-001  verified   unit            -                tests.test_reset::test_expired_token_is_rejected
001-account-recovery:AC-002  waived     integration     -

2 criteria in 1 feature: 1 verified, 1 waived, 0 pending, 0 failing, 0 unlinked.
Exit 0: every criterion is verified or waived.
```

!!! warning "Commit first, then rerun the tests"
    With uncommitted changes to tracked files, results count as `stale`. After a new commit, always rerun the tests: CraftRail ties a report to the commit you are on when you run it, so a leftover report from an earlier commit would count as current. CI avoids this by running the tests and CraftRail in the same job. Never restore a report from a cache.

!!! note "After v0.3.0: run the tests through CraftRail"
    The next release catches leftover reports itself. Run your tests with `craftrail run --junit reports/junit.xml -- pytest --junit-xml=reports/junit.xml`: it deletes the old report, runs the command and records the commit. Outside CI, `craftrail status` then treats a report without a matching record as `stale`. The CI setup below doesn't change.

This local verdict is advisory. Without `--base`, it also counts links and waivers nobody has accepted yet. To see what the merge gate will see, compare with the base branch:

```bash
craftrail status --junit reports/junit.xml --base origin/main
```

### 4. Add the merge gate

In GitHub Actions, run CraftRail in the same job as the tests:

```yaml
name: verify
on:
  push:
    branches: [main]
  pull_request:

permissions:
  contents: read

jobs:
  craftrail:
    name: craftrail gate
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v5
      # Set up your language and install dependencies here.
      - name: Run the tests
        run: pytest --junit-xml="$RUNNER_TEMP/junit.xml"
      - name: CraftRail gate
        if: ${{ !cancelled() }}
        uses: KshitijV97/craft-rail@v0.3.0
        with:
          junit: ${{ runner.temp }}/junit.xml
```

The `if` line lets CraftRail report which criteria are failing even when the test step fails. The job still fails in that case. If tests run in several jobs, pass their reports to one gate job; `junit` takes one path or glob per line.

Then change three repository settings yourself, rather than leaving them to an agent:

1. Protect `main`: require a pull request and the `craftrail gate` check.
2. Add a `CODEOWNERS` file covering `/specs/` and `/.github/`, and require review from code owners. This is what makes a person look at links, waivers and the gate itself.
3. If you work alone and can't approve your own pull requests, set `fail-on-acceptance-changes: true` on the action. Pull requests with acceptance changes then fail until you override the check as an admin.

On another CI system, fetch the base branch with enough history to reach the merge base, and run `craftrail status --ci --junit REPORT --base origin/main`. `--ci` needs the `CI` environment variable to be `true`. Treat exit `3` as "a person must review", not as a pass.

### 5. Accept the first links

Your first pull request adds links and waivers that aren't on `main` yet, so CraftRail lists them and exits `3`:

```text
Acceptance changes for human review (2):
  added    link       001-account-recovery:AC-001  tests.test_reset::test_expired_token_is_rejected
  added    waiver     001-account-recovery:AC-002
```

For each link, open the test and check that it would fail if the criterion weren't met. For each waiver, check that you accept the risk. Merging the pull request accepts them.

## Adopt it in an existing project

Don't write criteria for everything you already have. Start with one change, and let coverage grow with the work.

1. **Get JUnit XML from the tests you have.** Most runners support it directly or through a small add-on; see [evidence](#what-counts-as-evidence).
2. **Pick one upcoming feature or bug fix** whose outcome matters. Write its criteria in a new folder under `specs/`. Tests that already prove a criterion can be linked as they are.
3. **Run it locally** until the verdict makes sense to you.
4. **Add the action, but don't require the check yet.** Watch it on a few pull requests. The verdict appears in the job summary.
5. **Make the check required,** and add `CODEOWNERS`, once the results are ones you'd act on.
6. **Add criteria as you touch things.** New features get them from the start; older code gets them when it changes.

The gate judges **every** criterion under `specs/` on every pull request, not only those the pull request touches. The job therefore has to run all the linked tests. It also means a criterion added before its test exists blocks merging, so add criteria with the work that satisfies them, or waive them.

### If you already have specifications

| You have | What to do today |
|---|---|
| A `specs/` folder with other content | Numbered folders whose `verification.md` lacks a `## Verification links` heading are listed as not adopted and not judged. You can convert them one at a time. |
| Spec Kit or OpenSpec | Keep planning there. Write the criteria you want gated in a CraftRail feature file, and link back to the source. Reading their files directly is planned (M7). |
| Criteria in GitHub Issues or Jira | Copy the criteria for the feature you're working on, and refer to the issue. A GitHub Issues importer is planned (M7); Jira follows in v1.1. |
| Flaky tests | Fix them before linking them. A linked check that both passes and fails at a commit counts as `failing`. |

## Work with coding agents

Any agent that can run a command can use CraftRail. After v0.3.0, `craftrail guide` prints a full [guide for agents](guide.md). With v0.3.0, or until the ready-made `AGENTS.md` section arrives (M3), add something like this to your `AGENTS.md`:

```markdown
## Acceptance criteria

- Before you say a change is done, commit it, run the tests with JUnit output, then run
  `craftrail status --junit reports/junit.xml --base origin/main`.
- Exit 1 or 2: fix the reported reason and repeat. Exit 3: stop and list the acceptance changes for a human.
- You may propose links. Never add a waiver, weaken a criterion, or edit a link just to change the verdict.
```

| Reason | What it means | What to do |
|---|---|---|
| `no-link` | No check is linked | Write a test and propose a link |
| `no-evidence` | No report was given | Run the tests and pass the report with `--junit` |
| `check-not-found` | The linked check isn't in the report | Run that test, or correct a renamed check |
| `stale` | The results aren't tied to this commit | Commit, then rerun the tests (after v0.3.0, through `craftrail run`) |
| `skipped` | The check was skipped | Make it run |
| `below-level` | The check is of a lower or different kind than required | Write a check at the required level |
| `failed` | The check failed | Fix the code or the test |
| `flaky` | The check passed and failed at this commit | Make it reliable |
| `link-unaccepted` | The link isn't on the base branch yet | Ask a person to review it |

The exit code sums up the run: `0` everything is verified or waived, `1` work is left, `2` the input is invalid, `3` only a person's review is left.

## Everyday tasks

**Feed another program.** `--format json` prints the versioned `craftrail.status/2` output. Read it instead of the text, which can change. The [technical reference](technical.md#the-json-output) lists every field.

**Change a feature's form.** YAML and JSON go to standard output unless you give a folder. Markdown always needs one:

```bash
craftrail convert --to yaml specs/001-account-recovery
```

```bash
craftrail convert --to markdown --out converted/001-account-recovery specs/001-account-recovery
```

`convert` never overwrites a feature file, and it carries over only criteria, links and waivers, not other prose. A feature that lists required artifacts can't be written as Markdown yet.

**Judge a repository from elsewhere.** `--repo DIR` names the repository root. Report paths stay relative to your current folder.

### When something goes wrong

Exit `2` means CraftRail couldn't judge anything. The message goes to standard error and names the file, with a line number for feature files.

| Message contains | Cause | Fix |
|---|---|---|
| `an integration link needs dependencies` | An `integration` link has `-` or nothing under Dependencies | Say what is real and what is simulated |
| `a feature uses exactly one form` | One folder holds feature files in more than one form | Keep one form |
| `does not match its folder name` | The `id` in a YAML or JSON file differs from its folder | Make them the same |
| `no commit named` | The `--base` branch hasn't been fetched | Run the `git fetch` it suggests |
| `no common ancestor in this shallow clone` | The clone lacks the history back to where the branch started | Fetch the full history |
| `report declares a DTD or entity` | The JUnit file has a `DOCTYPE` or entity declaration | Turn that off in the test runner |
| `--ci is for CI runs` | `--ci` was used without `CI=true` | Leave `--ci` out on your own machine |

## What counts as evidence

CraftRail isn't limited to one kind of test. JUnit XML is a report format, and unit, integration, contract, architecture and end-to-end tests can all produce it.

| Runner | How to get JUnit XML |
|---|---|
| pytest | `pytest --junit-xml=reports/junit.xml` |
| Vitest | `vitest run --reporter=junit --outputFile=reports/junit.xml` |
| Playwright | The built-in `junit` reporter |
| Jest | The `jest-junit` package |
| Go | A converter such as `gotestsum` |
| Maven, Gradle | Written by default by the standard test tasks |

Skipped tests don't count as evidence. Checking screenshots and traces attached to a result is planned (M6).

### Example: TanStack Oracles

[TanStack Oracles](https://tanstack.com/blog/introducing-tanstack-oracles) is an early-preview framework that tests an implementation against rules, called laws, using generated sequences of actions and an independent model. It answers "does the code obey this law?" CraftRail answers "is every agreed criterion proven at this commit, by a check a person accepted?"

The two fit together: a law can be strong evidence for a criterion about behaviour. Oracles checks [run inside Vitest](https://azukiazusa.dev/en/blog/tanstack-oracles), so Vitest's JUnit reporter should let you link them like any other test. We haven't tested this combination yet.

## Checklist

- [ ] The test runner writes JUnit XML
- [ ] One feature has criteria, links and any waivers under `specs/`
- [ ] A local `craftrail status` gives a verdict you agree with
- [ ] CI runs the tests and the gate in one job, with CraftRail pinned to a release
- [ ] `main` requires a pull request and the gate check
- [ ] A person must review changes to `specs/` and `.github/`
- [ ] Agent instructions say to run `craftrail status` before claiming a change is done

## Read next

- [User journeys](user-journeys.md): the same steps as diagrams, from first setup to merge.
- [How it behaves](functional.md): the exact rules behind each status and exit code.
- [Roadmap](roadmap.md): what is planned, and in what order.
- [ADR-002](adr/ADR-002-evidence-gated-acceptance-is-the-core.md), [ADR-006](adr/ADR-006-acceptance-is-recorded-on-the-protected-branch.md) and [ADR-020](adr/ADR-020-ci-computes-the-authoritative-verdict.md): why evidence, human acceptance and CI decide.
- [Glossary](https://github.com/KshitijV97/craft-rail/blob/main/GLOSSARY.md): the exact meaning of each term.
- [This repository's own feature file](https://github.com/KshitijV97/craft-rail/tree/main/specs/001-commit-bound-verdict-core): a real, larger example.
