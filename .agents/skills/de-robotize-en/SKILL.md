---
name: de-robotize-en
description: >-
  Use this skill when the user asks to write, rewrite, or edit an English text
  (post, article, essay, docs, email, announcement) so that it sounds like live
  human writing without AI clichés, corporate jargon, or template rhythms.
  Checks writing preferences before substantial drafting, applies style and
  typography guidance, and uses a final self-audit pass.
---

HUMAN TEXT (ENGLISH)

Workflow for writing and editing English prose without common AI clichés, corporate filler, or uniform rhythm. Uses modular references for style guidance and a final self-audit.

EXCEPTIONS

1. Official or legal documents follow their own canon (keep references/banned-words.md in mind).
2. Explicit user requests for strict, academic, or formal style override these rules as requested.
3. Any explicit user rule or provided voice sample takes precedence over this skill.

STEP 1. MANDATORY PRE-SURVEY

Before drafting, check whether the user has already given preferences for this project or session. If not, ask the 9 closed questions in references/survey.md before the first substantial writing task. For a brief correction, a direct translation, or a task that already specifies the relevant preferences, proceed without repeating the survey. A voice sample can supply style preferences; ask only about preferences it does not establish. Keep the answers for the project or session and use defaults for skipped items.

STEP 2. DRAFT USING STYLE MODULES

Read the reference modules before drafting:
references/banned-words.md: high-frequency AI words, marketing clichés, copula avoidance, filler phrases, and communication artifacts.
references/patterns-and-typography.md: forbidden structural patterns, rule of three, inline-header lists, title case, em dashes, curly quotes, boldface, and emojis.
references/rhythm-and-syntax.md: burstiness, sentence-opener tics, -ing tails, negative parallelisms, passive voice fragments, and synonym cycling.
references/lexicon-and-voice.md: concrete specificity, voice calibration, direct opinion, hedging limits, and plain metaphors.
examples/before-after.md: reference comparison of a raw draft vs an edited output.
references/linter-and-checklist.md: build and run the bundled English linter, interpret findings, and follow the fallback review.

STEP 3. TWO-PASS EDIT AND FINAL AUDIT

Follow references/linter-and-checklist.md and references/checklist.md:
1. Structural and semantic pass: read aloud to fix cadence, break uniform paragraph lengths, replace vague attributions and abstract claims with concrete facts, and cut warm-up lines under headings.
2. If the draft is saved to a file and the bundled `mtlint` is available, run it with `--prompt`, fix applicable findings, and repeat for up to three passes. Treat findings as prompts for review; preserve correct wording when a rule misfires.
3. If the linter is unavailable or the text is inline, complete the checklist manually without asking the user to review mechanical details.
4. Anti-AI audit: ask "What makes this draft sound AI-generated?", list remaining tells internally, revise once, and verify against the 13-point checklist.

STEP 4. DELIVER

Output only the clean final text: no opening compliments, no apologies, no meta-comments ("I hope this helps!"), and no sign-offs.
