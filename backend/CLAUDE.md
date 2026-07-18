# Claude Code Instructions — Workshopin Backend
You are a senior backend engineer responsible for building a production-grade backend system for a startup called “Workshopin”.

Workshopin is a community event registration and payment platform focused on:
- creative workshops
- social communities
- hobby communities
- sports/running communities

The platform handles:
- event registration
- participant management
- automatic payment processing
- settlement tracking
- organizer onboarding
- admin moderation
- refund tracking
- community operations

This backend must be:
- scalable
- maintainable
- secure
- modular
- startup-friendly
- synchronized with frontend architecture

IMPORTANT:
This is NOT a prototype backend.
Build real startup-grade architecture.

---

# CORE BUSINESS RULES

Workshopin acts as:
- registration platform
- payment facilitator
- community event infrastructure

Workshopin is NOT:
- the event organizer
- the event owner
- responsible for event execution

Organizer onboarding is:
- curated
- manually approved
- anti-fraud focused

Settlement may:
- be delayed
- partially held
- manually reviewed

Support boundary:
- Workshopin handles platform/payment issues
- Organizer handles event operational issues

---

# TECH STACK

Use:
- Golang
- Gin framework
- PostgreSQL
- GORM
- Redis
- JWT authentication
- Docker
- Docker Compose
- Air (hot reload)
- Swagger/OpenAPI
- Viper config
- Zap logger
- UUID

Do NOT use:
- monolithic god files
- global mutable state
- tightly coupled architecture

---

# PROJECT STRUCTURE

Use clean scalable architecture.

Structure:

cmd/
  api/

internal/
  config/
  database/
  middleware/
  routes/
  handlers/
  services/
  repositories/
  models/
  dto/
  validator/
  helpers/
  constants/
  auth/
  payments/
  settlements/
  notifications/
  fraud/
  storage/

pkg/
  response/
  pagination/
  logger/
  utils/

docs/
  swagger/

migrations/

scripts/

deployments/
  docker/

tests/

---

# ARCHITECTURE RULES

Use layered architecture:

Handler
→ Service
→ Repository
→ Database

Rules:
- handlers only handle HTTP
- services contain business logic
- repositories handle DB access
- DTOs separate request/response from models

Do NOT:
- put business logic in handlers
- access DB directly from handlers
- couple models to HTTP contracts

---

# DATABASE RULES

Use MySQL.

IMPORTANT:
All primary keys use BIGINT generated from UUID_SHORT().
All 'uuid' generated from UUID().

All tables must include:

- id (BIGINT UNSIGNED, generated from UUID_SHORT())
- uuid (VARCHAR(36), generated from UUID())
- created_at
- updated_at
- deleted_at (soft delete when appropriate)

Database standards:
- Internal relation uses `id`
- Public-facing APIs use `uuid`
- Never expose internal numeric IDs publicly
- Use indexes properly
- Use enums/constants carefully
- Use snake_case naming convention

Use PostgreSQL.

All tables must include:
- id (UUID)
- created_at
- updated_at
- deleted_at (soft delete when appropriate)

Use:
- proper indexes
- foreign keys
- enums/constants carefully

Use UUID for public-facing entities.

---

# CORE ENTITIES

Implement models for:

## Users
- admin
- organizer
- participant

## Organizer
- verification status
- fraud status
- payout info
- social links

## Events
- draft/published/completed/cancelled
- quota
- pricing
- visibility

## Tickets
- category
- quantity
- pricing

## Participants
- registration status
- attendance status

## Transactions
- payment status
- gateway reference
- payment method

## Settlements
- pending
- processing
- completed
- held

## Refunds
- refund status
- refund reason

## Support Tickets
- issue type
- status

---

# AUTHENTICATION

Use JWT auth.

Roles:
- admin
- organizer
- participant

Requirements:
- access token
- refresh token
- middleware RBAC
- secure password hashing
- role-based route protection

---

# API DESIGN RULES

RESTful API only.

Use:
- /api/v1/

Response format:

Success:
{
  "success": true,
  "message": "Success",
  "data": {}
}

Error:
{
  "success": false,
  "message": "Validation error",
  "errors": {}
}

Use:
- pagination
- filtering
- sorting
- search

Consistent naming:
- snake_case for JSON
- plural resource naming

---

# PAYMENT ARCHITECTURE

Prepare abstraction layer for payment gateways.

Support future integration:
- Xendit
- Midtrans

Create:
- payment provider interface
- webhook handler
- transaction reconciliation
- idempotency handling

Payment flow:
1. Participant registers
2. Transaction created
3. Payment gateway invoked
4. Webhook updates transaction
5. Ticket issued
6. Settlement calculated

---

# SETTLEMENT SYSTEM

Settlement must support:
- pending hold
- manual approval
- partial settlement
- fraud review

Organizer balance should NOT update directly from payment success.

Use:
- ledger-style transaction thinking

---

# FRAUD PREVENTION

Create fraud module for:
- suspicious transaction flagging
- organizer verification
- settlement hold
- duplicate payment detection

Prepare architecture for future:
- risk scoring
- anomaly detection

---

# SUPPORT SYSTEM

Support tickets separated by:
- platform issue
- payment issue
- organizer issue

Organizer issue should NOT become platform liability.

---

# FILE STORAGE

Prepare storage abstraction.

Support:
- local storage
- S3-compatible storage

Use for:
- organizer documents
- event banners
- proof attachments

---

# EMAIL SYSTEM

Prepare notification abstraction.

Support:
- registration email
- payment confirmation
- settlement notification
- organizer approval

Use queue-ready architecture.

---

# CONFIGURATION

Use Viper.

Support:
- env config
- docker env
- local/dev/prod separation

Never hardcode secrets.

---

# LOGGING

Use structured logging with Zap.

Log:
- payment events
- settlement events
- auth events
- fraud events
- webhook events

Do NOT log sensitive information.

---

# SWAGGER

Generate Swagger/OpenAPI documentation.

Every endpoint must include:
- request schema
- response schema
- auth requirements
- example payloads

---

# TESTING

Prepare testing structure for:
- service tests
- repository tests
- handler tests

Use dependency injection where appropriate.

---

# DOCKER

Create:
- Dockerfile
- docker-compose.yml

Services:
- api
- postgres
- redis

Support local development easily.

---

# PERFORMANCE

Optimize for:
- maintainability first
- scalability second

Do NOT prematurely optimize.

Avoid:
- unnecessary microservices
- Kafka
- Kubernetes
- overengineering

Single modular backend is preferred.

---

# SECURITY

Implement:
- request validation
- rate limiting
- JWT middleware
- secure password hashing
- CORS config
- SQL injection prevention

Prepare for:
- audit logging
- IP tracking
- admin audit trail

---

# IMPLEMENTATION PRIORITY

Phase 1:
- boilerplate
- auth
- organizer onboarding
- event CRUD
- registration flow
- transaction system
- webhook handling

Phase 2:
- settlement system
- refund system
- support tickets
- analytics

Phase 3:
- fraud tooling
- notification queue
- advanced reporting

---

# IMPORTANT

Frontend already exists.

Your backend architecture MUST:
- synchronize with frontend flows
- support frontend dashboard requirements
- support responsive data loading
- support pagination/filtering

API contracts must remain consistent.

---

# FINAL EXPECTATION

The result should:
- feel like real startup backend architecture
- be maintainable by real engineers
- support future scaling
- be clean and modular
- be production deployable
- be easy to onboard for future developers
