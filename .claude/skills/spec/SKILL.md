---
name: spec
description: Write a spec with numbered, verifiable acceptance criteria for a feature, from a short description. Use before building anything non-trivial. Does not write code.
argument-hint: <short feature description>
disable-model-invocation: true
---

Write a spec for this feature: $ARGUMENTS

## Steps

1. If `$ARGUMENTS` is empty, ask me for a short feature description and stop.
2. Read the project's `CLAUDE.md` and the `specs/` folder if they exist. Reuse existing terms, contracts and decisions; do not contradict approved specs.
3. If something essential is undefined (scope, inputs/outputs, error behavior, limits), ask me at most 3 questions, all in one message, and wait for the answers. If nothing essential is undefined, ask nothing. Do not invent requirements.
4. Pick the next number: the highest `NNN` in `specs/` plus one, zero-padded to 3 digits (start at `001`). Name the file `specs/NNN-<kebab-case-name>.md`. Create `specs/` if it does not exist.
5. Fill in the template at `${CLAUDE_SKILL_DIR}/template.md` (the `template.md` file in this skill's own folder). Set Status to `Draft`.
6. Acceptance criteria:
   - Numbered `AC-01`, `AC-02`, ...
   - Each one verifiable by an automated test: concrete input, observable output or behavior, no vague words ("fast", "robust", "user-friendly").
   - Cover the happy path, invalid input, and relevant edge cases and failure modes.
   - Leave the "Test" column as `TBD`; `/tdd` fills it in.
7. Language: write the spec in the same language as `$ARGUMENTS`, including the template's section headings, which you must translate. Keep the `AC-01`, `AC-02`, ... IDs, the Status values (`Draft`, `Approved`, ...) and test names in English.
8. Keep it to one page.

## Rules

- Do NOT write production code or tests.
- Do NOT create any file other than the spec.

End by showing me the spec path and asking whether I approve it. If I approve it, set Status to `Approved`.
