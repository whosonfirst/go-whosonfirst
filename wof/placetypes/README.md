# placetypes

Query Who's On First placetypes and the relationships between them.

```
$> ./bin/wof placetypes -h
Usage: wof placetypes [CMD] [OPTIONS]
Valid commands are: ancestors, children, descendants, is-valid, list
```

The `ancestors`, `children` and `descendants` commands print one placetype name per line. When more than one placetype is passed the results are printed one after the other.

The `-role` flag may be repeated. Valid roles are `common`, `optional`, `common_optional` and `custom`.

## list

Lists known placetypes.

```
$> ./bin/wof placetypes list
```

## ancestors

Lists ancestor placetypes. Ancestors with any role are listed unless one or more `-role` flags are passed.

```
$> ./bin/wof placetypes ancestors -role common -role optional locality
```

## children

Lists immediate child placetypes. Children with any role are listed unless one or more `-role` flags are passed.

```
$> ./bin/wof placetypes children -role common country
```

## descendants

Lists descendant placetypes. Descendants with any role are listed unless one or more `-role` flags are passed.

```
$> ./bin/wof placetypes descendants locality
```

## is-valid

Prints each name, followed by a tab and `true` or `false` depending on whether it is a known placetype.

```
$> ./bin/wof placetypes is-valid locality village
```
