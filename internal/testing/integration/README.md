# Integration tests

This directory contains integration tests for the [pressly/goose/v3][goose_module] Go module. An
integration test is a test that runs against a real database (docker container) and exercises the
same driver used by the CLI.

## Why is this a separate module?

There are separate `go.mod` and `go.sum` files in this directory to allow for the use of different
dependencies. We leverage [multi-module workspaces](https://go.dev/doc/tutorial/workspaces) to glue
things together.

Namely, we want to avoid dependencies on docker, sql drivers, and other dependencies **that are**
not necessary for the core functionality of the goose library.

## Overview

There are separate migration files for each database that we support, see the [migrations
directory][migrations_dir]. Databases typically have different SQL syntax and features, so the
migration files are different.

A good set of migrations should be representative of the types of migrations users will write
typically write. This should include:

- Creating and dropping tables
- Adding and removing columns
- Creating and dropping indexes
- Inserting and deleting data
- Complex SQL statements that require special handling with `StatementBegin` and `StatementEnd`
  annotations
- Statements that must run outside a transaction, annotated with `-- +goose NO TRANSACTION`

There is a common test function that applies migrations up, down and then up again.

The gold standard is the PostgreSQL migration files. We try to make other migration files as close
to the PostgreSQL files as possible, but this is not always possible or desirable.

Lastly, some tests will assert for database state after migrations are applied.

To add a new `.sql` file, you can use the following command:

```
goose -s -dir testdata/migrations/<database_name> create <filename> sql
```

- Update the database name (e.g. `postgres`)
- Update the filename name (e.g. `b`) as needed

## Oracle Database 19c

CI uses Oracle Database Free (23.x). To check 19c separately, use an existing
**disposable, non-production Oracle Database 19c instance or PDB**; this test
does not pull an image or download Oracle software.

Have a DBA provision a fresh, empty local schema named `GOOSE_TEST` on that
test instance. Give it `CREATE SESSION`, `CREATE TABLE`, a quota on its test
tablespace, and `GRANT EXECUTE ON SYS.DBMS_LOCK TO GOOSE_TEST`.
Do not use an application user or grant DBA privileges. The preflight checks the
actual server version, session user, current schema, SYSDBA status, and schema
emptiness before running any fixture.

From the repository root:

```sh
# Supply the oracle://GOOSE_TEST:...@host:1521/service connection URL using
# your shell/secret manager; do not put the actual password in command history.
: "${GOOSE_TEST_ORACLE19C_DSN:?load the disposable 19c connection URL}"
# Only set the variable in this invocation, not for unrelated test runs.
GOOSE_TEST_ORACLE19C_DSN="$GOOSE_TEST_ORACLE19C_DSN" make test-oracle-19c GO_TEST_FLAGS='-race -v -timeout=5m'
```

This checks lock exclusion across sessions and commits, and release on disconnect.
It uses plain SQL DDL and DML to verify migration up/down/reapply, version
tracking, and an idempotent repeat invocation; no custom PL/SQL migrations are
required. A successful run restores the empty schema. On failure, inspect the
fixtures before recreating the disposable schema. Do not run two copies
concurrently against the same database: the locking check uses a fixed ID.

### GitHub Actions

The separate **Oracle Database 19c smoke** workflow is opt-in and intended for
on-demand compatibility checks, not as a required status check. It does not
provision or reset an Oracle instance. Pull requests and forks do not run it. The
ordinary integration workflow still uses Oracle Free 23.x and runs the 19c
target-validation unit tests without connecting to a 19c instance.

1. Provide a disposable Oracle 19c test instance and a clean `GOOSE_TEST`
   schema as above. The GitHub-hosted runner needs an approved network path to
   that instance. Do not expose a production database or attach a self-hosted
   runner with private-network access to this public fork. If the instance is
   private and hosted runners cannot reach it safely, keep this workflow
   disabled and run the target in a private test environment instead.
2. Create the `oracle-19c-test` GitHub environment. Allow deployments only from
   `oracle-support`, require trusted reviewers, and store the DSN there as
   environment secret `GOOSE_TEST_ORACLE19C_DSN`. Protect `oracle-support` so
   unreviewed workflow or test changes cannot access the environment.
3. Set the repository Actions variable `ORACLE19C_CI_ENABLED` to `true`. The next
   push to `oracle-support` can run the check after environment approval. Manual
   dispatch is available only after the workflow also exists on the repository's
   default branch; when dispatching, select `oracle-support`.

Before approving a new run or rerun, ensure the disposable schema is empty.
Keep the variable unset or set to `false` while no test instance is available.

## Limitation

Note, the integration tests are not exhaustive.

They are meantto ensure that the goose library works with the various databases that we support and
the chosen drivers. We do not test every possible combination of operations, nor do we test every
possible edge case. We rely on the unit tests in the goose package to cover library-specific logic.

[goose_module]: https://pkg.go.dev/github.com/pressly/goose/v3
[migrations_dir]: ./testdata/migrations
