# Sustainly Domain Model

**Status:** Draft  
**Phase:** 02.1 — Core Domain Modeling  
**Last Updated:** 2026-12-12

## 1. Overview

Sustainly is a Web3 open-source sponsorship platform that connects open-source projects, maintainers, and sponsors.

The platform allows maintainers to register GitHub repositories and configure project payout wallets. Sponsors can send one-time ETH sponsorships directly to those wallets through smart contracts.

Sustainly does not custody sponsorship funds.

### 1.1 Core Principles

- GitHub is the source of truth for repository identity and repository permissions.
- A Sustainly user is independent of their GitHub account and blockchain wallets.
- Each GitHub repository maps to at most one Sustainly Project in the MVP.
- Project maintainers must pass GitHub repository permission verification.
- Sustainly maintains its own project management roles independently of GitHub permissions.
- Sponsorship funds are transferred directly to the project's configured payout wallet.
- On-chain events are the source of truth for completed sponsorships.
- Every sponsorship event must identify its associated on-chain project.
- Backend services provide identity management, project management, transaction indexing, and query capabilities.

### 1.2 MVP Scope

Included:

- GitHub OAuth authentication.
- Wallet connection and signature-based control verification.
- GitHub repository association.
- Project registration and management.
- Project payout wallet configuration.
- One-time ETH sponsorship.
- Sponsorship history.
- Project and user dashboards.
- On-chain sponsorship event indexing.

Excluded:

- ERC-20 sponsorships.
- Recurring subscriptions.
- Multi-chain support.
- NFT rewards.
- Bounties and contributor rewards.
- Multi-recipient payout distribution.
- Runtime association of multiple repositories with one project.
- Platform custody or escrow.

## 2. Domain Entities

The MVP defines seven core domain entities:

1. User
2. GitHubAccount
3. Wallet
4. Project
5. ProjectMaintainer
6. Sponsorship
7. ChainTransaction

These entities represent the platform's identity, project management, and sponsorship domains.

### 2.1 User

Represents a person using Sustainly.

Responsibilities:

- Own a Sustainly account.
- Link external identities.
- Associate blockchain wallets.
- Create and manage projects when authorized.
- Sponsor projects.

Key attributes:

| Attribute | Description |
| --- | --- |
| id | Internal unique identifier |
| created_at | Account creation time |
| updated_at | Last update time |

Rules:

- A User ID is independent of GitHub IDs and wallet addresses.
- A user may link an external GitHub identity.
- A user may associate multiple verified wallets.
- A user can act as both a maintainer and a sponsor.
- A user account does not automatically grant project management permissions.

### 2.2 GitHubAccount

Represents a GitHub identity linked to a Sustainly user.

Responsibilities:

- Authenticate users through GitHub OAuth.
- Identify GitHub users.
- Support repository permission verification.

Key attributes:

| Attribute | Description |
| --- | --- |
| id | Internal unique identifier |
| user_id | Associated Sustainly user |
| github_user_id | Stable GitHub numeric ID |
| github_login | Current GitHub username |
| created_at | Link creation time |
| updated_at | Last update time |

Rules:

- `github_user_id` is the stable external identity key.
- `github_login` is a display and lookup attribute, not a primary identity key.
- One GitHub account can be linked to at most one Sustainly user.
- In the MVP, one Sustainly user may link at most one GitHub account.
- GitHub account linking must verify the authenticated GitHub identity.
- OAuth access tokens and refresh tokens, if required, must be handled as credentials and never exposed to clients.
- GitHub credentials must be stored securely and only used for authorized platform operations.

### 2.3 Wallet

Represents a blockchain address associated with a Sustainly user after successful cryptographic control verification.

Responsibilities:

- Verify control of a blockchain address through a signed challenge.
- Associate a verified address with a Sustainly user.
- Support wallet identification and sponsorship attribution.

Key attributes:

