# Live TrainingPeaks API captures

`trainingpeaks-readonly.har` is a HAR 1.2 file of **real, read-only** TrainingPeaks API
responses captured from a live logged-in session (via Claude in Chrome), for hardening the
MCP structs against the actual undocumented API (see the "Matching the Real TrainingPeaks
API" section in `AGENTS.md`).

- Captured: 2026-07-19, `athleteId=<redacted>`, sample `workoutId=<redacted>` (a Trail Run with
  power, HR, GPS, and laps).
- **The `.har` is git-ignored** — it contains account PII (email, address, coordinates,
  health metrics). This index is keys-only and safe to commit. Regenerate the HAR locally
  when you need fresh bodies.
- Only read paths are included: every `GET`, plus the `performancedata` `POST` (a read that
  happens to use POST). Write calls seen during capture were **excluded**:
  `POST /notification/v1/markworkoutread/{id}` and `PUT /users/v1/user/{id}/settings/expando`.

## Endpoints captured (all `https://tpapi.trainingpeaks.com`)

| Status | Method | Path | Top-level shape |
|---|---|---|---|
| 200 | GET | `/users/v3/user` | `object{user, accountStatus}` (`user.user` has `userId, settings, athletes, …`) |
| 200 | GET | `/fitness/v6/workouttypes` | `array` of `{id, name, subTypes}` |
| 200 | GET | `/fitness/v6/athletes/{id}/workouts/{start}/{end}` | `array` of workout summaries — **still 200** (see drift note) |
| 200 | GET | `/fitness/v7/athletes/{id}/workouts/{start}/{end}` | `array` of workout summaries — **version the live app uses** |
| 200 | GET | `/fitness/v6/athletes/{id}/workouts/{wid}` | `object{workoutId, athleteId, title, workoutTypeValueId, code, workoutDay, …}` |
| 200 | GET | `/fitness/v6/athletes/{id}/workouts/{wid}/details` | `object{timeInHeartRateZones, timeInPowerZones, timeInSpeedZones, meanMaxHeartRates, meanMaxPowers, meanMaxCadences, meanMaxSpeeds, meanMaxSpeedsByDistance, workoutDeviceFileInfos}` |
| 200 | GET | `/fitness/v6/athletes/{id}/workouts/{wid}/detaildata` | `object{totalStats, lapsStats, peakCadences, peakHeartRates, peakPowers, peakSpeeds, peakSpeedsByDistance, sampleRate, boundingBox, …}` (~1.2 MB) |
| 204 | GET | `/fitness/v6/workouts/{wid}/privateWorkoutNote` | **empty body** when no note exists |
| 200 | GET | `/personalrecord/v2/athletes/{id}/workouts/{wid}?displayPeaksForBasic=true` | `object{calcsPending, workoutId, personalRecordCount, personalRecords}` |
| 200 | GET | `/personalrecord/v2/athletes/{id}/Run?prType=&startDate=&endDate=` | `array` of `{id, athleteId, workoutId, workoutDate, workoutTypeId, workoutTitle, class, type, timeFrame, value, invalid, rank, eventName}` |
| 200 | GET | `/personalrecord/v2/athletes/{id}/Bike?prType=&startDate=&endDate=` | same shape as Run |
| 200 | POST | `/fitness/v1/athletes/{id}/reporting/performancedata/{start}/{end}` | `array` of `{workoutDay, tssActual, tssPlanned, ctl, atl, tsb, ifActual, ifPlanned}` |
| 200 | GET | `/fitness/v1/athletes/{id}/equipment` | `array` of equipment — **see key-mismatch finding** |
| 200 | GET | `/fitness/v1/athletes/{id}/settings` | `object{athleteId, heartRateZones, powerZones, speedZones, athleteType, units, …}` |
| 200 | GET | `/fitness/v1/athletes/{id}/poollengthsettings` | `object{options, defaultId, supportedUnits}` |
| 200 | GET | `/fitness/v6/athletes/{id}/events/{start}/{end}` | `array` of `{id, personId, eventDate, name, eventType, description, comment, results, …}` |
| 200 | GET | `/fitness/v6/athletes/{id}/events/focusevent` | single event `object` |
| 200 | GET | `/fitness/v6/athletes/{id}/events/nextplannedevent` | single event `object` |
| 200 | GET | `/fitness/v1/athletes/{id}/atp/{start}/{end}` | `array` (empty for the captured range) |
| 200 | GET | `/fitness/v1/athletes/{id}/availability/{start}/{end}` | `array` (empty for the captured range) |
| 200 | GET | `/fitness/v1/athletes/{id}/calendarNote/{start}/{end}` | `array` of notes — **v1 works, richer than v3** |
| 200 | GET | `/fitness/v3/athletes/{id}/calendarNote/{start}/{end}` | `array` of `{commentCount, unreadCommentCount, id, title, description, noteDate, createdDate, modifiedDate, athleteId, isHidden, ownerId, appliedPlanId, parentPlanNoteId, attachments}` |
| 200 | GET | `/fitness/v1/athletes/{id}/nutrition/{start}/{end}` | `array` (empty for the captured range) |
| 200 | GET | `/metrics/v3/athletes/{id}/consolidatedtimedmetrics/{start}/{end}` | `array` of `{id, athleteId, timeStamp, details}` |
| 200 | GET | `/exerciselibrary/v2/libraries` | `array` of `{exerciseLibraryId, libraryName, ownerId, ownerName, imageUrl, isDefaultContent}` |
| 200 | GET | `/exerciselibrary/v2/libraries/{lid}/items` | `array` of `{exerciseLibraryId, exerciseLibraryItemId, exerciseLibraryItemType, itemName, workoutTypeId, distancePlanned, totalTimePlanned, caloriesPlanned, …}` |

## Hardening findings

### 🐞 Confirmed bugs — `Equipment` struct (`api/types.go`)

The live `/fitness/v1/athletes/{id}/equipment` items use these keys:
`equipmentId, athleteId, type, name, notes, brand, model, dateOfPurchase, retired, retiredDate,
isDefault, startingDistance, actualDistance, maxDistance`.

Our struct maps two of them to keys that **do not exist** in the payload, so they silently
decode to `0`:

| Field | Current tag | Live key | Effect |
|---|---|---|---|
| `Type` | `json:"equipmentType"` | `type` (int; `2`=shoes) | `Type` always `0` |
| `ActualDistance` | `json:"distance"` | `actualDistance` | `ActualDistance` always `0` |

Fix: `Type` → `json:"type"`, `ActualDistance` → `json:"actualDistance"`. Regression fixtures
must use the **real** keys (a self-authored fixture certified the wrong keys before).

> Note: the `AGENTS.md` equipment example is **inverted** — it says the API uses
> `equipmentType`/`distance`; the live payload proves it uses `type`/`actualDistance`.
> That line should be corrected.

### ⚠️ Version drift — workouts list (`api/workouts.go`)

The live web app calls `/fitness/**v7**/athletes/{id}/workouts/{start}/{end}`; our code uses
**v6**. v6 **still returns 200** with byte-identical data for the same range, so nothing is
broken today — but v7 is the current version. Worth tracking (v6 could be retired later).

### ✅ Verified correct — keep as-is

- **`calendarNote` on v1.** On a matched range, both `/fitness/v1/…/calendarNote` and
  `/fitness/v3/…/calendarNote` return the note; the **v1 payload is richer** (more bytes).
  Do not "upgrade" to v3 — it would drop fields.
- **`detaildata` keys.** Live confirms `lapsStats` (plural), `peakCadences`, `peakHeartRates`,
  `peakPowers`, `peakSpeeds`, `peakSpeedsByDistance`, `boundingBox`, `sampleRate`, `totalStats`
  — matches current code.
- **`privateWorkoutNote` → HTTP 204** with an empty body when a workout has no note. Ensure
  the client tolerates 204/empty (don't treat it as a decode error).

## Regenerating

Open `app.trainingpeaks.com` logged in, install a `fetch`/XHR interceptor, drive the app (or
`fetch` each endpoint with `credentials:'include'`), then serialize `window.__tpHar` to a HAR
Blob and download it. All endpoints authenticate via the session cookie — no bearer token
needed from the page context.
