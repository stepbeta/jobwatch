# Interview prep: coaching notes

JobWatch's interview prep is a personal notebook: `question` + `answer` (markdown) + optional free-form `category`. Duplicates are allowed. Nothing is graded, so the value is how useful the user's own answers are on the day.

## Principles

- **Source of truth is the user.** Ask for the real story first ("Tell me about a time something broke in production. What was your part?"). If they don't have one, record the entry with an empty answer or a visible placeholder rather than inventing one.
- **One story, several questions.** Strong behavioural stories get reused ("conflict", "failure", "leadership" often share one). Suggest cross-references in the answer text instead of duplicating.
- **Don't fill the gaps with plausible filler.** Each STAR section may only contain what the user said. This is most tempting in **Task** (users rarely state it) and in inferences in **Action/Result** ("so changes hit a small slice of traffic", "catches this class of bad change"): if the user didn't say it, leave the section as an explicit open gap (`_Task: ? what was your responsibility?_`) and ask. Restating the situation as a role ("it was my change, so the response was mine") counts as invented. A shorter honest answer with visible gaps beats a polished one the user can't defend in an interview.
- **Keep their voice.** Tighten, don't rewrite into corporate language. First person, concrete.

## STAR template (markdown)

Use this scaffold in `answer`; omit sections the user hasn't supplied yet and mark them as open:

```markdown
**Situation** - context in 1-2 sentences: where, when, what was at stake.

**Task** - what you were responsible for specifically (not the team).

**Action** - what *you* did, step by step; decisions and why.

**Result** - outcome, with a number or observable change if one exists; what you'd do differently.
```

Prompts to pull out the details people skip: "What would have happened if you hadn't acted?", "Who disagreed and how did you handle it?", "What number moved?", "What did you learn?"

Non-behavioural questions (technical, motivation, "why this company") don't need STAR: bullet the key points and one example.

## Categories

Free-form; suggest a small consistent set and reuse existing ones (check `GET /interview-entries` first so you don't create near-duplicates like "Behavioral"/"Behavioural"): e.g. `Behavioural`, `Technical`, `System design`, `Motivation`, `Questions to ask`, `Salary & logistics`.

## Workflows

- **Add a question**: confirm wording and category, create it, offer to draft the answer together.
- **Draft/improve an answer**: read the entry, ask for missing STAR parts, show the proposed markdown, save with PATCH after the user agrees (an edit replaces the whole answer, so keep their existing content).
- **Prep for a specific interview**: fetch the offer (company, title, description, contacts, previous events) and the FAQ; suggest likely questions for that role, point to existing entries that fit, flag categories with empty answers, and add new questions the user wants to keep.
- **Mock practice**: ask questions one at a time from the FAQ, give feedback on structure (is the Result concrete? is the Action about "I" or "we"?), and offer to save the improved version.