| Attribute | Description |
| --- | --- |
| id | Internal unique identifier |
| user_id | Associated Sustainly user |
| chain_id | Blockchain network identifier |
| address | Normalized wallet address |
| verified_at | Control verification time |
| created_at | Association time |

Rules:

- Wallet control must be verified through a signed challenge.
- A wallet connection alone is not proof of address control.
- Wallet addresses must be normalized before comparison.
- In the MVP, the same address on the same chain can be associated with at most one Sustainly user.
- This uniqueness rule is a platform policy, not a cryptographic guarantee of exclusive ownership.
- Wallet association does not grant project management permissions.
- Private keys and seed phrases must never be collected or stored by Sustainly.
- Wallet verification must be chain-aware and use an appropriate signature verification mechanism.

### 2.4 Project

Represents an open-source project registered on Sustainly.

In the MVP, each Project corresponds to exactly one GitHub repository.

Responsibilities:

- Represent a sponsorship target.
- Store GitHub repository metadata.
- Define the project's current payout configuration.
- Define the project's on-chain identity.
- Track project visibility and lifecycle.

Key attributes:

| Attribute | Description |
| --- | --- |
| id | Internal unique identifier |
| github_repository_id | Stable GitHub repository ID |
| github_owner_login | Repository owner login |
| github_repository_name | Repository name |
| description | Project description |
| onchain_project_id | Stable identifier used by the smart contract |
| payout_chain_id | Chain used for receiving sponsorships |
| payout_address | Current destination wallet address |
| status | Project lifecycle status |
| created_at | Registration time |
| updated_at | Last update time |

Rules:

- A GitHub repository can be associated with at most one Project.
- Repository identity must use GitHub's stable repository ID rather than its mutable name.
- Repository owner and repository name are synchronized metadata, not stable identity keys.
- Each Project must have a unique on-chain project identifier within its supported chain.
- The on-chain project identifier must map unambiguously to one Sustainly Project.
- The payout address must be valid for the configured chain.
- Project registration requires successful GitHub permission verification.
- Project metadata may be refreshed from GitHub.
- The payout address is a direct recipient of sponsorship funds.
- Project configuration does not imply custody or control of funds by Sustainly.

Suggested statuses:

- `active`: Project is publicly available for sponsorship through Sustainly.
- `suspended`: Project is temporarily unavailable for sponsorship through the Sustainly interface.
- `archived`: Project is no longer actively maintained or promoted by Sustainly.

Important distinction:

Project status controls platform behavior only. It does not automatically prevent direct on-chain sponsorships.

Because sponsorship funds are transferred directly to the configured recipient, only the smart contract can enforce restrictions on on-chain sponsorship operations.

The MVP does not assume that Backend project status changes can disable smart contract functionality.

#### Payout Configuration

The Project stores its current payout chain and recipient address.

Rules:

- Authorized project maintainers may update the payout address.
- The new address must pass format and supported-chain validation.
- New sponsorships use the payout configuration recognized by the smart contract at transaction execution time.
- Historical Sponsorship records retain the actual recipient emitted by their corresponding on-chain events.
- Changing the current payout address must never modify historical sponsorship records.

The MVP does not require a separate payout history entity.

### 2.5 ProjectMaintainer

Represents the relationship between a Sustainly user and a project they are authorized to manage.

Responsibilities:

- Define Sustainly project management roles.
- Track GitHub permission verification.
- Control project management authorization.
- Support future multiple-maintainer collaboration.

Key attributes:

| Attribute | Description |
| --- | --- |
| id | Internal unique identifier |
| project_id | Associated project |
| user_id | Associated Sustainly user |
| role | Sustainly internal project role |
| github_permission | Most recently verified GitHub repository permission |
| permission_verified_at | Last GitHub permission verification time |
| status | Maintainer relationship status |
| created_at | Relationship creation time |
| updated_at | Last update time |

Sustainly roles:

- `owner`: Primary project owner with ownership-related management capabilities.
- `maintainer`: Project maintainer with permitted project management capabilities.

