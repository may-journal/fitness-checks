# fitness-checks

The fitness checks that the [fitness-runner](https://github.com/may-journal/fitness-runner) engine runs.

- [Architecture](docs/architecture/03-components.md)
- [Write a check](docs/write-a-check.md)
- [Every check](cmd)

## Example

```sh
gh attestation verify fitness-bundle-v1.2.0-linux-amd64.tar --repo may-journal/fitness-checks --signer-workflow may-journal/fitness-checks/.github/workflows/release.yml
```
