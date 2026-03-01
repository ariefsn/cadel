---

# ✅ Frontend Engineering Rules (Optimized for Sonnet)

**Stack: SvelteKit (SPA-only) + TypeScript strict + GraphQL + urql + GraphQL Code Generator + Extended Atomic Design**

This document is mandatory.

---

# 1. Application Mode — STRICT SPA

This project runs in strict SPA mode.

Hard constraints:

* ❌ No SSR
* ❌ No `+page.server.ts`
* ❌ No `+layout.server.ts`
* ❌ No server-only hooks
* ❌ No server-side data fetching
* ❌ No REST API calls
* ❌ No `fetch('/api/...')`

All data fetching MUST:

* Run in browser runtime
* Use GraphQL
* Use urql
* Use generated documents only

Every route MUST include:

```ts
export const ssr = false;
```

---

# 2. Folder Structure (Fixed)

```
src/
  routes/
  lib/
    components/
      ui/
      atomic/
        atoms/
        molecules/
        organisms/
        templates/
    graphql/
      {entity}/
        operations.gql.ts
        index.ts
      generated/
```

Example:
```
graphql/site/
  operations.gql.ts
  index.ts
```
graphql/site/operations.gql.ts:
```ts
export const GET_SITE = gql`
  query GetSite($id: ID!) {
    site(id: $id) {
      id
      name
    }
  }
`;
```

graphql/site/index.ts:
```ts
class SiteApi {
  client: Client;

  constructor(client: Client) {
    this.client = client;
  }

  getSite(id: string) {
    return this.client.query<GetSiteQuery, GetSiteQueryVariables>(GET_SITE, { id });
  }
}
```

Structure must not be modified.

---

# 3. Atomic Design — STRICT Dependency Flow

Dependency direction:

```
ui → atoms → molecules → organisms → templates → routes
```

Layer skipping is forbidden.

---

## 3.1 Import Rules

Routes:

* ❌ Must NOT import ui
* ❌ Must NOT import atoms
* ❌ Must NOT import molecules
* ❌ Must NOT import organisms
* ✅ May import templates only

Templates:

* ✅ May import organisms only

Organisms:

* ✅ May import molecules only

Molecules:

* ✅ May import atoms only
* ❌ Must NOT import organisms/templates

Atoms:

* ✅ May import ui only
* ❌ Must NOT import molecules/organisms/templates

ui:

* No dependency on atomic layers

---

# 4. Layer Responsibilities

## 4.1 UI

* Low-level primitives
* No business logic
* No GraphQL
* Not used directly in routes

## 4.2 Atoms

* Presentational only
* No business logic
* No GraphQL
* No global state
* Stateless whenever possible

## 4.3 Molecules

* Combine atoms
* Small local UI state allowed
* No GraphQL
* No API calls
* No orchestration logic

## 4.4 Organisms

* Compose molecules
* Accept data via props
* No GraphQL
* No API calls
* No global logic

## 4.5 Templates

* Layout structure only
* Arrange organisms
* No GraphQL
* No API
* No business logic
* No global state

## 4.6 Routes (ONLY orchestration layer)

Routes are the ONLY place allowed to:

* Execute GraphQL queries
* Execute GraphQL mutations
* Use urql hooks
* Manage loading state
* Manage error state
* Orchestrate data
* Pass typed props to templates

Routes must import templates only.

---

# 5. Dynamic Routes (SPA-Compliant)

Example:

```
routes/sites/[id]/
  +page.ts
  +page.svelte
```

Rules:

* Must include `export const ssr = false`
* Must not use server files
* Must not call REST
* Must not use inline GraphQL

Primary identifiers MUST use path params:

Correct:

```
/sites/[id]
```

Incorrect:

```
/sites?id=123
```

Query string allowed only for:

* Filters
* Sorting
* Pagination
* Optional UI state

---

# 6. GraphQL Rules

## 6.1 Operation Location

All operations must be stored in:

```
src/graphql/{entity}/
```

Example:

```
src/graphql/site/queries.graphql
src/graphql/site/mutations.graphql
```

## 6.2 Inline GraphQL Forbidden

Forbidden:

```ts
const query = `query {...}`
```

All operations must be `.graphql` files.

---

# 7. GraphQL Code Generator

Generated output:

```
src/generated/
```

Rules:

* Generated files are read-only
* Never edit generated files
* Never define manual response types
* Never use `any`
* Never cast blindly
* Always use generated documents
* Always use generated types

Development flow:

1. Create `.graphql`
2. Run `pnpm generate:gql`
3. Import generated document in route
4. Use urql hook
5. Pass typed data to template

---

# 8. urql Rules

* Client configured centrally
* No ad-hoc client creation
* GraphQL calls allowed in routes only
* Must handle:

  * loading
  * error
  * data

Error state must never be ignored.

---

# 9. State Management

* Prefer local state
* Use stores only for cross-route shared state
* Stores must NOT:

  * Execute GraphQL
  * Contain API logic
  * Contain business orchestration

---

# 10. Clean Code Enforcement

Forbidden anywhere outside routes:

* GraphQL calls
* REST fetch
* Inline queries
* Layer skipping
* Editing generated files
* Using `any`

Components must be:

* Small
* Typed
* Composable

---

# 11. AI Enforcement Contract

When generating code, AI MUST:

* Respect atomic layering strictly
* Ensure routes import templates only
* Place GraphQL operations in `src/graphql/`
* Use GraphQL Code Generator outputs
* Use urql in routes only
* Disable SSR in all routes
* Avoid REST calls
* Avoid inline queries
* Avoid `any`
* Never edit generated files

Violation of these rules is considered invalid output.

---