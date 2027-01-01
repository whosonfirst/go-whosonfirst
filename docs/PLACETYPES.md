# Placetypes

_Note: This document was originally written by machines. It has been reviewed and approved by humans._

Placetypes define *what kind of place* a Who's On First (WOF) record is and *how it can relate to other kinds of places*. They are the backbone of WOF hierarchies, validation, point-in-polygon resolution, and filtering.

The canonical source of truth for the core placetype definitions is the [whosonfirst/whosonfirst-placetypes](https://github.com/whosonfirst/whosonfirst-placetypes) repository. In this Go module, the compiled specification is embedded in [`placetypes/placetypes.json`](../placetypes/placetypes.json) and exposed through the [`placetypes`](../placetypes/) package.

For broader context on the design philosophy behind Who's On First—including why places are modeled as overlapping, social, and sometimes ambiguous concepts rather than a single rigid administrative grid—see:

* [Who's On First — The Spelunker](https://www.aaronland.info/weblog/2015/09/28/vision/#spelunker)
* [Mapping With Bias](https://www.aaronland.info/weblog/2016/08/15/things/#bias)

---

## Contents

* [Structure of a placetype](#structure-of-a-placetype)
* [Roles](#roles)
* [How placetypes form a graph](#how-placetypes-form-a-graph)
* [Querying placetypes (CLI and Go)](#querying-placetypes-cli-and-go)
* [Implementing a custom placetype specification](#implementing-a-custom-placetype-specification)
* [Related tools and docs](#related-tools-and-docs)

---

## Structure of a placetype

Each entry in a `WOFPlacetypeSpecification` is a `WOFPlacetype` with four core fields and optional concordances:

```go
type WOFPlacetype struct {
	Id           int64             `json:"id"`
	Name         string            `json:"name"`
	Role         string            `json:"role"`
	Parent       []int64           `json:"parent"`
	Concordances map[string]string `json:"concordances,omitempty"`
}
```

| Field | Example | Meaning |
| --- | --- | --- |
| `id` | `102312317` | Stable, unique numeric identifier for the placetype itself (used in `parent` lists and lookups). |
| `name` | `"locality"` | Human- and machine-readable name stored in a record's `properties.wof:placetype`. |
| `role` | `"common"` | Controls how the placetype participates in default hierarchies and filtering (see [Roles](#roles)). |
| `parent` | `[404221409, 102312313, 102312311]` | IDs of the allowed *direct* parent placetypes (for `locality`: `localadmin`, `county`, and `region`). |
| `concordances` | `{"wof:placetype":"campus"}` | Optional mappings from namespace to name or identifier. Omitted when empty. |

For example, in `placetypes/placetypes.json`:

```json
{
  "102312307": {
    "id": 102312307,
    "name": "country",
    "role": "common",
    "parent": [102312309, 102322043]
  }
}
```

The root of the hierarchy is `planet` (`102312341`), which has an empty `parent` list (`[]`).

---

## Roles

Not every place type exists everywhere in the world, and not every consumer wants the same level of granularity. Placetype **roles** capture that distinction without forcing a single rigid tree:

| Role | Constant (`placetypes`) | Purpose | Examples |
| --- | --- | --- | --- |
| `common` | `COMMON_ROLE` | Placetypes that most people expect to find in a standard hierarchy anywhere on Earth. Used by the `whosonfirst://` hierarchy strategy when padding missing common ancestors with `-1`. | `continent`, `country`, `region`, `locality`, `neighbourhood` |
| `common_optional` | `COMMON_OPTIONAL_ROLE` | Widely recognized placetypes that are important in many places, but not universally present or required. | `planet`, `empire`, `dependency`, `disputed`, `county`, `localadmin`, `borough`, `campus`, `address`, `building`, `venue`, `postalcode`, `postalregion`, `timezone`, `ocean`, `marinearea` |
| `optional` | `OPTIONAL_ROLE` | Specialized, regional, or domain-specific placetypes (for example, airport/interior structures or statistical/editorial groupings). | `macroregion`, `macrocounty`, `macrohood`, `microhood`, `metroarea`, `marketarea`, `intersection`, `wing`, `concourse`, `arcade`, `enclosure`, `installation`, `nation`, `custom` |
| `custom` | `CUSTOM_ROLE` | Reserved role for project- or domain-specific placetypes defined outside the core WOF specification. | Domain-specific types in custom specs |

When querying with the `placetypes` package or `wof placetypes`, you can pass one or more roles to include or filter ancestors, children, and descendants. When no roles are specified, all roles are returned.

---

## How placetypes form a graph

A placetype specification is a **directed acyclic graph (DAG)**, not a strict tree:

* A placetype can have **multiple valid parents**. For example, `region` can have `macroregion`, `dependency`, `disputed`, or `country` as its direct parent.
* Relationships are defined upward (via `parent`), and the `placetypes` package derives `Ancestors`, `Children`, and `Descendants` from that graph.
* This mirrors Who's On First's bias toward "consensual hallucinations" and multiple perspectives: a place can sit cleanly inside different administrative or cultural hierarchies depending on where it is and who is asking.

During **point-in-polygon hierarchy resolution** (`spatial/hierarchy` and `spatial/hierarchy/strategy`), the resolver uses the placetype graph to:

1. Query direct parent placetypes first.
2. Fall back to more distant ancestors if no direct parent matches.
3. Pad missing `common` ancestors with `-1` in `wof:hierarchy` (under the `whosonfirst://` strategy).

---

## Querying placetypes (CLI and Go)

### Command line (`wof placetypes`)

```sh
# List all known placetypes
./bin/wof placetypes list

# Check whether placetype names are valid
./bin/wof placetypes is-valid locality village

# List ancestors filtered by role
./bin/wof placetypes ancestors -role common -role optional locality

# List immediate children filtered by role
./bin/wof placetypes children -role common country

# List all descendants
./bin/wof placetypes descendants locality
```

See [`wof/placetypes/README.md`](../wof/placetypes/README.md) for more examples.

### In Go

The package-level functions operate on the default embedded WOF specification:

```go
package main

import (
	"fmt"
	"log"

	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
)

func main() {

	pt, err := placetypes.GetPlacetypeByName("locality")

	if err != nil {
		log.Fatalf("Failed to look up placetype, %v", err)
	}

	fmt.Printf("%s (%d) role=%s\n", pt.Name, pt.Id, pt.Role)

	// Pass roles to filter, or omit for all roles
	spec, err := placetypes.DefaultWOFPlacetypeSpecification()

	if err != nil {
		log.Fatalf("Failed to load default spec, %v", err)
	}

	ancestors := spec.AncestorsForRoles(pt, []string{placetypes.COMMON_ROLE})

	for _, a := range ancestors {
		fmt.Println("ancestor:", a.Name)
	}
}
```

---

## Implementing a custom placetype specification

Who's On First intentionally supports extending the core placetypes for domain-specific datasets (for example, SFO Museum's architecture and gallery placetypes) without forcing those types into `whosonfirst/whosonfirst-placetypes`.

There are three common ways to work with custom placetypes in this codebase:

### 1. Define individual JSON placetype files and compile them

Create a directory of `WOFPlacetypeRecord` JSON files with `wof:id`, `wof:name`, `wof:role`, `wof:parent` and optional `wof:concordances`. The compiler resolves parent names to IDs using the input files and copies `wof:concordances` to `concordances` without resolving the values.

```sh
./bin/wof-placetypes-compile-spec \
  -iterator-uri directory:// \
  -iterator-source /path/to/my-placetypes/placetypes \
  > my-placetypes.json
```

You can also visualize the resulting graph with `wof-placetypes-render-spec`.

### 2. Construct or merge a `WOFPlacetypeSpecification` in Go

Use `placetypes.AppendPlacetype` or `placetypes.AppendPlacetypeSpecification` to extend the default specification, or load your own standalone `*placetypes.WOFPlacetypeSpecification`:

```go
custom_pt := placetypes.WOFPlacetype{
	Id:     999000001,
	Name:   "gallery",
	Role:   placetypes.CUSTOM_ROLE,
	Parent: []int64{102312327}, // building
}

err := placetypes.AppendPlacetype(custom_pt)

if err != nil {
	log.Fatalf("Failed to append custom placetype, %v", err)
}
```

Both append methods reject duplicate IDs or names. Register custom placetypes at startup: `AppendPlacetypeSpecification` clears cached relationships on success, but `AppendPlacetype` does not.

### 3. Register a `placetypes.Definition` (URI-based)

For tools and servers that need to select a placetype specification from a URI (and optionally store the custom placetype name in a separate property from `wof:placetype`), implement the `placetypes.Definition` interface:

```go
type Definition interface {
	Specification() *WOFPlacetypeSpecification
	Property() string
	URI() string
}
```

Register your factory in `init()`:

```go
func init() {
	ctx := context.Background()
	placetypes.MustRegisterDefinition(ctx, "myorg", NewMyOrgDefinition)
}
```

Callers can then instantiate it with `placetypes.NewDefinition(ctx, "myorg://")`.

### Placetype concordances

A concordance maps a placetype to another classification without adding a parent edge. For example, a custom specification can describe an airport as a WOF campus:

```json
{
  "1175747225": {
    "id": 1175747225,
    "name": "airport",
    "role": "common",
    "parent": [102312317, 404221409, 102312313, 102312311],
    "concordances": {"wof:placetype": "campus"}
  }
}
```

After merging this specification with the core specification, `building` accepts `campus` as a parent but has no literal `airport` ancestor. A validator can opt into the mapping:

```go
literal := spec.IsAncestor(building, airport) // false
mapped := spec.IsAncestorWithConcordances(building, airport, "wof:placetype") // true
```

The second check tries literal ancestry first, then substitutes the mapped parent, the mapped child, or both. It follows only one mapping per endpoint, in the requested namespace. Missing or unresolved mappings do not match. Ordinary ancestry queries and graph traversal remain unchanged.

Use `spec.GetConcordance(airport, "wof:placetype")` to read the declared string and presence flag without resolving it. Use `spec.GetConcordantPlacetype(airport, "wof:placetype")` to resolve the string as a name in the combined specification and report missing or unknown targets. For stricter institutional rules, resolve only the endpoint you want to substitute and call `IsAncestor` directly.

### Records with custom placetypes

On GeoJSON records themselves:

* Set `"wof:placetype": "custom"` when the record uses a non-core placetype.
* Store the custom placetype name(s) in `"wof:placetype_alt"` (or your domain property, such as `sfomuseum:placetype`).
* `export/properties.EnsureHierarchy` automatically adds `{alt}_id` keys to `wof:hierarchy` when `wof:placetype` is `"custom"`.
* In spatial servers (`wof-spatial-http-server`, `wof-spatial-grpc-server`), pass `-custom-placetypes` with your JSON specification or `-enable-custom-placetypes` to allow non-core names.

---

## Related tools and docs

* [Concepts](CONCEPTS.md) — overview of WOF records, IDs, URIs, and hierarchies.
* [Spatial](SPATIAL.md) — how `spatial/hierarchy` uses placetype definitions and `SkipPlacetypeFilter` for custom placetypes.
* [`wof placetypes`](../wof/placetypes/README.md) — CLI queries over the placetype graph.
* [`wof-placetypes-compile-spec`](../cmd/wof-placetypes-compile-spec/README.md) and [`wof-placetypes-render-spec`](../cmd/wof-placetypes-render-spec/README.md) — compiling and graphing specifications.
* [`placetypes/wasm`](../wasm/placetypes/) — WebAssembly bindings for JavaScript and WASI hosts.
