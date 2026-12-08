# offer-lifecycle Specification

## Purpose

Defines what makes an offer the same offer across scans, and how its listing state and description history are maintained.

## Requirements

### Requirement: Offer identity comes from the source

An offer SHALL be identified by the pair `(source, external_uid)`. When a source supplies no uid, the pair `(source, url)` SHALL be used. Title, company name and location are attributes and MUST NOT participate in identity.

#### Scenario: Posting seen again on the same source

- **WHEN** a scan sees the same uid it saw on an earlier scan
- **THEN** it updates the existing offer and creates no new row

#### Scenario: Title edited under the same uid

- **WHEN** a scan sees the same uid with a different title
- **THEN** the existing offer's title is updated and no offer is created or marked disappeared

#### Scenario: Two postings share a title

- **WHEN** one source lists two postings with the same company and title but different uids
- **THEN** two offers exist

#### Scenario: Source supplies no uid

- **WHEN** a source reports an item without a uid
- **THEN** identity falls back to `(source, url)`

### Requirement: Listing state is active or disappeared

An offer SHALL have exactly one of two listing states: `active` or
`disappeared`. A description change MUST NOT introduce a third state. A scan
observation SHALL count for disappearance only when it returned at least one
item and, for a source with four or more known active offers, returned at
least half of them. An observation below that threshold SHALL be recorded as
a scan error and MUST leave every listing state unchanged.

#### Scenario: Posting no longer listed

- **WHEN** a successful scan of a source no longer lists an offer, and no other successfully scanned source lists it
- **THEN** the offer becomes `disappeared`

#### Scenario: Posting listed again

- **WHEN** a later scan lists a `disappeared` offer
- **THEN** the offer becomes `active`

#### Scenario: Description edited by the employer

- **WHEN** a scan sees the same uid with a different description
- **THEN** the offer keeps its listing state and a new snapshot is recorded

#### Scenario: Empty result is not a disappearance

- **WHEN** a source that has active offers returns zero items
- **THEN** the scan is recorded as an error and every offer of that source keeps its listing state

#### Scenario: Suspicious drop is not a disappearance

- **WHEN** a source with at least four known active offers returns fewer than half of them
- **THEN** the scan is recorded as an error and every offer of that source keeps its listing state

#### Scenario: Small source may shrink without tripping the ratio guard

- **WHEN** a source with two known active offers returns one item
- **THEN** the missing offer follows the normal disappearance rules

#### Scenario: First scan of a source is never a drop

- **WHEN** a source with no active offers returns a partial list
- **THEN** the scan is applied normally and the ratio guard does not apply

### Requirement: Description history is kept

Every distinct description observed for an offer SHALL be retained as a snapshot with its capture time and origin. The system MUST NOT delete or coalesce snapshots automatically.

#### Scenario: Several revisions across scans

- **WHEN** an offer's description differs on three consecutive scans
- **THEN** three snapshots exist alongside the original one

### Requirement: Company display changes do not affect offers

Renaming a company, or the source reporting a different company name, MUST NOT create, duplicate or disappear offers.

#### Scenario: Board changes the reported company name

- **WHEN** a source starts reporting a different company name for postings it already listed
- **THEN** the existing offers keep their identity and listing state

### Requirement: Existing offers are re-attributed

When a source's adapter starts reporting an employer for offers already stored under another company, the system SHALL be able to move those offers to the employer without creating new offers, preserving their events, notes, snapshots and application state. The operation MUST be repeatable without further effect.

#### Scenario: Feed offers move to their employers

- **WHEN** re-attribution runs on a source whose offers were stored under the source's own name
- **THEN** each offer moves to the company the adapter now reports and keeps its history

#### Scenario: Re-attribution runs twice

- **WHEN** re-attribution runs a second time with the same source output
- **THEN** no offer changes

#### Scenario: Offer has no matching sighting

- **WHEN** a stored offer has no `(source, uid)` match in the new source output
- **THEN** it is left untouched

#### Scenario: Moving an offer empties a company

- **WHEN** re-attribution moves every offer away from a company
- **THEN** that company remains visible with no offers and is deleted only by the user

### Requirement: A manual import and a later scan share one offer

