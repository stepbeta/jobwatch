# offer-contacts Specification

## Purpose
Stores the people attached to an offer — recruiter, hiring manager,
interviewers — with a role and a contact link, and keeps them with the
application when offers are merged.

## Requirements

### Requirement: Contacts belong to one offer

The system SHALL store zero or more contacts per offer. A contact SHALL have a
required name and optional role and link. Contacts SHALL be listed in creation
order. Deleting an offer SHALL delete its contacts.

#### Scenario: A contact is added to an offer

- **WHEN** the user adds a contact named "Marie" with role "Recruiter" to an offer
- **THEN** the offer detail returns that contact
- **AND** other offers do not see it

#### Scenario: Name is required

- **WHEN** a contact is submitted with an empty name
- **THEN** the request returns `400 validation_failed` and no contact is stored

#### Scenario: Contact survives an offer edit

- **WHEN** the offer's title or application state changes
- **THEN** its contacts are unchanged

#### Scenario: Contacts are scoped to the deleted offer

- **WHEN** an offer is removed by an explicit merge
- **THEN** no contact row points at the removed offer

### Requirement: Contact links use safe schemes

A contact link SHALL be accepted only when it is an absolute `http`, `https`,
`mailto` or `tel` URI. The system MUST NOT fetch or follow the link. A link with
another scheme SHALL be rejected with `400 validation_failed`.

#### Scenario: A recruiter profile link is accepted

- **WHEN** a contact link is `https://example.com/in/marie`
- **THEN** the contact is stored and returned as a link

#### Scenario: A script link is rejected

- **WHEN** a contact link is `javascript:alert(1)`
- **THEN** the request returns `400 validation_failed` and no contact is stored

#### Scenario: A mail link is accepted

- **WHEN** a contact link is `mailto:marie@example.com`
- **THEN** the contact is stored with that link

### Requirement: Contacts are available with the offer

The offer detail response SHALL include the offer's contacts, and the API SHALL
provide create, update and delete operations for a single contact under the
offer.

#### Scenario: Detail includes contacts

- **WHEN** the offer detail is requested
- **THEN** the response contains an ordered `contacts` array

#### Scenario: A contact is edited

- **WHEN** the role of an existing contact is changed
- **THEN** the offer detail returns the new role and the contact keeps its position

#### Scenario: A contact is deleted

- **WHEN** an existing contact is deleted
- **THEN** it no longer appears in the offer detail

#### Scenario: Unknown contact is rejected

- **WHEN** an update or delete names a contact that does not belong to the offer
- **THEN** the request returns `404 not_found`

### Requirement: Contacts follow an offer merge

When an offer is merged into another, its contacts SHALL move to the kept
offer in the same transaction. Contacts SHALL NOT be de-duplicated
automatically. A split SHALL leave contacts on the original offer.

#### Scenario: Merge keeps every contact

- **WHEN** an offer with two contacts is merged into an offer with one contact
- **THEN** the kept offer has three contacts

#### Scenario: Merge is atomic

- **WHEN** the merge transaction fails
- **THEN** no contact has moved

#### Scenario: Split does not copy contacts

- **WHEN** provenance rows are split from an offer into a new offer
- **THEN** the new offer has no contacts and the original keeps its contacts
