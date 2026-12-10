# Camunda Load Test Helm Chart Release Process

The charts are built, linted and tested on each pull request. A release starts when a release
pull request gets the `release` label. Then the [Chart - Release](.github/workflows/chart-release.yaml)
workflow creates a GitHub release with the packaged chart, with the
[chart-releaser-action](https://github.com/helm/chart-releaser-action). The charts are hosted via
GitHub pages and use the release artifacts.

## Process

We are trying to automate as much as possible of the release process yet without sacrificing
transparency so we are using PR release flow with minimal manual interactions.

When it's time to release, just do the following steps.

Locally, run:

```
make release.chores
```

> [!Note]
>
> If you use podman, you will run into issues with this.
> As workaround you can install [git-chglog](https://github.com/git-chglog/git-chglog) and run `make release.chores chgLogCmd="git-chglog"`.

This action will:

- Locally pull latest updates to the `main` branch.
- Locally create a new branch called `release` from `main` branch.
- Bump chart version and make a commit.
- Generate release notes and make a commit.
- Push updated `release` branch to the repo.
- Generate a link to open a PR with prefilled title and template.

By default, the patch version increases. For a minor version, run
`is_minor_version=1 make release.chores`. The workflow below supports only a patch version.

> [!Note]
>
> If you are using macOS or Windows, the `make release.chores` command might not work as expected.
> Instead, you can run the [Chart - Prepare Release](https://github.com/camunda/camunda-load-tests-helm/actions/workflows/chart-prepare-release.yaml) workflow.
> The link to open the pull request will be shown in the workflow logs.

Next, open the PR with the generated link and follow the checklist there. When all checks pass,
add the `release` label to the PR. This publishes the chart. Then merge the PR.

> **Note**
>
> The release notes depend on git commit log, only the commits that follow
[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) format) will be added to
the release notes.
