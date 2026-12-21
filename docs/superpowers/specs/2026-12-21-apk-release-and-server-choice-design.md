# APK releases from GitHub, and choosing the server in the app

Status: built on `feat/apk-release-self-host`. The workflow still needs its first run
on GitHub.

## Why

- Fariz should not build, sign and upload an APK by hand for each version.
- The repository is public. Anyone may install the app; only accounts an admin
  created can sign in. Someone who hosts their own Wangku should be able to use
  the same APK with their own server.
- A user should be able to tell whether the server is up or down.

## Goals

1. A push to `main` that touches `android/` ends in a signed APK on GitHub
   Releases, and the web's download link always serves the newest one.
2. The server address can be changed before signing in, or left at the default.
   Changing it later signs the user out.
3. The app shows the address and the server's status.

Non-goals: registration, several servers or accounts at once, in-app update
notices, moving data between servers, Play Store. Failure would be entries,
photos or a token from one server reaching another.

## Part 1: releases

- `.github/workflows/android-release.yml`, on push to `main` with changes under
  `android/**` or in the workflow, and by hand (`workflow_dispatch`). One run
  at a time. Steps: unit tests, `assembleRelease`, signature check, then a
  release tagged `android-v1.0.<n>` holding `wangku.apk`. A failed step means
  no release. Pull requests never run it, so forks never see the secrets.
- `n` is the workflow run number + 1. It is both `versionCode` and the last
  part of `versionName`; hand-made builds were `versionCode` 1. Local builds
  keep 1 / 1.0.0.
- Secrets: `WANGKU_KEYSTORE_BASE64`, `WANGKU_STORE_PASSWORD`,
  `WANGKU_KEY_ALIAS`, `WANGKU_KEY_PASSWORD`. It must be today's keystore, or
  installed apps refuse the update. Variable: `WANGKU_BASE_URL`, the default
  server. The run stops with a clear message when any is missing or the address
  is not https.
- Gradle reads these from the environment first, then `local.properties`.
- Web: `/unduh/apk` stays (existing links keep working) and redirects to
  `https://github.com/FarizInk/wangku/releases/latest/download/wangku.apk`.
  The admin APK page, its upload route, the `apkAvailable` "coming soon" state
  and the size label go. An already uploaded file and its setting are left
  alone, unused.
- Order: the first release must exist before this web version is deployed.

## Part 2: server choice (Android)

- **Sign-in screen:** below the button, the server's address, its status and
  "Change server". That opens a form: address, "Use default" and Save. A
  missing scheme becomes `https://`; trailing slashes go. Save asks
  `GET <address>/healthz` and keeps the address only when it answers
  `{"ok":true}`; otherwise it says why and keeps the old one.
- **https only**, except `localhost` and `10.0.2.2` as today: passwords travel
  to this address.
- **Settings → Server:** the address (read only), "Default" or "Custom", the
  status, and "Change server". Confirming signs the user out and returns to
  the sign-in screen with the form open.
- **Status:** "Checking…", "Online", or "Can't reach the server". Checked when
  the screen opens and on tap, with a 5 second timeout. Without a network it
  says "You're offline", so the server is not blamed. It is text plus a dot,
  never colour alone.
- The API client follows the stored address at once. Today it is built once at
  start, so the existing address field does nothing until a restart, and typing
  in it also stores half-typed addresses. That field goes.

### Local data

Found while reading the code: signing out today leaves every transaction and
unsent change on the phone. The next account to sign in sees them, and the sync
pushes the unsent ones to that account. Server switching would make it worse.

- **Log out and Change server** sync first. Then local transactions, categories,
  unsent changes, waiting photos and the sync cursor are erased. If anything is
  still unsent, a dialog says how many entries would be lost and offers Cancel.
- **A forced sign-out** (expired token) erases nothing, so unsent work survives.
  The app remembers which server and account the data belongs to; signing in as
  the same one continues, any other one erases first, after the same warning.
- An installed app that is signed in when it updates adopts the current server
  and account as the owner.

### Offline and sync

Already true: every transaction is in the phone's database, so Home, Recap,
adding, editing and deleting work without a connection, and changes wait in an
outbox. Fariz's rules for when it syncs:

- **Send:** saving, editing or deleting queues a sync that runs as soon as there
  is a connection. Today the change waits for the next app open or the 6-hour
  job.
- **Fetch:** changes made elsewhere come in when the app is opened, including a
  return from the background (today only a fresh start). The 6-hour background
  job goes, and is cancelled on phones that already have it.
- Home shows how many entries still wait to be sent.
- Reading a receipt with AI and creating a category need a connection. Offline, a
  receipt opens the form with its photo attached, as today.

## Part 3: account passwords

The admin's "add user" and "reset password" refuse passwords under 8 characters,
the limit the API already has for changing one. Existing passwords still work.

## Approaches

- **Download link redirects to GitHub Releases (chosen):** nothing to configure
  and no token. Needs a public repository, which this is.
- Actions uploads the APK to the server: needs a token and a reachable server.
- The server fetches and caches from GitHub: more code, only worth it for a
  private repository.
- **One server at a time, erased on switch (chosen):** a database per server
  would keep both, at the cost of a data-layer change nobody asked for.

## Tests

- Android unit: address normalising, health answers, owner rules (same, other
  account, other server), erase and keep, warning count, client follows address,
  a save queues a sync, the 6-hour job is cancelled.
- Go: `/unduh/apk` redirect, the admin APK route is gone, short passwords are
  refused. The contract goldens stay untouched.
- By hand on the emulator: switch between two local servers; server down.
- The workflow itself can only be proven by its first run on GitHub.

## Docs

`design/05-android.md` and `design/06-web.md` before the UI, then the READMEs.
