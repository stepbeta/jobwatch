# Spec Delta

## REMOVED Requirements

### Requirement: Offer search matches titles by default

**Reason**: Replaced by substring search. Whole-token FTS5 matching cannot
answer the expected `ale` → "Sales" query, and the FTS index costs 26 MB of the
database file.

**Migration**: Clients that sent FTS5 syntax must send plain text. The
`search_in=title|all` parameter keeps its meaning; `400 invalid_query` is no
longer returned because plain text has no syntax errors.

## ADDED Requirements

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
