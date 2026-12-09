<div align="right">

**English** · [Bahasa Indonesia](README.id.md)

</div>

# Rasaloka: catering operations from quote to delivery

[![Flutter](https://img.shields.io/badge/Flutter-02569B?style=flat-square&logo=flutter&logoColor=white)](#tech-stack)
[![SQLite](https://img.shields.io/badge/SQLite-003B57?style=flat-square&logo=sqlite&logoColor=white)](#tech-stack)
[![SvelteKit](https://img.shields.io/badge/SvelteKit-FF3E00?style=flat-square&logo=svelte&logoColor=white)](#tech-stack)
[![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white)](#tech-stack)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?style=flat-square&logo=postgresql&logoColor=white)](#tech-stack)

Rasaloka runs a catering business from the first quote to the last payment. Customers pick a package and a delivery time on a light web page; the caterer gets a quote, a deposit schedule, a capacity-checked production plan, a merged shopping list and a delivery route. Staff and couriers use a native app that keeps working on a poor signal. The system plans backwards from the delivery time, so the kitchen is never promised more than it can produce.

**Product form:** a Go API, a Flutter app for staff and couriers (with local storage), and a SvelteKit page for customers, opened from a WhatsApp link.

## Table of contents

- [Background](#background)
- [Roles and permissions](#roles-and-permissions)
- [Features](#features)
- [Benefits](#benefits)
- [Design reference](#design-reference)
- [Architecture](#architecture)
- [Tech stack](#tech-stack)
- [Data model](#data-model)
- [Key flows](#key-flows)
- [Security and reliability](#security-and-reliability)
- [Testing](#testing)
- [Development phases](#development-phases)
- [Customization](#customization)
- [Status](#status)
- [Getting started](#getting-started)
- [Author](#author)

## Background

Catering orders are large and scheduled, yet they are run over chat. Kitchen capacity is invisible, so a busy Saturday is accepted three times over. Deposits and final payments are missed, ingredients are over- or under-bought, and couriers wander without an efficient route. Changes ("add 20 boxes") are agreed in a message and forgotten by the kitchen.

Event orders can be planned backwards from the delivery time. With capacity, production, shopping and routes in one system, a small business can accept more orders without being overwhelmed and with a measurable margin.

## Roles and permissions

One client per installation, not multi-tenant. Roles are access control inside one catering business, enforced on the server. Hiding a menu in the app is never the control.

| Role | Who | Can | Cannot |
| --- | --- | --- | --- |
| **Owner** | The business owner | Everything: prices, recipes and costs, margin, capacity rules, cancellation policy, users, write-offs, refunds above a limit, reports, backups, settings | Delete the audit log |
| **Admin** | The order desk | Manage menus and packages, write and revise quotes, accept orders, move the capacity calendar within the owner's limits, handle the waiting list, assign couriers, talk to customers | See ingredient costs and margin, change policies, issue refunds, manage users |
| **Finance** | Bookkeeper or the owner's partner | Record and verify payments, issue invoices, run receivables, approve refunds within the policy, see revenue and ageing | Edit menus, recipes or capacity, change production plans |
| **Cook** | Kitchen staff | See the production plan and labels for assigned days, mark items prepared and packed, record stock used and waste | See prices, payments or customer contact details beyond what the label needs |
| **Courier** | Delivery staff | See own route and stops, change stop status, capture proof of receipt, report a failed delivery | See other couriers' routes, prices, payments or the full customer history |
| **Customer** (no login, link with a signed token) | Someone ordering | Browse the menu, build an order, accept a quote, pay, request a change, follow delivery status | See other customers' orders or any internal data |

Sensitive actions (price override, capacity override, refund, write-off, order change after production started, cancellation outside the policy) require the owner's approval and are written to the audit log with who, what, why and when.

## Features

**Catalogue and pricing**
- Menus with variants, photos, allergen and halal labels and seasonal availability; an item can be hidden without losing its history.
- Modular packages: the customer chooses dishes per category with a minimum and maximum count; the package price follows the choices that carry a surcharge.
- Tiered prices by portion count, extra charges (serving equipment, waiters, rental) and optional tax; every line of a price is shown separately on the quote.
- Special pricing rules per event type and per corporate customer; when two rules match, the most specific wins and the quote names the rule used.
- Minimum order size per menu and per package, with a clear message when the customer is below it.

**Quotes and orders**
- Quotes with a validity period and numbered revisions; an accepted quote becomes an order, and an expired quote cannot be accepted without a re-check of capacity and price.
- A capacity calendar per day and per production type (for example boxed rice and buffet have separate capacity), with a daily cap on portions and on distinct hot dishes.
- A dynamic lead time: the larger the portion count, the longer the lead time, so a 500-portion order is refused for tomorrow with the earliest possible date shown.
- Capacity is held when the quote is sent for a short period and confirmed when the deposit arrives; an unpaid hold is released automatically and the next waiting order is offered the slot.
- An automatic waiting list when capacity is full, ordered by request time, with an expiry on each offer.
- Order changes up to a cut-off before the event, with the price difference and bill recomputed; after the cut-off only the owner can approve a change, and a change that exceeds free capacity is refused.
- Recurring orders (for example weekly office catering) that generate dated child orders and respect capacity each time, and monthly invoices for corporate customers.
- A guest-count tolerance: a customer can lower the final count by a limited percentage up to the cut-off without penalty.

**Payment and receivables**
- A percentage deposit per event type and an instalment schedule; the order is confirmed only when the deposit is verified.
- Numbered PDF invoices; reconciliation with verified, idempotent payment notifications, and manual transfer proof that finance confirms.
- Partial payments, overpayment kept as customer balance, and an unmatched payment queue.
- Tiered refunds per the cancellation policy (for example full, half or none depending on days before the event), computed by the system and approved by finance.
- Receivables ageing and staged collection reminders sent through the WhatsApp adapter, with a human approving the first reminder for a new customer.

**Kitchen and ingredients**
- A production plan scheduled backwards from the delivery time, with prep, cooking, cooling and packing steps and their durations.
- A shopping list that merges needs across orders and days, with unit conversion and a purchase day that respects each supplier's lead time.
- Recipes with yield and waste factors; ingredient cost and margin estimates per order, shown to the owner only.
- Stock, suppliers and purchases with received quantities against ordered ones; a shortfall highlights the affected orders.
- Printed package labels (order name, dish, allergens, reheating notes) and a packing checklist per order.
- A substitution log when an ingredient is replaced, so allergen labels stay correct.

**Delivery**
- Grouping orders per zone and time window, with a delivery fee per zone.
- An efficient route order computed from real road distance, and an estimated arrival per stop; a stop that would arrive after its window is flagged before dispatch.
- Courier assignment, status per stop and proof of receipt (photo, name and signature).
- A failed-delivery flow: call the customer, wait, reschedule, or return the food, with each outcome recorded and its cost assigned.
- The courier app records proof of receipt and status changes with no signal, then syncs; a conflict with a newer server status is flagged, not overwritten.
- A customer tracking page shows status (preparing, packed, on the way, delivered) without exposing the courier's phone number.

**Customers and reports**
- History, preferences, dietary notes, segmentation, reviews after delivery and coupons.
- Reports: revenue, margin, best-selling menu, capacity utilisation, receivables ageing, cancellations by reason and an order forecast from the calendar and recurring orders.

**Administration**
- Message templates and a log of every message sent; a template cannot be sent with an unfilled placeholder.
- An immutable audit log filtered by user, action and date; encrypted daily backup with a documented restore.

## Benefits

**For the caterer:** controlled capacity, cash monitored, accurate shopping and a visible margin per order.

**For customers:** a firm price and date up front, easy changes within clear rules and clear delivery status.

## Design reference

A style reference, not a copy. Images are in `../../refrensi-design/`.

- `web/dashboard/dashboard-flowpilot-shipment-tracking.png`: a grouped left sidebar, three number cards on top (one red "needs action" number), a shipment list with status badges (In transit, Actions needed) and a route progress line, and a map on the right with a detail card per shipment. A yellow and black accent on a warm grey background. Used on the shipping and delivery board: a list of delivery orders with status, progress and action buttons.
- `mobile/mobile-barbershop-booking.png`: a single orange accent, a big featured card, round category icons, service cards with an add button, and a detail screen with a date and time picker, a wide booking button at the bottom and a five-menu bottom tab bar. Used in the customer app to choose a package and delivery time and then order.

## Architecture

```mermaid
flowchart LR
    A["Flutter<br/>staff, courier"] --> C["Go API"]
    B["SvelteKit<br/>customers"] --> C
    C --> D[("PostgreSQL")]
    C --> E["River jobs"] --> F["WhatsApp, payment adapters"]
    C --> G["MinIO<br/>photos"]
    C --> H["OSRM<br/>routes"]
```

## Tech stack

Staff and couriers work on the move with unreliable signal, so they need a native app that can hold data temporarily. Customers only order occasionally, so a light web page is enough. The backend needs reliable transactions and scheduled jobs.

| Layer | Technology | Why |
| --- | --- | --- |
| Staff and courier app | Flutter (Android) with local SQLite | Couriers record proof of receipt without signal, then sync. |
| Customer ordering page | SvelteKit | Light and quick to open from a WhatsApp link on a slow network. |
| Backend | Go (chi) as a modular monolith | Efficient on a small VPS and simple to operate. |
| Database | PostgreSQL, one database per client | Row locks for capacity, transactions and report aggregation. Not multi-tenant. |
| Scheduled jobs | River (a PostgreSQL-based queue) | Reminders, collection and capacity-hold expiry without Redis. |
| Routes | OSRM (open-source routing engine) on its own server | Real road distance with no per-request cost. |
| Files | MinIO (S3-compatible) | Menu photos and proof of receipt. |
| Integration | WhatsApp and payment through adapters | Can be switched off by configuration. |

## Data model

Customer, Menu, Variant, Package, PackageCategory, PricingRule, Quote, QuoteRevision, Order, OrderItem, OrderChange, Payment, Instalment, Invoice, Refund, CapacitySlot, CapacityHold, WaitingEntry, ProductionPlan, ProductionStep, Recipe, Ingredient, Supplier, Purchase, Delivery, Route, Stop, Courier, ProofOfReceipt, MessageTemplate, MessageLog, SyncOperation, AuditLog.

## Key flows

- **Order:** quote, accepted, awaiting deposit, confirmed, production, packed, delivered, done, settled. Every status change is written to the audit log.
- **Capacity hold:** quote sent, slot held, deposit verified (confirmed) or hold expired (released, waiting list offered the slot).
- **Cancellation:** requested, policy computed, refund approved by finance, paid; the slot is released.
- **Failed delivery:** stop failed, courier calls, then rescheduled (new stop) or returned (cost recorded).
- **Courier sync:** local operation, queued, sent, acknowledged; a duplicate upload is ignored by its idempotency key.
- **Recurring order:** a schedule generates child orders ahead of time; a child that cannot get capacity is flagged to the admin instead of being skipped silently.

## Security and reliability

- Access rights per role are checked on the server for every request; customers' personal data is minimal, and the customer link carries a signed, expiring token.
- Payment notifications have their signature verified and are idempotent; money is stored as integer rupiah.
- Capacity is claimed with row locks, so two requests for the last slot cannot both succeed.
- Rate limiting on public pages and on the token endpoints.
- Proof-of-receipt photos and signatures are stored in object storage with private access and short-lived URLs.
- Encrypted daily PostgreSQL backup, with regular restore tests.

## Testing

- Unit tests for price calculation (tiers, packages, rules, tax) and capacity and lead-time rules.
- Property-based tests for backward scheduling: every step of a plan ends before its dependants start and before the delivery time.
- A concurrency test for the last capacity slot and for two couriers syncing the same stop.
- The flow from quote to settled, including a cancellation at each refund tier and an expired hold with a waiting list.
- Webhook tests for duplicate and forged payment notifications.
- Offline sync of the courier app, with a conflicting server status.
- Permission tests for every role against every sensitive endpoint.

## Development phases

1. Catalogue, ordering and deposit.
2. Production and shopping list.
3. Delivery, routes and the courier app.
4. Corporate quotes, monthly invoices and advanced reports.

## Customization

Business name, logo, colours, menu, packages, tiered prices, capacity, lead-time rules, zones and fees, cancellation policy, deposit percentages and message templates, through configuration. One client per installation, not multi-tenant.

## Status

The project skeleton is installed and tested: a Go API (`backend/`, with the chi router, a health endpoint and configuration), a Flutter app (`app/`) and a SvelteKit page (`web/`), all with passing starter tests and CI. River, the database schema, SQLite sync, OSRM and MinIO are not wired yet, and none of the features above is implemented. The Android APK has not been built, because the Android SDK was not available when the skeleton was made.

## Getting started

### Requirements

- Go 1.27+
- Node.js 24+ and npm
- Flutter 3.44+ (stable)
- PostgreSQL 17+ (not needed by the skeleton yet)

### 1. Backend (API)

```bash
cd backend
go vet ./...
go test ./...
go run ./cmd/server          # http://localhost:8080  (health check: /healthz)
```

Configuration comes from environment variables; see `.env.example`.

### 2. Customer page

```bash
cd web
npm install
npm run dev                  # http://localhost:5173
```

### 3. Staff and courier app

```bash
cd app
flutter pub get
flutter run                  # needs a connected Android device or emulator
```

### Tests

```bash
cd backend && go vet ./... && go test ./...
cd web && npm run check && npm test && npm run build
cd app && flutter analyze && flutter test
```

### Deployment

Containerisation is done by hand on the VPS and is not part of this repository.

## Author

**Rizky Eka Haryadi**  
[GitHub](https://github.com/Rizky28eka) · [LinkedIn](https://www.linkedin.com/in/rizky28eka/) · [Portfolio](https://heyeka.io)
