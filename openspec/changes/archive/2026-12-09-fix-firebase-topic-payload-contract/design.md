# Design

## Context

See [proposal.md](proposal.md) for motivation and the explicitly out-of-scope delivery limitation. `buildMessage` currently sets `Message.Topic` when a topic is configured and sets `Message.To` to `/topics/default` otherwise. The existing test expects a configured-topic `To` value that the builder does not produce.

## Goals / Non-Goals

**Goals:**

- Make the tests assert the existing configured-topic and default-topic builder outputs.
- Preserve production code and behavior.

**Non-Goals:**

- Change Firebase request construction, endpoint, authentication, or payload.
- Claim that passing these unit tests means a real push can be delivered.
- Start the separate HTTP v1 migration.

## Decisions

- Treat the current builder as the selected contract for this test-only change: assert `Topic == "users"` and empty `To` when configured; assert `To == "/topics/default"` and empty `Topic` by default. This avoids a runtime behavior change and directly covers both branches. The alternative, changing `buildMessage` to legacy `To` semantics, would alter production payloads and is outside the confirmed decision.
- Keep the legacy endpoint limitation explicit and separate. The test only checks `buildMessage`; it does not validate remote delivery. The HTTP v1 migration requires credentials, project setup, and a dependency decision, so it remains a follow-up.

## Risks / Trade-offs

- [Passing tests could be mistaken for proof that push delivery works] → Keep the retired endpoint limitation prominent in the proposal and follow-up list.
- [Assertions could become coupled to incidental details] → Assert only the configured/default topic destination fields and retain relevant notification content assertions.

## Migration Plan

No runtime migration is part of this change. Run the focused Firebase package tests. Revert the test-only change if the selected builder contract changes before implementation; track protocol migration separately.
