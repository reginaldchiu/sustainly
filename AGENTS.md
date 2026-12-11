
# Sustainly - Project Instructions

## 1. Project Overview

Sustainly is a Web3 open-source sponsorship platform.

Tagline: Keep Open Source Growing.

The platform connects open-source projects, developers, and sponsors.

## 2. Product Decisions

The initial product follows these decisions:

- Support open-source projects first.
- Use GitHub repositories as the initial project identity.
- One GitHub repository maps to one Sustainly project in the MVP.
- Sponsorship payments go directly to the maintainer's designated wallet.
- Sustainly does not custody or escrow sponsorship funds.
- The initial blockchain is Base Sepolia.
- Start with one-time ETH sponsorship.

Do not introduce multi-repository projects, subscriptions, ERC-20
payments, multi-chain support, NFTs, bounties, or contributor rewards
unless explicitly requested.

## 3. Technology Stack

- Frontend: React, TypeScript, Vite.
- UI: Tailwind CSS.
- Backend: Go, Gin.
- Database: PostgreSQL.
- Smart Contracts: Solidity, Foundry.
- Blockchain: Base Sepolia.
- Toolchain management: mise.
- Local database environment: Docker Compose.

Use the Go version pinned in the root mise.toml.

## 4. Architecture Principles

- Prefer a modular monolith for the backend.
- Keep API and blockchain indexer as separate executables.
- Application services must depend on interfaces, not concrete database
  implementations or HTTP framework details.
- Keep business logic independent from Gin and PostgreSQL.
- Keep modules small, readable, and easy to extend.
- Avoid premature abstractions and unnecessary dependencies.

## 5. Smart Contract Principles

- Support ETH sponsorship in the initial version.
- Transfer sponsorship funds directly to the designated recipient.
- Emit events required for off-chain indexing.
- Do not introduce custody or escrow functionality.
- Keep contract scope minimal.

## 6. Development Workflow

- Use main as the only long-lived development branch.
- Do not create a develop branch.
- Create feature branches from the latest main.
- Use pull requests for changes.
- Prefer squash merging.
- Keep each pull request focused on one logical change.

## 7. Coding Guidelines

- Inspect existing code before modifying it.
- Explain the implementation approach before substantial changes.
- Prefer simple, explicit, maintainable implementations.
- Avoid unrelated refactoring.
- Add tests for meaningful behavior.
- Run formatting, tests, and builds relevant to each change.
- Never claim that a command or test passed unless it was actually run.

## 8. Current Development Phase

The current task is repository foundation only.

Do not implement business APIs, frontend features, smart contract
business logic, database schemas, or blockchain integration in this phase.

