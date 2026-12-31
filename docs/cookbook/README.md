# Who's On First cookbook

A Who's On First (WOF) record is a GeoJSON Feature. Its geometry tells you where the place is. Its properties tell you what the place is, what it has been called, when it existed and how it relates to other places.

## Command line

Run these recipes from the root of this checkout. The examples use records from the Canadian administrative data, such as Montreal (`101736545`). Create a checkout with:

```sh
git clone https://github.com/whosonfirst-data/whosonfirst-data-admin-ca /usr/local/data/whosonfirst-data-admin-ca
```

* [Find a record and its alternate geometries](cli/find-record.md)
* [Find a place's ancestors and successors](cli/ancestors-and-successors.md)
* [Extract current localities for a map or spreadsheet](cli/extract-localities.md)
* [Calculate a label point for a map](cli/label-centroid.md)
* [Validate, format or export a record](cli/validate-format-export.md)
* [Index records in a database](cli/index-database.md)
* [Run point-in-polygon queries](cli/point-in-polygon.md)
* [Find the parent of a point and update a hierarchy](cli/resolve-hierarchy.md)

These recipes change records, either in a local Git checkout or as pull requests against [whosonfirst-data](https://github.com/whosonfirst-data):

* [Create a stub record](cli/create-record.md)
* [Edit a record's properties](cli/edit-properties.md)
* [Deprecate a record](cli/deprecate-record.md)
* [Supersede a record](cli/supersede-record.md)
* [Change a record's parent and hierarchy](cli/reparent-record.md)
* [Propagate a parent record across repositories](cli/propagate-parent.md)

### GitHub tokens and forks

Opening a pull request with `-writer-uri wof-pr://` needs a GitHub personal access token, passed as `-gh-access-token-uri`. See [set up](cli/edit-properties.md#set-up) for how to store it.

#### Which token to use

Unless you are a member of the organization which owns the repository (`whosonfirst-data`), use a [classic token](https://github.com/settings/tokens) with the `public_repo` scope. It can write to any public repository which your account can write to, so give it an expiry date.

A [fine-grained token](https://github.com/settings/personal-access-tokens) only has access to repositories belonging to one "resource owner". GitHub [does not yet allow](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens#fine-grained-personal-access-tokens-limitations) it to contribute to public repositories where you aren't a member or, as an outside collaborator, to an organization's repositories. A fork doesn't help, because the pull request is still opened on the original repository. If you are a member, the token needs:

* `whosonfirst-data` as its resource owner.
* Access to each repository you want to change.
* "Contents" and "Pull requests" permissions set to "Read and write".
* The organization's approval, if it requires that.

An organization can also restrict the use of either kind of token.

#### Where the branch is created

| Your account | Branch is created in |
|--------------|----------------------|
| Has push access to the repository | The repository itself |
| Doesn't have push access | Your fork |
| Either, with `-gh-pr-owner YOUR_ORGANIZATION` | The organization's fork |

An existing fork is used as is. If a fork is needed and there isn't one, you are asked before it is created. Add `-gh-fork` to create it without being asked, which is required if there is no terminal to ask in. The fork has the same name as the original repository; a fork of it with another name is renamed.

The choice depends on what your **account** can do, not your token. If your account has push access but your token doesn't, the command fails with:

```text
403 Resource not accessible by personal access token
```

Check the token's resource owner, repositories and permissions, or use a classic token.

## Spelunker

* [Run the Spelunker from a Parquet distribution](spelunker/index-parquet-distribution.md)

## Go

The first recipe is a complete program. The others provide functions to use in your own Go module.

* [Read a record in Go](go/read-record.md)
* [Create a stub record in Go](go/create-record.md)
* [Count records by placetype in Go](go/count-placetypes.md)
* [Edit a property without rewriting unchanged records](go/edit-property.md)
* [Write a new `wof` command](go/write-wof-command.md)
