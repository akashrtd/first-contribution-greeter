# First Contribution Greeter

A [GitHub Action](https://docs.github.com/actions) that automatically posts a welcome comment on a contributor's **first** pull request in your repository.

Built on the [GitHub REST API](https://docs.github.com/rest) via [`google/go-github`](https://github.com/google/go-github).

## What it does

When a pull request is opened, the action:

1. Reads the PR author from the event payload.
2. Uses the GitHub **Search API** to count the author's prior PRs in the same repo.
3. If the author has **zero prior PRs**, posts a configurable welcome comment on the PR.
4. If the author has contributed before, it exits silently.

## Usage

Add this workflow to your repo at `.github/workflows/greet.yml`. Note the `permissions:` block — the default `GITHUB_TOKEN` is read-only, so you must grant write access to pull requests for the comment to post.

```yaml
name: Greet first-time contributors

on:
  pull_request:
    types: [opened]

permissions:
  pull-requests: write

jobs:
  greet:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: akashrtd/first-contribution-greeter@v1
        with:
          github_token: ${{ secrets.GITHUB_TOKEN }}
          welcome_message: "Hey @{user}, thanks for your first PR! We'll take a look soon."
```

## Inputs

| Input             | Required | Default                                                                 | Description                                            |
| ----------------- | -------- | ----------------------------------------------------------------------- | ------------------------------------------------------ |
| `github_token`    | yes      | -                                                                       | Token with write permission on pull requests. `secrets.GITHUB_TOKEN` works with the `permissions` block above. |
| `welcome_message` | no       | `Hey @{user}, thanks for your first contribution! A maintainer will...` | Message body. Use `{user}` as a placeholder for the contributor's username. |

## How it detects first-time contributors

It runs the search query `repo:<owner>/<repo> author:<login> is:pr` against the GitHub Search API. Because the current (just-opened) PR is included in the count, a **total > 1** means the author has prior PRs and is skipped.

## Fork pull requests

Pull requests opened from a **fork** receive a read-only `GITHUB_TOKEN`, even with `permissions: pull-requests: write` set. The action detects this and skips greeting with a log message instead of failing. To greet fork contributors, supply a personal access token or GitHub App installation token via the `github_token` input.

## Support

For questions, bug reports, or feature requests, open an [issue](https://github.com/akashrtd/first-contribution-greeter/issues) or email `93878935+akashrtd@users.noreply.github.com`.

## License

MIT
