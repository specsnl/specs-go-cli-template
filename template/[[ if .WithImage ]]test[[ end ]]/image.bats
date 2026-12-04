#!/usr/bin/env bats
#
# Acceptance checks for the published runtime images, run by both ci.yml and
# `task image:smoke`.
#
# IMAGE and EXPECTED_VERSION name the image under test and the version it must
# report. TARGET is the Dockerfile stage it was built from: the two stages ship
# the same binary on different bases, so a few checks belong to one of them and
# are skipped on the other.

setup_file() {
    bats_require_minimum_version 1.5.0

    : "${IMAGE:?set IMAGE to the image reference under test}"
    : "${EXPECTED_VERSION:?set EXPECTED_VERSION to the version the image must report}"
    : "${TARGET:?set TARGET to the Dockerfile stage the image was built from}"
}

setup() {
    bats_load_library bats-support
    bats_load_library bats-assert

    # Under TMPDIR, which points at a directory mounted at the same path on the
    # host — the daemon resolves bind mounts against the host.
    WORKDIR="$(mktemp -d)"
}

teardown() {
    rm -rf "$WORKDIR"
}

# Copies a path out of the image without running it — the scratch image has no
# shell to read a file with. The container is removed whether or not the copy
# worked, and the copy's status is what the caller sees.
extract() {
    local path="$1" dest="$2" cid status=0

    cid="$(docker create "$IMAGE")"
    docker cp "$cid:$path" "$dest" || status=$?
    docker rm --force "$cid" > /dev/null

    return "$status"
}

@test "reports the version injected at build time" {
    run docker run --rm "$IMAGE" version --dont-prettify

    assert_success
    # "dev" here means [[ .VersionArg ]] never reached the ldflag — which is
    # what a renamed build arg looks like: buildx warns, the build succeeds.
    assert_output "$EXPECTED_VERSION"
}

@test "runs as nobody rather than root" {
    run docker inspect --format '{{.Config.User}}' "$IMAGE"

    assert_success
    assert_output "65534:65534"
}

@test "ships the CA bundle where Go looks for it" {
    run extract /etc/ssl/certs/ca-certificates.crt "$WORKDIR/ca-certificates.crt"

    # Without the trailing slash on the COPY the bundle lands as a file named
    # /etc/ssl/certs and this copy fails.
    assert_success
    assert [ -s "$WORKDIR/ca-certificates.crt" ]
}

@test "the debian image has a shell with [[ .ProjectName ]] on PATH" {
    [ "$TARGET" = debian ] || skip "the $TARGET stage is scratch and ships no shell"

    run docker run --rm --entrypoint bash "$IMAGE" -c 'command -v [[ .ProjectName ]]'

    assert_success
    assert_output "/usr/local/bin/[[ .ProjectName ]]"
}

@test "the scratch image gives its uid a name" {
    [ "$TARGET" = binary ] || skip "the $TARGET stage inherits a passwd file from its base"

    run extract /etc/passwd "$WORKDIR/passwd"
    assert_success

    run grep -q '^nobody:' "$WORKDIR/passwd"
    assert_success
}
