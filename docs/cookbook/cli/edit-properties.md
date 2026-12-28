# Edit a record's properties

Run from the root of this checkout:

```sh
make cli-wof
```

The examples edit [Montreal-Pierre Elliott Trudeau International Airport](https://spelunker.whosonfirst.org/id/102554351) (`102554351`). Each can be run against a local Git checkout or directly against [whosonfirst-data](https://github.com/whosonfirst-data).

## Local checkout

The examples use a checkout of [whosonfirst-data-admin-ca](https://github.com/whosonfirst-data/whosonfirst-data-admin-ca) in `/usr/local/data/whosonfirst-data-admin-ca`. If yours is somewhere else, change the paths, and use an absolute path in `repo://` URIs.

To set values:

```sh
./bin/wof ensure-property \
  -iterator-uri file:// \
  -writer-uri repo:///usr/local/data/whosonfirst-data-admin-ca \
  -string-property 'properties.wof:name=Montreal-Trudeau Airport' \
  -int-property 'properties.mz:is_current=1' \
  -float-property 'properties.lbl:latitude=45.4621' \
  /usr/local/data/whosonfirst-data-admin-ca/data/102/554/351/102554351.geojson
```

There are `-string-property`, `-int-property`, `-float-property` and `-boolean-property` flags, each of which may be repeated. Add `-if-missing` to leave existing values alone. To remove a property:

```sh
./bin/wof remove-property \
  -iterator-uri file:// \
  -writer-uri repo:///usr/local/data/whosonfirst-data-admin-ca \
  -property 'properties.example:note' \
  /usr/local/data/whosonfirst-data-admin-ca/data/102/554/351/102554351.geojson
```

Both commands export each record they change, which updates `wof:lastmodified`, and do nothing if no value changes. **Without `-writer-uri` nothing is saved.** Without `-iterator-uri file://` the arguments are whole repositories, and every record in them is changed.

These flags set single values. To edit lists such as `name:eng_x_preferred`, or geometries, use the web editor:

```sh
./bin/wof edit /usr/local/data/whosonfirst-data-admin-ca/data/102/554/351/102554351.geojson
```

Review the result before committing it:

```sh
git -C /usr/local/data/whosonfirst-data-admin-ca diff
```

## Pull requests

No checkout is needed. Records are named by ID, read from GitHub and saved as a pull request.

### Set up

Create a [GitHub access token](https://github.com/settings/tokens) and store it in a file which only you can read. The examples use `/usr/local/data/gh_token`. A classic token needs the `public_repo` scope. A fine-grained token needs write access to "Contents" and "Pull requests", and can only be used with repositories belonging to you or your organization. See [GitHub tokens and forks](../README.md#github-tokens-and-forks) before choosing.

Pull request commands use these flags:

* `-reader-uri wof-findingaid://` looks up which repository holds a record and reads it from that repository's default branch.
* `-writer-uri wof-pr://` opens a pull request against the repository named in each record's `wof:repo`, using its default branch (currently `master`).
* `-gh-access-token-uri` is a [runtimevar](https://gocloud.dev/howto/runtimevar/) URI or a file path, so the token itself never appears on the command line.

If you have push access to the repository, the branch for the pull request is created there. If you don't, it is created in your own fork and the pull request is made from that. An existing fork is used as is. If you don't have one you are asked before it is created, or add `-gh-fork` to create it without being asked. If there is no terminal to ask in (in a script, for example) the command fails unless `-gh-fork` is set.

To make pull requests from an organization's fork instead, even if you have push access, add `-gh-pr-owner` to the command. Replace `YOUR_ORGANIZATION` with the organization's name:

```sh
./bin/wof ensure-property \
  -reader-uri wof-findingaid:// \
  -writer-uri wof-pr:// \
  -gh-access-token-uri file:///usr/local/data/gh_token \
  -gh-pr-owner YOUR_ORGANIZATION \
  -string-property 'properties.wof:name=Montreal-Trudeau Airport' \
  102554351
```

The fork is expected to have the same name as the original repository; if the account already has a fork under a different name, it is renamed.

### Edit

To preview a change, write to STDOUT instead. No token is needed:

```sh
./bin/wof ensure-property \
  -reader-uri wof-findingaid:// \
  -writer-uri stdout:// \
  -string-property 'properties.wof:name=Montreal-Trudeau Airport' \
  102554351
```

Then open the pull request:

```sh
./bin/wof ensure-property \
  -reader-uri wof-findingaid:// \
  -writer-uri wof-pr:// \
  -gh-access-token-uri file:///usr/local/data/gh_token \
  -string-property 'properties.wof:name=Montreal-Trudeau Airport' \
  102554351
```

`remove-property` takes the same flags:

```sh
./bin/wof remove-property \
  -reader-uri wof-findingaid:// \
  -writer-uri wof-pr:// \
  -gh-access-token-uri file:///usr/local/data/gh_token \
  -property 'properties.example:note' \
  102554351
```

The URL of the pull request is logged. You may list several IDs: there is one pull request for each repository involved. Nothing is opened if nothing changes or if the command fails beforehand. If GitHub fails part way through several repositories, check which pull requests were opened before trying again.

To use the web editor:

```sh
./bin/wof edit \
  -reader-uri wof-findingaid:// \
  -writer-uri wof-pr:// \
  -gh-access-token-uri file:///usr/local/data/gh_token \
  102554351
```

The web editor opens a new pull request every time you save. A later one includes your earlier edits, so close the ones it replaces.

Each run of the other commands makes a new branch from the default branch and does not include changes in pull requests which haven't been merged yet. Make all the changes to a record in one run, or merge the first pull request before starting the next.

[Back to the cookbook](../README.md)
