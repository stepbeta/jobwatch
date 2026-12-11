---
tags: [jobwatch]
max_turns: 25
timeout_seconds: 600
allowed_tools: [Read, Glob, Grep, Skill, Write, Edit, Bash]
---

add to my jobwatch interview prep the question 'Tell me about a production incident'. what happened: last March our payments API started returning 500s after I rolled out a config change to the connection pool. I spotted it from the alert, rolled back within about 10 minutes, then wrote the postmortem and added a canary step to the deploy pipeline. i don't remember how many customers were hit.