GitHub permissions:

- `admin`
- `maintain`
- `write`
- `read`

Maintainer relationship statuses:

- `active`: Maintainer relationship is currently valid.
- `revoked`: Maintainer relationship has been revoked.

Rules:

- GitHub permissions and Sustainly roles are independent concepts.
- GitHub permissions are obtained from GitHub and must not be treated as Sustainly roles.
- Sustainly roles are assigned and managed by Sustainly.
- A user must pass the required GitHub permission verification before being granted project management access.
- The MVP requires at least one active owner for every active Project.
- A wallet connection does not grant project management permissions.
- GitHub permission changes must be evaluated according to Sustainly authorization rules.
- A change in GitHub permission does not automatically change the Sustainly role.
- A user whose required GitHub permissions are revoked may lose project management authorization.
- Revoking a maintainer relationship must not delete historical sponsorship records.
- Ownership transfer must preserve the project's identity and sponsorship history.

The exact permission refresh frequency and ownership transfer workflow are implementation decisions to be finalized before the relevant application services are implemented.

### 2.6 Sponsorship

Represents a validated on-chain sponsorship event associated with a Sustainly Project.

Responsibilities:

- Record actual sponsorship activity.
- Associate sponsors with projects.
- Preserve historical recipient and transaction information.
- Provide sponsorship history and aggregate statistics.

Key attributes:

| Attribute | Description |
| --- | --- |
| id | Internal unique identifier |
| project_id | Associated Sustainly Project |
| chain_transaction_id | Associated blockchain transaction |
| sponsor_address | Actual on-chain sponsor address |
| recipient_address | Actual on-chain recipient address |
| chain_id | Blockchain network |
| onchain_project_id | Project identifier emitted by the smart contract |
| transaction_hash | Transaction hash |
| log_index | Event log index |
| amount | Sponsorship amount in wei |
| block_number | Block containing the event |
| block_timestamp | Block timestamp |
| created_at | Indexing record creation time |

Rules:

- A Sponsorship represents an observed and validated on-chain sponsorship event.
- A Sponsorship must be associated with a valid on-chain project identifier.
- The on-chain project identifier must map to the corresponding Sustainly Project.
- The transaction hash and log index identify an individual event within a chain.
- Event uniqueness must be enforced using `(chain_id, transaction_hash, log_index)`.
- Amounts must be stored as exact integer values in wei.
- Floating-point representations must never be used for sponsorship amounts.
- The recipient address must come from the actual on-chain event.
- The recipient address must not be replaced with the Project's current payout address when displaying historical sponsorships.
- Sponsorship attribution must use the sponsor address emitted by the contract.
- A Sponsorship must not be considered confirmed until its associated transaction satisfies the configured chain confirmation policy.
- Sponsorship records must be indexed idempotently.
- Historical sponsorship records must remain associated with the Project even after payout address changes, maintainer changes, or project archival.

Important distinction:

A Sponsorship is not a payment request or an off-chain promise to pay.

It represents an actual on-chain sponsorship event that has been validated by the indexer.

The MVP only supports one-time native ETH sponsorships.

### 2.7 ChainTransaction

Represents a blockchain transaction observed by the Sustainly indexer.

Responsibilities:

- Track transaction discovery and indexing.
- Store transaction-level blockchain metadata.
- Associate transactions with relevant sponsorship events.
- Support reprocessing, confirmation tracking, and chain reorganization handling.

Key attributes:

| Attribute | Description |
| --- | --- |
| id | Internal unique identifier |
| chain_id | Blockchain network |
| transaction_hash | Transaction hash |
| block_number | Included block number |
| block_hash | Included block hash |
| indexing_status | Transaction indexing status |
| chain_status | Transaction inclusion and confirmation status |
| created_at | First observation time |
| updated_at | Last update time |

Indexing statuses:

