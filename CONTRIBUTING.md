# Contributing

## Setup

```bash
make dependencies   # air, swag, yq
make api            # sandbox-api on :8080 with hot reload
```

Or run it in Docker with `docker-compose up dev`.

## Tasks

Run from the repo root:

- `make test` - Unit tests (`go test ./...` in `sandbox-api`)
- `make integration-test` - Integration tests against a running API (see [integration-tests](sandbox-api/integration-tests/README.md))
- `make identity-test` - Same suite with the workload running as an unprivileged user (needs root)
- `make reference` - Regenerate `sandbox-api/docs/openapi.yml` after changing a handler annotation
- `make benchmark` - Go benchmarks

Run `go vet ./...` in `sandbox-api` before pushing: CI runs it with the tests.

## Hub templates

Each template lives in `hub/<name>/` with a `Dockerfile` and a `template.json`:

```json
{
  "name": "template-name",
  "displayName": "Template Name",
  "categories": ["web"],
  "description": "One or two sentences.",
  "longDescription": "Longer description.",
  "url": "https://link-to-the-technology",
  "icon": "https://link-to-an-icon.png",
  "memory": 2048,
  "ports": [
    { "name": "sandbox-api", "target": 8080, "protocol": "HTTP" }
  ],
  "enterprise": false,
  "coming_soon": false
}
```

- Start from `docker.io/baseten/sandbox` and keep `sandbox-api` on port 8080.
- Web app templates put the project in `/app`. Generic and agent templates work in `/workspace`.
- `iconLight` and `iconDark` are optional; see [Configuration](README.md#configuration) for the fallback rules.
- Add the template to `docker-compose.yaml` and check it builds and serves its ports locally.

CI ([build.yaml](.github/workflows/build.yaml)) pushes `sandbox-api` to `docker.io/baseten/sandbox`, then builds every changed `hub/<name>` template from its Dockerfile on the hub builder and publishes it. Only `docker.io/baseten/sandbox` is public; template images live in the hub.

## Releasing

Releases are cut by [release-please](https://github.com/googleapis/release-please), from [Conventional Commits](https://www.conventionalcommits.org/) on `main` (`fix: ...`, `feat: ...`, `feat!: ...` for a breaking change). The [commit titles check](.github/workflows/commit-titles.yaml) fails a PR whose commits don't follow that format, because release-please would leave them out of the changelog.

1. After each push to `main`, the [release-please workflow](.github/workflows/release-please.yml) updates one open PR titled `chore(main): release X.Y.Z`. It bumps the version and adds the new commits to [CHANGELOG.md](CHANGELOG.md). While the version is below 1.0, `fix` and `feat` bump the patch number and a breaking change bumps the minor one.
2. Merge that PR to release. The workflow creates the `vX.Y.Z` tag and a draft GitHub release with the changelog as notes, then starts:
   - the [release workflow](.github/workflows/release.yaml): `sandbox-api` binaries for Linux and macOS, plus `checksums.txt`, attached to the release, which it then publishes (so `latest` never lacks binaries);
   - the [build workflow](.github/workflows/build.yaml): `docker.io/baseten/sandbox` tagged `X.Y.Z`, `X.Y` and `latest`, and every hub template.

Do not push `v*` tags by hand: nothing builds them. To rebuild a release, run the release or build workflow by hand on its tag (`gh workflow run release.yaml --ref vX.Y.Z`).

Between releases, `main` builds are published as the `docker.io/baseten/sandbox:main` image only. `POST /upgrade` accepts `latest` or a release tag.
