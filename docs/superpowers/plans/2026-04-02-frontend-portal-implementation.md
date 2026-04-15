# Frontend Portal Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a separately deployed frontend portal for the project filesystem platform that connects to `http://127.0.0.1:9424`, supports four-surface token entry, and exposes the currently implemented backend workflows including workspace tree browsing.

**Architecture:** Create a new React + Vite + TypeScript frontend app inside the repository, add surface-aware API clients and local connection-profile storage, then implement the portal shell and its main vertical slices: connect, projects, workspace tree and metadata, commit studio, and operations center. Deploy the SPA behind Nginx with `/api` reverse proxy support so the browser can use one frontend origin while targeting the remote backend cleanly.

**Tech Stack:** React, Vite, TypeScript, TanStack Query, React Router, Vitest, Testing Library, Playwright, Nginx

---

### Task 1: Scaffold The Frontend App

**Files:**
- Create: `frontend/package.json`
- Create: `frontend/tsconfig.json`
- Create: `frontend/vite.config.ts`
- Create: `frontend/index.html`
- Create: `frontend/src/main.tsx`
- Create: `frontend/src/App.tsx`
- Create: `frontend/src/styles/global.css`
- Create: `frontend/src/test/setup.ts`

- [ ] **Step 1: Write the failing test**

Create a smoke test:

```tsx
import { render, screen } from "@testing-library/react";
import { App } from "../App";

test("renders the connect entry point", () => {
  render(<App />);
  expect(screen.getByText(/connect to platform/i)).toBeInTheDocument();
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd frontend && npm test -- --runInBand`
Expected: FAIL because the frontend app does not exist yet.

- [ ] **Step 3: Write minimal implementation**

Add the Vite React app scaffold and render a minimal `Connect to Platform` entry screen.

- [ ] **Step 4: Run test to verify it passes**

Run: `cd frontend && npm test -- --runInBand`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add frontend
git commit -m "feat: scaffold frontend portal app"
```

### Task 2: Add Connection Profile And Surface Clients

**Files:**
- Create: `frontend/src/lib/storage/connectionProfile.ts`
- Create: `frontend/src/lib/api/types.ts`
- Create: `frontend/src/lib/api/http.ts`
- Create: `frontend/src/lib/api/clients.ts`
- Create: `frontend/src/features/connect/ConnectPage.tsx`
- Create: `frontend/src/features/connect/ConnectPage.test.tsx`
- Modify: `frontend/src/App.tsx`

- [ ] **Step 1: Write the failing tests**

Add tests that verify:
- the connect form accepts base URL plus four tokens
- submitting the form persists a connection profile
- surface clients attach the correct bearer token for each request

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd frontend && npm test -- --runInBand`
Expected: FAIL because connection storage and surface-aware clients do not exist.

- [ ] **Step 3: Write minimal implementation**

Implement:
- connection-profile type and local storage helpers
- four surface clients: `controlClient`, `dataClient`, `collectionClient`, `adminClient`
- connect page with default base URL `http://127.0.0.1:9424`

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd frontend && npm test -- --runInBand`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add frontend/src
git commit -m "feat: add connection profile and surface api clients"
```

### Task 3: Build The Shell And Navigation

**Files:**
- Create: `frontend/src/app/router.tsx`
- Create: `frontend/src/components/layout/AppShell.tsx`
- Create: `frontend/src/components/layout/Sidebar.tsx`
- Create: `frontend/src/components/layout/ContextPanel.tsx`
- Create: `frontend/src/features/overview/OverviewPage.tsx`
- Create: `frontend/src/features/overview/OverviewPage.test.tsx`
- Modify: `frontend/src/App.tsx`

- [ ] **Step 1: Write the failing test**

Add a test that expects:
- app shell navigation items to render after a saved connection exists
- overview page to show the configured API endpoint

- [ ] **Step 2: Run test to verify it fails**

Run: `cd frontend && npm test -- --runInBand`
Expected: FAIL because the shell and route structure do not exist.

- [ ] **Step 3: Write minimal implementation**

Implement:
- route structure
- shell layout
- left navigation
- right context panel
- overview page

- [ ] **Step 4: Run test to verify it passes**

Run: `cd frontend && npm test -- --runInBand`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add frontend/src
git commit -m "feat: add frontend portal shell"
```

### Task 4: Add Projects Vertical Slice

**Files:**
- Create: `frontend/src/features/projects/projectsApi.ts`
- Create: `frontend/src/features/projects/ProjectsPage.tsx`
- Create: `frontend/src/features/projects/ProjectsPage.test.tsx`
- Create: `frontend/src/features/projects/templateEditor.tsx`
- Modify: `frontend/src/app/router.tsx`

- [ ] **Step 1: Write the failing tests**

Add tests that expect:
- project creation form submission
- template initialization submission
- current policy version fetch for the active project

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd frontend && npm test -- --runInBand`
Expected: FAIL because the projects slice does not exist.

- [ ] **Step 3: Write minimal implementation**

Implement:
- project creation form
- active project selection
- template JSON editor
- policy version fetch card

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd frontend && npm test -- --runInBand`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add frontend/src/features/projects frontend/src/app/router.tsx
git commit -m "feat: add projects management workflow"
```

### Task 5: Add Workspace Tree And Metadata Flow

**Files:**
- Create: `frontend/src/features/workspace/workspaceApi.ts`
- Create: `frontend/src/features/workspace/WorkspacePage.tsx`
- Create: `frontend/src/features/workspace/WorkspaceTree.tsx`
- Create: `frontend/src/features/workspace/MetadataPanel.tsx`
- Create: `frontend/src/features/workspace/WorkspacePage.test.tsx`
- Modify: `frontend/src/app/router.tsx`

- [ ] **Step 1: Write the failing tests**