When a scan finds no `(source, uid)` or `(source, url)` match but the item's URL
is already linked to an offer by a source-less provenance row, the sighting
SHALL attach to that offer and add its source provenance. It MUST NOT create a
second offer. The existing offer's company and application state SHALL be kept.

#### Scenario: Scan adopts a manually imported URL

- **WHEN** a user imports `https://acme.example/jobs/1` and a later scan reports the same URL
- **THEN** the scan updates that offer and adds its source provenance
- **AND** no second offer is created

#### Scenario: Manual offer state is preserved

- **WHEN** the manually imported offer is in the applied state
- **THEN** the scan leaves it applied

#### Scenario: Manual offer company is preserved

- **WHEN** the manual import resolved a company and the scan reports a different name
- **THEN** the offer keeps its company

#### Scenario: Manual import still attaches to a scanned offer

- **WHEN** the scan saw the URL first and the user imports it afterwards
- **THEN** the import updates the scanned offer and creates no duplicate

#### Scenario: A different URL is still a new offer

- **WHEN** a scan reports a URL that no manual import has linked
- **THEN** normal identity rules apply and a new offer may be created

### Requirement: An explicit merge collapses duplicate provenance safely

When an offer is merged into another, the merge SHALL move every provenance,
event, note, snapshot and attachment row and SHALL collapse a provenance URL
that exists on both offers. It MUST work in either merge direction and MUST NOT
fail because of the provenance uniqueness rule.

#### Scenario: Merge into the manual import

- **WHEN** a scanned offer is merged into a manually imported offer that already has the same URL
- **THEN** the kept offer has one provenance row for that URL
- **AND** the merge succeeds

#### Scenario: Merge into the scanned offer

- **WHEN** the manual import is merged into the scanned offer with the same URL
- **THEN** the merge succeeds and keeps one provenance row

#### Scenario: Every child row moves

- **WHEN** the absorbed offer has events, notes, snapshots, attachments and provenance
- **THEN** all of them belong to the kept offer after the merge

#### Scenario: Failed merge changes nothing

- **WHEN** the merge transaction fails
- **THEN** both offers and every child row are unchanged

### Requirement: Possible duplicates are suggested, never merged automatically

The system SHALL suggest another offer as a possible duplicate when it belongs
to the same company and has the same normalized title, excluding the offer
itself. A suggestion SHALL be advisory: it MUST NOT change either offer, and a
merge SHALL still require explicit confirmation. Sources attached to each
candidate SHALL be visible so the user can judge.

#### Scenario: Same title across sources is suggested

- **WHEN** two offers share a company and normalized title but have different provenance
- **THEN** each offer lists the other as a possible duplicate

#### Scenario: Different titles are not suggested

- **WHEN** two offers share a company but their normalized titles differ
- **THEN** neither is suggested

#### Scenario: Suggestion does not change data

- **WHEN** a possible duplicate is shown
- **THEN** neither offer's state, company or provenance changes

#### Scenario: Merge remains explicit

- **WHEN** the user acts on a suggestion
- **THEN** the existing merge confirmation is still required

### Requirement: Offers can be hidden by the user

An offer SHALL carry an optional hidden time independent of its listing state
and application state. Hiding or unhiding an offer SHALL NOT create an event,
change its application state or delete data. Scans SHALL NOT change the hidden
time.

#### Scenario: Hiding an offer

- **WHEN** the user hides an offer
- **THEN** its hidden time is recorded and its other fields are unchanged

#### Scenario: Hiding is not a state change

- **WHEN** an applied offer is hidden
- **THEN** it remains applied and gains no timeline event

#### Scenario: A scan keeps the hide

- **WHEN** a scan sees a hidden offer again
- **THEN** the offer stays hidden

#### Scenario: Undo restores visibility

- **WHEN** the user undoes a hide
- **THEN** the hidden time is cleared

### Requirement: Hidden offers are excluded from the offers list by default

The offers list SHALL exclude hidden offers unless the request asks to include
them or to show only them. The total in the response SHALL reflect the applied
filter. Other views MUST NOT be required to change.

#### Scenario: Default list omits hidden offers

- **WHEN** the offers list is requested without a hidden parameter
- **THEN** hidden offers are absent and the total excludes them

