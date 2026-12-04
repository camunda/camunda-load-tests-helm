The changelog is automatically generated using [git-chglog](https://github.com/git-chglog/git-chglog)
and it follows [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) format.


<a name="camunda-load-tests-0.2.0"></a>
## [camunda-load-tests-0.2.0](https://github.com/camunda/camunda-load-tests-helm/compare/camunda-load-tests-0.1.19...camunda-load-tests-0.2.0) (2026-12-03)

### Refactor

* rename the saas values key to oidc

### Pull Requests

* Merge pull request [#125](https://github.com/camunda/camunda-load-tests-helm/issues/125) from camunda/release

### BREAKING CHANGE


The top-level `saas` values key has been renamed to
`oidc` (`saas.enabled` -> `oidc.enabled`, `saas.credentials.*` ->
`oidc.credentials.*`).

