#How to start development on minectl


# Install pre-commit

    brew install pre-commit

# Bump the latest Minecraft versions

`versions.yaml` holds the latest Java version, its JDK and the latest Bedrock version. Do not edit it by hand.
Run the bump target instead. It rewrites `versions.yaml`, the vanilla Java and Bedrock example manifests under
`config/`, and the version strings in the README, docs and `minectl-skill`. Leave an argument empty to keep its value.

    make bump-versions JAVA=26.4 JDK=25 BEDROCK=1.26.70.1

`go test ./internal/manifest/...` reads `versions.yaml` and fails if an example manifest was not updated.
Review the diff: prose that spells a version in another form (for example `1.21` without a patch) is not rewritten.
