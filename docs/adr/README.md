# Architecture Decision Records

ADRs capture decisions that are expensive to rediscover. An ADR must explain
the context, decision, alternatives, consequences, and migration implications.

## Format

```text
0001-short-title.md
```

Each ADR contains:

- Status: Proposed, Accepted, Rejected, or Superseded.
- Context and problem statement.
- Decision.
- Alternatives considered.
- Consequences and operational impact.
- Links to the PRD, architecture docs, and implementation plan.

## Rules

- Do not edit an Accepted ADR to hide history; create a superseding ADR.
- Small implementation choices do not need ADRs.
- Boundary, protocol, data ownership, security, and operational choices do.