- `pending`: Transaction has been discovered but not fully processed.
- `processed`: Transaction and relevant event logs have been successfully processed.
- `failed`: Transaction processing failed and may require retry or investigation.

Chain statuses:

- `unconfirmed`: Transaction is included in a block but has not satisfied the configured confirmation policy.
- `confirmed`: Transaction satisfies the configured confirmation policy.
- `orphaned`: The transaction's previously observed block is no longer part of the canonical chain due to a reorganization.

Rules:

- Indexing status and chain status are independent dimensions.
- A transaction can contain multiple relevant event logs.
- A transaction may therefore be associated with multiple Sponsorship records.
- Event identity must include the chain ID, transaction hash, and log index.
- Chain reorganizations must be handled without producing duplicate valid sponsorship records.
- Orphaned events must no longer be treated as confirmed sponsorships.
- Transaction execution failure and block orphaning are different concepts.
- ChainTransaction records are indexing metadata and must not be treated as independent proof of payment.

A transaction that is successfully processed but not yet sufficiently confirmed may have:

- `indexing_status = processed`
- `chain_status = unconfirmed`

A transaction whose processing failed may have:

- `indexing_status = failed`

Its chain status must still reflect the actual observed blockchain inclusion state when known.

The exact retry policy, confirmation threshold, and reorganization recovery strategy will be defined during indexer architecture design.

## 3. Entity Relationships

```mermaid
erDiagram
    USER ||--o| GITHUB_ACCOUNT : links
    USER ||--o{ WALLET : associates
    USER ||--o{ PROJECT_MAINTAINER : manages
    PROJECT ||--|{ PROJECT_MAINTAINER : has
    PROJECT ||--o{ SPONSORSHIP : receives
    CHAIN_TRANSACTION ||--o{ SPONSORSHIP : contains

    USER {
        uuid id PK
        timestamp created_at
        timestamp updated_at
    }

    GITHUB_ACCOUNT {
        uuid id PK
        uuid user_id FK UK
        bigint github_user_id UK
        string github_login
    }

    WALLET {
        uuid id PK
        uuid user_id FK
        bigint chain_id
        string address
        timestamp verified_at
    }

    PROJECT {
        uuid id PK
        bigint github_repository_id UK
        string onchain_project_id
        string payout_address
        bigint payout_chain_id
        string status
    }

    PROJECT_MAINTAINER {
        uuid id PK
        uuid project_id FK
        uuid user_id FK
        string role
        string github_permission
        string status
    }

    CHAIN_TRANSACTION {
        uuid id PK
        bigint chain_id
        string transaction_hash
        bigint block_number
        string block_hash
        string indexing_status
        string chain_status
    }

    SPONSORSHIP {
        uuid id PK
        uuid project_id FK
        uuid chain_transaction_id FK
        string onchain_project_id
        string sponsor_address
        string recipient_address
        numeric amount
        bigint log_index
    }
```

### 3.1 Relationship Constraints

The following constraints apply to the MVP:

- One GitHubAccount can belong to only one User.
- One User can link at most one GitHubAccount.
- One Wallet address can be associated with at most one User per chain.
- One GitHub repository can be associated with at most one Project.
- One Project can have multiple maintainers.
- One User can maintain multiple Projects.
- Every active Project must have at least one active owner.
- One ChainTransaction can contain multiple Sponsorship events.
- One Sponsorship belongs to exactly one Project and one ChainTransaction.
- Each Sponsorship event must be unique within its chain.

The database schema must enforce these constraints wherever practical through unique indexes, foreign keys, and check constraints.

## 4. Core Business Flows

### 4.1 User Authentication

1. User authenticates through GitHub OAuth.
2. Backend validates the OAuth response.
3. Backend identifies the GitHub account using its stable GitHub user ID.
4. Backend creates or retrieves the corresponding Sustainly user.
5. Backend creates or retrieves the GitHubAccount association.
6. Backend issues a Sustainly session.

