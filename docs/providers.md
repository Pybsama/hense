# Conversation providers

For supported shares, Hense checks the public path without query parameters or fragments. The full link stays on the post for signed-in readers. Extra parameters do not create a second post for the same author. Known credential, invitation and redirect parameters are rejected. Only share URLs intended for public use.

Hense verifies links signed out and requires a conversation. It never accepts a title or a successful HTTP status as proof. It saves up to four text messages on publication. Apps and other interactive content remain at the source.

- ChatGPT, Claude, Codex, Gemini, Grok, Perplexity and v0 have been checked with live public examples. Access can vary by provider, region and page layout.
- Cursor public transcripts still need a live test with a working public link. Sign-in or human verification screens stop the import.
- Lovable, Replit and Bolt have experimental checks that require readable message pairs. Published websites, project previews without a transcript and invitations are insufficient. No working public example has been established.
- T3 Code guest sessions and discontinued OpenCode links are unsupported.

Codex snapshots use chatgpt.com/s/cx_ links. Their public pages expose separate user bubbles and final answers. Hense keeps the first four visible messages in order, including consecutive prompts. It skips command output and file diffs. The local test uses a synthetic transcript so it can run without contacting a provider.

Claude uses full Chromium in a virtual display inside the inspector. It opens a public share in a new signed-out browser and reads only the matching snapshot response. The reader requires an explicit public flag and a matching share ID, and skips tool output, reasoning and account metadata. Publication repeats the public check while keeping the saved preview unchanged. An access challenge stops the import. The CLI uses the same Docker display. The response format is undocumented and may change.

The link rules are shared by the composer, Go server and isolated browser in reader/providers.json. After changing them, run npm run dev. The operator CLI uses the same inspector logic. Check public links only with permission.

## Add a provider

1. Find a public, read-only transcript you can open signed out. A live workspace, invitation or finished app alone is insufficient.
2. Add the narrowest host and path pattern to [the registry](../reader/providers.json). Keep it compatible with Go, JavaScript and PostgreSQL. Declare only the asset hosts the reader needs.
3. For ordinary pages, supply user and assistant selectors. For custom extraction, follow [the existing reader](../scripts/chat.mjs). Keep the outbound proxy and redirect checks in place. Stop on sign-in or a verification challenge.
4. Add valid and invalid examples to [the Go tests](../reader/providers_test.go) and synthetic markup to [the browser tests](../scripts/transcript.test.mjs). Check ordering, missing answers, hidden content and the four-message limit. Keep real chats, tokens and cookies out of fixtures.
5. Update the Explore list in [Feed.tsx](../resources/js/pages/Feed.tsx) when the integration is ready. Add a licensed icon and attribution if available. Rebuild and run [the checks](development.md#checks).

For an optional manual check, run `node scripts/chat.mjs check 'SHARE_URL'` locally. Use `import` in place of `check` to create a local post. Keep provider support marked experimental until someone verifies a permitted live example.

## Model tags

After a public chat is verified, select an optional suggestion or choose More models. Search by model name across providers. Choose up to three tags or click a selected tag to remove it. Hense does not infer a model from a chat URL.

The composer loads a local list only when a preview is present. The server validates selections against that same list. To update it, run `npm run models:refresh` followed by `npm run dev`. This is a manual refresh. The script reads the [models.dev chat catalog](https://models.dev/api.json?type=chat), filters for text models from selected providers, removes duplicate names and preserves older tag labels for drafts. The catalog license is in reader/models.LICENSE. No drafts or chat URLs go to models.dev.
