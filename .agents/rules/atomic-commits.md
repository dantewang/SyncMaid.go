---
trigger: always_on
description: Make atomic Conventional Commits automatically after verified changes
---

# Atomic Commits Workflow

- After completing and verifying a coherent code, UI, or configuration change requested by the user, proactively stage only the files belonging to that change and create a clean atomic git commit without waiting for an extra prompt.
- Follow the repository's Conventional Commits convention (`feat:`, `fix:`, `refactor:`, `chore:`, `test:`, `docs:`, etc.) and split unrelated changes into separate atomic commits.
- Never commit temporary build artifacts or untracked scratch files, and do not push to remote unless explicitly asked.
