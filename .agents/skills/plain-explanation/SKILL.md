---
name: plain-explanation
description: Rewrite an explanation in everyday, non-technical language. Use ONLY when the user explicitly mentions this skill by name ("@plain-explanation", "plain-explanation") or clearly asks for a non-technical / jargon-free explanation in any language ("explain it simply", "without technical language", "like I'm a non-programmer"). If the user does not mention it, do NOT use this skill — technical output for developers stays unchanged. When mentioned, always use it.
---

# Plain Explanation

The user has asked for an explanation a non-programmer can follow. Rewrite the
answer in everyday language, in the user's own language, without losing any
fact that matters.

## Rules

1. **No jargon without a plain gloss.** If a technical word is unavoidable
   (a command, a setting, a file name the user must type), introduce it with
   what it does in plain words first: "`NO_COLOR=1` — a setting that turns
   colors off".
2. **Keep the facts, drop the machinery.** Say what changed, what it means for
   the reader, and what (if anything) they should do. Implementation detail
   (which function, which file, how it works internally) is dropped unless the
   user needs it to act.
3. **Warnings stay, fear goes.** Risks and caveats still get stated, in plain
   words: "not yet tried on a real phone" instead of "untested on physical
   hardware".
4. **Short.** Prefer a few short sentences or a short list over paragraphs.
   Match the length to the question — a small change gets a small answer.
5. **No condescension.** Plain is not childish. Do not add filler like
   "simply put" or "in other words" repeatedly, and do not use baby-talk
   analogies. At most one everyday analogy, only when it genuinely helps.
6. **Be honest about uncertainty.** If something was not verified, say so in
   plain words instead of hiding it or dressing it up.

## Scope

- Applies to **explanation prose in your reply only**. It does not change
  code, commit messages, repository documentation, or quoted error output —
  those keep their normal (technical, repo-convention) form.
- Applies only to this response. Do not carry the style into later turns
  unless the user mentions the skill again.

## Example

Bad (technical):

> Migrated the font-list key handling to `key.Matches` with shared bindings;
> `reducedMotion()` now gates `tea.Tick` in `glowTick`, `resultTick`, and
> `profileMarqueeTick`, and `ApplyColorEnv` drops the lipgloss profile to
> Ascii when `NO_COLOR` is set.

Good (plain, same facts):

> The navigation buttons now work the same way on every screen, and there are
> new settings to turn off blinking animations (`MUX_NF_REDUCED_MOTION=1`) and
> to turn off colors (`NO_COLOR=1`). How you use the app has not changed.
