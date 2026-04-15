# Frontend Portal Design

## Overview

This document defines the first frontend for the project filesystem platform.

The frontend is a separately deployed single-page application that connects to the existing backend API at `http://127.0.0.1:9424`. It is designed as an integrated portal rather than a narrow admin console, but it remains strictly aligned with the currently implemented backend API surface.

The first release must support:

- project creation
- workspace template initialization
- policy version lookup
- workspace tree browsing
- file metadata lookup and history lookup
- content-object upload
- explicit commit submission
- file lock operations
- skill submission
- job lookup
- exception ACL creation

The first release must not pretend to support APIs that do not exist. In particular, it should not implement file-content preview or in-browser file editing because the current backend does not expose file-content read APIs to the frontend.

## Constraints

- The frontend is deployed separately from the backend.
- The backend API endpoint is `http://127.0.0.1:9424`.
- Authentication is not unified; the backend requires four separate bearer tokens:
  - control
  - data
  - collection
  - admin
- The login experience must allow the user to enter all four tokens and the frontend must automatically attach the correct token based on the API surface being called.
- The frontend should stay within the existing backend API and should not require backend changes for v1.

## Recommended Architecture

## Option A: Pure SPA Calling The Backend Directly

The browser calls `http://127.0.0.1:9424` directly from JavaScript.

Pros:

- simplest implementation
- fewest deployment parts

Cons:

- likely CORS friction
- weaker production deployment flexibility
- backend host changes require direct client reconfiguration

## Option B: SPA Plus Thin Reverse Proxy

The frontend is built as a static SPA and deployed behind a lightweight reverse proxy such as Nginx. The browser talks to the frontend origin and API calls are proxied through `/api` to `http://127.0.0.1:9424`.

Pros:

- avoids direct browser-to-backend CORS problems
- keeps deployment clean and production-friendly
- allows backend address changes without rebuilding the SPA

Cons:

- adds a thin deployment layer

## Option C: Prototype-Only UI

Build the portal visually first without wiring the real API.

Pros:

- fastest visual iteration

Cons:

- does not satisfy the requirement to stay within the current API

## Recommendation

Use Option B.

This yields a production-friendly frontend with minimal operational complexity while preserving strict compatibility with the current API.

## Product Structure

The product is an integrated portal, but the information architecture should mirror the backend surfaces and the real operator workflow.

Top-level areas:

- Connect
- Overview
- Projects
- Workspace
- Operations

## Connect

Purpose:

- collect connection details
- store token configuration
- validate that the frontend can reach the backend

Fields:

- API base URL, default `http://127.0.0.1:9424`
- control token
- data token
- collection token
- admin token

Behavior:

- save the connection profile locally in the browser
- allow clearing or replacing the profile
- show per-surface readiness status

This is not a username-password login screen. It is a platform connection screen.

## Overview

Purpose:

- show current connection state
- provide a fast entry point into common tasks
- expose the last request and response summary

Content:

- current API endpoint
- token presence and validation status by surface
- current project shortcut
- quick actions
  - create project
  - initialize template
  - browse workspace
  - upload object
  - query job

## Projects

Purpose:

- create projects
- initialize workspace templates
- inspect current policy version

Capabilities:

- create a new project
- choose the active project
- submit `workspace-template:init`
- fetch current `policy-version/current`

The template editor in v1 should be JSON-first. It should not attempt to provide a full visual template designer.

## Workspace

Purpose:

- browse the workspace tree
- inspect directory and file metadata
- view file version history
- prepare commit operations

Important correction based on current code:

The backend now supports directory tree APIs:

- `GET /projects/{project_id}/files/children`
- `GET /projects/{project_id}/files/tree`

So the frontend can implement a real workspace tree browser.

However, the backend still does not expose file-content retrieval. Therefore the workspace page is a metadata browser, not a document editor.

Main workspace interactions:

- load the root tree from `/workspace`
- expand folders
- select a node
- show node metadata
- if the node is a file, also load `history`

Displayed metadata:

- `path`
- `entry_type`
- `logical_file_id`
- `file_version_id`
- `content_ref`
- `snapshot_id`

## Operations

Purpose:

