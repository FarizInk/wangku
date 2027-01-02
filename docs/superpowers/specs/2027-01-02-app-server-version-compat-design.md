# App ↔ server version compatibility — design

Status: approved and built 2027-01-02 (conversation with Fariz).

## Why

The web app always comes from the server, so it never lags behind. What lags is an
APK installed on a phone. Other people may run this repo on their own servers and
update them rarely. Two things can then go wrong, and both should be visible instead
of silently breaking sync:

1. the server changed its API and the installed app is too old for it;
2. the app is newer than the server and needs API the server doesn't have yet.

On top of that, a phone should learn that a newer APK exists, without being forced to
install it.

Releases stay deliberate. A minor server fix is a push to `main` and ends up in
`latest`. It creates no APK release and no version tag, so GitHub doesn't fill up
with pointless releases.

## Goals

- One version number for the whole repo, set by hand (or by the agent doing the
  work) before a push: the `VERSION` file at the repo root, `MAJOR.MINOR.PATCH`.
- The server says which version it is and which Android version it needs at least.
  The app says which server version it needs at least.
- The app checks on every open and every return to the foreground, in the
  background. Every API request also carries the app's version, and a too-old app
  is refused on the spot.
- A newer paired APK: a dismissible banner on Home. Too old on either side: a
  lock screen.
- Being locked never deletes data.
- Clear docs, so an AI agent picks the right version bump and tells Fariz what his
  push will publish.

## Non-goals

- Automatic APK install or an in-app updater (side-loaded; Android asks anyway).
- Locking installs older than 1.1.0: they don't know about any of this. 1.0.2 keeps
  working against servers, because a request without the version header is let
  through (the contract goldens replay such requests too).
- A version for the web app. It is served by the server, so it always matches.

## Anti-goals

- A lock screen while offline. Offline the app uses the last check it got, so it
  works without internet as it does today.
- Pushing people to an APK their server can't serve. The banner and the download
  link follow the server's paired version, never GitHub's `latest`.
- An agent pushing or merging. Fariz pushes; agents commit and wait.

## Approaches considered

- **Build number from the Actions run** (the old scheme). The number isn't known
  until the build runs, so a server change can't name the APK it needs. Rejected.
- **A separate "contract" number in each codebase.** This works, but it adds a
  second number next to the version, and Fariz thinks in versions. Rejected in
  favour of the next one.
- **One hand-set `VERSION` file, semver** (chosen). The number is known before the
  push. Android releases happen only when it changes. The image gets a version tag
  only when it changes.
- **Releases by git tag** (`git tag v1.3.0`). This is tidier, but every small server
  fix would need a tag before it could be deployed, and Fariz wants `latest` to be
  every push. Rejected.

## Versioning rules (what the agent follows)

| Change | Bump |
|---|---|
| Web / server only, with nothing the app sees (UI, admin, docs, internals) | none |
| An Android fix or small tweak | patch `1.3.0 → 1.3.1` |
| A new Android feature, or the app starts using new server API (`MIN_SERVER` rises) | minor `1.3.x → 1.4.0` |
| The API changes so that older APKs break (`MinAndroid` rises) | major `1.x → 2.0.0` |

Bumping resets the lower parts. `MinAndroid` may only rise to a version that is
already released, or to the `VERSION` in the same push: the image workflow waits
for that release before it publishes anything.

## The pieces

### Repo
- `VERSION`: one line, `1.1.0` to start. This is the first version with the feature.

### Server (`backend/`)
- `version` package:
  - `Current`: set at build time with `-ldflags "-X app/version.Current=…"`.
    The default is `dev`.
  - `MinAndroid`: a constant, `"1.1.0"`.
  - Semver parsing and comparison.
- `GET /api/version`: needs no token, is rate-free and is never version-gated. It
  answers
  `{"version":"1.1.0","min_android":"1.1.0","apk_url":"https://github.com/FarizInk/wangku/releases/download/android-v1.1.0/wangku.apk"}`.
  With `Current == "dev"`, `apk_url` is the `releases/latest` link.
- The `/api` gate:
  - A request carries `X-Wangku-Version`. If that version parses and is below
    `MinAndroid`, or doesn't parse at all, the gate answers
    `426 {"error":"update_required","min_android":"1.1.0"}`.
  - A request without the header passes.
  - `/api/version` is outside the gate.
