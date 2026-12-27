# scripts/releaseretry

Gets a release out when GitHub has no free macOS runner.

| File | Purpose |
|---|---|
| `retry.sh` | Re-runs one release run until a runner picks it up, waiting 5, 10, 20, 40 and then 60 minutes between tries. It stops at once if the release succeeded, was cancelled, or failed on a runner, because that is a real failure and may have published some files |
| `retry_test.go` | Runs `retry.sh` with a fake `gh` and `sleep` (`make test`) |

The [Retry release](../../.github/workflows/release-retry.yml) workflow runs it when a release fails. It can also be started by hand for one run; see [WORKFLOWS.md](../../.github/WORKFLOWS.md#when-a-release-gets-no-runner).

**Architecture.** Outside the layers: nothing imports this folder and it is not part of the `facman` binary. Back to [scripts](../README.md).
