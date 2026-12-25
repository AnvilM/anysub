# Conventions

Rules that hold for every component. Behavior they come from is in [spec.md](spec.md).

## Errors and warnings

- Which situation is an error and which a warning: [spec section 10](spec.md#10-errors-warnings-writing).
- A warning is data returned to the caller (code, message, source, tag). Only a client prints it.
- Warning codes are constants in `core`; clients and tests compare codes, never message text.
- Error and warning messages shown to the user are written in English.

## Secrets

- A secret is a subscription URL, a UUID, a password, a key, HWID, or a source header value.
- A secret never reaches a log, an error text or a warning; this includes the URL inside a Go `*url.Error`.
- Fixtures use fake values only. Real subscriptions are never committed.

## Files and processes

- A file that may hold a secret is created with mode `0600`.
- Results and stored subscriptions are written atomically: temporary file in the same directory, then rename.
- A temporary config and a child process do not outlive the client.

## Determinism

- The same request gives the same output bytes: do not depend on map iteration order or on the completion order of goroutines.
