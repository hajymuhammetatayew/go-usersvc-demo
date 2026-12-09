# Proposal

## Why

The Firebase client test currently asserts a topic destination in `Message.To`, while the builder places a configured topic in `Message.Topic`. This change will make the tests describe the selected builder behavior and cover its default-topic branch without changing production behavior.

## What Changes

- Update the configured-topic test to assert `Topic == "users"` and `To == ""`.
- Add a test for the default-topic case that asserts `To == "/topics/default"` and no configured `Topic`.
- Keep production code and behavior unchanged; scope is limited to `internal/infrastructure/firebase` tests.
- Explicitly record that `Client.Send` still posts to the retired legacy `/fcm/send` endpoint using a server key. Real push delivery does not work through that endpoint, and this test-only change does not fix delivery.
- Track `migrate-fcm-to-http-v1` as a separate follow-up. That work needs a Firebase project, service-account credentials, and a decision on the dependency to use.

## Capabilities

### New Capabilities

None. This is a test-only change and introduces no product behavior.

### Modified Capabilities

None.

## Impact

- Updates and adds tests under `internal/infrastructure/firebase` only.
- No production code, public API, dependency, Dockerfile, or CI changes.
- The Firebase endpoint and credentials remain unchanged; the existing delivery limitation remains.