Add tests that expect:
- `/workspace` tree data to render
- selecting a node to display metadata
- selecting a file to trigger history lookup

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd frontend && npm test -- --runInBand`
Expected: FAIL because the workspace slice does not exist.

- [ ] **Step 3: Write minimal implementation**

Implement:
- `files/tree` query
- tree rendering
- node selection
- metadata panel
- file history panel

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd frontend && npm test -- --runInBand`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add frontend/src/features/workspace frontend/src/app/router.tsx
git commit -m "feat: add workspace tree browser"
```

### Task 6: Add Commit Studio

**Files:**
- Create: `frontend/src/features/operations/commit/CommitStudio.tsx`
- Create: `frontend/src/features/operations/commit/CommitStudio.test.tsx`
- Create: `frontend/src/features/operations/commit/commitApi.ts`
- Modify: `frontend/src/features/workspace/WorkspacePage.tsx`

- [ ] **Step 1: Write the failing tests**

Add tests that expect:
- content-object upload
- commit request assembly
- conflict response rendering
- lock-required response rendering

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd frontend && npm test -- --runInBand`
Expected: FAIL because the commit studio does not exist.

- [ ] **Step 3: Write minimal implementation**

Implement:
- upload form
- commit payload form
- request result panel
- refresh hooks after commit success

- [ ] **Step 4: Run tests to verify it passes**

Run: `cd frontend && npm test -- --runInBand`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add frontend/src/features/operations/commit frontend/src/features/workspace/WorkspacePage.tsx
git commit -m "feat: add commit studio workflow"
```

### Task 7: Add Locks, Skills, And Admin Operations

**Files:**
- Create: `frontend/src/features/operations/locks/LocksPanel.tsx`
- Create: `frontend/src/features/operations/skills/SkillsPanel.tsx`
- Create: `frontend/src/features/operations/admin/AdminPanel.tsx`
- Create: `frontend/src/features/operations/OperationsPage.tsx`
- Create: `frontend/src/features/operations/OperationsPage.test.tsx`
- Create: `frontend/src/features/operations/operationsApi.ts`
- Modify: `frontend/src/app/router.tsx`

- [ ] **Step 1: Write the failing tests**

Add tests that expect:
- lock acquire, renew, and release actions
- skill submission result rendering
- job lookup rendering
- exception ACL submission

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd frontend && npm test -- --runInBand`
Expected: FAIL because the operations center does not exist.

- [ ] **Step 3: Write minimal implementation**

Implement:
- locks panel
- skills panel
- admin panel
- one operations page with sectional layout

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd frontend && npm test -- --runInBand`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add frontend/src/features/operations frontend/src/app/router.tsx
git commit -m "feat: add operations center"
```

### Task 8: Add Request Console And Error System

**Files:**
- Create: `frontend/src/components/requests/RequestConsole.tsx`
- Create: `frontend/src/lib/errors/normalizeError.ts`
- Create: `frontend/src/lib/errors/normalizeError.test.ts`
- Modify: `frontend/src/components/layout/ContextPanel.tsx`
- Modify: relevant feature slices

- [ ] **Step 1: Write the failing tests**

Add tests that expect:
- unauthorized errors to identify the failing surface
- conflict errors to expose both snapshot ids
- lock-required errors to expose the path

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd frontend && npm test -- --runInBand`
Expected: FAIL because no shared error normalizer exists.

- [ ] **Step 3: Write minimal implementation**

Implement:
- error normalization
- request console
- context-panel integration

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd frontend && npm test -- --runInBand`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add frontend/src/components frontend/src/lib/errors
git commit -m "feat: add request console and error handling"
```

### Task 9: Add Deployment And Frontend Docs

**Files:**
- Create: `frontend/Dockerfile`
- Create: `frontend/nginx.conf`
- Create: `deploy/frontend/docker-compose.yml`
- Modify: `README.md`
- Modify: `README_ch.md`
- Modify: `docs/runbooks/local-dev.md`
- Modify: `docs/runbooks/local-dev_ch.md`

- [ ] **Step 1: Write the failing verification target**

Define expected behavior:
- frontend build succeeds
- nginx proxies `/api` to the backend host
- static frontend can be served independently

- [ ] **Step 2: Run verification to show it is not yet possible**

Run: `cd frontend && npm run build`
Expected: FAIL because deployment assets are not complete yet.

- [ ] **Step 3: Write minimal implementation**

Implement:
- production Dockerfile
- nginx reverse proxy config
- frontend deployment compose example
- docs for using the portal against `127.0.0.1:9424`

- [ ] **Step 4: Run verification to show it works**

Run:
- `cd frontend && npm run build`
- `docker build -t project-filesystem-frontend ./frontend`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add frontend deploy README.md README_ch.md docs/runbooks
git commit -m "feat: add frontend deployment setup"
```

### Task 10: End-To-End Frontend Verification

**Files:**
- Create: `frontend/playwright.config.ts`
- Create: `frontend/tests/e2e/connect-and-workspace.spec.ts`
- Modify as needed based on verification findings

- [ ] **Step 1: Write the failing e2e scenario**

Cover:
- connect with four tokens
- create project
- initialize template
- browse tree
- inspect file metadata

- [ ] **Step 2: Run the scenario to verify it fails**

Run: `cd frontend && npm run test:e2e`
Expected: FAIL because the end-to-end harness does not exist yet.

- [ ] **Step 3: Write minimal implementation**

Add:
- Playwright setup
- one happy-path portal scenario

- [ ] **Step 4: Run final verification**

Run:
- `cd frontend && npm test -- --runInBand`
- `cd frontend && npm run build`
- `cd frontend && npm run test:e2e`

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add frontend
git commit -m "test: add frontend end-to-end coverage"
```