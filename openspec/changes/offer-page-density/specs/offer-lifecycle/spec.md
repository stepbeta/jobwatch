# Spec Delta

## ADDED Requirements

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