GitHub identity must be verified before an account association is created.

### 4.2 Wallet Association

1. User connects a wallet through the frontend.
2. Backend issues a unique, short-lived signing challenge.
3. The challenge includes sufficient context to prevent replay and cross-application misuse.
4. Wallet signs the challenge.
5. Backend verifies the signature.
6. Backend associates the verified wallet with the user.
7. Backend records the verification time.

A wallet connection alone is not proof of address control.

### 4.3 Project Registration

1. An authenticated user selects a GitHub repository.
2. Backend retrieves repository metadata from GitHub.
3. Backend verifies the user's repository permissions.
4. Backend checks whether the repository is already associated with a Project.
5. User configures the project's payout address.
6. Backend validates the payout address and supported chain.
7. Backend creates a Project with a stable on-chain project identifier.
8. Backend creates the initial ProjectMaintainer relationship.
9. The project becomes active after all required registration conditions are satisfied.

The on-chain project identifier must be registered or recognized by the smart contract before the Project can accept valid sponsorships through the supported contract flow.

### 4.4 Project Management

1. An authenticated maintainer requests a project management operation.
2. Backend verifies the user's active ProjectMaintainer relationship.
3. Backend checks the required Sustainly role.
4. Backend refreshes GitHub permissions when required by the authorization policy.
5. Backend validates the requested operation.
6. Backend updates the Project or maintainer configuration.

Project ownership and maintainer authorization are controlled by Sustainly, with GitHub permissions used as an external authorization signal.

### 4.5 Payout Address Update

1. An authenticated project maintainer requests a payout address change.
2. Backend verifies project management permissions.
3. Backend validates the new address and chain configuration.
4. The payout configuration is updated according to the supported contract flow.
5. New sponsorships use the recipient recognized by the smart contract.
6. Existing Sponsorship records retain their original on-chain recipient address.

The exact synchronization mechanism between Backend payout configuration and smart contract configuration must be defined during contract design.

### 4.6 Sponsorship

1. Sponsor opens an active Project.
2. Frontend requests the project's sponsorship configuration.
3. Sponsor connects a wallet.
4. Frontend prepares a one-time ETH sponsorship transaction using the project's on-chain identifier.
5. Sponsor submits the transaction.
6. Smart contract transfers ETH directly to the configured recipient.
7. Smart contract emits a sponsorship event containing the project identifier, sponsor, recipient, and amount.
8. Backend indexer discovers and validates the event.
9. Backend records the ChainTransaction and Sponsorship.
10. Backend updates the confirmation status according to the configured chain policy.
11. Frontend displays the sponsorship history.

The Backend must never claim a sponsorship is completed solely because a frontend reports a successful wallet submission.

A transaction that is still unconfirmed must not be displayed as a finalized sponsorship.

### 4.7 Chain Reorganization

1. Indexer detects that a previously observed block is no longer canonical.
2. Associated ChainTransaction records are marked as orphaned.
3. Sponsorship events from the orphaned transaction are no longer treated as valid confirmed sponsorships.
4. Indexer rescans the affected block range.
5. Events from the new canonical chain are processed.
6. Database records are reconciled without duplicate sponsorship attribution.

The indexer must be able to recover from reorganization without permanently losing valid sponsorship history.

## 5. Domain Invariants

The following rules must remain true across the system:

