I want to assess how the last chat session went. 

a) There were some commits where an agent rewrote OUTCOME.md, which made the diff large and hard to review. I didn't love that.

b) An agent used a markdown table, which is difficult to read as ASCII, and against repo-wide markdown conventions. I didn't love that.

c) Some paragraphs were long, which made the diff large. I think that's a symptom of the same problem.

d) In the previous chat session, the agent cleared TOPIC.md and OUTCOME.md to be empty files. In this most recent session, the agent deleted the files. I like having the empty files.

e) In general, agents should focus on surgical edits to OUTCOME.md, to make diffs readable by humans. Formatting approaches for content in that file should keep this in mind (short paragraphs, bullets over tables, any other ideas)

I would like proposals for improving AGENTS.md to account for these issues.
