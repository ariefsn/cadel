---

# Frontend Engineering Rules

*SvelteKit (SPA Mode) + GraphQL + urql + GraphQL Code Generator*

---

## 1. Core Stack

Frontend stack:

* SvelteKit (SPA mode only)
* TypeScript (strict mode enabled)
* GraphQL
* urql
* GraphQL Code Generator
* Atomic Design Pattern (Extended: includes Templates)

---

## 2. Application Mode (STRICT SPA)

This project runs in:

**SPA (Single Page Application) mode**

Rules:

* No SSR
* No `+page.server.ts`
* No server-side data fetching
* All GraphQL operations executed client-side
* No server-only hooks

All data fetching must occur in browser runtime.

---

## 3. Folder Structure

```text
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
    user/
      queries.graphql
      mutations.graphql
  generated/
```

---

## 4. Atomic Design Rules (STRICT)

### 4.1 Dependency Flow

```text
ui → atoms → molecules → organisms → templates → routes
```

Layer skipping is forbidden.

---

### 4.2 Import Restrictions

Hard rules:

* ❌ Routes must NOT import from `ui/`
* ❌ Routes must NOT import from `atoms/`
* ❌ Routes must NOT import from `molecules/`
* ❌ Routes must NOT import from `organisms/`
* ❌ Molecules must NOT import from organisms/templates
* ❌ Atoms must NOT import from molecules/organisms/templates

Allowed:

* Atoms → may import from `ui`
* Molecules → may import from atoms
* Organisms → may import from molecules
* Templates → may import from organisms
* Routes → may import from templates only

No layer skipping allowed.

---

## 5. Component Responsibilities

### 5.1 UI (`ui/`)

* Low-level primitives
* No business logic
* No GraphQL usage
* Must not be used directly in routes
* Must be wrapped in atomic layer

---

### 5.2 Atoms

* Presentational only
* No business logic
* No GraphQL
* No global state
* Stateless whenever possible

---

### 5.3 Molecules

* Combine atoms
* Small local UI state allowed
* No API calls
* No GraphQL usage
* No cross-domain orchestration

---

### 5.4 Organisms

* Compose molecules
* Represent complex UI sections
* Accept data via props
* No GraphQL calls
* No API usage
* No global orchestration logic

---

### 5.5 Templates

Templates define page structure/layout.

Responsibilities:

* Arrange organisms into layout structure
* Handle layout concerns (spacing, structure, composition)
* No GraphQL calls
* No direct API usage
* No business logic
* No global state logic

Templates are structural containers only.

---

### 5.6 Routes (Pages)

Routes are responsible for:

* Executing GraphQL queries/mutations
* Managing loading state
* Managing error state
* Orchestrating data
* Passing typed data into templates

Routes are the ONLY place allowed to call GraphQL hooks.

Routes may import from:

```text
atomic/templates/*
```

Only.

---

## 6. GraphQL Rules

### 6.1 Operation Location

All GraphQL operations must live in:

```text
src/graphql/{entity}/
```

Example:

```text
src/graphql/user/queries.graphql
src/graphql/user/mutations.graphql
```

---

### 6.2 No Inline Queries

Forbidden:

```ts
const query = `
  query Users {
    users { id name }
  }
`
```

All operations must be stored in `.graphql` files.

---

## 7. GraphQL Code Generator Rules

Using:

GraphQL Code Generator

### 7.1 Generated Output

* All generated types must go to:

```text
src/generated/
```

* Generated files are read-only.
* Never manually edit generated files.

---

### 7.2 Strict Typing Rules

* Always use generated types.
* Never manually define GraphQL response types.
* Never use `any`.
* Never cast blindly.
* Use generated documents with urql.

---

### 7.3 Development Flow

1. Create `.graphql` operation
2. Run codegen
3. Use generated types in route
4. Pass typed data to templates
5. Templates pass to organisms

Run:

```bash
pnpm generate:gql
```

(or project-specific equivalent)

---

## 8. urql Usage Rules

Using:

urql

Rules:

* urql client must be configured centrally.
* Do not create ad-hoc clients inside components.
* GraphQL calls allowed only in routes.
* Always handle:

  * loading
  * error
  * data

Error state must never be ignored.

---

## 9. State Management Rules

* Prefer local state.
* Use Svelte stores only for shared cross-route state.
* Stores must not execute GraphQL calls.
* No business logic inside stores.
* No API logic inside stores.

---

## 10. Naming Conventions

* Atoms: `AppButton.svelte`
* Molecules: `UserCard.svelte`
* Organisms: `UserListSection.svelte`
* Templates: `UserPageTemplate.svelte`
* GraphQL files: `queries.graphql`, `mutations.graphql`
* Stores: `{entity}.store.ts`

PascalCase for components.

---

## 11. Clean Code Rules

* No business logic in UI layers.
* No GraphQL calls outside routes.
* No inline GraphQL.
* No layer skipping.
* Keep components small and composable.
* Generated files are read-only.

---

## 12. AI Enforcement Rules

When AI generates frontend code, it MUST:

* Respect strict atomic layering including Templates.
* Ensure routes import from templates only.
* Place GraphQL operations in `src/graphql/`.
* Use GraphQL Code Generator types.
* Never write inline queries.
* Never use `any`.
* Never edit generated files.
* Keep GraphQL calls inside routes only.
* Respect SPA-only constraints.

---

This document is mandatory for all frontend implementation and refactoring.
