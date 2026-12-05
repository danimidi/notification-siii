---
name: tdd
description: Implement one acceptance criterion from a spec in specs/ with a strict red → confirm → green TDD cycle, proposing one commit for the red step and one for the green step.
argument-hint: <AC-ID, e.g. AC-03, or specs/NNN-name.md AC-03>
disable-model-invocation: true
---

Implement this acceptance criterion using TDD: $ARGUMENTS

## Steps

1. **Read the criterion.** Find it in `specs/`. If `$ARGUMENTS` is empty, the ID is not found, or it matches more than one spec, ask me which one and stop. If the spec Status is not `Approved`, warn me and ask whether to continue.
2. **Write ONLY the test.** One test (or a small table-driven test) that covers exactly this criterion and fails for the right reason. No production code, except the minimal stubs needed to compile, which must not implement the behavior.
3. **Run it (RED).** Run the test and show the real output. Confirm it fails on the assertion, not on a compile or setup error. If it passes already, stop and tell me: the test is not falsifiable or the behavior already exists.
4. **Stop.** Show me the test and the red output and ask for my confirmation. Do not continue until I confirm.
5. **Write the minimum code** that makes the test pass. Nothing beyond this criterion.
6. **Run it (GREEN).** Run this test and the rest of the suite, with the race detector when the language supports it (for example `go test -race ./...`). Show the real output. If anything fails, fix it and run again; never declare green without output.
7. **Refactor** only if it clearly helps, then run the suite again and show the output.
8. **Update traceability.** In the spec, fill in the test name for this AC in the Acceptance criteria table and in the Traceability section.
9. **Propose two commits** (conventional commits, do not run them unless I say so):
   - Red: `test(<scope>): add failing test for AC-XX <short description>` with the test file(s).
   - Green: `feat(<scope>): <short description> (AC-XX)` with the production code and the spec update.
