# Monthly summary and reminder (Android) — design

Status: built 2027-01-01 (branch feat/monthly-summary).

## Why

Fariz wants to see how much money went out last month without having to
remember to look. On the 1st, the phone reminds him. Tapping the reminder
opens that month's summary. The summary is always worked out from the
transactions. Nothing is stored at month end, and entries can still be edited
at any time.

## What exists today

- The web `/rekap` page already is the month summary: a month stepper, the
  totals (out, in, kept), spending and income per category, and a six-month
  spending trend. The web gets nothing new.
- The Android Recap tab only shows the current month's spending per category.
  It has no month stepper and no totals.
- The phone holds the full history, because sync pulls from the start. So any
  month's summary can be worked out on the phone, offline too.

## Goals

1. The Android Recap matches the web summary: a month stepper, the totals
   (out, in, kept), spending per category, income per category, and the
   six-month trend. Tapping a trend bar opens that month.
2. A local reminder on the 1st of each month at 08:00 phone time, for the month
   that just ended: title "Your November summary is ready", with no amounts.
   Tapping it opens the app on the Recap for that month. The usual sync-on-open
   then brings in any entries that are still missing.
3. A switch in Settings: "Monthly summary reminder", on by default.

## Non-goals and anti-goals

- No amounts in the reminder. They might miss entries made on the web that the
  phone has not pulled yet (approach A, chosen).
- No network use in the background, and no background sync. The reminder reads
  nothing, not even the local database.
- No Firebase and no server push. The server and web do not change.
- No stored month-end snapshot, and no limit on editing.

## Approaches (decided)

- **A. Reminder without amounts.** **Chosen.** It can never be wrong, and it
  needs no background data access.
- B. Amounts from the phone's data. This can under-count entries made on the
  web since the app was last opened.
- C. Amounts fetched from the server on the 1st. Accurate, but it means a
  network call in the background every month.

## How it works

- **Scheduling.** A WorkManager one-time job is set for the next 1st at 08:00
  local time.
  - When it runs, it posts the reminder and sets the job for the following
    month.
  - The job is set again, replacing the old one, every time the app starts and
    after sign-in.
  - Signing out, or turning the switch off, cancels it.
  - If the phone is off or dozing at 08:00, the reminder may come late. That
    is fine.
- **Who gets it.** Only a signed-in user, with the switch on and the Android
  notification permission granted.
- **Permission** (Android 13 and up). The app asks once, after the first
  sign-in.
  - If the user refuses, the Settings switch shows "Notifications are off for
    Wangku" and a button that opens the system settings.
  - Android 8 to 12 needs no prompt.
- **Notification channel:** "Monthly summary", default importance.
- **Tapping the reminder.** The intent carries `month=YYYY-MM`. MainActivity
  opens the Recap with that month selected.
- **Months** use the same UTC month key as the rest of the app (`MonthCursor`).
  At 08:00 WIB it is already the 1st in UTC, so "last month" agrees.

## Design language

Before building, add the Recap layout (stepper, totals, category lists, trend)
and the reminder copy to `design/05-android.md`. Reuse the Home month stepper
and the existing bars.

## Left to the builder

- The exact Compose layout within the Galaxy tokens.
- Where the month shift helper lives.
- The tests. The scheduling math (next 1st at 08:00 from any moment, and
  December rolling over to January) and the Recap sums get unit tests. The
  reminder itself is checked on the emulator.