- `/unduh/apk` redirects to the same paired `apk_url`.
- Dockerfile: `ARG WANGKU_VERSION=dev` goes into the ldflags.
  `compose.prod.yaml`'s build section passes `${WANGKU_VERSION:-dev}` along.

### Android
- `versionName = VERSION`. `versionCode = major*10000 + minor*100 + patch`, so
  1.1.0 is 10100, well above 1.0.2's 3. Minor and patch stay below 100.
- `MIN_SERVER = "1.1.0"` is a constant in code.
- Every request carries `X-Wangku-Version: <versionName>`. A 426 answer locks the
  app immediately.
- On every activity start, and whenever the server address changes, the app
  fetches `<server>api/version` without a token. It remembers the last answer
  per server address.
- The pure rule `evaluate(app, minServer, answer) → Compat`:
  - Answer `Unknown` (never reached this server) → `Ok`.
  - App below `min_android` → `AppTooOld(min, apkUrl)`, checked first, also for a `dev` server (its API refuses such apps all the same).
  - Server `dev` → `Ok`: no banner and no server check (local development).
  - No `/api/version` (404, an old server) → `ServerTooOld(null)`.
  - Server below `MIN_SERVER` → `ServerTooOld(version)`.
  - Server above the app → `UpdateAvailable(version, apkUrl)`.
  - Anything else → `Ok`.
  - Unreachable or offline → the rule uses the remembered answer.
- The Home banner shows for `UpdateAvailable`. Dismissing it hides it for that
  version only.
- The lock screen replaces everything, signed in or out, for `AppTooOld` and
  `ServerTooOld`:
  - `AppTooOld`: title "Update Wangku to keep going". The text names the host and
    says "needs Wangku X or newer. You have Y." The primary button is "Download
    the update", with the line "Updating keeps everything on this phone."
  - `ServerTooOld`: title "Your server needs an update". The text says the app
    needs a server on Wangku `MIN_SERVER` or newer and asks whoever runs the host
    to update it. There is no download button.
  - Signed in: "N entries not sent yet", which expands into the list (title,
    date, amount; deleted ones marked). Then "Change server" and "Log out", through
    the existing sign-out flow. Its loss confirmation now lists the entries that
    would be lost, not just their count.
  - Signed out: "Change server" opens the existing server form.
- A sync first refreshes the check (up to 6 s, else the last answer) and sends nothing while locked: otherwise the sync that starts on open could reach a too-old server before the lock screen shows. A request that does go out from a too-old app gets 426.
- Settings shows "Version X · Server Y".

### GitHub Actions
- `android-release.yml`:
  - Triggers on `android/**`, `VERSION` and its own file. It reads `VERSION`.
  - If `android-v<VERSION>` already exists and the APK sources
    (`android/app`, `android/*.kts`, `android/gradle`, `VERSION`) differ from that
    tag, it fails with "bump VERSION". If nothing relevant changed, it skips.
  - Otherwise it builds the APK and releases it as `android-v<VERSION>`.
- `web-image.yml`:
  - Triggers on `backend/**`, `VERSION` and its own file.
  - It checks that `MinAndroid ≤ VERSION`, then waits up to 30 minutes for the
    release `android-v<VERSION>`.
  - It tests, builds with `WANGKU_VERSION`, and pushes `latest`.
  - It pushes `<VERSION>` only if that tag is not in the registry yet, so version
    tags never move.
  - No `sha-` tags.
- `image-cleanup.yml`: weekly and by hand, it deletes untagged image versions and
  keeps the newest 5.

### Docs
- Root `CLAUDE.md` gets two new sections:
  - "Versioning": the table above, where the numbers live, and what a push
    publishes.
  - "Git": agents may commit on a branch and then stop for Fariz's review; they
    never push and never merge to `main` unasked. At the end of a piece of work the
    agent reports `old → new version (why)` or "no bump (why)", plus what the push
    will publish.
- Also updated: `backend/README.md` (deploy, tags, rollback to a version tag),
  `android/README-ANDROID.md` (releasing), and `design/05-android.md` (the banner
  and lock screen recipes).

## Left to the builder

Exact composable layout within `design/05-android.md`, how the stored answer is
kept (SharedPreferences is fine), and the test split.
