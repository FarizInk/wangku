# Monthly Summary and Reminder Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Bring the Android Recap up to the web `/rekap` summary (month
stepper, totals, categories, six-month trend) and post a local reminder
without amounts on the 1st of each month at 08:00. Tapping the reminder
opens that month's Recap.

**Architecture:**
- The summary is computed from Room data through pure functions in
  `RecapMath`. A `RecapViewModel` holds the selected month.
- The reminder is a WorkManager one-time job, scheduled for the next 1st at
  08:00 local time. The app schedules or cancels it by watching
  `session.state`.
- The job posts a notification whose intent carries `month=YYYY-MM`.
  MainActivity routes that intent to the Recap.

**Tech Stack:** Kotlin, Jetpack Compose, Room, WorkManager 2.10, DataStore
Preferences, JUnit 5 and Robolectric (already in the project).

**Spec:** `docs/superpowers/specs/2027-01-01-monthly-summary-notification-design.md`

## Global Constraints

- All copy is English. The exact strings:
  - Reminder title: `Your <Month> summary is ready`, where `<Month>` is the
    English month name with no year.
  - Reminder body: `Tap to see what went out and what came in.`
  - Channel name: `Monthly summary`, at default importance. Channel id:
    `monthly-summary`.
  - Settings switch: `Monthly summary reminder`.
  - Shown when the permission is denied: `Notifications are off for Wangku`,
    with a button `Open settings`.
- Reminder time: the 1st of the month, 08:00 phone local time. It covers the
  month before the 1st it fires on.
- The reminder reads nothing. It makes no network calls and does no database
  reads. There is no background sync.
- The reminder is only posted when all of these hold: the user is signed in,
  the switch is on (on by default), and the permission is granted. Signing
  out cancels it.
- Month keys are `YYYY-MM`. The Recap uses `MonthCursor` (UTC) like the rest
  of the app.
- The web and backend do not change.
- Galaxy tokens only (`LocalGalaxy`). Tap targets are at least 44dp. Motion
  uses `GalaxyMotion`. Check light and dark.
- Android commands run from `android/` with
  `JAVA_HOME=/opt/homebrew/opt/openjdk@17` and
  `ANDROID_HOME=/opt/homebrew/share/android-commandlinetools`. Tests:
  `./gradlew :app:testDebugUnitTest`.

## Review Focus

- **The job runs late, for example on the 3rd after the phone was off.** It
  should still name the previous month and schedule the 1st of next month,
  not fire twice. Pinned in Task 3: `reminderMonth` on the 3rd, and
  `nextReminderAt` from the 3rd.
- **The app starts at 07:59 on the 1st.** The schedule should be today at
  08:00, not next month. **The app starts at exactly 08:00 or later on the
  1st.** The schedule should be next month. Pinned in Task 3.
- **The reminder is tapped while the app is already open.** `onNewIntent`
  should still open the Recap on that month. Pinned in Task 4 with the
  routing helper test, and checked on the emulator.
- **A month with no entries at all.** The Recap should show Rp 0 totals,
  "No expenses yet." / "No income yet.", and a trend with empty bars, with
  no divide-by-zero. Pinned in Task 1 (`trendBars` with all zeros,
  `categoryRows` empty).
- **Deleted transactions.** They must not count in the totals, categories or
  trend. Pinned in Task 1.

---

### Task 1: Recap math

**Files:**
- Modify: `android/app/src/main/java/id/wangku/app/ui/recap/RecapMath.kt`
- Test: `android/app/src/test/java/id/wangku/app/ui/recap/RecapMathTest.kt`

**Interfaces:**
- Produces:
  - `data class CategoryRow(val name: String, val amount: Long, val percent: Int)`
  - `data class TrendBar(val month: String, val label: String, val amount: Long, val heightPercent: Int, val selected: Boolean)`
  - `data class MonthTotals(val out: Long, val income: Long) { val net: Long get() = income - out }`
  - `RecapMath.totals(txs: List<TransactionRecord>): MonthTotals`
  - `RecapMath.categoryRows(txs: List<TransactionRecord>, arah: String, names: Map<String, String>): List<CategoryRow>`
    - Only non-deleted rows with the given `arah`.
    - Grouped by `kategoriId`. A missing name becomes `"Uncategorized"`.
    - Sorted by amount, descending. Percent comes from the existing
      `percents`.
  - `RecapMath.trendBars(months: List<String>, outByMonth: Map<String, Long>, selected: String): List<TrendBar>`
    - `heightPercent` is relative to the largest month. It is 0 when every
      month is 0.
    - `label` is the 3-letter English month (`Nov`).
  - `RecapMath.monthName(month: String): String` returns `"November"` for
    `"2026-11"`.

