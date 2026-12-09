# local-development-stack Specification

## Purpose

Defines safe and consistent database credential configuration for contributors running the application through the local Compose stack.

## Requirements

### Requirement: Local Compose startup requires database credentials
The local Compose stack MUST require configured database user, password, and database name values and MUST NOT substitute weak hardcoded defaults or enable trust authentication.

#### Scenario: Required database variable is missing
- **WHEN** a required database variable is unset while resolving the Compose configuration
- **THEN** Compose fails with an instruction identifying the missing variable

#### Scenario: Database initializes with configured credentials
- **WHEN** all required database variables are configured
- **THEN** PostgreSQL starts with password authentication using those values

### Requirement: Database credentials are consistent across local services
The local Compose stack MUST use the same configured database user, password, and name for PostgreSQL initialization, the application database connection, and database migrations.

#### Scenario: Stack starts with one credential set
- **WHEN** the local stack is configured with database credentials
- **THEN** PostgreSQL, the application connection, and migrations use the same credential values
