# Hense local build

Run from the hense directory with Docker Compose, Go 1.27 and Node 24.11+.

```sh
npm ci
npm run dev
```

Open [Hense](http://localhost:8097) in a recent browser with passkey support. Use localhost consistently. The previous loopback IP redirects there. The start script creates local secrets once, builds Go and React, migrates PostgreSQL and starts the web app, renderer, mail inbox and conversation inspector. Rerun after changing code. Stop with `docker compose down`. The database volume and local uploads persist.

## Try it

1. Choose Join Hense or New post. Use an address such as reader@example.test. All email is captured in [Mailpit](http://localhost:8027). Anyone with access to this local inbox can see the codes. Never use it for production.
2. Enter the code, create a passkey, then choose a handle and name. To edit your avatar, bio or passkeys, open your profile and select Edit profile. After ten minutes, adding or removing a passkey prompts you to verify an existing passkey without signing out. Removing a key still signs out other sessions. Add a backup with a different authenticator. Recovery replaces all existing keys and invalidates other sessions.
3. Paste a public conversation link in New post. Hense checks the link automatically after you stop typing for 450 ms. Review the preview and optionally add text, model tags and one attachment. The local inspector reads the first four text messages at most. It checks access again at publication. Signed-in members can open the original from the post. Reusing the same link under one account opens its existing post.
4. JPG and PNG files are limited to 10 MiB and 24 megapixels. MP4 and WebM files are limited to 50 MiB. FFmpeg rewrites the video container without transcoding. Choose a browser-compatible codec. Uploads stay in storage/uploads. Author deletion removes the post and stops public access to its attachment.

## Reading and drafts

Click a post to open it. Use the share icon to copy its link. Authors can delete a post from the options menu. Use Load more for older posts.

The composer keeps a draft for the current account in this browser tab until publication or discard. Closing the tab ends that storage. Previews expire after 30 minutes and can be checked again. Daily cleanup removes expired preview and sign-in records and unreferenced uploads older than seven days.

## Social features

Guests can read inline previews and open replies. The full chat action opens sign-in. Hense omits the original URL from feed data and checks the session and source availability again at /original/{id}. The provider still controls access for people who already have the public URL. Sign in to like, reply or follow a member. Open Likes to revisit your own liked posts. The public view exposes only the total number of likes. Following shows posts from accounts you follow. There are no public follow counts. The local CLI author is not an account and cannot be followed.

Hover or focus an author to see their profile card, or tap on mobile. Click Replies in the feed to expand the thread. On a post page replies start open. Selecting a deep reply highlights its parent. Click the parent reference to go back to it. Drafts are stored per tab. Sending after sign-in requires another explicit submit.

## Providers

For supported shares, Hense checks the public path without query parameters or fragments. The full link stays on the post for signed-in readers. Extra parameters do not create a second post for the same author. Known credential, invitation and redirect parameters are rejected. Only share URLs intended for public use.

Hense verifies links signed out and requires a conversation. It never accepts a title or a successful HTTP status as proof. It saves up to four text messages on publication. Apps and other interactive content remain at the source.

- ChatGPT, Claude, Codex, Gemini, Grok, Perplexity and v0 have been checked with live public examples. Access can vary by provider, region and page layout.
- Cursor public transcripts still need a live test with a working public link. Sign-in or human verification screens stop the import.
- Lovable, Replit and Bolt have experimental checks that require readable message pairs. Published websites, project previews without a transcript and invitations are insufficient. No working public example has been established.
- T3 Code guest sessions and discontinued OpenCode links are unsupported.

Codex snapshots use chatgpt.com/s/cx_ links. Their public pages expose separate user bubbles and final answers. Hense keeps the first four visible messages in order, including consecutive prompts. It skips command output and file diffs. The local test uses a synthetic transcript so it can run without contacting a provider.

Claude uses full Chromium in a virtual display inside the inspector. It opens a public share in a new signed-out browser and reads only the matching snapshot response. The reader requires an explicit public flag and a matching share ID, and skips tool output, reasoning and account metadata. Publication repeats the public check while keeping the saved preview unchanged. An access challenge stops the import. The CLI uses the same Docker display. The response format is undocumented and may change.

The link rules are shared by the composer, Go server and isolated browser in reader/providers.json. After changing them, run npm run dev. The operator CLI uses the same inspector logic. Check public links only with permission.

## Model tags

After a public chat is verified, select an optional suggestion or choose More models. Search by model name across providers. Choose several tags or click a selected tag to remove it. Hense does not infer a model from a chat URL.

The composer loads a local list only when a preview is present. The server validates selections against that same list. To update it, run `npm run models:refresh` followed by `npm run dev`. This is a manual refresh. The script reads the [models.dev chat catalog](https://models.dev/api.json?type=chat), filters for text models from selected providers, removes duplicate names and preserves older tag labels for drafts. The catalog license is in reader/models.LICENSE. No drafts or chat URLs go to models.dev.

## Verification

```sh
npx playwright install chromium
go test ./...
npm run test:db
npm run types:check
TEST_CHAT='YOUR_PUBLIC_CHATGPT_OR_CLAUDE_SHARE_URL' node scripts/creator.mjs
npm test
```

The creator test uses a virtual authenticator, a temporary local account, generated media and the local inbox. Supply a public share you have permission to reuse. It exercises enrollment, sign-in, a backup passkey, revocation, publishing, video playback, author deletion, likes, follows, reply drafts through sign-in, nested discussions, guest access on touch and recovery. The normal smoke test expects a populated feed. The visibility test adds and removes a temporary record. Run these sequentially.

For a fresh empty database, create a post in the UI or use `node scripts/chat.mjs import 'SHARE_URL' 'Optional description'`. The CLI uses the reserved local handle. Use `node scripts/chat.mjs check 'SHARE_URL'` to check availability manually. HTTP 404 or 410 flags the source. Inconclusive checks leave the last status in place.

## Review changes

Explore finds people even if they have never posted. Select a tool to filter by provider. Search accepts a name, a handle with or without @, or words in a post or prompt. The phone tool row scrolls horizontally. Select its active chip to clear it.

Back reloads current permissions, then restores the open preview, discussion pages and scroll position. Search and tool filters work together. Guest replies need one final Send after sign-in. When two drafts share a parent, use Switch saved draft to see the other. Threads load 40 replies at a time. Notifications show the latest 50 direct replies and open the relevant branch. Share opens an editable X draft or copies the canonical hense.social post link. Those links require the public deployment.

Use the menu on another member’s profile or post to report or block. Manage blocked accounts on your own profile. Blocking also unfollows that person. Profile actions require both the stable profile ID and the displayed handle. A rename requires refreshing the page. A moderator sees Reports on their profile and can dismiss a report, remove a post or suspend an account. No real account is made a moderator automatically. The reviewer permission is the moderator flag on a user row in PostgreSQL. The moderation_log table retains decision IDs and times after a post is deleted.

### Local safeguards

- Email verification allows five guesses per code. Rolling ten-minute budgets allow five sends and fifteen checks per address. The direct network peer has ten times those limits. Configure a trusted proxy policy before putting the app behind a reverse proxy.
- The scheduler claims one overdue source each minute. It prioritizes viewed links after 24 hours. Uncertain checks retry after one hour, four hours and then daily. A confirmed loss hides the imported preview and URL, keeping the post and discussion. Restoring access shows the saved preview. Existing short links join their canonical group on successful verification. Daily cleanup prunes unused links older than a day and retries failed file removals.
- The browser is sandboxed. The local Docker profile in scripts/chromium.json adapts the [Moby default profile](https://github.com/moby/profiles/blob/main/seccomp/default.json) to permit clone, setns and unshare for Chromium. See scripts/chromium.LICENSE. Browser traffic uses a separate HTTPS tunnel restricted to provider hosts. Page downloads have a 32 MiB browser budget. The inspector handles two jobs at once. Uploads run one at a time in a separate container with no database credentials, external route or persistent storage.
- Opening someone else’s conversation records a member and day, with no post ID or transcript. Guest opens are a daily total. After 14 complete days the following query counts returning readers for the previous two complete weeks.

```sql
SELECT count(*) FROM (
  SELECT member FROM reads
  WHERE day >= current_date - 14 AND day < current_date
  GROUP BY member
  HAVING min(day) < current_date - 7 AND max(day) >= current_date - 7
) returning_members;
```

The database tests create and drop a separate schema on localhost. They cover concurrent attempts and publication, provider availability, canonical links and cleanup. The browser suite uses temporary accounts and Mailpit. It tests a failed refresh after sending, filters, blocked threads, reports, moderator access, mobile navigation and registration. The creator test also exercises a conflict between a guest draft and an existing member draft.

## Scope

Mailpit, local storage and localhost passkeys are for testing. Review provider permissions and deployment limits before expanding access. Claude is required for MVP. Cursor, Lovable, Replit and Bolt still need confirmed public transcripts.

## Production

A push to main triggers the Production workflow. GitHub Actions uses a dedicated SSH key with a forced command. The server checks that the requested commit matches main, builds a fresh release, runs TypeScript, browser parser and Go checks, and starts the Docker services. GitHub has no database, email or application keys. The workflow can also be run manually on main.

- The VPS has a public clone in `/opt/hense`. Its private `.env` supplies APP_KEY, DB_PASSWORD and RESEND_API_KEY. Keep these out of Git. The sender is hello@hense.social.
- The server copy of `deploy/release` is installed as `/usr/local/sbin/hense-release`. Install changes to this trusted entry point separately as an administrator. The Actions public key is restricted to that command. Configure HENSE_HOST as a repository variable and HENSE_KNOWN_HOSTS and HENSE_DEPLOY_KEY as Actions secrets.
- Caddy terminates HTTPS. Compose combines compose.yaml and compose.production.yaml with project name hense. Mailpit is excluded. Postgres uses a named volume. The additional compose.storage.yaml file enables private media storage in production. Keep the environment and recovery credentials separate from the repository.
- Check `/opt/hense-current` for the live release and `docker ps` for container status. A failed app health check attempts to restart the preceding release. This does not undo migrations. Keep schema changes backward compatible. Revert a bad commit on main to redeploy.

### Media and database recovery

Production uses a private gateway for the media/ prefix of the Nuremberg bucket hense-production-media. Only the gateway mounts /etc/hense/rclone.conf. The web service checks access before streaming files, including partial video reads. The gateway has no published ports. Local development keeps its filesystem storage. The production flag /etc/hense/storage-enabled requires a working gateway on deployment. Copy existing uploads before enabling it on a populated system.

The VPS uses restic and systemd. The trusted administrator installs deploy/backup and deploy/verify-restore as /usr/local/sbin/hense-backup and /usr/local/sbin/hense-verify-restore, plus the service and timer under /etc/systemd/system. The configure-storage script accepts the access and secret keys on separate lines via private stdin. It tests S3 before installing root-only configuration. Restore the original /etc/hense/restic-password on a replacement server before accessing existing backups. Keep an independent recovery copy in a secure place.

At 02:15 UTC the timer creates a PostgreSQL custom-format dump. Encrypted snapshots are retained for seven days locally and 14 daily, eight weekly and six monthly snapshots under database/ in the bucket. This covers PostgreSQL only. Media and environment secrets are separate. Check the latest job with `journalctl -u hense-backup`. Run `systemctl start hense-backup` for an extra backup. Use `hense-verify-restore` for the latest remote snapshot or `hense-verify-restore --local` for the local copy. Both use a temporary isolated database and leave production untouched.

For disaster recovery, source /etc/hense/restic.env as root and run `restic snapshots`, then `restic restore SNAPSHOT_ID --target /path/to/private-directory`. Use pg_restore with --exit-on-error against a new empty PostgreSQL database owned by hense. Verify it before redirecting the app.

### Public links and discovery

The server supplies page titles, canonical URLs, Open Graph and X tags in the initial HTML. Public posts with captions, profiles and the homepage include JSON-LD. Search results and private feeds are marked noindex. The sitemap lists the homepage, Explore, public posts and active profiles, up to 50,000 URLs. Split it into multiple files before reaching that limit.

The /og/ routes render 1200 × 630 PNG images on demand with a 128-entry memory cache. Public post and profile visibility is checked before each lookup. Cards use initials and public captions, never the source URL. The renderer uses DM Sans weights 500 and 680 from public/dm.woff2 (see public/DM-Sans-LICENSE.txt). The embedded PNGs in reader/cards are exports of the public SVGs at 187 px for the logo, 590 px for the Hense icon and 360 px for providers. Bump the version in reader/share.go after changing the template.