- [x] **Step 1: Write the failing tests** in `RecapMathTest.kt`:
  - `totals ignore deleted rows`: out 10000 + out 5000 (deleted) + in 20000
    gives `MonthTotals(10000, 20000)`, with `net == 10000`.
  - `category rows for one direction, largest first`: two "Food" rows
    (3000, 2000) and one "Fuel" row (1000). The result is
    `[CategoryRow("Food", 5000, 83), CategoryRow("Fuel", 1000, 17)]`. An
    `in` row is ignored.
  - `category without a known name is Uncategorized`.
  - `trend bars scale to the largest month`: months `2026-10..2026-12`,
    values 0 / 5000 / 10000, selected `2026-11`. Heights are 0 / 50 / 100,
    only the middle bar is `selected`, and the labels are `Oct, Nov, Dec`.
  - `trend bars with no spending are all zero height`.
  - `month name`: `monthName("2026-11") == "November"` and
    `monthName("2027-01") == "January"`.
- [x] **Step 2: Run** `./gradlew :app:testDebugUnitTest --tests '*RecapMathTest*'`.
  Expected: FAIL (unresolved references).
- [x] **Step 3: Implement** the Interfaces above in `RecapMath.kt`. Keep
  `percents`, `katChipIndex` and `lastMonths` unchanged.
- [x] **Step 4: Run** the same command. Expected: PASS.
- [x] **Step 5: Commit** `feat(android): recap totals, category rows and trend math`.

### Task 2: Recap screen with month stepper, totals and trend

**Files:**
- Modify: `design/05-android.md`. Add a `### Recap` recipe under
  "Component recipes" covering the stepper, totals block, the two category
  lists and the trend. Do this first.
- Create: `android/app/src/main/java/id/wangku/app/ui/recap/RecapViewModel.kt`
- Modify: `android/app/src/main/java/id/wangku/app/ui/recap/RecapScreen.kt`
  (rewrite; drop the `RecapPane` alias)
- Modify: `android/app/src/main/java/id/wangku/app/AppScaffold.kt`
  (`RecapRoute` and the `recap` route)
- Test: `android/app/src/test/java/id/wangku/app/ui/recap/RecapViewModelTest.kt`

**Interfaces:**
- Consumes: Task 1's `RecapMath.totals`, `categoryRows`, `trendBars` and
  `monthName`, plus `MonthCursor.shift`.
- Produces:
  - `class RecapViewModel(start: String, observeMonth: (String) -> Flow<List<TransactionRecord>>, names: Flow<Map<String, String>>) : ViewModel`
  - Its methods: `val state: StateFlow<RecapUi>`, `fun previousMonth()`,
    `fun nextMonth()`, `fun show(month: String)`.
  - `data class RecapUi(val month: String, val monthLabel: String, val totals: MonthTotals, val out: List<CategoryRow>, val income: List<CategoryRow>, val trend: List<TrendBar>)`
    - `monthLabel` looks like `"November 2026"`.
    - The trend covers the 6 months ending at the selected month.
  - Route `recap?month={month}`. The `month` argument is optional and
    defaults to `MonthCursor.current()`. A bottom-bar tap navigates to
    plain `recap`.

- [x] **Step 1: Write the failing tests** (`RecapViewModelTest`, fake flows
  backed by a `Map<String, List<TransactionRecord>>`, `runTest` with a test
  dispatcher like the existing ViewModel tests):
  - `starts on the given month`: `start = "2026-11"` gives
    `state.month == "2026-11"` and `monthLabel == "November 2026"`.
  - `previous and next month wrap the year`: from `2027-01`, `previousMonth()`
    gives `2026-12`, and `nextMonth()` twice gives `2027-02`.
  - `show jumps to a trend month`: `show("2026-08")` gives that month, and
    the trend ends at `2026-08`.
  - `totals and categories follow the selected month`: the data for
    `2026-11` produces the expected `totals` and `out` rows. After
    `nextMonth()` they reflect `2026-12`.
- [x] **Step 2: Run** `--tests '*RecapViewModelTest*'`. Expected: FAIL.
- [x] **Step 3: Implement** `RecapViewModel`. Combine `observeMonth` for the
  6 trend months with `names` using `flatMapLatest` on the selected month.