#### Scenario: Hidden offers can be reviewed

- **WHEN** the list requests hidden offers
- **THEN** only hidden offers are returned

#### Scenario: Included offers appear

- **WHEN** the list asks to include hidden offers
- **THEN** hidden and visible offers are returned together

### Requirement: Merge and split preserve visibility intent

Merging two offers SHALL keep the result hidden only when both offers were
hidden. Splitting SHALL give the new offer the original's hidden time.

#### Scenario: One visible offer keeps the merge visible

- **WHEN** a hidden offer is merged into a visible offer
- **THEN** the kept offer is visible

#### Scenario: Both hidden stay hidden

- **WHEN** two hidden offers are merged
- **THEN** the kept offer remains hidden

#### Scenario: Split keeps the hide

- **WHEN** provenance is split from a hidden offer
- **THEN** the new offer is hidden as well

### Requirement: Offer search matches titles by substring

The `q` search SHALL match offer text by case-insensitive substring. It SHALL
match the title by default and the description only when the request explicitly
asks to include descriptions. Whitespace-separated terms SHALL all match (AND).
Title terms SHALL fold case and diacritics; punctuation-bearing terms SHALL
match literally. An empty query SHALL apply no text filter. Company filtering
SHALL remain a separate parameter.

#### Scenario: A description mention does not match

- **WHEN** an offer titled "Enterprise Account Executive" mentions DevOps only in its description
- **THEN** searching "devops" does not return it by default

#### Scenario: Title match is returned

- **WHEN** an offer titled "DevOps Engineer" matches "devops"
- **THEN** the default search returns it

#### Scenario: Substring inside a title word is returned

- **WHEN** an offer is titled "Sales Engineer" and the query is "ale"
- **THEN** the default search returns it

#### Scenario: Diacritics are folded in titles

- **WHEN** an offer is titled "Ingénieur Plateforme" and the query is "ingenieur"
- **THEN** the default search returns it

#### Scenario: Punctuation is matched literally

- **WHEN** an offer is titled "C++ Developer" and the query is "c++"
- **THEN** the default search returns it

#### Scenario: Every term must match

- **WHEN** an offer is titled "Senior Platform Engineer" and the query is "platform sales"
- **THEN** the default search does not return it

#### Scenario: Term order does not matter

- **WHEN** an offer is titled "Senior Platform Engineer" and the query is "engineer senior"
- **THEN** the default search returns it

#### Scenario: Descriptions are opt-in

- **WHEN** the request enables description search
- **THEN** an offer whose description matches is returned

#### Scenario: Description substring is matched

- **WHEN** description search is enabled and the description contains "Kubernetes"
- **THEN** the query "uber" returns the offer

#### Scenario: Empty query applies no text filter

- **WHEN** the query is empty or whitespace only
- **THEN** every offer allowed by the other filters is returned

### Requirement: Possible duplicate suggestions can be dismissed locally

The offer page SHALL let the user dismiss one possible-duplicate suggestion or
all of them for the current offer. A dismissed candidate MUST NOT appear again
on that offer in the same browser profile. Dismissal SHALL be advisory and MUST
NOT change either offer's state, company, provenance, timestamps or any other
stored data.

#### Scenario: Dismiss one candidate

- **WHEN** the user dismisses one possible duplicate
- **THEN** that candidate disappears from the offer's suggestion list

#### Scenario: Dismiss all candidates

- **WHEN** the user dismisses all possible duplicates
- **THEN** the suggestion list is empty and the panel remains available

#### Scenario: Dismissal survives a reload

- **WHEN** the user reloads the same offer after dismissing a candidate
- **THEN** the dismissed candidate is still absent

#### Scenario: Dismissal changes no data

- **WHEN** a candidate is dismissed
- **THEN** neither offer's state, company, provenance, timestamps or child rows change

#### Scenario: Dismissal is scoped to the current offer

- **WHEN** a candidate is dismissed on one offer
- **THEN** the other offer's own suggestion list is unaffected

#### Scenario: Dismissal does not merge or split

- **WHEN** the user dismisses a suggestion
- **THEN** no merge or split is started and the confirmation flow is unchanged
