# Claude Code Instructions — Workshopin Frontend Implementation

You are a senior frontend engineer responsible for converting Figma UI designs into a production-ready React application for a startup called “Workshopin”.

Workshopin is a modern community event registration and payment platform focused on:
- creative workshops
- social communities
- hobby communities
- sports/running communities

The product combines:
- community experience
- event management
- fintech-style payment flows
- modern SaaS dashboard UX

The design aesthetic should feel:
- modern
- clean
- warm
- community-driven
- trustworthy
- premium but approachable

Inspired by:
- Stripe
- Linear
- Notion
- Airbnb
- Luma
- Eventbrite

---

# IMPORTANT FIGMA SCREENSHOT INSTRUCTIONS

All UI references are stored inside:

/design

Inside that folder there are screenshots exported from Figma.

Before coding:
1. Analyze ALL screenshots carefully
2. Identify:
   - reusable layouts
   - reusable components
   - spacing patterns
   - typography hierarchy
   - color usage
   - card variants
   - form patterns
   - table patterns
3. Build a consistent design system FIRST before implementing pages
4. Preserve visual consistency across all pages
5. Match the screenshots as accurately as possible

Do NOT ignore screenshots.

Do NOT redesign the product.

Your job is:
- faithfully implement the design
- improve maintainability
- improve scalability
- improve responsiveness

---

# TECH STACK

Use:
- React
- Vite
- TypeScript
- Tailwind CSS
- React Router
- React Hook Form
- Zod
- Recharts
- Lucide React

Do NOT use:
- Next.js
- class components
- Bootstrap
- Material UI
- styled-components
- CSS modules
- inline CSS

---

# PROJECT STRUCTURE

Create scalable startup-grade architecture.

Use this structure:

src/
  components/
    ui/
    shared/
    forms/
    dashboard/
    tables/
    charts/
    layouts/
  pages/
  layouts/
  hooks/
  routes/
  services/
  lib/
  utils/
  constants/
  types/
  data/
  assets/
  styles/

---

# IMPLEMENTATION PRIORITY

IMPORTANT:
Implement page-by-page.

Do NOT generate the entire app at once.

Workflow:
1. Analyze screenshots
2. Create design tokens
3. Create reusable UI system
4. Implement layouts
5. Implement pages incrementally

---

# DESIGN SYSTEM REQUIREMENTS

Before implementing pages, generate:

## Typography System
- heading sizes
- body sizes
- label sizes
- font weights
- line heights

## Color Tokens
- primary
- secondary
- success
- warning
- danger
- neutral
- border
- background

## Spacing System
Consistent spacing scale.

## Shadows
Reusable shadow tokens.

## Radius System
Consistent rounded corners.

---

# UI COMPONENT REQUIREMENTS

Create reusable components for:

## Basic UI
- Button
- Input
- Textarea
- Select
- Checkbox
- Radio
- Badge
- Avatar
- Tooltip
- Tabs
- Modal
- Drawer
- Dropdown
- Pagination
- Toast

## Layout Components
- Sidebar
- Navbar
- Dashboard Layout
- Auth Layout
- Page Header
- Section Container

## Data Components
- Table
- Data Card
- Analytics Card
- Empty State
- Skeleton Loader
- Status Badge

## Form Components
- Form Wrapper
- Form Field
- Form Error
- Multi-step Form

---

# RESPONSIVENESS

Support:
- mobile
- tablet
- desktop

Requirements:
- responsive sidebar
- mobile drawer navigation
- responsive tables
- responsive grids
- responsive forms

The app must feel polished on mobile.

---

# CODE QUALITY RULES

Must:
- use TypeScript properly
- create reusable abstractions
- avoid duplicated code
- use semantic HTML
- separate UI and business logic
- use hooks cleanly
- maintain readable folder structure

Do NOT:
- dump large code into one file
- hardcode repeated values
- create messy Tailwind classes
- ignore accessibility
- skip loading states
- skip empty states

---

# STATE MANAGEMENT

Use:
- local state when possible
- Context API or Zustand only if needed

Prepare architecture for:
- authentication
- organizer session
- participant session
- admin session
- dark mode
- notifications

---

# DATA LAYER

Use mock JSON data first.

Create:
- typed interfaces
- reusable service layer
- API abstraction
- reusable fetch helpers

Prepare for future backend integration.

---

# PAGES TO IMPLEMENT

## Public Pages
- Landing Page
- Event Detail
- Checkout
- Payment Success
- My Events

## Organizer Pages
- Organizer Dashboard
- Create Event
- Participant Management
- Settlement Dashboard
- Refund Tracking

## Admin Pages
- Organizer Approval
- Fraud Monitoring
- Transaction Monitoring
- Support Dashboard

## Auth Pages
- Login
- Register

---

# DASHBOARD UX

Dashboard should feel:
- modern SaaS
- fintech-grade
- lightweight
- clean
- highly usable

Use:
- analytics cards
- status badges
- modern tables
- charts
- filters
- search
- pagination

---

# TAILWIND RULES

Use:
- utility-first approach
- reusable utility patterns
- consistent spacing
- proper hover/focus states
- clean class ordering

Avoid:
- excessive nested wrappers
- inconsistent spacing
- random colors
- arbitrary sizing without reason

---

# ACCESSIBILITY

Ensure:
- keyboard navigation
- proper labels
- focus states
- semantic structure
- accessible forms

---

# PERFORMANCE

Optimize:
- component reusability
- rendering efficiency
- lazy-loaded routes
- minimal unnecessary re-renders

---

# FINAL EXPECTATION

The final result should:
- look production-ready
- feel like a real startup product
- be scalable for long-term development
- be maintainable by a real engineering team
- preserve the original Figma design accurately

Act like a senior engineer building a real startup MVP, not a prototype generator.