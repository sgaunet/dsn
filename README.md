![GitHub Downloads](https://img.shields.io/github/downloads/sgaunet/dsn/total)
![GitHub Release](https://img.shields.io/github/v/release/sgaunet/dsn)
![Test Coverage](https://raw.githubusercontent.com/wiki/sgaunet/dsn/coverage-badge.svg)
[![Coverage](https://github.com/sgaunet/dsn/actions/workflows/coverage.yml/badge.svg)](https://github.com/sgaunet/dsn/actions/workflows/coverage.yml)
[![Linter](https://github.com/sgaunet/dsn/actions/workflows/linter.yml/badge.svg)](https://github.com/sgaunet/dsn/actions/workflows/linter.yml)
[![Build](https://github.com/sgaunet/dsn/actions/workflows/snapshot.yml/badge.svg)](https://github.com/sgaunet/dsn/actions/workflows/snapshot.yml)
[![Release](https://github.com/sgaunet/dsn/actions/workflows/release.yml/badge.svg)](https://github.com/sgaunet/dsn/actions/workflows/release.yml)
[![GoDoc](https://godoc.org/github.com/sgaunet/dsn/v3?status.svg)](https://godoc.org/github.com/sgaunet/dsn/v3)
[![License](https://img.shields.io/github/license/sgaunet/dsn.svg)](LICENSE)

# dsn

Tiny library to handle data source name : scheme://user:password@host:port/dbname&sslmode=disable

It's really dumb but useful for me at least.


And now it's a binary that can be used in bash script.

```
$ eval "$(dsn setenv --d "pg://login:password@host/mydb?timeout=1000"  --pr DB_)"
$ echo $DB_HOST
host
```

`setenv` single-quotes every value, so its output is safe to `eval` whatever the password contains. Keep the double quotes around `$(...)` so that spaces and newlines in values are kept as they are. The `--pr` prefix must match `[A-Za-z_][A-Za-z0-9_]*`. If a value contains a NUL byte (`%00`), `setenv` exits with code 1 and writes nothing to stdout, because an environment variable cannot hold one.

## Special characters in user name and password

The user info is everything between `://` and the **last** `@`. The user name ends at the first `:`, and the password is the rest.

* Raw values are accepted, as a bastion or a password vault gives them: `pg://user#target:p/s?s w@rd@host:5432/db` gives user `user#target` and password `p/s?s w@rd`.
* Percent-encoded values are still decoded: `pg://user%23target:pw@host/db` gives user `user#target`.
* Because the user info ends at the last `@`, an `@` in a parameter value must be written `%40`: `?email=a%40b`.

# Install

## Option 1

* Download the release
* Install the binary in /usr/local/bin 

## Option 2: With brew

```
brew tap sgaunet/homebrew-tools
brew install sgaunet/tools/dsn
```

## Option 3: Docker image

Possibility to copy the binary by using the docker image

```
FROM ghcr.io/sgaunet/dsn:latest as builder

FROM ....
COPY --from builder /dsn /usr/bin/dsn
```

# Development


This project is using :

* golang 1.19+
* [task for development](https://taskfile.dev/#/)
* docker
* [docker buildx](https://github.com/docker/buildx)
* docker manifest
* [goreleaser](https://goreleaser.com/)

The docker image is only created to simplify the copy of dsn in another docker image.


