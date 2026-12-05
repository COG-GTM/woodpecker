---
toc_max_heading_level: 2
---

# GitHub

Woodpecker comes with built-in support for GitHub and GitHub Enterprise.
To use Woodpecker with GitHub the following environment variables should be set for the server component:

```ini
WOODPECKER_GITHUB=true
WOODPECKER_GITHUB_CLIENT=YOUR_GITHUB_CLIENT_ID
WOODPECKER_GITHUB_SECRET=YOUR_GITHUB_CLIENT_SECRET
```

You will get these values from GitHub when you register your OAuth application.
To do so, go to Settings -> Developer Settings -> GitHub Apps -> New Oauth2 App.

:::warning
Do not use a "GitHub App" instead of an Oauth2 app as the former will not work correctly with Woodpecker right now (because user access tokens are not being refreshed automatically)
:::

## App Settings

- Name: An arbitrary name for your App
- Homepage URL: The URL of your Woodpecker instance
- Callback URL: `https://<your-woodpecker-instance>/authorize`
- (optional) Upload the Woodpecker Logo: <https://avatars.githubusercontent.com/u/84780935?s=200&v=4>

## Client Secret Creation

After your App has been created, you can generate a client secret.
Use this one for the `WOODPECKER_GITHUB_SECRET` environment variable.

## Configuration

This is a full list of configuration options. Please note that many of these options use default configuration values that should work for the majority of installations.

---

### GITHUB

- Name: `WOODPECKER_GITHUB`
- Default: `false`

Enables the GitHub driver.

---

### GITHUB_URL

- Name: `WOODPECKER_GITHUB_URL`
- Default: `https://github.com`

Configures the GitHub server address.

---

### GITHUB_CLIENT

- Name: `WOODPECKER_GITHUB_CLIENT`
- Default: none

Configures the GitHub OAuth client id to authorize access.

---

### GITHUB_CLIENT_FILE

- Name: `WOODPECKER_GITHUB_CLIENT_FILE`
- Default: none

Read the value for `WOODPECKER_GITHUB_CLIENT` from the specified filepath.

---

### GITHUB_SECRET

- Name: `WOODPECKER_GITHUB_SECRET`
- Default: none

Configures the GitHub OAuth client secret. This is used to authorize access.

---

### GITHUB_SECRET_FILE

- Name: `WOODPECKER_GITHUB_SECRET_FILE`
- Default: none

Read the value for `WOODPECKER_GITHUB_SECRET` from the specified filepath.

---

### GITHUB_MERGE_REF

- Name: `WOODPECKER_GITHUB_MERGE_REF`
- Default: `true`

---

### GITHUB_SKIP_VERIFY

- Name: `WOODPECKER_GITHUB_SKIP_VERIFY`
- Default: `false`

Configure if SSL verification should be skipped.

---

### GITHUB_PUBLIC_ONLY

- Name: `WOODPECKER_GITHUB_PUBLIC_ONLY`
- Default: `false`

Configures the GitHub OAuth client to only obtain a token that can manage public repositories.

## Forge behavior

### Webhook events

Woodpecker starts a `pull_request` pipeline for the GitHub pull request actions `opened`, `synchronize`, `reopened` and `ready_for_review`, and a `pull_request_closed` pipeline for `closed`. Other pull request actions are ignored, and no pull request pipeline is started if pull requests are disabled in the repository settings; approval rules still apply. The pull request's draft state is passed to pipelines as [`CI_COMMIT_PULL_REQUEST_DRAFT`](../../../20-usage/50-environment.md#ci_commit_pull_request_draft-forge-support).

GitHub marks a webhook delivery as failed if it gets no response within 10 seconds. Once the webhook is parsed, Woodpecker waits at most [`WOODPECKER_WEBHOOK_SYNC_TIMEOUT`](../10-server.md#webhook_sync_timeout) (default 5s) for the pipeline to be created, then answers `202 Accepted` and finishes creating it in the background. With `WOODPECKER_WEBHOOK_SYNC_TIMEOUT=0` it waits for creation to finish and never answers `202`, so a slow config fetch can exceed GitHub's 10 seconds.
Time spent before that, such as listing a pull request's changed files, counts against GitHub's 10 seconds but not against the sync timeout. Within the sync timeout the response is `200` (pipeline created, possibly in an error state such as a failed config fetch), `204` (nothing to run: no config found, a skip-CI marker such as `[skip ci]`, which for pull request events is read from the pull request title, or no workflow matched) or an error.
After a `202`, GitHub does not see the result: config fetch and parse errors are shown on the pipeline in Woodpecker, a skipped pipeline leaves nothing behind, and other errors are only written to the server log. See [`WOODPECKER_FORGE_TIMEOUT`](../10-server.md#forge_timeout) before raising the config fetch timeout.

### Fetching the pipeline config

When the pipeline config is a folder (by default `.woodpecker/`), Woodpecker reads all of its files at the pipeline's commit with one query to the GitHub GraphQL API (`https://api.github.com/graphql`, or `<WOODPECKER_GITHUB_URL>/api/graphql` for GitHub Enterprise Server) instead of one REST request per file.
Subfolders and binary files are skipped. A file whose content GraphQL returns truncated or not at all is fetched again through the REST contents API; if the GraphQL response contains errors, the fetch fails without falling back. A single config file is always fetched through the REST API.

The GraphQL query uses the repository user's OAuth token, the same one used for the REST API, so no extra scope is needed.
