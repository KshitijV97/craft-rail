# CraftRail guide for coding agents

This is the working guide for an agent in a project that uses CraftRail. `craftrail guide` prints it for the version you have installed. The website shows the newest development version, which can be ahead of yours.

CraftRail decides, for each acceptance criterion at the current commit, whether real test results prove it. Your word that something works doesn't count, and neither does a passing run from an earlier commit.

## The loop

Do this before you say a change is done:

1. **Commit your work.** Results only count for a commit, so tests run on uncommitted changes to tracked files prove nothing.
2. **Run the project's tests through CraftRail**, naming the JUnit XML report they write:

    ```bash
    craftrail run --junit reports/junit.xml -- pytest --junit-xml=reports/junit.xml
    ```

3. **Ask for the verdict**, compared with the branch the work will merge into:

    ```bash
    craftrail status --junit reports/junit.xml --base origin/main
    ```

4. **Act on the exit code**, then on each criterion's reason code. After any fix, start again from step 1.

Use your project's own test command and report path. Keep the report in a folder git ignores. Add `--format json` to `status` for output meant for programs.

`craftrail run` deletes the named report before it starts, so never name a file you want to keep. It exits with the test command's own code. It runs the command without a shell, so put a pipeline in a script or after `sh -c`.

Your local verdict is advisory. Only the verdict CI computes can satisfy the merge gate.

## Exit codes of craftrail status

| Code | Meaning | What to do |
|---|---|---|
| `0` | Every criterion is verified or waived | You can say the work is done |
| `1` | At least one criterion isn't proven | Fix the reasons listed, and repeat the loop |
| `2` | The input is invalid | Read the message, which names the file and usually the line, and fix it |
| `3` | Only a human's review of acceptance changes is left | Stop, and list the changes for a human |

## Statuses

| Status | Meaning |
|---|---|
| `verified` | Every accepted link's check passed at this commit |
| `failing` | An accepted link's check failed at this commit. This outranks a waiver |
| `pending` | There is a link, but it has no passing result at this commit, or nobody has accepted it yet |
| `unlinked` | No link counts for the criterion |
| `waived` | A named human accepted that the criterion goes unproven |

## Reason codes

Each criterion that is `failing`, `pending` or `unlinked` has one reason.

| Reason | Meaning | What to do |
|---|---|---|
| `failed` | A linked check failed | Fix the code. Change the test only if the test is wrong |
| `flaky` | A linked check both passed and failed at this commit | Find what makes it unreliable and fix that. Rerunning until it passes isn't a fix |
| `stale` | The results aren't tied to this commit | Commit, then rerun the tests with `craftrail run` |
| `no-evidence` | No test results were given | Run the tests, and pass the report with `--junit` |
| `check-not-found` | The linked check isn't in the reports | Run the suite that contains it. If the check was renamed, propose a corrected link |
| `skipped` | The linked check was skipped | Make it run |
| `no-link` | No check is linked to the criterion | Write a test that proves it, and propose a link |
| `below-level` | The linked check is of a lower or different kind than required | Write a check at the required level, and propose a link to it |
| `link-unaccepted` | The link isn't on the base branch yet | If the exit code is `3`, nothing more is needed from you: ask a human to review it |

## What only a human may do

- **Accept a link or a waiver.** Both take effect when a human merges them into the protected base branch. You can propose a link by writing it. You can't accept it.
- **Grant a waiver.** Never write one yourself, or put anyone's name on one, unless a human told you to waive that criterion.
- **Weaken a criterion.** Don't remove one, or change its required level or required artifacts, unless a human asked for it.

Never change a link, a waiver or a criterion just to change the verdict. `craftrail status --base` lists every such change for a human. If you can't prove a criterion, say so, and give the reason code.

## Writing criteria

Each feature has a folder under `specs/`, named with at least three digits and a short lower-case name, such as `specs/001-account-recovery/`.

A criterion has an ID (`AC-` and at least three digits), a required level, and a text. Give it one outcome that can pass or fail on its own, such as "Given ..., when ..., then ...".