- [x] **Step 4: Rewrite `RecapScreen(state: RecapUi, onPrevious, onNext, onShow)`**:
  - The month stepper, with the same look as Home: chevrons, 44dp
    `IconButton`s, and "Previous month" / "Next month" descriptions.
  - The totals block: `Spent` in large type, then `Received` and `Kept` (net,
    with a `+` sign when positive, `Rupiah.format`).
  - "Expenses by category" and "Income by category", each using the
    existing bar row. The empty copy is "No expenses yet." / "No income yet.".
  - "Six months of spending": tappable columns of at least 44dp, the
    selected one in `galaxy.brand`. Tapping a column calls `onShow`.
  - Keep the existing bar wipe and reduced-motion handling.
- [x] **Step 5: Wire `RecapRoute(app, month: String?)`** in `AppScaffold.kt`.
  Use `viewModel(key = "recap")` with `dao.observeMonth` and the category
  names flow, and call `show(month)` when the `month` argument changes.
- [x] **Step 6: Run** the full `./gradlew :app:testDebugUnitTest`. Expected:
  PASS.
- [x] **Step 7: Commit** `feat(android): recap by month with totals and trend`.

### Task 3: Reminder schedule math

**Files:**
- Create: `android/app/src/main/java/id/wangku/app/reminder/ReminderSchedule.kt`
- Test: `android/app/src/test/java/id/wangku/app/reminder/ReminderScheduleTest.kt`

**Interfaces:**
- Produces:
  - `object ReminderSchedule`
  - `fun nextReminderAt(now: ZonedDateTime): ZonedDateTime` returns the
    first 1st-of-month at 08:00 in `now`'s zone that is strictly after
    `now`.
  - `fun reminderMonth(firedAt: ZonedDateTime): String` returns the
    `YYYY-MM` of the month before `firedAt`'s month.
  - `fun title(month: String): String` returns
    `"Your ${RecapMath.monthName(month)} summary is ready"`.
  - `const val BODY = "Tap to see what went out and what came in."`

- [x] **Step 1: Write the failing tests.** Zone `Asia/Jakarta`.
  - From 2026-11-15 10:00 → 2026-12-01 08:00.
  - From 2026-12-20 → 2027-01-01 08:00 (year wrap).
  - From 2027-01-01 07:59 → 2027-01-01 08:00.
  - From 2027-01-01 08:00 → 2027-02-01 08:00.
  - From 2027-01-03 09:00 (late run) → 2027-02-01 08:00.
  - `reminderMonth` at 2027-01-01 08:00 is `"2026-12"`. At 2027-01-03 it is
    also `"2026-12"`. At 2026-03-01 it is `"2026-02"`.
  - `title("2026-12") == "Your December summary is ready"`.
- [x] **Step 2: Run** `--tests '*ReminderScheduleTest*'`. Expected: FAIL.
- [x] **Step 3: Implement** with `java.time` (`YearMonth`, `atDay(1)`,
  `atTime(8, 0)`, `atZone`).
- [x] **Step 4: Run** the same command. Expected: PASS.
- [x] **Step 5: Commit** `feat(android): work out when the monthly reminder fires`.

### Task 4: Reminder job, notification and opening the Recap

**Files:**
- Create: `android/app/src/main/java/id/wangku/app/reminder/ReminderPrefs.kt`
  - DataStore `wangku_reminder`.
  - `enabled: Flow<Boolean>`, default true; `suspend fun setEnabled(Boolean)`.
  - `asked: Flow<Boolean>`; `suspend fun markAsked()`.
- Create: `android/app/src/main/java/id/wangku/app/reminder/MonthlyReminder.kt`
  - `object MonthlyReminder` with `fun schedule(context: Context, now: ZonedDateTime = ZonedDateTime.now())`
    and `fun cancel(context: Context)`.
  - The unique work name is `monthly-reminder`, with
    `ExistingWorkPolicy.REPLACE`.
  - The initial delay is `Duration.between(now, nextReminderAt(now))`.
  - It also creates the channel `monthly-summary`.
- Create: `android/app/src/main/java/id/wangku/app/reminder/ReminderWorker.kt`
  - A `CoroutineWorker`.
  - It checks the gate: signed in (`tokenStore.token != null` through
    `WangkuApp`), `enabled`, and `NotificationManagerCompat.areNotificationsEnabled()`.
  - If the gate passes, it posts the notification: `ReminderSchedule.title(reminderMonth(now))`
    and `BODY`, small icon `R.drawable.ic_launcher_foreground`,
    auto-cancel. The content intent is a `PendingIntent` to `MainActivity`
    with extra `"month"`, `FLAG_IMMUTABLE or FLAG_UPDATE_CURRENT`.
  - It always calls `MonthlyReminder.schedule(applicationContext)` before
    returning `success()`.
