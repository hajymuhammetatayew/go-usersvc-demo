# http-authentication Specification

## Purpose

Defines how HTTP bearer authentication handles failed and successful requests while protecting credential material and parser details from clients and logs.

## Requirements

### Requirement: Authentication failures use a generic unauthorized response
The HTTP authentication middleware MUST preserve the 401 status for authentication failures and return a generic response body that does not reveal token parsing or validation details.

#### Scenario: Missing authorization header
- **WHEN** a request has no Authorization header
- **THEN** the middleware returns status 401 with a generic unauthorized body

#### Scenario: Malformed authorization header
- **WHEN** a request has an Authorization header that is not a valid bearer credential
- **THEN** the middleware returns status 401 with the same generic unauthorized body

#### Scenario: Invalid bearer token
- **WHEN** a request supplies a bearer token that fails validation
- **THEN** the middleware returns status 401 with the same generic unauthorized body and no validation detail

### Requirement: Authentication logs do not disclose bearer credentials
The HTTP authentication middleware MUST NOT log any part of a bearer token and MUST limit authentication failure logs to non-sensitive failure reasons.

#### Scenario: Authentication failure is logged safely
- **WHEN** authentication fails for a missing header, malformed header, or invalid token
- **THEN** the log output contains a non-sensitive failure reason and no bearer token text

#### Scenario: Valid bearer token
- **WHEN** a request supplies a valid bearer token
- **THEN** authentication succeeds and the request proceeds without logging any part of the token
