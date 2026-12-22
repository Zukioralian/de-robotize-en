# Linter and final checklist

## `mtlint`

The English linter catches a limited set of mechanical patterns. It does not judge whether prose sounds human and must not override the user's instructions or the meaning of the text.

From the repository root, build and test it with:

```bash
cd mtlint
go test ./...
go build -o mtlint .
```

Run it on a saved draft:

```bash
./mtlint --prompt path/to/draft.md
```

The linter exits with status 1 when it reports findings, 0 when there are none, and 2 for a usage or file error. Findings include line and column numbers. Disable a check only when the user explicitly allows that pattern:

```bash
./mtlint path/to/draft.md --disable EMDASH,CURLYQUOTE
```

Supported codes: `FILLER`, `SIGNPOST`, `AIWORD`, `PROMO`, `COPULA`, `NEGPAR`, `EMDASH`, `CURLYQUOTE`, `EMOJI`, `CHATBOT`.

## Editing loop

1. Make the structural and semantic passes described in `checklist.md`.
2. If the draft is in a file and `mtlint` is available, run it with `--prompt`; resolve relevant findings and run it again, up to three passes.
3. If the linter is unavailable, review the checklist manually. Do not ask the user to perform a mechanical review unless the task specifically requires their judgement.
4. Keep valid user wording and necessary quoted material when a lint finding is a false positive. State any remaining exception only when it affects the delivered text.
5. Deliver the clean text. Include the lint command only when the user asks for it or needs to reproduce the check.

## Final checklist

Apply the 13-point checklist in `checklist.md`. The linter's clean result is not proof that the text is natural or factually grounded.
