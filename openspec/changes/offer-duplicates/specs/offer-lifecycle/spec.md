# Spec Delta

## ADDED Requirements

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
