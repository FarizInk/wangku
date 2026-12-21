# APK releases and server choice: implementation plan

**Goal:** signed APKs come from GitHub Actions, the app can point at any Wangku
server, and local data never crosses accounts.

**Spec:** `docs/superpowers/specs/2026-12-21-apk-release-and-server-choice-design.md`

**Execution:** inline, test first, one commit per task.

## Constraints

- English everywhere; no AI attribution; no push.
- API contract goldens stay green and unedited.
- `design/05-android.md` and `design/06-web.md` change with the UI.

## Review focus

1. A photo upload or sync running while the user logs out must not write into
   the erased database or reach the next server.
2. Token from server A is never sent to server B.
3. An installed, signed-in app updates: its data must survive.
4. A server that answers 200 with a non-Wangku page is refused.
5. An outbox op that the server rejects must not block logging out for good.

## Tasks

- [x] 1. **Web:** `/unduh/apk` redirects to the newest GitHub release; admin APK
      page, route, `apkAvailable` and size go; 8-character minimum in
      `users.Store` and `passwords.Update`.
- [x] 2. **Release build:** Gradle reads env then `local.properties`;
      `WANGKU_VERSION_CODE`; `.github/workflows/android-release.yml`.
- [x] 3. **Server address:** `ServerAddress.normalize(input): String?`,
      `ServerCheck.check(url): ServerStatus`, API client rebuilt when the
      address changes.
- [x] 4. **Data ownership:** `LocalData` (`pendingCount()`, `erase()`, owner),
      used by `SessionManager` for log out, forced sign-out and sign-in.
- [x] 5. **Sync timing:** queue after every save, edit and delete; sync on app
      start and return; cancel the 6-hour job; count of unsent entries on Home.
- [x] 6. **Screens:** server row and form on sign-in; server section, status
      and dialogs in Settings.
- [x] 7. **Prove it:** full suites, emulator against two local servers, docs.
