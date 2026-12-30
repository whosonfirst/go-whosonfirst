# Relationships in Who's On First

_Note: This document was originally written by machines. It has been reviewed and approved by humans._

[Who's On First](https://whosonfirst.org/what/) (WOF) is a gazetteer. It gives us a way to refer to a place even if we disagree about its boundaries, what to call it or whether it still exists. A place does not have to appear on today's map to be worth identifying. Someone may need to describe where a photograph was taken a hundred years ago.

Every WOF record has a permanent, unique numeric identifier. The number itself tells us nothing about the place's type, location, importance or age. To find out what a place is part of, what came before it or which other records refer to it, we need to read the records and follow their relationships.

At rest, those records are plain-text GeoJSON files. The directory path derived from an ID tells us where to find a file, not where the place belongs geographically. Taken together, the relationships declared in the files describe a graph. A tree is one useful view of part of that graph, for example when browsing a building's layout at a particular time. Neither a graph database nor a single preferred tree is required to publish the data.

Consider two questions about a museum:

* Which exhibitions were in this gallery in July 2024?
* How many exhibitions did the museum present in 2024?

Counting WOF records can give the wrong answer to the second question even when every record is correct. One exhibition can occupy several galleries at once. It can also outlast several changes to the building that houses it. Those are two different reasons for finding more than one relationship between an exhibition and a gallery.

This document describes how to read those relationships. It draws on the [WOF hierarchy documentation](https://whosonfirst.org/docs/hierarchies/) and [SFO Museum's public data repositories](https://github.com/sfomuseum-data). The museum examples illustrate choices made by one publisher, not requirements for other WOF datasets. Examples omit unrelated properties and reflect the records at the time of writing.

## What stays the same when a place changes?

A permanent identifier is a promise that a reference will continue to identify the same record. It is not a promise that the contents of the file will never change. An editor can correct a spelling or add a geometry without issuing a new ID. A record can have several geometries, several hierarchies or both. Counting files, geometries or hierarchies is not a reliable way to count places.

Sometimes changing a property in place would change the meaning of someone else's existing reference. The [WOF account of BoCoCa](https://whosonfirst.org/docs/hierarchies/#superseding) describes just such a decision. BoCoCa is a name derived from three Brooklyn neighbourhoods: Boerum Hill, Cobble Hill and Carroll Gardens. WOF initially described it as a neighbourhood. When editors decided to describe it as a macrohood encompassing the three neighbourhoods, they issued a new ID rather than silently changing the placetype attached to the old one.

| WOF ID | Placetype | Relationship |
| --- | --- | --- |
| `85892915` | `neighbourhood` | `wof:superseded_by: [102147495]` |
| `102147495` | `macrohood` | `wof:supersedes: [85892915]` |

An application that stored `85892915` can still retrieve the neighbourhood record it referred to. A search service might follow the link and prefer the macrohood. A researcher studying how neighbourhoods have been classified might want both. Supersession preserves the earlier reference; it does not delete the record or redirect every use of its ID.

Nothing in those two links establishes that Brooklyn physically changed on the day the new record was created. They document a change in how a place was understood and described. Deciding whether a change merits a new identity or an update to an existing record is an editorial decision. The links let other people see the result of that decision.

### When does a change warrant a new ID?

A useful question for an editor is: **If we update this record in place, what will someone who saved its ID yesterday be unable to say tomorrow?**

Correcting a misspelling and recording a renaming can both involve editing `wof:name`. In the first case the old spelling may simply have been wrong. In the second it may be exactly the right name for a particular period. The difference matters even if the boundary never moved.

[Who's On First Life Cycle Documentation](https://whosonfirst.org/blog/2016/10/06/wof-lifecycle-documentation/) illustrates this with a city that was called St. Petersburg, later Leningrad, and then St. Petersburg again. A list of names would help someone find the city. It would not distinguish the first period called St. Petersburg from the later one. Reusing the first ID when the name returned would make those periods indistinguishable to anyone who had only the ID.

The 2016 account describes four parts of the editorial process:

| Term | Decision |
| --- | --- |
| Create | The feature is not yet represented. Give it an ID. |
| Alter | Something about an existing feature needs to change. Decide whether the existing ID still describes it adequately. |
| End of life | The feature is no longer current. Preserve the record even if nothing succeeds it. |
| Renew | Preserve the earlier record and issue a new ID for a distinct incarnation. Link the records in both directions. |

Renewal can be the outcome of considering an alteration. These are not four stages every place must pass through. Nor is every edit a new incarnation. An editor can correct a date on a historical record long after the period it describes has ended.

In this document a **phase shift** is a change significant enough that a publisher wants to be able to refer separately to the circumstances before and after it. What counts as significant depends on what the publisher is trying to preserve. A shift can involve the place itself, its classification or its relationship to other places. There is no single property whose change establishes that a phase shift occurred.

## A tree answers a particular question

Suppose we start at an airport and ask what it contains. For one period in the airport's history we might draw the following tree:

```text
Airport
    Terminal complex
        Terminal
            Concourse
                Gallery A
                    Exhibition
                Gallery B
```

The tree is convenient for browsing. Starting at the exhibition and walking up the tree tells us how to get back to the airport. Starting at the airport and walking down tells us which exhibitions to include in a list for that terminal.

Now suppose the same exhibition also occupies Gallery B. We could draw the exhibition twice, once under each gallery. That is useful in a directory, but counting the leaves of the tree would count the exhibition twice. Alternatively, we could put it under just one gallery. A visitor browsing the other gallery would never find it.

In a graph we can draw the exhibition once and show both relationships:

```text
              Concourse
              /       \
       Gallery A     Gallery B
              \       /
              Exhibition
```

The diagram describes where the exhibition is installed. It does not imply that the exhibition record contains two `wof:parent_id` values. That property holds a single integer. To understand what the graph represents we need to know **which property supplied each relationship**.

## Reading the properties

| Property | Question it helps answer |
| --- | --- |
| `wof:id` | Which WOF feature does this document describe? |
| `wof:parent_id` | Which immediate parent does the record designate, or what special value does it use instead? |
| `wof:hierarchy` | Which places occur together in each recorded geographic context, and in which roles? |
| `wof:belongsto` | Which IDs does this record list as places it belongs to, without grouping them by hierarchy? |
| `wof:supersedes` | Which earlier records does this record say it replaces? |
| `wof:superseded_by` | Which records does this record say replace it? |
| `wof:breaches` | Which other features of the same placetype have been identified as intersecting this one? |
| `wof:controlled` | Which properties has an editor explicitly identified for control over automated updates? |

The direction matters. If A declares B as its parent, we can build a list of B's children by finding all the records that make that declaration. The list is something we calculate from the records we have. It is not a statement by B that these are all its children.

### Parent IDs

A parent ID that identifies a feature gives us a direct link to look up. A missing `wof:parent_id`, a special negative value and an ID for a record we have not loaded are three different situations. Preserve the distinction when reading a record.

In particular, do not use zero as a substitute for a missing property. [Earth][0] has WOF ID `0`. The record for [Null Island][1] (`1`) uses `0` as its parent ID.

The `go-whosonfirst` feature constants distinguish the following special values:

| Value | Constant | Meaning |
| --- | --- | --- |
| `-1` | `UNKNOWN` | The parent is unknown. |
| `-2` | `ITS_COMPLICATED` | A single parent would not adequately describe a geopolitical relationship. |
| `-3` | `MULTIPLE_NEIGHBOURHOODS` | The feature belongs to multiple neighbourhoods. |
| `-4` | `MULTIPLE_COUNTIES` | The feature belongs to multiple counties. The older name `MULTIPLE_PARENTS` is retained for compatibility. |

These are not IDs of features to fetch. Nor does a negative value establish that there is no geographic information about the record. Inspect its hierarchies. A dataset may also have used an older convention for a special value. The value alone does not tell us which galleries an exhibition occupies.

### Hierarchies

WOF uses a shared set of placetypes and a common baseline hierarchy. This gives applications a familiar way to ask about a country or region without requiring every place to have exactly the same set of ancestors. Publishers can supplement the [common properties](https://whosonfirst.org/docs/properties/) with their own. For example, an application can read an `enclosure_id` without knowing that a museum uses that enclosure as a gallery.

`wof:hierarchy` is an array of maps. Each map associates roles such as `country_id`, `county_id` and `locality_id` with identifiers. A hierarchy can include the feature itself. The keys of a map are not an ordered route from child to parent.

Why repeat the shared ancestors in each map? Two contexts might differ only in the county. Storing the country and region twice takes more space, but a reader can inspect either context on its own without fetching other files or working out which values to combine. That matters when a record travels independently of the rest of the gazetteer.

For example, [San Francisco International Airport][sfo-architecture] (`102527513`) has a designated parent and two hierarchies:

```json
{
  "wof:parent_id": 85922583,
  "wof:hierarchy": [
    {
      "campus_id": 102527513,
      "continent_id": 102191575,
      "country_id": 85633793,
      "county_id": 102087579,
      "locality_id": 85922583,
      "postalcode_id": 554784711,
      "region_id": 85688637
    },
    {
      "campus_id": 102527513,
      "continent_id": 102191575,
      "country_id": 85633793,
      "county_id": 102085387,
      "region_id": 85688637
    }
  ],
  "wof:controlled": ["wof:hierarchy", "wof:parent_id"]
}
```

The designated parent, the [locality of San Francisco][85922583], occurs in the first hierarchy but not the second. Both hierarchies identify the airport as the campus and share [California][85688637], the [United States][85633793] and [North America][102191575]. They identify different counties: [San Francisco][102087579] and [San Mateo][102085387]. Only one lists a locality and a postal code.

Following `wof:parent_id` repeatedly would give us one path. It would not recover the other county. Conversely, knowing the two hierarchies would not by itself tell us which locality the editor designated as the immediate parent.

This is why a check requiring the parent to appear in **every** hierarchy would report a discrepancy here. Rebuilding both hierarchies from the designated parent would risk losing information that the editor explicitly controlled.

### A designated parent does not settle a dispute

Multiple hierarchies can also describe competing accounts of the same place. The [WOF discussion of parent IDs and “custody”](https://whosonfirst.org/docs/hierarchies/#parent-ids-and-custody) gives an example in which two hierarchies identify different countries while the parent ID records a single assessment of authority on the ground. Reading only the parent loses the fact that the relationship is disputed. Reading both hierarchies as two simultaneous administrations would make a different, equally unwarranted claim.

Nor does every geographic disagreement involve a parent. `wof:breaches` can signal that the boundaries of two places of the same placetype intersect. An overlap might prompt an editor to correct a boundary, or it might reflect two widely used accounts of where adjoining neighbourhoods begin and end. The relationship is useful in either case. It signals something to examine, not which boundary to redraw.

### Membership without a path

The same airport record lists these IDs:

```json
{
  "wof:belongsto": [
    85688637, 102191575, 85633793, 85922583,
    102087579, 554784711, 102085387
  ]
}
```

This is useful for finding the airport by either county ID. It does not tell us which county appeared alongside [postal code 94128][554784711] (`554784711`). To answer that question, look for both IDs **in the same hierarchy**. Testing whether the record contains each ID somewhere would associate the postal code with both counties.

The distinction applies equally to a database index. An index of `(member ID, feature ID)` pairs can answer membership questions. To answer questions about which places occur together, retain the original hierarchy entries or a way to retrieve them. Do not assume that a flat list can be expanded back into the original maps.

## Several locations at the same time

The record for [*The AIDS Memorial Quilt*][1947939403] (`1947939403`) has `wof:parent_id` set to `-4`. It has four hierarchies. Looking at just two keys from each makes the reason for the four entries apparent:

| `enclosure_id` | `county_id` |
| --- | --- |
| [1947304213] | [102087579] |
| [1947304213] | [102085387] |
| [1947304211] | [102087579] |
| [1947304211] | [102085387] |

The museum uses the WOF placetype `enclosure` for a gallery. In this record there are two galleries, each represented in two county contexts. There are four hierarchy entries, two gallery IDs and one exhibition record. Counting each gives a valid answer to a different question.

An application looking for exhibitions in gallery `1947304213` could search the `enclosure_id` values and return this record once. An index of direct parent IDs alone would miss it. Treating every ID in the four hierarchies as an immediate parent would go too far: the country and the airport are not galleries.

The example also illustrates why it is important to preserve the combinations actually recorded. All four combinations happen to occur here. If another exhibition occupied two galleries in different counties, independently collecting the gallery IDs and county IDs and combining them in every possible way could invent two locations.

## A child's hierarchy is not a copy of its parent's

Consider a station and a waypoint at that station. These are excerpts from their first hierarchies:

| Record | `wof:id` | `arcade_id` | `venue_id` |
| --- | --- | --- | --- |
| Rental Car Center AirTrain Station | [1729791943] | 1729791943 | 1729791943 |
| AirTrain Rental Car Center Blue Line (Outbound) | [1796889559] | 1729791943 | 1796889559 |

The waypoint's `wof:parent_id` is `1729791943`. Its `arcade_id` also identifies the station. Its `venue_id` identifies the waypoint itself.

Suppose a program checks that every key in the parent's hierarchy is present with the same value in the child's hierarchy. It reports a difference for `venue_id`. If it then copies the parent's value into the child, the check passes. The waypoint has lost the entry that identified itself.

Comparing all the hierarchies rather than just the first would not fix this mistake. The problem is the assumption about what the key means. A map has room for only one value under `venue_id`, and the two records use that key for different features.

When comparing hierarchies, distinguish a missing key, a different ancestor, a key identifying the child itself and a context with no matching counterpart. Match entries by their contents rather than assuming that entry zero in one record corresponds to entry zero in another. A difference is worth describing before deciding whether it warrants a change.

## When a change to one place affects another

Suppose an address stays the same while the administrative district containing it changes. The address has not moved, but an answer to “Which district was this address in?” now needs a date. Looking up today's district for a historical photograph can give a precise answer to the wrong question.

The [2016 life cycle example](https://whosonfirst.org/blog/2016/10/06/wof-lifecycle-documentation/) shows what happened to the hierarchy of Sunset Reservoir when San Francisco's Sunset District was reclassified from a neighbourhood to a macrohood:

| Hierarchy key | Before | After |
| --- | --- | --- |
| `macrohood_id` | Not listed | 907212605 |
| `neighbourhood_id` | 85887463 | 85865975 |
| `venue_id` | 588405947 | 588405947 |

The example shows a new role and a different neighbourhood, but the same reservoir ID in both excerpts. To find records affected by the change, it is not enough to look for features whose own names or geometries changed. Look for references to the earlier district as well. Whether to issue new IDs for those descendants is a separate decision from identifying which relationships changed.

### How much of the surrounding context should an ID preserve?

[Mapping Space, Time, and the Collection at SFO Museum](https://mw19.mwconf.org/paper/mapping-space-time-and-the-collection-at-sfo-museum/) describes a deliberate choice about the extent of a phase shift. The museum distinguishes the airport campus from the **terminal complex**, the set of buildings a passenger generally experiences as the airport. Opening or closing a terminal or boarding area can change that experience. The museum records a new terminal complex and new instances of its descendants, not a new airport campus for every such change.

The paper describes five records for the terminal now called Terminal 3, despite no significant passenger-facing change in the terminal itself during that interval. The changes were elsewhere in the complex. The five IDs let a photograph refer both to the terminal and, through its hierarchy, to the arrangement of the airport at the time.

| Approximate period | Name in the record | WOF ID |
| --- | --- | --- |
| 1981–1983 | North Terminal | [1159396129] |
| 1983–1988 | North Terminal | [1159554819] |
| 1988–2000 | North Terminal | [1159554821] |
| 2000–2006 | Terminal 3 | [1159396123] |
| 2006–2011 | Terminal 3 | [1159396167] |

That choice makes two queries possible:

* **Show photographs associated with the terminal now called Terminal 3.** Identify the relevant terminal records across periods and combine the photographs associated with them.
* **Show photographs associated with Terminal 3 as it existed from 1988 to 2000.** Select [the North Terminal record for that period][1159554821]. Searching only for records named Terminal 3 would miss it.

The cost is more records to create, link and maintain. The benefit is that a cataloguer can attach a photograph to a specific period while the evidence is available. A later application can combine those periods. If the cataloguer recorded only “Terminal 3” and the photograph is undated, a later application may have no way to separate them again.

This is not a recommendation to renew every descendant of every place when an ancestor changes. A gazetteer that needs only the present district for an address might reasonably update its hierarchy. A collection that needs the historical district must preserve the earlier association somewhere. The question is whether a reference to the descendant's ID alone needs to distinguish the two periods.

## One event across several periods

One record can describe several geographic contexts at once. Conversely, several records can describe one event over time. BoCoCa illustrates a change of placetype. In the following example the placetype stays the same, but the place containing the event changes its WOF identity.

An exhibition that continues through an architectural phase shift now needs to refer to the gallery in the new arrangement. This can happen even when none of the objects on display has moved.

Why issue a new exhibition record instead of changing its parent? Replacing the parent on the only record would make a query about the old arrangement return the new gallery. Listing both galleries without a time distinction would suggest that the exhibition occupied both at once. Separate records preserve which relationship applied when.

### Three records, one exhibition

*Everyday Elegance in Chinese Ceramics* has the museum exhibition identifier `2102`. Each of the following WOF records carries that identifier, a start date of `2024-01-20` and an end date of `2026-01-11` in the museum's `sfomuseum:date_start` and `sfomuseum:date_end` properties.

| Exhibition `wof:id` | Gallery `wof:parent_id` | Complex `building_id` | `edtf:inception` | `edtf:cessation` |
| --- | --- | --- | --- | --- |
| [1897149851] | [1763588551] | [1763588121] | 2024-01-20 | 2024-06-17 |
| [1914632805] | [1914601151] | [1914600839] | 2024-06-17 | 2024-11-05 |
| [1947305569] | [1947304221] | [1947304067] | 2024-11-05 | .. |

Read down a column in the diagram to see the architectural context. Read across the bottom row to follow the exhibition records through `wof:superseded_by`.

```text
                  January 2024       June 2024       November 2024

Complex            1763588121       1914600839        1947304067
                        |                |                 |
Gallery            1763588551       1914601151        1947304221
                        |                |                 |
Exhibition         1897149851 ----> 1914632805 ----> 1947305569

Museum ID              2102             2102              2102
```

The exhibition spans two phase shifts and three architectural periods. Under a policy of issuing one record per period, an exhibition already open when the first shift occurs and continuing across *n* shifts has *n + 1* records. This is a consequence of the publisher's recording practice, not a rule for counting WOF features. A publisher might instead record a move, a closure or a correction independently of a phase shift.

Each of the three exhibition records also has two hierarchies. Flattening the records into one row per hierarchy would produce six rows. There were not six exhibitions, three openings or necessarily even one physical move.

### Which date and which ID?

| Question | How to answer it in this example |
| --- | --- |
| Which gallery was associated with the exhibition on July 1, 2024? | Select the incarnation covering that date, `1914632805`, and read its parent, `1914601151`. |
| Which exhibitions were presented in 2024? | Use the museum's exhibition dates to select events overlapping the year. Count distinct museum exhibition IDs, including `2102` once. |
| What was the history of this exhibition's architectural associations? | Gather the records for `2102`, follow their supersession links and inspect each period's gallery and hierarchies. |
| Was the exhibition still on display in February 2026? | The recorded exhibition end date is in January. The open `edtf:cessation` on the last incarnation is not evidence that the exhibition continued. |

The dates on either side of each phase shift coincide. An inclusive date comparison for `2024-06-17` can return two candidates. A publisher might specify that the incoming record takes effect on that date. Without such a convention, return the ambiguity rather than silently choosing the first match. With an approximate date or one known only to the year, the data may not establish which side of a boundary an event falls on.

### Knowing what came next without knowing exactly when

The exhibition example has day-level dates. What if several well-documented events could reasonably mark the transition? That is a different problem from knowing the day but not which record to include on it.

[Tackling Space and Time in Who's On First](https://whosonfirst.org/blog/2017/06/29/tackling-space-and-time-in-whosonfirst/) uses Croatia's independence referendum and declaration of independence as an example. The dates of the events are known. The editorial question is which event to use for inception. The article illustrates the choice with this Extended Date/Time Format (EDTF) expression:

```json
{
  "edtf:inception": "1991-05~/1991-06~"
}
```

The interval qualifies **inception**. It does not say that the country existed only from May to June. A query about a photograph from that interval may have to return more than one possible context. Choosing the first day of May as an exact transition would introduce precision the record did not claim.

The article also shows why “follow the successor” can be an incomplete instruction. In its account of Yugoslavia, [record `1126113567`][1126113567] lists three successors, including [Slovenia][85633779] and [Croatia][85633229]:

```text
             +--> 1108955787  Yugoslavia in the next period
1126113567 --+-->   85633779  Slovenia
             +-->   85633229  Croatia
```

Following only the record still named Yugoslavia would omit two of the changes that distinguish this period from the previous one. Conversely, following every successor and treating them all as later names for one country would conflate distinct places. For a photograph, we may need to know where within the earlier territory it was taken as well as when.

The links tell us which records to investigate. The dates tell us when each might apply. Neither, by itself, tells us which successor supplies the context for a particular object or event.

### Dates on a record

It helps to separate questions that a directory of current places might treat alike:

| Question | Evidence to consult |
| --- | --- |
| When did this incarnation begin or cease? | `edtf:inception` and `edtf:cessation`, with attention to precision and open or unknown dates. |
| When did an editor determine that this record was invalid? | `edtf:deprecated`. This is different from recording that a place once existed and later closed. |
| Which records supersede this one, and when? | `wof:superseded_by` identifies successors. `edtf:superseded`, when supplied, dates the supersession. A place can cease without a successor, and a successor need not imply a physical closure. |
| Is the record marked current? | `mz:is_current`. This alone cannot answer a question about a past date. |
| When was the document last edited? | `wof:lastmodified`. An editor today can correct a boundary that applied a century ago. |

None of these substitutes for the dates an exhibition was on display. A publisher can record the lifetime of an event separately from the lifetime of the place or the record used to describe it.

## Supersession is not necessarily a single chain

If B replaces A, a common pair of declarations is:

```text
A.wof:superseded_by = [B]
B.wof:supersedes    = [A]
```

Both describe the same direction of succession: A came before B. If a graph stores each property as a link in the direction it was written, following both kinds indiscriminately leads straight back to A. That is not a succession cycle. To test for cycles, follow one chronological direction. To test agreement, compare the two declarations.

Keep the declarations independently. If only A names B, it may be convenient to list A when someone asks for B's predecessors. Label that answer as inferred from A. Inventing a declaration on B while loading the data would hide the discrepancy from anyone trying to investigate it.

Several predecessors or successors can be meaningful. A municipality can split, several places can merge, or an editor can replace an erroneous record. Here is an example from the records for *Harvey Milk Temporary Concession Walls*:

```text
1746382299 --------------------> 1863466805
     |                                ^
     +--------> 1863468913 -----------+
```

From [1746382299], one path leads directly to [1863466805]. The other passes through [1863468913], which is marked deprecated. A researcher investigating the editing history needs to see that branch. A public directory might omit it. The links alone do not establish that the physical installation split and later merged.

The example has one starting record and one ending record, yet there is more than one path between them. Counting starts and ends cannot prove that a history is a single chain. Conversely, a branch is not inherently an error. Decide whether a single chain is expected for the particular entity before enforcing one.

An external identifier and a supersession link also answer different questions. Grouping the exhibition records by the museum's identifier can reveal a record disconnected from the others. Following links alone would miss it. Conversely, a merger can connect records for entities with different identifiers. Neither a common name nor membership in a connected graph establishes that two records describe the same institutional entity.

## What can be established from a partial dataset?

WOF aims to accommodate all places rather than decide which ones are important enough to include in a particular application. A publisher building an airport directory, a historical atlas or a museum catalog can make a different selection from the same gazetteer. A graph built from that selection describes the records that were loaded. Its boundaries need not coincide with those of the places it describes.

For example, [SFO Museum's selection of WOF data](https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst) includes [Guam][85632163] (`85632163`). Its record refers to parent `136253057`. That parent was not present in the five repositories examined for these examples. We can report the ID, the property that refers to it and the fact that no document was found locally. We cannot conclude that the parent does not exist.

In the sample, 944 of the 1,604 principal records in that selection had positive parent IDs absent from the combined data. By contrast, all 963 waypoints had parents in the accompanying architecture repository. A missing parent in a later waypoint export might warrant investigation even if an external parent in a regional extract is routine.

This matters when walking a graph. A traversal that stops at an unloaded parent has reached the limit of the available evidence, not necessarily the root of a tree. A history with no locally available successor is not necessarily complete. An application can report the unresolved reference, consult another source or require a complete set of records for a particular operation.

### One identity, several documents

Combining repositories raises the opposite problem as well. What if a lookup finds two documents for an ID?

* The airport (`102527513`) occurs in both the [architecture repository][sfo-architecture] and the [museum's WOF selection][sfo-wof]. The copies examined agree on the parent, hierarchies and supersession links but differ in repository metadata and modification time. A count of airports should not count both copies.
* In the exhibition data, [`1863468163.geojson`][1863468163] has top-level `id` `1863468163` but declares `wof:id` `1763595023`. Another document named [`1763595023.geojson`][1763595023] declares that same `wof:id`. The two documents differ in their hierarchies and supersession links. Treating them as interchangeable copies would hide an identity conflict.

A map that keeps only the first or last document for each ID loses the distinction. Retain the source and path for each declaration until the copies have been compared. A newer timestamp alone does not establish which source is authoritative. Check filename conventions only when the source actually uses WOF filenames.

## Reading, checking and changing relationships

A useful way to keep these operations separate is to ask three questions in order:

1. **What does each document say?** Preserve the source, property, direction and, for hierarchies, the context in which an ID occurs. Keep unresolved references, conflicting copies and deprecated records available for inspection.
2. **What can we establish from those statements?** Build reverse indexes, follow paths, compare declarations and describe differences. Identify where an answer is incomplete or inferred. A spatial query can supply additional evidence, but a point inside a building does not tell us which historical incarnation an editor meant.
3. **What should change, if anything?** Apply the expectations of the dataset. Check for controlled properties and ambiguous identities. If two declarations disagree, adding the missing link and removing the existing one are different editorial decisions. The graph alone may not tell us which is right.

For the question “Which exhibitions were in this gallery in July 2024?”, these distinctions lead to a practical sequence: identify the gallery records for that period, look for both direct parent references and relevant gallery roles in hierarchies, check the exhibition and incarnation dates, then group the matches by exhibition identity. Keep the contributing WOF IDs so the answer can be explained.

The result might be a tree for browsing, a list of exhibitions for a catalog or a history of the building. A directory can omit a superseded record without making its ID obsolete for a historian. A map can choose one boundary without erasing the other accounts. The value of keeping the underlying relationships is that the next reader can ask a different question.

[sfo-architecture]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/102/527/513/102527513.geojson
[1159396129]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/115/939/612/9/1159396129.geojson
[1159554819]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/115/955/481/9/1159554819.geojson
[1159554821]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/115/955/482/1/1159554821.geojson
[1159396123]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/115/939/612/3/1159396123.geojson
[1159396167]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/115/939/616/7/1159396167.geojson
[1729791943]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/172/979/194/3/1729791943.geojson
[1763588121]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/176/358/812/1/1763588121.geojson
[1763588551]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/176/358/855/1/1763588551.geojson
[1914600839]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/191/460/083/9/1914600839.geojson
[1914601151]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/191/460/115/1/1914601151.geojson
[1947304067]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/194/730/406/7/1947304067.geojson
[1947304211]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/194/730/421/1/1947304211.geojson
[1947304213]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/194/730/421/3/1947304213.geojson
[1947304221]: https://github.com/sfomuseum-data/sfomuseum-data-architecture/blob/main/data/194/730/422/1/1947304221.geojson

[1746382299]: https://github.com/sfomuseum-data/sfomuseum-data-exhibition/blob/main/data/174/638/229/9/1746382299.geojson
[1763595023]: https://github.com/sfomuseum-data/sfomuseum-data-exhibition/blob/main/data/176/359/502/3/1763595023.geojson
[1863466805]: https://github.com/sfomuseum-data/sfomuseum-data-exhibition/blob/main/data/186/346/680/5/1863466805.geojson
[1863468163]: https://github.com/sfomuseum-data/sfomuseum-data-exhibition/blob/main/data/186/346/816/3/1863468163.geojson
[1863468913]: https://github.com/sfomuseum-data/sfomuseum-data-exhibition/blob/main/data/186/346/891/3/1863468913.geojson
[1897149851]: https://github.com/sfomuseum-data/sfomuseum-data-exhibition/blob/main/data/189/714/985/1/1897149851.geojson
[1914632805]: https://github.com/sfomuseum-data/sfomuseum-data-exhibition/blob/main/data/191/463/280/5/1914632805.geojson
[1947305569]: https://github.com/sfomuseum-data/sfomuseum-data-exhibition/blob/main/data/194/730/556/9/1947305569.geojson
[1947939403]: https://github.com/sfomuseum-data/sfomuseum-data-exhibition/blob/main/data/194/793/940/3/1947939403.geojson

[1796889559]: https://github.com/sfomuseum-data/sfomuseum-data-wayfinding/blob/main/data/179/688/955/9/1796889559.geojson

[sfo-wof]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/102/527/513/102527513.geojson
[0]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/0/0.geojson
[1]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/1/1.geojson
[85632163]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/856/321/63/85632163.geojson
[85633229]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/856/332/29/85633229.geojson
[85633779]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/856/337/79/85633779.geojson
[85633793]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/856/337/93/85633793.geojson
[85688637]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/856/886/37/85688637.geojson
[85922583]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/859/225/83/85922583.geojson
[102085387]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/102/085/387/102085387.geojson
[102087579]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/102/087/579/102087579.geojson
[102191575]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/102/191/575/102191575.geojson
[554784711]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/554/784/711/554784711.geojson
[1126113567]: https://github.com/sfomuseum-data/sfomuseum-data-whosonfirst/blob/main/data/112/611/356/7/1126113567.geojson
