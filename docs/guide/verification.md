# Prove a check works

A teammate renames a test. CI stays green. Did the new test pass, or did the old filter select nothing?

In this exercise you will create two different failures. First, a documentation page will disappear. Then the test itself will disappear from the filter. Use a new, disposable starter so the experiment leaves your work alone.

## Establish a baseline

Use [the current source build](/getting-started/quickstart.md#_1-install-faber) if your installed release predates the guarded Make recipe. The exercise needs Go, Bash and Make. Start in an empty parent directory.

```bash
faber new review-lab --git-init=false
cd review-lab
make tidy
faber check .
make docs-check
```

Both checks should succeed. Near the end of the Make output, look for `1 TestDocsSidebar* test(s) passed`. If you only see a plain Go test invocation, [review the Make recipe](/guide/upgrades.md#wire-the-documentation-test) before continuing.

## Break a link

Temporarily move one linked page outside the documentation tree.

```bash
mkdir -p .work/tmp
mv docs/getting-started/quickstart.md .work/tmp/quickstart.md
faber check .
```

**Expected result** — the audit still passes. The sidebar file, test source and Make target are present. Now run the test.

```bash
make docs-check
```

**Expected failure** — the command exits with an error that names the missing page. The test followed the sidebar link. Restore the page and check again.

```bash
mv .work/tmp/quickstart.md docs/getting-started/quickstart.md
make docs-check
```

## Miss the test

Keep the project intact. This time, use a deliberately misspelled filter to simulate a rename.

```bash
./scripts/go-test-nonempty.sh TestDocsSidebar -count=1 -run '^TestDocsSidebaar$' ./internal/contract
```

**Expected failure** — Go can report a successful package with no matching tests. The wrapper still exits `1` because no matching top-level test passed. A skipped test also fails this requirement. A passing subtest alone cannot satisfy it.

Fix the filter and run it again.

```bash
./scripts/go-test-nonempty.sh TestDocsSidebar -count=1 -run '^TestDocsSidebar$' ./internal/contract
```

The first argument is a literal name prefix. The anchored expression selects the exact test. `-count=1` requests a fresh run. Use one invocation per required test so a passing neighbor cannot hide an absent one.

## Break the response while keeping the status

In the [quickstart service](/getting-started/quickstart.md), run this focused check on both health routes.

```bash
./scripts/go-test-nonempty.sh TestServerHealthDegradedOnStorageError -count=1 -run '^TestServerHealthDegradedOnStorageError$' ./internal/api
```

In a disposable copy only, insert `payload.Status = "ok"` immediately after `payload := toHealthResponse(report)` in `internal/api/server.go`. Repeat the check. The status code stays 503. Both routes must now fail because their response body contradicts that status. Remove the line and verify a pass. The test checks the exact JSON keys independently of the production DTO. It expects `storage` to be `error` and rejects the injected connection detail anywhere in the body. Renaming only the `storage` JSON tag to `db` in `internal/api/dto.go` must also fail. Restore the tag before continuing.

## Use the result in review

A useful review comment names the condition, the experiment and the limit of the evidence.

> I moved the quickstart page out of the documentation tree. The static audit passed and the sidebar test failed on that path. After restoration the same test passed. I also verified that a misspelled test filter fails. This covers local navigation checks. Browser rendering and hosted CI still need separate evidence.

Apply the same method to another rule. In a disposable project with SQLite, find the driver restriction in `.golangci.yml`, introduce a forbidden import in a production file under `internal/api`, and check that `make lint` identifies the boundary. [Understand the starter](/guide/project-blueprint.md) explains why that dependency belongs behind the storage interface.
