# Working on Hense

- Read [CONTRIBUTING.md](CONTRIBUTING.md) and the relevant [architecture notes](docs/architecture.md). Keep changes small and review all callers of shared code.
- Go handlers live in `reader/`, migrations in `database/migrations/`, React and Inertia in `resources/js/`. Keep public pages server-rendered. Reuse the compact dark UI, existing components and keyboard behaviour.
- Preserve the required public conversation link, four-message snapshot, guest preview, signed-in original link and unavailable-post notice. Keep follower counts and liker identities private. Authentication uses verified email and passkeys.
- Use synthetic chats and Mailpit locally. Never include real credentials, private links or personal data in fixtures, screenshots, logs or prompts. Preserve the isolated browser, outbound allowlist and signed-out verification.
- Run `npm run dev` after changes and `npm run seed` for demo data. Run the [relevant checks](docs/development.md#checks) and report what passed or could not run. Add tests for changed behaviour. Do not edit generated builds or directly change the live database.
- Work on a branch. A merge to main deploys production. Leave deployment and repository settings to maintainers.