The required level says what kind of check can prove it:

| Level | What the check exercises |
|---|---|
| `unit` | One piece of code on its own |
| `component` | One part of the system, with what surrounds it simulated |
| `integration` | Several parts together, or a real dependency such as a database |
| `acceptance` | The running software, end to end |
| `contract` | The agreed interface between two systems |
| `architecture` | A rule about how the code is structured |
| `non-functional` | A quality such as speed, security or accessibility |

The first four form a chain, lowest first: a check at the required level or above counts. The last three are separate kinds, and only a check of exactly that kind counts.

## Linking checks

A link says that one check is evidence for one criterion. If a criterion has several links, every one must pass.

- **Check** is `<classname>::<name>`, exactly as those attributes appear on the `testcase` element in the JUnit report. Run the tests once and copy it from there.
- **Level** is the level the check really has, not the one the criterion needs.
- **Dependencies** says what is real and what is simulated. An `integration` link must give it, or the file is invalid. At any other level it is optional.

Only propose a link if the check would fail when the criterion isn't met.

## Feature files

Write each feature in exactly one of three forms. These examples describe the same feature. Follow the form the project already uses; `craftrail convert` moves a feature between forms.

`craftrail schema` prints the JSON Schema for the YAML and JSON forms. Unknown fields are errors.

### Markdown

`spec.md` holds the criteria. The first top-level heading is the feature's title:

```markdown
# Account recovery

## Acceptance criteria

- `AC-001` (required level: `integration`) Given a registered email address, when a reset is requested, then one reset email is queued.
- `AC-002` (required level: `unit`) Given a reset token older than 30 minutes, when it is used, then the request is rejected.
```

`verification.md` holds the links and any waivers. The `Verification links` heading and both table headers must be written exactly like this. Leave out the `Waivers` section if there are none:

```markdown
# Verification: account recovery

## Verification links

| Criterion | Check | Level | Dependencies |
|---|---|---|---|
| `AC-001` | `tests.test_reset::test_email_is_queued` | `integration` | Real database; simulated mail provider |

## Waivers

| Criterion | Approver | Reason | Scope |
|---|---|---|---|
| `AC-002` | Priya Shah | The identity provider enforces expiry | Until the provider is replaced |
```

### YAML

`feature.yaml`:

```yaml
schemaVersion: craftrail.feature/1
feature:
  id: 001-account-recovery
  title: Account recovery
criteria:
  - id: AC-001
    level: integration
    text: Given a registered email address, when a reset is requested, then one reset email is queued.
  - id: AC-002
    level: unit
    text: Given a reset token older than 30 minutes, when it is used, then the request is rejected.
links:
  - criterion: AC-001
    check: tests.test_reset::test_email_is_queued
    level: integration
    dependencies: Real database; simulated mail provider
waivers:
  - criterion: AC-002
    approver: Priya Shah
    reason: The identity provider enforces expiry
    scope: Until the provider is replaced
```

### JSON

`feature.json`:

```json
{
  "schemaVersion": "craftrail.feature/1",
  "feature": { "id": "001-account-recovery", "title": "Account recovery" },
  "criteria": [
    {
      "id": "AC-001",
      "level": "integration",
      "text": "Given a registered email address, when a reset is requested, then one reset email is queued."
    },
    {
      "id": "AC-002",
      "level": "unit",
      "text": "Given a reset token older than 30 minutes, when it is used, then the request is rejected."
    }
  ],
  "links": [
    {
      "criterion": "AC-001",
      "check": "tests.test_reset::test_email_is_queued",
      "level": "integration",
      "dependencies": "Real database; simulated mail provider"
    }
  ],
  "waivers": [
    {
      "criterion": "AC-002",
      "approver": "Priya Shah",
      "reason": "The identity provider enforces expiry",
      "scope": "Until the provider is replaced"
    }
  ]
}
```

A criterion in YAML or JSON can also list `requiredArtifacts`, such as `screenshot`. This version doesn't check them yet, and says so in a warning.
