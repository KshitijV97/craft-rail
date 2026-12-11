# ADR-017: Criteria, links and waivers may be written in Markdown, YAML or JSON

- **Status:** accepted
- **Date:** 2026-12-11
- **Decision owner:** CraftRail project owner
- **Related:** [ADR-015](ADR-015-criteria-links-and-waivers-are-written-as-markdown-in-the-feature-folder.md), [ADR-016](ADR-016-craftrail-ships-as-a-single-static-go-binary.md)

## Context and forces

ADR-015 chose Markdown so that humans accepting links and waivers can read them in pull-request review, and rejected YAML because the Python core could not parse it without a dependency. Some teams prefer structured files, and generators and other tools write YAML or JSON more reliably than Markdown tables.

## Decision

- A feature's criteria, links and waivers may be written in Markdown, YAML or JSON. All three parse into one internal model.
- The Markdown form is the syntax defined in ADR-015, with a strict grammar: malformed rows are rejected with file and line (exit `2`).
- A published JSON Schema defines the model. YAML and JSON files are validated against it.
- Each feature uses exactly one form, so there is one source of truth per feature.
- Equivalence tests prove that the same feature in all three forms produces a byte-identical verdict.
- `craftrail convert` moves a feature between forms.
- YAML parsing uses one maintained, pinned library, isolated from the verdict core.

## Alternatives considered

- **Markdown only (ADR-015).** Not chosen: excludes teams and tools that work in structured formats.
- **YAML or JSON only.** Rejected: worse to review, and review is how links are accepted (ADR-006).
- **Mixing forms within one feature.** Rejected: two sources of truth.

## Consequences

- Positive: format is a matter of taste; the verdict is not.
- Negative / risks: three parsers to keep equivalent; the equivalence tests carry that guarantee.
- Open: the file names and layout of the YAML and JSON forms. The draft schema in `schema/` proposes one file per feature holding criteria, links and waivers.

## Supersedes / superseded by

Supersedes in part [ADR-015](ADR-015-criteria-links-and-waivers-are-written-as-markdown-in-the-feature-folder.md) (its rejection of YAML and its Markdown-only scope).