- Create: `android/app/src/main/java/id/wangku/app/reminder/OpenMonth.kt`
  - `fun monthFrom(intent: Intent?): String?` returns the extra only when
    it matches `^\d{4}-(0[1-9]|1[0-2])$`.
- Modify: `android/app/src/main/AndroidManifest.xml`. Add
  `POST_NOTIFICATIONS` and `android:launchMode="singleTop"` on MainActivity.
- Modify: `WangkuApp.kt`
  - Add `val reminders = ReminderPrefs(this)`.
  - In `onCreate`, use an app-scope coroutine to combine `session.state`
    with `reminders.enabled`: SignedIn and enabled → `schedule`, otherwise
    `cancel`.
- Modify: `MainActivity.kt`
  - Keep `openMonth: MutableStateFlow<String?>`, set from `monthFrom(intent)`
    in `onCreate` and in `onNewIntent`.
  - Pass it to `AppScaffold`. On a non-null value, AppScaffold navigates to
    `recap?month=$m` with `launchSingleTop`, then clears it.
- Test: `android/app/src/test/java/id/wangku/app/reminder/OpenMonthTest.kt`
  (Robolectric `Intent`).
  - `"2026-11"` is accepted.
  - `"2026-13"`, `"abc"`, a missing extra and a null intent give null.

- [x] **Step 1: Write the failing `OpenMonthTest`.** Run it. Expected: FAIL.
- [x] **Step 2: Implement** `OpenMonth.kt`. Run it. Expected: PASS.
- [x] **Step 3: Implement** `ReminderPrefs`, `MonthlyReminder`,
  `ReminderWorker`, and the manifest, WangkuApp and MainActivity wiring.
- [x] **Step 4: Run** `./gradlew :app:testDebugUnitTest :app:assembleDebug`.
  Expected: PASS and BUILD SUCCESSFUL.
- [x] **Step 5: Commit** `feat(android): monthly summary reminder`.

### Task 5: Settings switch and permission prompt

**Files:**
- Modify: `android/app/src/main/java/id/wangku/app/ui/settings/SettingsScreen.kt`
  - Add a `Reminders` section with the `Monthly summary reminder` switch
    (44dp row), bound to `ReminderPrefs.enabled`.
  - When the switch is on but `areNotificationsEnabled()` is false, show
    `Notifications are off for Wangku` and an `Open settings` button.
    The button starts `Settings.ACTION_APP_NOTIFICATION_SETTINGS` with
    `EXTRA_APP_PACKAGE`.
  - Re-check the permission when the app resumes.
- Modify: `MainActivity.kt`
  - In the SignedIn branch on API 33 and up, when `asked` is false, launch
    `rememberLauncherForActivityResult(RequestPermission())` for
    `POST_NOTIFICATIONS` once.
  - Then call `markAsked()` whatever the answer.
- Modify: `AppScaffold.kt`. Pass `app.reminders` to `SettingsRoute`.
- Modify: `design/05-android.md`. Add the Settings Reminders row and the
  reminder copy.

- [x] **Step 1: Implement** the above.
- [x] **Step 2: Run** `./gradlew :app:testDebugUnitTest :app:assembleDebug`.
  Expected: PASS.
- [x] **Step 3: Commit** `feat(android): switch for the monthly reminder`.

### Task 6: Emulator check and docs

- [x] **Step 1: Install a `.dev` build on AVD `wangku-test`** using the
  scratchpad `dev.init.gradle`. Never uninstall `id.wangku.app`.
  - The permission prompt appears once after sign-in. Deny it: Settings
    shows the off notice, and `Open settings` works.
  - The Recap stepper moves across the year boundary. The totals match the
    web `/rekap` for the same month. Tapping a trend column switches the
    month.
  - Empty month and dark mode.
- [x] **Step 2: Force the job** with `adb shell cmd jobscheduler run -f`, or
  use a debug `schedule(now = <07:59:50 on the 1st>)` temporarily, never
  committed.
  - The notification reads "Your December summary is ready".
  - Tapping it with the app closed opens Recap December. Tapping it with
    the app open does the same.
  - Signed out → no notification. Switch off → no notification.
- [x] **Step 3: Update docs.** Update `android/README-ANDROID.md` (reminder
  behavior in one paragraph) and the spec status ("built").
- [x] **Step 4: Commit** `docs: monthly summary reminder built`. Uninstall
  `.dev`, then stop the emulator.
