# Release a new version

Goal: publish version `X.Y.Z`, with its changelog entry, a git tag and a container image.

The rules behind the files are in [Versioning and releases](../reference/versioning-and-releases.md).

## Prerequisites

- A clean working tree on the main branch, with `make test` passing.
- Every change since the last release is listed under `## [Unreleased]` in `CHANGELOG.md` (technical), and every
  user-visible one in `WHATS_NEW.md` (short, plain language).

## Steps

1. **Choose the number.** Breaking change: bump the major (or the minor while the major is `0`). New feature: minor.
   Fix only: patch.
2. **Close the changelog sections.** In both `CHANGELOG.md` and `WHATS_NEW.md`, rename `## [Unreleased]` to `## [X.Y.Z] - YYYY-MM-DD`, and add a
   new empty `## [Unreleased]` above it. Update the link references at the bottom if the file has any.
3. **Set the version.**

   ```sh
   echo X.Y.Z > VERSION
   make test
   ```

   The test fails if the version and the changelog disagree.
4. **Commit and tag.**

   ```sh
   git commit -am "Release X.Y.Z"
   git tag -a vX.Y.Z -m "Release X.Y.Z"
   ```

5. **Build and push the image** with the commit recorded:

   ```sh
   docker build --build-arg COMMIT=$(git rev-parse HEAD) -t <registry>/book-tracker:X.Y.Z .
   docker push <registry>/book-tracker:X.Y.Z
   ```

6. **Deploy** by changing the `image:` tag in the manifest and applying it
   ([Deploy to Kubernetes](deploy-to-kubernetes.md)).
7. **Start the next cycle.** Set `VERSION` to the next development version, for example `X.Y.(Z+1)-dev`, and commit:

   ```sh
   echo X.Y.1-dev > VERSION   # adapt
   git commit -am "Start X.Y.1-dev"
   git push --follow-tags
   ```

## Check that it works

Open the application: the footer shows `vX.Y.Z (<commit>)` and the "What's new" dialog lists `vX.Y.Z` with its date.
