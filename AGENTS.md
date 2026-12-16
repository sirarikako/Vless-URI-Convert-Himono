# Development rules

- Use the upstream Mihomo converter as the source of truth; pin the upstream commit.
- Keep all node input, output and processing in the browser. No analytics, remote subscription fetching, telemetry or persistence of node credentials.
- Use synthetic fixtures only; never commit live credentials or print user input to logs.
- Keep GPL-3.0 obligations, attribution and corresponding source/build instructions intact.
- Use independent commits for scoped changes, draft PRs, and CI before merging.
- W0 is a feasibility gate: compare native and JS/WASM results, record size and dependency/build blockers. Do not claim compatibility until tested.
- Subsequent work: browser bridge, UI, YAML export, template merge, integration tests, Pages and offline packaging.
- Never deploy unverified builds or automatically merge upstream upgrades.
