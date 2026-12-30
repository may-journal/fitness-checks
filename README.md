# fitness-checks

The fitness checks that the [fitness-runner](https://github.com/may-journal/fitness-runner) engine runs.

- [Architecture](docs/architecture/03-components.md)
- [Write a check](docs/write-a-check.md)
- [Every check](cmd)
- [The bundle fitness v1.92.0 or newer installs](docs/requirements/0018-releases-publish-one-bundle.md)

## Example

```sh
gh attestation verify fitness-bundle-v1.2.0-linux-amd64.tar --repo may-journal/fitness-checks --signer-workflow may-journal/fitness-checks/.github/workflows/release.yml
```