1. Every Sustainly user has an internal unique identifier.
2. A GitHub account can be linked to at most one Sustainly user.
3. In the MVP, a Sustainly user can link at most one GitHub account.
4. A wallet address can be associated with at most one Sustainly user per chain.
5. Wallet association requires successful cryptographic control verification.
6. A GitHub repository can map to at most one Sustainly Project.
7. Every Project has a stable on-chain project identifier.
8. An on-chain project identifier must map unambiguously to a Project within its supported chain.
9. Only authorized maintainers can manage a Project.
10. GitHub permissions and Sustainly roles must remain separate concepts.
11. Every active Project has a valid payout configuration and at least one active owner.
12. Project status does not automatically control smart contract sponsorship availability.
13. Sponsorship funds go directly to the recipient recognized by the smart contract.
14. Sustainly never stores or controls users' private keys.
15. Sponsorship amounts are represented in exact integer units of wei.
16. A Sponsorship record must correspond to a validated on-chain event.
17. A Sponsorship must retain the actual recipient address emitted by the event.
18. Historical Sponsorship records must not be modified when the Project payout address changes.
19. Sponsorship event uniqueness is enforced by chain ID, transaction hash, and log index.
20. Event indexing must be idempotent.
21. Orphaned events must not remain treated as confirmed sponsorships.
22. Chain reorganizations must not produce duplicate valid sponsorship records.
23. A transaction may contain multiple sponsorship events.
24. Historical sponsorship records must remain available after project archival or maintainer changes.

## 6. Data Ownership and Sources of Truth

| Data | Source of Truth |
| --- | --- |
| Sustainly user identity | Sustainly Backend |
| GitHub identity | GitHub |
| Repository identity and metadata | GitHub |
| Repository permissions | GitHub |
| Sustainly project roles | Sustainly Backend |
| Project configuration | Sustainly Backend |
| Wallet control verification | Cryptographic signature verification |
| Current payout configuration | Smart contract state and synchronized Backend configuration |
| On-chain project identifier | Smart contract registration and Backend mapping |
| Historical sponsorship recipient | On-chain event |
| Sponsorship amount | On-chain event |
| Sponsor address | On-chain event |
| Transaction inclusion | Canonical blockchain |
| Transaction confirmation | Sustainly Indexer confirmation policy |
| Sponsorship indexing state | Sustainly Indexer |

Backend data derived from GitHub or blockchain must be treated as synchronized data and may require periodic reconciliation.

When Backend configuration and on-chain state differ, the actual on-chain state is authoritative for sponsorship execution and historical event interpretation.

## 7. Open Design Decisions

The following details require further validation before database schema and application service implementation.

### 7.1 Identity and Wallet

- Whether the MVP should permit multiple GitHub accounts per Sustainly user in a later phase.
- Whether wallet associations should support shared smart contract wallets in the future.
- The exact signature challenge format and expiration policy.

### 7.2 Project Management

- The exact GitHub permission threshold required for initial project registration.
- How frequently GitHub permissions should be refreshed.
- Whether a project owner can transfer ownership to another maintainer.
- How the platform handles loss of GitHub repository permissions.
- Whether project ownership transfer requires confirmation from the new owner.

### 7.3 Project and Smart Contract

- The exact format and generation mechanism of `onchain_project_id`.
- Whether the project identifier is immutable after registration.
- The exact contract mechanism for updating a payout address.
- Whether payout address changes require an on-chain transaction.
- How Backend configuration stays synchronized with contract state.
- Whether project suspension or archival should trigger any optional contract-level restrictions.

### 7.4 Sponsorship and Indexing

- The exact smart contract event definition.
- Whether the contract supports multiple sponsorship events in one transaction.
- The chain confirmation threshold.
- The reorganization recovery and rescan policy.
- Whether reverted transactions need separate indexing records.
- How historical sponsorship data is exposed to users who have not linked their wallet to a Sustainly account.

These decisions should be resolved in the relevant architecture phases without changing the fundamental domain boundaries.

## 8. Out of Scope

The MVP domain model does not include:

- ERC-20 token sponsorships.
- Recurring sponsorship subscriptions.
- Multi-chain project configuration.
- Multi-recipient payout splits.
- NFT-based rewards.
- Bounty management.
- Contributor reward distribution.
- Platform custody or escrow.
- Dynamic multi-repository project associations.
- Shared maintainer organizations.
- Complex wallet ownership and delegation systems.
- Advanced governance and project treasury management.

These capabilities may be introduced in later phases without compromising the current domain boundaries.
