---
paths: ["site/**", "backend/internal/plugins/trackers/**", "backend/internal/plugins/clients/**", "backend/internal/plugins/notifiers/**", "backend/cmd/server/main.go"]
blocking: false
---
# Marketing site (Astro, marauder.cc)

- Canonical origin, brand name, social handles and author come from `SITE` in `src/data/seo.ts`. Absolute URLs (canonical, OG, JSON-LD, sitemap) are built from `SITE.url`, never from a hard-coded origin. Mentioning the domain in prose is fine.
- `SITE.software.version` and the version in `src/pages/install.astro` are written by the release workflow only. `releaseDate` is the original publish date and is never bumped.
- `src/data/trackers.ts`, `clients.ts` and `notifiers.ts` list exactly the plugins the server registers (the blank imports in `backend/cmd/server/main.go`). An entry is removed only when its plugin is gone. A tracker's `status` is `alpha` until its supported workflow was verified end to end against the real service, with a live account only where the workflow uses one (public trackers such as Rutor and NNM-Club need none).
- Feature claims on the site match shipped behaviour on master. No planned feature is described as available, and no example output, statistic or screenshot is invented.
- Comparison pages (`src/pages/vs/*`) state facts about other projects that can be checked against their public docs; no unverifiable claims about them.
- Every page goes through `layouts/Page.astro` so `BaseHead` and `JsonLd` are emitted. A new page has a title and description.
- `src/pages/ru.astro` is the Russian landing page; a change to the English landing copy that adds or removes a section changes it too.
