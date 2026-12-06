# release process

releases come from a tag. `scripts/release.sh` does the local half (run all tests, build the binaries, write checksums) and ci does the public half (attach the files, announce the version). one rule: **a tag means the full test suite is green.**

## versions

plain semver. a tag looks like `v1.2.3`. the script refuses anything else. the workflow triggers on any `v*` tag though, so if you want ci to refuse bad tags too someone has to add a check.

before `1.0.0` every release is an experimental pre-release. a `v0.x.y` tag gets published as a github pre-release, `go2js version` prints the same `v0.x.y`, and the announcement says its a trial build with known limitations (see [limitations](limitations.md)). at `1.0.0` that warning goes away.

## changelog and version

update [CHANGELOG.md](../CHANGELOG.md) before you push the tag. new entry with the version, what changed, and for pre-1.0 releases a reminder of what still doesnt work.

the same version goes in `compiler/version.go`, which is what `go2js version` prints. bump both together so a released binary always reports the version it was tagged with.

## cutting one

clean working tree, tests passing:

```sh
git tag v0.9.0
git push origin v0.9.0
```

thats it. the tag fires `.github/workflows/release.yml`, which builds linux/amd64, linux/arm64, darwin/amd64, darwin/arm64 and windows/amd64, writes sha-256 checksums and puts them on the github release. if you want to check the artifacts before pushing the tag:

```sh
scripts/release.sh v0.9.0
```

it runs the whole suite, builds every target into `dist/` and prints the checksums. nothing gets published until you push the tag.

## why like this

- green tests then ship. nothing in `scripts/` or the workflow skips `go test ./...`.
- the workflow pins the go version and builds from the tag, so checksums you see locally match what github publishes.
- if a step fails the run fails. no best-effort releases.

## what bumps what

- **patch**: a parity fix or a newly wired function, nothing that changes behavior.
- **minor**: new stdlib package, new cli flag, new verification rule.
- **major**: breaks compiled output or drops an option.

the compiled js is output and output can change shape without much notice. only the go api of the tool follows semver this strictly.
