# Funneler Skill evals

These evals check whether an agent turns Funneler requests into safe and correct
`funnel` CLI calls. Each case asserts the tool-call trace and, where relevant, the
agent's final response.

The runner returns deterministic mock results for all API calls, so model evals do
not change a real tenant. Help requests are routed to the locally built CLI, which
keeps command discovery tied to the actual command surface.

## Deterministic checks

Run these checks from `cli/`:

```bash
cd skill-evals
make check-eval-patterns
make eval-self-test
make check-skill-drift
```

`eval-self-test` builds the CLI, then checks that the cases load, regex patterns
compile, and safe help discovery works. It does not call a model or require credentials.
`check-skill-drift` verifies that command examples in the English Skill still exist in
the current CLI and that structured help returns the expected command path.

## Model evaluation

Model evaluation requires `ANTHROPIC_API_KEY` and sends the Skill plus each task to
the configured Anthropic model. API calls made by the model are answered by local
case mocks.

```bash
cd skill-evals
make eval
MODEL=claude-sonnet-4-20250514 make eval
```

Use `--samples` by invoking the runner directly when measuring variance:

```bash
./run --skill ../skills/funneler/SKILL.md --funnel-bin ../bin/funnel --samples 3
```

The cases cover normal reads, draft changes, confirmation before sending or deleting,
authentication failure, ambiguous targets, failed-write recovery, and automation
with recipient impact.