- perform active data and admin actions that are not passive browsing

This area contains four panels:

- Commit Studio
- Locks
- Skills
- Admin

### Commit Studio

The UI is a commit orchestrator rather than an editor.

Flow:

1. upload a content object
2. receive `content_ref`
3. compose commit payload with `base_snapshot_id`
4. submit explicit commit
5. refresh workspace metadata after success

The only supported operation in v1 is `update_file`, matching the current backend implementation.

### Locks

Capabilities:

- acquire lock
- renew lock
- release lock
- force-release lock

The UI must clearly separate:

- data-surface lock actions
- admin-surface force-release action

### Skills

Capabilities:

- submit a skill manifest
- display whether the submission was accepted or deduplicated

### Admin

Capabilities:

- create exception ACL
- query asynchronous job state

## Layout

The recommended layout is a three-pane shell.

Left pane:

- global navigation
- project switcher
- workspace tree

Center pane:

- primary working surface for the active page

Right pane:

- context panel
- active project id
- selected path
- latest snapshot id
- latest request result
- error details

This layout reinforces that the product is a working console rather than a simple CRUD dashboard.

## Visual Direction

The portal should feel like an engineering control surface rather than a generic admin template.

Recommended visual direction:

- graphite and slate as base tones
- industrial blue as the working accent
- safety orange for conflict, stale state, and lock-required signals
- subtle blueprint or grid texture in large surfaces
- strong monospace treatment for ids, paths, snapshot references, and token-surface labels

Avoid:

- soft consumer-app styling
- overly rounded dashboard aesthetics
- pretending this is a cloud drive

## Frontend Technology

- React
- Vite
- TypeScript
- TanStack Query for server state
- a lightweight client-side state store for active project, selected node, and connection profile

The repository currently has no frontend project, so the frontend should be created as a new isolated app within this repo rather than blended into the Go server structure.

## Routing

Suggested routes:

- `/connect`
- `/app/overview`
- `/app/projects`
- `/app/workspace`
- `/app/operations`

## API Client Design

Create four surface-aware clients:

- `controlClient`
- `dataClient`
- `collectionClient`
- `adminClient`

They share:

- one base URL
- one request abstraction

They differ by:

- bearer token source

Page components should call the correct surface client and should not manually manage bearer tokens.

## Data Flow

### Initial Connection

1. read saved connection profile
2. construct surface clients
3. navigate into the application shell

### Workspace Tree

1. fetch root tree for `/workspace`
2. render folders and files
3. when selecting a file, fetch `by-path` and `history`
4. after commit success, refresh tree and selected node data

### Commit Flow

1. upload content object
2. store `content_ref`
3. collect `base_snapshot_id`, target path, and author information
4. submit commit
5. on success, refresh workspace data

### Lock Flow

1. acquire lock for path
2. store returned `lock_id` and `token`
3. allow renew or release
4. if a commit returns `lock_required`, guide the user into this flow

## Error Handling

Errors must be visible and actionable.

Classify them into:

- connection errors
- authentication errors
- input validation errors
- business conflicts

Expected specialized handling:

- surface-specific unauthorized errors should identify which token failed
- `409 conflict` should display both `base_snapshot_id` and `current_snapshot_id`
- `lock_required` should show the exact path
- all responses should be visible in a request console for troubleshooting

## Testing Strategy

### Unit Tests

- API client token routing
- request payload assembly
- response and error normalization

### Component Tests

- connection form
- workspace tree
- metadata panel
- commit composer
- lock actions

### End-To-End Tests

- connect to platform
- create project
- initialize workspace
- browse workspace tree
- query file metadata
- upload object
- submit commit
- perform a lock workflow

## Non-Goals For V1

- file-content preview
- in-browser file editing
- drag-and-drop desktop-like filesystem behavior
- visual workspace-template designer
- multi-user role management

## Delivery Guidance

Implementation should proceed in two phases:

### Phase 1

- frontend app scaffolding
- connection screen
- shared shell
- surface-aware API clients

### Phase 2

- projects page
- workspace tree and metadata panels
- commit studio
- operations panels
- deployment proxy configuration

This sequencing creates a usable frontend quickly while preserving clear vertical slices.