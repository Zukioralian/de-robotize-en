# de-robotize-en

![de-robotize-en: English writing skill and mtlint](assets/banners/banner-stack.svg)

An English writing and editing skill for reducing common AI-writing patterns while preserving meaning, the user's voice, and task-specific constraints. The package includes `mtlint`, a command-line linter for a limited set of mechanical checks.

## Contents

- `.agents/skills/de-robotize-en/SKILL.md` — skill entry point and workflow.
- `.agents/skills/de-robotize-en/references/` — style modules, survey, linter instructions, and checklist.
- `.agents/skills/de-robotize-en/examples/` — before/after editing example.
- `mtlint/` — Go source and tests for the English linter.
- `LICENSE` — MIT License for this package.
- `THIRD_PARTY_NOTICES.md` — retained upstream copyright and license notice for adapted material.

The skill is intended for agents that load `SKILL.md` together with its referenced files. Installation and discovery details depend on the host agent. The package is licensed under MIT; adapted upstream material and its required license notice are listed in `THIRD_PARTY_NOTICES.md`.

## Install the skill

Copy `.agents/skills/de-robotize-en/` into the same path in your project. For a global installation, place the directory in your agent's global skills folder.

Keep `references/` and `examples/` beside `SKILL.md`; the entry point links to those files. If your host agent uses a different skill discovery path, copy the whole skill directory there without changing its internal structure.

## Build and test `mtlint`

Go with module support is required. From the repository root:

```bash
cd mtlint
go test ./...
go build -o mtlint .
```

Run the linter with suggestions:

```bash
./mtlint --prompt path/to/draft.md
```

Run it without suggestions:

```bash
./mtlint path/to/draft.md
```

### Add `mtlint` to `PATH`

To run the linter from any directory, build it into a persistent location such as `~/.local/bin`:

```bash
mkdir -p "$HOME/.local/bin"
go build -o "$HOME/.local/bin/mtlint" .
```

Add that directory to `PATH` for the current terminal:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

To keep the setting in new terminals, add the line to your shell startup file, usually `~/.bashrc` for Bash or `~/.zshrc` for Zsh. Then open a new terminal or run `source` on the file you edited.

Check that the shell finds the binary:

```bash
command -v mtlint
mtlint --help
```

You can also ask an AI agent to build the program and configure `PATH`. For example:

> Build `mtlint`, make it available as a command from any directory, and check that it works.

Exit codes: `0` means no findings, `1` means findings were reported, and `2` means a usage or file error occurred.

### Disable checks

Disable a check only when the user explicitly allows the relevant pattern or the linter has flagged intentional wording:

```bash
./mtlint --disable EMDASH,CURLYQUOTE path/to/draft.md
```

Available codes: `FILLER`, `SIGNPOST`, `AIWORD`, `PROMO`, `COPULA`, `NEGPAR`, `EMDASH`, `CURLYQUOTE`, `EMOJI`, and `CHATBOT`.

## Editing workflow

The skill checks whether the user has already supplied preferences for the project or session. It skips the survey for brief corrections, direct translations, or tasks that already specify the relevant constraints. It then makes a structure-and-rhythm pass followed by a specificity pass. For a saved draft, it can run `mtlint --prompt`, review relevant findings, and repeat the check after edits. For inline text or when the binary is unavailable, it uses the manual checklist.

The linter does not replace the final editorial pass. It cannot determine whether the text is persuasive, factually grounded, or a good match for the user's voice.

## Linter limits

`mtlint` flags a limited set of phrases and typography patterns. It can produce false positives in quotations, names, and intentional stylistic choices; review each finding in context instead of applying replacements mechanically. A clean lint result is not a guarantee that prose sounds human or that its claims are accurate.
