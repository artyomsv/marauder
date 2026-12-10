---
paths: ["frontend/src/**", "frontend/index.html", "frontend/package.json"]
blocking: false
---
# Frontend (React 19 + Vite + Tailwind 4 + shadcn) rules

## Data
- Server calls go through `lib/api.ts` (`api` wrapper, `ApiError`). No direct `fetch` in components or hooks.
- Server state lives in React Query. New query keys come from `lib/queryKeys.ts` (`QK.*`); no new inline key arrays.
- Live updates arrive through the one app-wide SSE connection (`EventStreamProvider` / `useEventStream`); routing into the cache and stores happens only in `lib/events-stream.ts` `applyEvent`. No second `EventSource`.
- Data that SSE already delivers is polled only while `useSseStatus.connected` is false (`DeliveryStatus`). Screens with no event feed (`Audit`, `System`) may poll on an interval.
- Global UI state is a zustand store in `lib/`.
- New or changed bulk actions fan out per-item calls through `mapWithConcurrency` from `lib/concurrency.ts` with at most 4 in flight, not an unbounded `Promise.all` over a selection (the Topics page's pause/resume/delete `bulk` still does; a change to it moves it over).
- A control whose backend capability may be missing (`supports_*` on `/system/info` trackers or clients, read through `useSystemInfo`) is hidden or disabled when unsupported, not offered and left to fail.
- A form submits the value its visible control shows. A hidden or locked field must not send a stored value the server would reject (see how `TopicForm` sends `replaceDeleteData`).
- No placeholder data rendered as real: a missing poster hides the `<img>`, a failed load shows an error state or `—`, never a stock image or made-up value.

## UI
- Every user-visible string goes through `useT()` with a key added to both `i18n/en.ts` and `i18n/ru.ts` in the same change.
- Icons come from `lucide-react` only; no emoji as UI icons, no other icon set.
- `components/ui/*` are shadcn primitives and are not hand-edited; add variants by composition.
- A modal or drawer that must escape a blurred or transformed ancestor renders through a Radix portal (see `MobileNav`).
- Imports use the `@/` alias for `src/`.

## Code shape
- Object shapes are declared with `interface`, not `type` aliases. 2-space indent.
- A component file stays under 250 lines; a change that grows an already oversized file (`Credentials.tsx`, `Clients.tsx`, `TopicForm.tsx`) extracts at least what it adds.
- New response types in `lib/api.ts` and component-local interfaces carry no `Dto`/`View`/`Payload` suffix (`CredentialView` predates this).
- Tests are Vitest + Testing Library + `userEvent`, co-located as `*.test.tsx` next to the component.
