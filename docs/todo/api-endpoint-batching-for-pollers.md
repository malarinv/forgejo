# Batch endpoints for the API pollers (Backstage, KEDA, account syncer)

## Problem

Several clients poll Forgejo's REST API at high frequency, and each poll fans
out into many single-object queries. Measured on code-dev.whiteblossom.net
(2026-12-23, 2h of Forgejo server logs, 14 pods running, grouped by endpoint
family):

| Calls | Endpoint |
| --- | --- |
| 128 | `GET /api/v1/admin/runners/jobs` (KEDA Forgejo scaler) |
| 65 | `/api/v1/packages/whiteblossom` |
| 63 | `GET /api/v1/orgs/{org}/repos` |
| 63 | `/api/v1/admin/tools/authorized-integrations` |
| 53 | `/api/v1/user/packages/.../cleanup` |
| 36 | `/api/v1/packages/platform` |
| 28 | `/api/v1/repos/{owner}/{repo}/platform-catalog/contents/.forgejo/workflows` |
| 20 | `POST /api/v1/users/backstage/tokens` |
| 16 each | `/api/v1/repos/{owner}/{repo}/actions/runs` (stremio-linux-shell, rqbit, forgejo-gha-bridge, forgejo-cli) |
| 13 each | `/api/v1/repos/{owner}/{repo}/actions/secrets/{REGISTRY_USERNAME,REGISTRY_TOKEN}` |

The runner jobs list was already fixed (`perf(api): stop the runner jobs list from
loading every job's full details`, `d0cbb12b0b`). The next largest offenders are
the per-repo loops: Backstage's tech-debt task lists `.forgejo/workflows/` one
repository at a time, the account syncer writes each repo's Actions secrets
individually, and the KEDA scaler still polls `admin/runners/jobs` every interval.

## Impact

- Each single-repo call costs a full permission/auth path plus DB loads; with
  ~80 catalog components that is hundreds of calls per sweep.
- The Backstage `repo-reconciler-capability-sweep` exceeds its 5-minute task
  limit in dev (`Task timed out and was lost`), so manifests are not committed
  (see `whiteblossom/backstage/docs/todo/repo-reconciler-sweep-timeout.md`).
- Pollers are also the bulk of the Forgejo server's API load, and the `users/backstage/tokens`
  writes (680 token creations in 6h) indicate a token churn that could be one
  idempotent call.

## Proposed Direction

1. Prioritise by measured calls, not by guess: `admin/runners/jobs` first
   (already optimised once; check whether the KEDA scaler can request only queued
   jobs), then the per-repo loops.
2. Add batch reads where the clients loop:
   - a repository contents listing for many repos, or a single
     `GET /api/v1/repos/{owner}/{repo}/contents/{path}` accepting multiple repos
     (e.g. a new `POST /api/v1/repos/contents:batch` with a list of `{owner, repo, path}`);
   - a bulk Actions-secrets write (`PUT /api/v1/repos/{owner}/{repo}/actions/secrets`
     with a map) for the account syncer;
   - a packages listing that filters by owner in one call.
3. Keep each batch endpoint behind the same per-repo permission checks; a batch
   must return per-item errors, never a partial 200 that hides a denied repo.

## Workaround

Until then the clients stay serial and slow; the Backstage sweep is retried
every 30 minutes and the KEDA scaler simply polls more often.
