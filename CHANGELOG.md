# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.22.1] - 2026-12-18

This entry covers `v0.22.0..v0.22.1` (2 merged pull requests: #1348, a
documentation entry, and #1350, closing #1349). It is a PATCH release under the
0.x carve-out: the range holds one `bug fix` and one `documentation` change,
and no `feature` or `breaking` entry. No exported Go signature changes. One
admin JSON output does change, see Fixed.

### Fixed

- The admin DER control list reports the stored terminal status of a control
  written straight to the store: a cancelled, cancelled-with-randomization,
  superseded or complete external control is no longer listed as scheduled or
  active. A scheduled or active stored status still reads by timing, and a
  control with a lifecycle record is unchanged (#1349). This closes the caveat
  recorded under 0.22.0.
- Every admin view now takes its status word from one table. The flow
  reservation view changes as a result: EventStatus 5 reads `completed` (was
  `complete`) and a reserved value reads `unknown` (was `status_N`). Statuses 3
  and 5 read `cancelled` and `completed` in the DER control views instead of
  `unknown` (#1349). A script that matched the old flow reservation words must
  match the new ones.

## [0.22.0] - 2026-12-18

This entry covers `v0.21.0..v0.22.0` (1 merged pull request, #1345, closing
#1344). It is a MINOR release under the 0.x carve-out: the range adds two
optional fields to the exported `sep2adminplane.Config` (`DeviceProfiles`,
`TLSMode`), and nothing exported is removed or changed in signature.

### Added

- `sep2adminplane.Config.DeviceProfiles` and `Config.TLSMode`. An embedded admin
  plane now mounts `/api/device-profiles`, backed by an in-memory store unless
  the embedder passes one (a log line says edits are lost on restart), and
  `/dashboard/data` reports `TLSMode`, which defaults to `CCM-8` when empty
  (#1344). `TLSMode` is a display label the plane cannot check against the
  listener, so an embedder behind a proxy or on another cipher suite must set
  it.

### Changed

- `sep2server.NewStores()` builds `DERControls` as a `*memory.DERControlStore`,
  so the admin plane's DER control routes mount over its defaults (#1344).
- The standalone server and embedded planes share one CCM-8 label, the
  `TLSModeCCM8` constant, which lives in an internal package and is not
  exported (#1344).

### Fixed

- The admin DER control list includes controls written straight to the store,
  marked `issuedExternally: true` with an empty `origin` and unset lifecycle
  fields, instead of skipping them (#1344). Because such a control has an empty
  lifecycle record and its event status is derived from that record, a
  cancelled or superseded external control can be listed as scheduled or
  active.

## [0.21.0] - 2026-12-15

This entry covers `v0.20.0..v0.21.0` (19 merged pull requests). It is a MINOR
release under the 0.x carve-out: eleven `feature` changes add 27 routes and
methods, and the range changes DER PUT behavior, the exported
`assembly.Stores`, `assembly.ReaderStores` and `der.DERSingletonHandlers`
signatures and the subscription store contract (`breaking`, see Changed).
`ieee-2030_5-core-go` moves from v0.32.0 to v0.33.0.

### Added

- `GET /msg/{id}/acttm` lists the text messages active at request time for a
  messaging program, with the list's paging applied to the filtered set, and
  each program advertises `ActiveTextMessageListLink` with a live count (#1261).
- The metering reading-set hierarchy under a usage point: the MeterReading
  instance, `/rs`, `/rs/{id}`, `/rs/{id}/r`, `/rs/{id}/r/{id}` and `/rt`, listed
  in the order IEEE 2030.5 section 10.4.2 Table 39 specifies (#1251).
- `GET`, `HEAD` and `PUT` on a subscription instance. The owner may use all
  three; a subscription created under another EndDevice answers 404, another
  device's path answers 403, and a manager may read but not PUT (#1267).
- `DELETE` on DeviceStatus, and `PUT` on a LogEvent instance, which replaces an
  existing event only and writes a device-log line (#1264).
- `DELETE` on a FlowReservationRequest once every response to it has ended; a
  request with a live response, or none yet, answers 409 and is kept (#1264).
- `DELETE` on a Response in the response function set, by the device it names or
  that device's current manager (#1264).
- `GET /mup/{id}/mr/{mrId}` serves the Location a mirror meter reading POST
  returns (#1266).
- A manager certificate may `PUT` ReadingType and Reading, and `DELETE`
  UsagePoint, MeterReading, ReadingSet and Reading, under `/upt`; a plain device
  gets 403 (#1273).
- `<program>/dc` serves the DER curve list for a program, and a DER serves
  `/derp`, `/cdp` and `/upt`. `/derp` is advertised on every DER, `/cdp` and
  `/upt` only where the stored DER carries the link (#1262).
- `POST /ntfy` accepts a Notification from a registered device and records it
  in that device's log (#1250).
- `GET` and `HEAD /dc/{dcId}`, so the curve links a DERControl carries resolve
  (#1316).

### Changed

- **Breaking, DER PUT.** The DER instance `PUT` is update-only: a PUT to an id
  with no stored DER answers 404 and creates nothing (it was an upsert that took
  its href from the request path), and no protocol route creates a DER: the
  server seeds the one at id 1. The `/dercap`, `/derg`, `/ders` and `/dera`
  PUTs now require the parent DER, answer 404 under a missing one, and stamp the
  stored href from the request path (#1311, #1323).
- **Breaking, exported Go surface.** `assembly.Stores.ReadingTypes` is now a
  `store.ScopedStore[sep2.ReadingType]` (it was a `ResourceStore`), and
  `assembly.Stores` gains `ReadingSets`; a caller that builds `Stores` must
  supply both, and an unsupplied `ReadingSets` makes the reading-set routes
  answer 500. `assembly.ReaderStores` changes the same way, with
  `ScopedReader` types (#1251). `der.DERSingletonHandlers` takes a required
  `derExists func(r *http.Request) error` parameter (#1323).
- **Breaking, subscription store contract.** The optional
  `subscription.SubscriptionWriter` interface now requires
  `DeleteIfNotificationURI(ctx, id, uri)` where it required `Delete(ctx, id)`.
  A store that only has `Delete` no longer satisfies it and gets the log-and-leave
  behavior after a receiver's 4xx; `*memory.SubscriptionStore` satisfies it
  (#1267).
- `ieee-2030_5-core-go` moves from v0.32.0 to v0.33.0. A DrResponse POST is
  still refused with 400 until its demand response values are stored (#1260).
- `der.DERLinkPolicy` gains `AssociatedPrograms`, `CurrentProgram` and
  `AssociatedUsagePoint`; only a positional literal of it breaks (#1262).
- Routes that answered 405 on an instance or sub-resource now reach their
  handlers (#1250, #1251, #1261, #1262, #1264, #1266, #1267, #1273, #1316); a
  deployment whose ACL or tests assumed the 405 sees the handler's answer.
- Audit log lines pass every attribute value through `logsafe.Any`, so
  client-controlled values cannot put CR or LF into an audit line (#1340).

### Fixed

- A DER sub-resource PUT under a missing DER no longer creates a record, and a
  PUT whose path holds an encoded separator no longer stores a href other than
  the request path (#1323, #1311).
- Audit lines no longer carry raw CR, LF or an unescaped backslash from
  request values (#1340).

### Tests and internal

- The WADL sweep sends schema-valid bodies for DER program, control and curve
  writes (#1274).
- The WADL ratchet is one exact entry per WADL resource, so parallel changes
  edit different lines (#1318).
- One program write owner, `derwrite.Owner`, holds the lock the admin DER
  handlers shared; no behavior change (#1274).
- Every Linux CI job pins `ubuntu-24.04`, and the ci-local scripts no longer
  need `dirname` on PATH (#1336).

## [0.20.0] - 2026-11-10

This entry covers `v0.19.0..v0.20.0` (12 merged pull requests). It is a MINOR
release under the 0.x carve-out: the range adds the active DER control list,
operator-loaded content routes, manager-only registration writes and served
links that follow what is mounted (`feature`), and changes served status codes,
the `/upt` and `/mup` lists, exported Go surface and the core types a caller
builds (`breaking`, see Changed). `ieee-2030_5-core-go` moves from v0.30.0 to
v0.32.0.

### Added

- `GET /edev/{id}/fsa/{fsaId}/derp/{derpId}/actderc` lists the program controls
  that are Active at request time, in control-list order and paging. A DERProgram
  now advertises `ActiveDERControlListLink` with the live active count (#1252).
- Operator-loaded content for server-authored function sets on the admin
  listener: `POST`, `PUT` and `DELETE /api/content/{family}/{id}` validate the
  body against the registered core type, write the store the protocol handler
  reads, persist it under the data directory and roll memory back when the write
  fails. Writes need a real credential, and `/api/content/` is a sensitive read
  prefix. The routes are mounted only when the content store is wired (#1245).
- `PUT` and `DELETE /edev/{id}/rg`, new routes (only `GET` existed). A manager
  certificate acting for a device it currently manages may use them; PUT replaces
  only the `pIN` (at most 999999, else 400) and keeps `href`,
  `dateTimeRegistered` and `pollRate`, and DELETE returns the removed record.
  Concurrent first PUTs and a PUT racing a DELETE no longer answer 500 (#1263).

### Changed

- **Breaking, core types.** The core pin moves v0.30.0 to v0.31.0 and v0.32.0.
  A composite literal of `sep2.DeviceCapability` or `sep2.FunctionSetAssignments`
  that sets one of ten link fields must wrap them in
  `sep2.FunctionSetAssignmentsBase`, and a literal of any of 15 identified types
  that sets `MRID`, `Description` or `Version` must wrap them in
  `sep2.IdentifiedObject` (core v0.31.0 and v0.32.0 release notes). mRID is now
  always emitted, so the fallback FSA, the fallback DefaultDERControl shell and
  the default control a device program sends carry an mRID derived from their
  href (#1286, #1299).
- **Breaking, served status.** The outer mount, the ACL rows and the href probe
  are built from one route family table. A request under a path no family names
  is now refused with 403 before any handler (it was 404), ACL prefix matching
  stops at a path-segment boundary, and PUT and DELETE on a mirror usage point
  pass the ACL and reach their handlers (#1246).
- **Breaking, usage points.** `POST /upt` is now manager-only: a manager
  certificate with at least one live pair whose EndDevice exists, else 403. It is
  capped at 1000 records and answers 507 past the cap; a repeat of an existing
  mRID still answers 200. `GET /upt` returns the records to a manager and an
  empty list to anyone else. `GET /mup` lists only the mirrors the caller may act
  for, and `all` counts that visible list. Single-resource reads are unchanged
  (#1263).
- **Breaking, Go surface.** `HandleDeviceCapability` takes `routefamily.Wired`
  and a `CallerEndDevices` function, and `HandleFSA` takes `routefamily.Wired`;
  a caller must pass them. Added without breaking a call site:
  `HandleCreateUsagePoint` takes trailing `UsagePointOption`s,
  `memory.RegistrationStore.Upsert`, `HandleUsagePointList`,
  `HandleMirrorUsagePointList`, `HandlePutRegistration`,
  `HandleDeleteRegistration`, `paging.Slice`, `identity.Require`, the
  `routefamily` package and `coreedev.IsManager` and `HasLivePair`
  (#1249, #1252, #1263).
- Served links follow what is mounted. An EndDevice links its Configuration,
  DeviceStatus and PowerStatus exactly when those routes are mounted;
  DeviceCapability links come from the route family table and are written only
  for a family the deployment serves; the FSA instance and list drop their
  DERProgram link when the DER family is not wired. The `EndDeviceListLink` count
  on `/dcap` is the count `GET /edev` lists for the caller, bounded so a stalled
  management store cannot hold the entry point (#1249).

### Fixed

- Request, route, store and error text reaching log calls is escaped once, and a
  double quote inside a quoted field can no longer end it, at the 41 sites
  that had an open `go/log-injection` alert and the same-shape sites beside them
  (#1236).
- Every registration write undoes its in-memory change when the snapshot write
  fails (#1263).

### Tests and internal

- The WADL conformance sweep boots the production store set, seeds every probed
  resource and fails on a seed failure, finds resources by following links from
  `/dcap`, and pins the methods outside the method-mode policy as per-mode
  ceilings, lowered to the measured values as routes were mounted (#1235, #1244,
  #1247, #1253).

## [0.19.0] - 2026-11-04

This entry covers `v0.18.0..v0.19.0`. It is a MINOR release under the 0.x
carve-out: the range adds per-device logs, the DERMS grid-request surface, the
Overview power and events views, in-band device management and a Windows zip
(`feature`), and changes exported Go surface, the DER wire form and the
registration and rekey rules (`breaking`, see Changed). `ieee-2030_5-core-go`
moves from v0.27.0 to v0.30.0.

### Added

- Per-device logs. Each protocol request that passes identity and the ACL writes
  one line to the requesting device's file under `SEP2_DEVICE_LOG_DIR`
  (`<LFDI>.jsonl`, one rotated file kept, never blocking the request): method,
  path without query, status, duration, sizes, remote address and the EndDevice
  the path names, plus the response `Location`, a per-request note, the
  Response status a device posted, and up to 8 served control mRIDs (#1063,
  #1064, #1065, #1069, #1088, #1090, #1091). A posted LogEvent and a refused
  (403) request also land in the device's file with the gate's fixed reason.
- `GET /api/device-logs/{lfdi}` and `/download` on the admin listener read a
  device's log across its rotated file, with `limit`, `before`, `after`, `kind`
  and `scope`; a device's view includes its lines in the shared unregistered
  file and its manager's lines that name it. A real credential is required, and
  503 means the log is off (#1066). `sep2adminplane.Config` gains `DeviceLogs`.
- Admin UI: a top-level Logs tab with a device and aggregator picker, a tail that
  keeps its place while new lines arrive, an aggregator view of its managed
  devices, and a Logs link on each Devices row (#1067, #1068, #1083, #1085,
  #1129).
- In-band device management (CSIP MAINT). An aggregator registers a managed DER
  with `POST /edev` (#1087), and may delete a device it manages with
  `DELETE /edev/{id}`, which also releases the pair. `store.EndDeviceManagementStore`
  gains `Release(ctx, managerLFDI, managedLFDI)`, a compare-and-delete; an
  embedder that implements the interface must add it. `GET /api/management-pairs`
  now returns `{lfdi, hasRecord, lastSeen}` per side so a rotated certificate is
  visible. Subscribers of `/edev/{id}` are told when it is deleted (status 4),
  and a paired DER's notifications on its own certificate are withheld rather
  than deleted (#1101, #1128).
- DERMS grid requests. `POST /api/derms/grid-requests` takes 1 to 24 timed rows
  and splits each across the available aggregators in proportion to their
  devices' nameplate `rtgMaxW` (5 kW for a device without one, with a warning),
  as one control per aggregator on a server-managed fleet FSA; `GET` lists
  batches, blocks and shares. Each control records its origin, `admin` or `derms`,
  and the control lists return it (#1154, #1155, #1156, #1157).
- Power and energy. `GET /api/derms/power` serves real power over time per device
  and in total, energy charged and discharged per bucket, the instantaneous
  total power in watts (`latestW`, `latestAt`, `latestMissing`) and `aggregatorEnergy` per
  aggregator (#1112, #1113, #1114, #1147, #1148, #1189). The history is kept
  across restarts under `<SEP2_DATA_DIR>/power-history/` for
  `SEP2_POWER_HISTORY_HOURS` (default 48) (#1150).
- `GET /api/derms/control-events` lists the controls overlapping a window plus an
  equal look-ahead (#1190). The dashboard reports `underControl` per device from
  one control-state rule (#1149).
- `GET /api/derms/devices/{edevId}/ders` returns each DER's DERStatus,
  DERCapability, DERSettings and DERAvailability as stored, with freshness, and
  the time each status or availability element's current value was first seen
  (#1208, #1209).
- Admin UI: Overview power card, per-aggregator bars, energy chart, scheduled
  events timeline and "Under a control" count; DERMS tab grid-request entry and
  scheduled-block views; Send DER Control form layout; design tokens with
  light values defined (#1115, #1143, #1156 to #1159,
  #1170, #1172, #1173, #1188, #1190, #1133).
- Windows. `sep2server` runs on Windows (#1218), CI builds it and runs the admin
  UI Playwright suite there (#1219, #1228), and publishing a release attaches
  `sep2server-<tag>-windows-amd64.zip` and `SHA256SUMS` to it (#1220), and
  attests build provenance for both files; check a download with
  `gh attestation verify` as RELEASING.md section 16 describes (#1232). The
  binary is unsigned.
- `SEP2_PEN` defaults to `40732` and a device certificate made without a hardware
  type uses `1.3.6.1.4.1.40732.99`, the IEEE 2030.5 test arc. The PEN default is
  logged once at startup and the hardware type for each certificate created.
  `SEP2_HW_TYPE` sets the default; a malformed value stops startup (#1062,
  #1074).
- CI runs on every pull request, so its jobs can be required checks (#1224), and
  type-checks the Playwright suite (#1223).

### Changed

- **Breaking, wire form.** `ieee-2030_5-core-go` moves to v0.30.0 (through v0.28.0
  and v0.29.0). `DERCapability` `rtgMaxA` is now a `CurrentRMS` element,
  `<rtgMaxA><multiplier>0</multiplier><value>16</value></rtgMaxA>`, and a bare
  number such as `<rtgMaxA>16</rtgMaxA>` is refused with an error naming the
  element (v0.18.0 read the bare number as 16 into an `*int32`). A client that
  puts the bare form is now refused. The new `/api/derms/devices/{edevId}/ders`
  route carries `rtgMaxA` as `{value, multiplier}`, and the 16 DERCapability and
  2 DERStatus elements core adds, null when absent (#1111, #1168, #1226).
- **Breaking, Go surface.** `store.EndDeviceManagementStore` gains `Release`, so
  an embedder that implements it must add the method (#1087), and
  `activity.Recorder.Middleware` is removed because the recorder is fed by the
  shared request observer (#1064). `HandleCreateEndDevice` and
  `HandleDeleteEndDevice` take trailing options; a call site is unchanged.
- **Breaking, registration and rekey.** A request whose certificate LFDI is the
  managed side of a management pair gets 403 (`managed-direct`) on every
  protocol route, since a DER connects in one scenario only (#1128). A managed
  rekey answers 409 while the old LFDI still has an EndDevice record or owns
  MirrorUsagePoints; remove them first. A manager acting on `/mup` for a managed
  LFDI needs that device's EndDevice record, and a rotated manager certificate
  is refused as `not-owner-or-manager` on delegated routes until an operator
  runs rekey (#1087). A `POST /edev` whose body lFDI differs from the
  certificate's, which v0.18.0 silently overrode with the certificate's, now
  gets 403 (not its manager) or 400 (malformed) (#1127).
- Every EndDevice now advertises `DERListLink`, and the server seeds one DER at
  `/edev/{id}/der/1` for each EndDevice, on `POST /edev` and at boot. A device
  that registered itself was served no `DERListLink` and had no DER, so a client
  following links could not find where to PUT its DERStatus, DERCapability,
  DERSettings or DERAvailability, and the dashboard and fleet view showed none. A
  device that already has a DER is not given a second one (#1162).
- Deleting an EndDevice removes its DERs and their DERCapability, DERSettings,
  DERStatus and DERAvailability, and its subscriptions, so a re-registered
  device at the same `/edev/N` no longer inherits them (#1100).
- Fleet DERAvailability staleness uses `derstatus.Assess`, the rule DERStatus
  already uses (1860 s at the 900 s pollRate), in place of a fixed 15 minutes. A
  reading dated more than one pollRate ahead is now stale. Mirror readings keep
  15 minutes (#1211).
- `GET /api/der/controls` counts a Response toward a control when it is sent for
  the listed device or a device that device currently manages, and adds
  `responses.byDevice` (#1202).
- The serving-CA startup check uses core's `HardwareModuleName` SAN rule, so a
  CSIP leaf whose critical SAN holds only that name no longer warns (#1163).
- The dashboard stream ends on shutdown and extends its write deadline, so an
  open admin tab no longer holds shutdown to its 10 s deadline (#1109).

### Fixed

- Mirror usage points now persist in `mirrorusagepoints.json` in the data dir, so a
  client that mirrored before a restart can still `POST /mup/{id}/mr` at the same
  href instead of getting 404 (#1205).
- The power chart no longer loses its last 15 minutes across a restart, and
  `latestW` is no longer null after one (#1206). With a data dir the mirror meter
  readings are journaled to `mirrormeterreadings.jsonl` and replayed at boot; the
  recorder compacts the journal on its first pass after each start and hourly
  after that, to the readings that can still reach a bucket it has not
  recorded. A window that starts before the journal's floor answers
  `readingsExpired` true, so the device fields of the 6 h and 24 h windows are
  flagged after a restart rather than quietly short. A multi-reading POST is
  journaled as one line, so a disk fault stores all of the batch or none. The buckets recorded just after a restart are now
  built from the same readings an uninterrupted server holds, so a device that had
  gone quiet is no longer dropped from a covered Total.
- The device log directory check refused every directory on Windows, where Go
  reports mode 0777, so the log could not run there. On Windows the log stays off
  unless `SEP2_DEVICE_LOG_DIR` is set (#1218).
- Admin UI: the Logs tab no longer jumps to the top on each dashboard frame, the
  drawer's poll overlap, first-page and focus defects are gone (#1079, #1085, #1129).

### Tests and internal

- Session tests take time from one clock, and the commitments fixtures read it once
  (#1118, #1105). The `mrid` format check has one owner in `pkg/sep2srv/mrid`
  (#1089), and the chart encoder is exported as `sep2admin.MarshalChart` for
  admin routes (#1113).

## [0.18.0] - 2026-10-21

This entry covers `v0.17.0..v0.18.0`. It is a MINOR release under the 0.x
carve-out: the range adds runtime DER programs, device profiles and multi-function
controls (`feature`) and changes admin startup and stored-control loading
(`breaking`, see Changed). `ieee-2030_5-core-go` moves from v0.24.0 to v0.27.0.

### Added

- Runtime DER programs. An admin can create DER program templates on an FSA
  (#920), create a program directly on one device (#921), edit and delete
  programs (#922), and list every program with its origin and restart behavior
  (#923). Program templates and origins are stored (#918), DefaultDERControls
  persist with seed-once fixture tracking (#917), and a program's version
  increments on every edit (#919).
- A DER control can carry several functions (#968), plus six more control
  functions and a curve list (#969). Each value kind's descriptor is served in
  the catalog (#1016), and a program default's functions and a device's default
  DER control can be read (#1037, #1026).
- A DER control can be sent to one device through a device-only FSA (#970) and
  to every device of an FSA in one request (#972).
- Devices have a stored name and a kind (aggregator or device), with
  `GET /api/device-profiles` and `PUT /api/device-profiles/{lfdi}`;
  `POST /api/devices` takes `name` and `kind` in place of `description`; a body
  that still sends `description` gets 400 "invalid JSON" and no device is
  created (#1032). Management pairs are now gated by device kind: pair create
  and rekey answer 409 for a manager stored as `device`, for a manager that is
  itself managed, and for a managed LFDI that is an aggregator (stored or
  derived from managing a device), and a profile PUT answers 409 on a kind
  change that contradicts existing pairs (#1033). `kind` is `aggregator` or
  `device` and is optional: an empty kind follows the pairs. A device with no
  profile reads as an aggregator if it manages any device, else as a device, so
  pairs written before this release keep working; existing pairs are not
  re-checked at upgrade, and the gate applies when a pair or profile is
  written.
- Admin UI: manage management pairs from the Devices tab (#926); program
  templates on the FSAs tab (#924); a device Programs drawer with origin and
  restart badges (#925); empty states that point at template creation (#927);
  a control window with device and FSA targets and default or scheduled
  controls (#971, #973); set a program's default control from the catalog and
  with a checkbox on programs (#1036, #1044); device names shown in most views
  (#1034); choose aggregator or device when adding (#1035).
- `make` takes its run ports from the environment (#960).
- Admin UI: unassign a device from an FSA in its Programs drawer, per FSA, with
  the server's refusal text shown when programs block it (#1053). The existing
  `DELETE /api/devices/{id}/fsa-assignment` also gains new 409 refusals:
  `live_controls` while the device holds a live FSA control (#987), and while
  device programs sit under the FSA (#949).

### Changed

- The admin listener no longer starts without a usable key, and any admin key
  under 16 characters is refused at boot (v0.17.0 accepted short keys, and its
  Make targets set `SEP2_ADMIN_KEY=admin`). When an admin listener is
  configured and `SEP2_ADMIN_KEY` is unset, the server reads `admin.secret` in
  the cert directory (override with `SEP2_ADMIN_SECRET_FILE`), creating it with
  mode 0600 on first start, and refuses a symlink, a file with loose
  permissions or owner, an empty file or a key under 16 characters before the
  admin port opens. With no admin listener configured, nothing is read,
  created or required. An admin listener is configured by `SEP2_ADMIN_LISTEN`
  (or its deprecated alias `SEP2_ADMIN_ADDR`), and the cert directory is
  `SEP2_CERT_DIR`, default `~/tls`. `make admin-key` prints the key. The Make targets no
  longer set `SEP2_ADMIN_KEY=admin`.
  **Operator action:** an operator who ran without a key, or with a key under
  16 characters, must set `SEP2_ADMIN_KEY` to 16 characters or more or let the
  server generate `admin.secret`, and log in at `/login` with that key or send
  it as a Bearer token (#646).

- The server requires `ieee-2030_5-core-go` v0.27.0 (#998, #1012). v0.27.0 adds
  only a vendored decode file, with no server change. DER curve modes are served as
  links (`<opModVoltVar href="/dc/3"></opModVoltVar>`), `opModFixedVar` as a FixedVar
  (`refType`, `value`) and `opModFreqDroop` as a FreqDroopType (`dBOF`,
  `dBUF`, `kOF`, `kUF`, `openLoopTms`). In a boot fixture a curve mode names
  a `der_curves` id (`op_mod_volt_var: "3"`; an unquoted number still works),
  and `op_mod_freq_droop` is a mapping of `db_of`, `db_uf`, `k_of`, `k_uf` and
  `open_loop_tms`, all required (#998).

- **Upgrade:** with `SEP2_DATA_DIR`, a stored DER control written by an
  earlier release with a curve mode, `opModFixedVar` or `opModFreqDroop` no
  longer loads. The server exits at boot naming the file, the record and the
  field, and the current shape. Rewrite each such record in that shape or
  remove it, then restart; the load stops at the first old record, so check
  the later ones too. A curve number N becomes `{"Href":"/dc/N"}`. A fixed var
  cannot be converted mechanically: its new `Value` is hundredths of a percent
  of the device rating `RefType` names, so it needs that rating. The records
  sit in `dercontrols.json`, `defaultdercontrols.json` and `fsas.json`. In
  `fsas.json` a record is a whole FSA with its templates and controls, so
  removing it drops all of them. When unsure, start from a clean data
  directory (#998).

### Fixed

- DER lists are served in IEEE 2030.5 Table 50 order over any backend. The `a`
  (after) query parameter is now ignored on DER lists (#485). This ordering
  change broke two tests in a consumer (the bridge).
- Device FSAs are rebuilt from admin assignments at boot (#915), and each FSA
  lists only its own DER programs (#916).
- A program's default control can be removed and set again (#1043).
- Server-made IDs have one owner instead of separate generators (#1010). This
  fixes duplicate-ID 500 responses and a shared anonymous usage point, and FSA
  IDs change from the clock modulo 100000 to the full number.
- Log values at the first call sites are escaped through one helper; the work
  is partial (part of #1000).
- The e2e suite no longer races on a stale device field, a `datetime-local`
  value at :00 or server start (#964, #1048, #958), and several timing-sensitive Go
  tests wait on signals instead of wall-clock timing (#857).

### Internal

No wire or API change, though some admin audit log lines changed: DER control
audit and refusal lines gain `remote_addr` and `admission` and one message text
changes to "admin: DER control request refused" (#991), and the FSA undo log's
`part` value for the scoped FSA is now `scoped_fsa` (#990). DER control building, the write path, FSA assignment,
refusal logging, scope keys and the boot fixture now share one implementation
each (#989, #990, #991, #992, #993, #1008, #1020); CodeQL runs as an advanced
workflow that skips `e2e/` (#1030); `golangci-lint-action` is pinned to a commit
(#1004); the admin UI lockfile alerts are cleared (#1007); the README no longer
carries version numbers that go stale (#1056).

### Security

- Security tightening: the FSA admin writes (create, delete, program attach and detach, and device
  FSA assignment and unassignment) now require a real credential from
  loopback: a request admitted only by the loopback bypass gets 401. Operators
  who used these routes or the FSA cards without logging in must log in at
  `/login` or send the admin key as a Bearer token. `POST /api/devices` is
  unchanged (#930). The admin listener also now requires a key; see the
  Changed entry for #646.

## [0.17.0] - 2026-10-13

This entry covers `v0.16.1..v0.17.0`. It is a MINOR release under the 0.x
carve-out: the range adds two fields to the admin delivery wire (`feature`) and
changes how `make run-sunspec` is configured (`feature`). No exported Go
identifier is added, removed or changed, and `ieee-2030_5-core-go` is
unchanged.

### Added

- Admin DER control delivery reports `concurrentMirrors` (two DER mirrors of a
  device overlapped, so the figure may undercount; separate component mirrors
  are flagged, never summed) and `excludedReadings` (DER W readings in the
  window the figure could not read). Under 2023, Forward and Reverse readings
  are netted as |Forward| - |Reverse|; same-direction readings from concurrent
  mirrors are never summed. A restarted client is not flagged. 2018 is
  unchanged (#813).

### Changed

- `make run-sunspec` runs the server on the SunSpec test PKI: it takes the
  SunSpec server chain, key and client CA bundle as required variables with no
  default, keeps the local dev CA so the admin plane starts, and prints the
  `--ca` bundle a client must use. The `SUNSPEC_ROOTS` default is gone. See the
  operator guide (#911).

## [0.16.1] - 2026-10-13

This entry covers `v0.16.0..v0.16.1`. It is a PATCH release under the 0.x
carve-out: the range holds one `bug fix` (a security fix) and no `feature` or
`breaking` entry. No exported Go identifier is added, removed or changed, and
`ieee-2030_5-core-go` is unchanged.

### Security

- Page panels refuse a write admitted by a one-time ticket: a POST, PUT, PATCH
  or DELETE to `/apps/{id}/` with only `?ticket=` now gets 401 before the Page
  runs. GET and HEAD with a ticket, and session or Bearer writes, are unchanged
  (#908).

## [0.16.0] - 2026-10-12

This entry covers `v0.15.0..v0.16.0`. It is a MINOR release under the 0.x
carve-out: the range adds embedder page panels to the admin plane (`feature`)
and shows them as tabs in the admin UI (`feature`), with a new exported field
`sep2admin.Panel.Page` and an additive `"page"` kind in `GET /api/ui/panels`.
No exported Go identifier is removed or changed, `apps` joins the reserved panel
IDs, and `ieee-2030_5-core-go` is unchanged.

### Added

- `sep2admin.Panel.Page`: a panel can carry an `http.Handler` instead of a
  View. The admin plane serves it at `/apps/{id}/` behind its own credential,
  Host and cross-origin checks, lets only its own origin frame it, and names it
  as `"page"` in `GET /api/ui/panels`. `Register` refuses a panel with both or
  neither of View and Page, and `apps` joins the reserved panel IDs (#903).
- Admin UI shows each page panel as a same-origin iframe tab, so an embedder's
  page appears beside the built-in tabs without a separate login (#904).

## [0.15.0] - 2026-10-10

This entry covers `v0.14.0..v0.15.0`. It is a MINOR release under the 0.x
carve-out: the range adds `SEP2_ADMIN_TRUSTED_ORIGINS` support to
`pkg/sep2adminplane` (`feature`) with new exported fields
`Settings.TrustedOrigins` and `Config.TrustedOrigins`. No exported Go identifier
is removed or changed, and `ieee-2030_5-core-go` is unchanged.

### Added

- `pkg/sep2adminplane` honors `SEP2_ADMIN_TRUSTED_ORIGINS`: `SettingsFromEnv`
  parses it into `Settings.TrustedOrigins`, `Config.TrustedOrigins` carries it
  into `New`, and `*` logs the `admin_cross_origin_disabled` WARN once at `New`
  (#900).

## [0.14.0] - 2026-10-10

This entry covers `v0.13.0..v0.14.0`. It is a MINOR release under the 0.x
carve-out: the range adds a DERMS tab sign-help view (`feature`) and a setting
for the admin plane's cross-origin check (`feature`), and fixes descriptor chart
and table layout at fleet size (`bug fix`). No exported Go identifier is
removed or changed, and `ieee-2030_5-core-go` is unchanged.

### Added

- DERMS tab "Sign help" button: an in-tab table of how a 2018 client's reading
  is shown (flowDirection 1 as import, 19 as export, 4 or missing as direction
  unknown). 2023 follows in its own issue (#892).
- `SEP2_ADMIN_TRUSTED_ORIGINS` lists origins the admin plane's cross-origin
  check admits; `*` turns the check off and logs a startup warning (#897).

### Fixed

- Descriptor charts and tables from the bridge are usable at fleet size: taller
  charts with a scrolling legend and readable time axis, and tables with their
  own scroll area and sticky header (#895).

## [0.13.0] - 2026-10-05

This entry covers `v0.12.0..v0.13.0`. It is a MINOR release under the 0.x
carve-out: the range adds device-reported connection and inverter status to the
admin UI and its payload (`feature`), and adds a public extension point for
Devices tab columns (`feature`). It also changes how the DERMS surface decides
that a device is connected (see Changed), which is operator-visible and is
recorded as `breaking`. No existing exported Go identifier is removed or
changed. Requires `ieee-2030_5-core-go` v0.24.0, up from v0.23.0.

### Added

- **Device-reported connection and inverter status.** A new internal decoder
  reads `connectStatus` (2030.5-2023, taken first), `genConnectStatus` and
  `storConnectStatus`, and the inverter code, from a device's DERStatus. When
  both 2018 fields are present the generator is primary and storage is reported
  alongside it, and the DER counts as connected if either is. A reading is
  stale after twice the pollRate plus 60 seconds (pollRate default 900 s, so
  1860 s); a reading with no `readingTime` is stale, and one dated more than
  one pollRate ahead is stale and flagged `clockAhead`. The dashboard payload
  gains `lastKnown`, a per-DER `ders` list and a per-device `derError`; a DER
  list or status read failure marks only that device and the payload stays 200.
  ([#887](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/887))
- **Devices tab columns for reported status.** The Devices tab shows a DER
  connection column and an inverter state column from the payload above, with
  Stale, No reading time, Clock ahead and "Last known, <age> old" markers, and a
  per-device error shown on its own row. The Overview shows "DERs (reported)"
  with "N connected, M disconnected, K stale, L last known".
  ([#888](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/888))
- **Embedder columns.** `sep2admin.DeviceColumnSource` (`Columns` and `Cells`)
  and `sep2adminplane.Config.DeviceColumns` let an embedder add columns to the
  Devices tab; a nil entry is refused with `ErrNilDeviceColumnSource`. The
  payload gains top-level `columns` and per-device `cells`, both empty when no
  source is wired, so a standalone server is unchanged. A source that errors,
  panics or overruns its per-pass timeout never removes rows: its cells show
  "-" and its column carries the error.
  ([#889](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/889))

### Changed

- **Breaking, DERMS.** The DERStatus stale limit moves from 900 s to 1860 s.
  Storage devices and 2030.5-2023 devices now count as connected. A hybrid
  device counts as connected if either side is. A future-dated status is now
  stale rather than connected. The DERMS fleet routes still return 500 when a store read fails; only the
  dashboard payload now marks the one device and stays 200.
  DERAvailability and mirror readings keep their 15 minute limit.
  ([#887](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/887))
- `ieee-2030_5-core-go` v0.23.0 to v0.24.0 (re-vendored), which adds
  `DERStatus.StorConnectStatus` and the 2023 `ConnectStatus`.
  ([#887](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/887))

## [0.12.0] - 2026-10-05

This entry covers `v0.11.1..v0.12.0`. It is a MINOR release under the 0.x
carve-out: the range adds a per-device comms recorder and the admin UI columns
that show it (`feature`), fixes two admin UI display faults (`bug fix`), and
removes the legacy dashboard page and its `SEP2_ADMIN_LEGACY_DASHBOARD`
setting (`breaking`, operator-facing). No exported Go identifier is removed or
changed; the removed configuration field was in `internal/config`. Requires
`ieee-2030_5-core-go` v0.23.0, unchanged.

### Added

- **Per-device comms recorder.** The new package `pkg/sep2srv/activity`
  records the last request time and a request count per device LFDI, in memory
  only, so after a restart no device has been seen. It adds `Recorder`, `New`,
  `NewWithClock`, the `Comms` states (`Online`, `Offline`, `NotSeen`,
  `Unknown`) and `DefaultOfflineAfter` (5 minutes). `assembly.RouterConfig`
  gains an optional `Activity` field and `sep2adminplane.Config` gains
  `Activity` and `CommsOfflineAfter`; both default to nil or zero, so no
  existing caller changes, and a nil recorder reports Unknown. Only requests
  that pass the identity and ACL layers count. The server reads
  `SEP2_COMMS_OFFLINE_AFTER_SECONDS` (whole seconds, 1 to 86400, default 300)
  and refuses a value outside that range at startup.
  ([#879](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/879))
- **Comms and Last request columns.** The admin UI Devices tab shows a Comms
  column (Online, Offline, Not seen, Unknown) and a Last request column
  (relative age, absolute UTC time on hover). The Overview shows "Comms online
  N of M" and the activity chart gains a "Comms online" series.
  ([#882](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/882))

### Fixed

- The dashboard payload orders devices by the trailing integer of their href
  (`/edev/1`, `/edev/2`, `/edev/10`) instead of by text (`/edev/1`, `/edev/10`,
  `/edev/2`), so the REST, SSE and UI lists agree. Hrefs with no trailing number
  come after, by text.
  ([#883](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/883))
- Wide tables in admin UI panels stay inside their card instead of overflowing
  it. ([#885](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/885))

### Removed

- **Breaking.** The pre-Svelte dashboard page and the
  `SEP2_ADMIN_LEGACY_DASHBOARD` setting that served it at `GET /`. The embedded
  admin UI is the only page. A deployment that sets the variable keeps starting
  (the variable is simply no longer read) but `GET /` now serves the embedded
  admin UI instead of the old page. ([#882](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/882))

## [0.11.1] - 2026-10-05

This entry covers `v0.11.0..v0.11.1` (one bug fix, plus release preparation).
It is a PATCH release under the 0.x carve-out: the only entry is a `bug fix`,
and no exported identifier changes.

### Fixed

- The admin UI Devices column shows the EndDevice enabled flag as "Enabled"
  instead of "ONLINE", and the Overview card reads "Registered devices". The
  dashboard JSON `enabled` field is now `null` when the EndDevice has no enabled
  flag, so the UI can tell "not set" from "disabled"; `DashboardDevice` is in
  `internal/adminplane`, so no exported Go identifier changes.
  ([#876](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/876))

## [0.11.0] - 2026-10-05

This entry covers `v0.10.0..v0.11.0` (6 merged pull requests: five feature and
maintenance changes and this release-preparation change). It is a MINOR
release under the 0.x carve-out: the range adds a streaming panel kind and
typed panel actions to `pkg/sep2admin`, with the plane setting and shutdown
methods that serve them, and the admin UI renders both (`feature`), and the rest is `bug fix`, `chore` and
`test`. No exported identifier is removed or changed, so nothing is `breaking`
under the repository's API policy. The additions, all in `pkg/sep2admin` and
`pkg/sep2adminplane`, are: the new `Stream*` and `Action*` types; the
`Panel.Stream` and `Panel.Actions` fields and the `Config.PanelActions` field;
the constants `ActionChoice`, `ActionInteger`, `ActionBoolean`, `ActionToggle`,
`ActionText`, `StreamMessage`, `StreamStatus`, `MaxActionsPerPanel`,
`MaxActionFields`, `MaxActionLabel`, `MaxActionTextLen`, `MaxActionBodyBytes`,
`MaxActionMessageBytes`, `MaxStreamParamLen` and `MaxStreamEventBytes`; the
sentinel errors `ErrInvalidAction`, `ErrInvalidActionValues`,
`ErrInvalidStream` and `ErrInvalidStreamParam`; the methods `Action.Parse`,
`Action.CheckChoices`, `Action.ListChoices`, `ActionValues.Bool`,
`ActionValues.Int`, `ActionValues.String`, `StreamParam.Validate` and the
`Error` and `Is` methods of the new error types; and `Plane.CloseStreams` and
`Plane.Close`. The
module's `go` directive moves from 1.26.3 to 1.26.8, so building it needs
Go 1.26.8 or newer. Requires `ieee-2030_5-core-go` v0.23.0.

### Added

- **Streaming panels.** A `sep2admin.Panel` can set the new optional `Stream`
  field to serve a live feed over server-sent events beside its `View`.
  `Stream`, `StreamParam`, `StreamRequest`, `StreamEvent`, `StreamEventKind`,
  `StreamOpenFunc` and `StreamSendFunc` are new, and `Register` refuses a
  malformed `Stream`. Opens are bounded, the final status event is marked so
  clients stop reconnecting, and refused cross-origin streams are logged.
  `Plane.CloseStreams` ends every open stream with a final status and refuses
  new ones; call it before the serving `http.Server`'s `Shutdown`. The server
  mounts `GET /api/ui/panels/{id}/stream` unconditionally, so the boot route
  list gains one route, and registers `CloseStreams` for shutdown.
  ([#866](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/866))
- **Typed panel actions.** A `sep2admin.Panel` can set the new optional
  `Actions` field, typed forms the shell offers beside `View`. `Action`,
  `ActionField`, `ActionFieldKind`, `ActionResult`, `ActionRefusal`,
  `ActionValueError` and `ActionValues` are new, and `Register` refuses
  malformed actions. They are served under `/api/ui/panels/{id}/actions` only
  when the new `sep2adminplane.Config.PanelActions` is set; off, those routes
  answer 404. A running action is counted from admission. Every action that
  reaches the plane is audited, and a refused POST of a known action is
  logged; an unknown panel or action (404) and the action-list refusals (429
  and 503) are not logged. `CloseStreams` already tells running actions to
  stop and refuses new ones with 503; `Plane.Close(wait)` calls it and adds
  only a bounded wait of up to `wait` and a return value, the number of
  actions still running at the bound. Both are new methods, so no existing
  signature changes.
  ([#868](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/868))
- **Admin UI renders streaming panels.** The shell shows a stream panel's live
  feed and its state, and ends it on the final status event.
  ([#870](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/870))
- **Admin UI renders panel actions.** The shell shows a panel's typed actions
  as forms and runs them; the action toggle state, reload and timeout are
  handled.
  ([#872](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/872))

### Changed

- Moved to Go 1.26.8, `ieee-2030_5-core-go` v0.23.0 and current `golang.org/x`
  modules, clearing the standard-library and `x/crypto`, `x/net` advisories
  govulncheck reported at the old pins. The `Dockerfile` builder image and the
  CI note move with it.
  ([#871](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/871))
- README: latest-release and core-pin statements corrected to v0.11.0 and
  v0.23.0.

## [0.10.0] - 2026-10-03

This entry covers `v0.9.0..v0.10.0` (5 merged pull requests: four feature and
maintenance changes and this release-preparation change). It is a MINOR
release under the 0.x carve-out: the range adds a configuration surface and an
exported option (`feature`), and the rest is `chore` and `documentation`. No
exported identifier is removed or changed, and no request or response changes
shape, so nothing is `breaking`. Requires `ieee-2030_5-core-go` v0.22.0.

### Added

- **Configurable notification timeouts.** `subscription.WithNotificationTimeouts`
  sets the POST, dial and creation-resolve durations of a `Manager`; zero keeps
  the 30 s, 30 s and 5 s defaults, and `NotificationTimeouts.Validate` refuses
  a negative field by name; the dial budget is capped at the POST timeout.
  The server binary reads
  `SEP2_NOTIFICATION_POST_TIMEOUT`, `SEP2_NOTIFICATION_DIAL_TIMEOUT` and
  `SEP2_NOTIFICATION_RESOLVE_TIMEOUT` as Go durations; an unparseable or
  non-positive value keeps the default and logs a warning naming the variable.
  ([#856](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/856))

### Changed

- Moved to `ieee-2030_5-core-go` v0.22.0, which adds a configurable CCM
  handshake timeout.
  ([#860](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/860))
- `.gitignore` ignores only the repository-root `certs/` folder, so
  `internal/certs/` and nested `certs` folders are no longer hidden from
  `git status`.
  ([#852](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/852))
- README: removed the `SEP2_USE_CORE_ROUTER` toggle text, the `pkg/sep2` line,
  the Interop section and the `make run-ccm` line; documented the notification
  timeouts; corrected the release and core version statements.
  ([#854](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/854))

## [0.9.0] - 2026-10-01

This entry covers `v0.8.0..v0.9.0` (2 merged pull requests). It is a MINOR
release under the 0.x carve-out: the range adds an optional panel picker
contract, a route and the shell control for it (`feature`), and one request
that v0.8.0 answered 200 is now refused with 400 (`breaking`). Requires
`ieee-2030_5-core-go` v0.21.0.

### Added

- **Panel picker.** A `sep2admin.Panel` can set the new optional `Picker`
  field, a pair of functions `Choices` and `Select`, to offer a closed list of
  choices from which the shell asks it to show a subset. `Register` refuses a
  picker with either function nil (`ErrInvalidPicker`). `GET /api/ui/panels`
  adds `"picker":{"max":16}` to a panel that has one, and the new
  `GET /api/ui/panels/{id}/choices` returns `{"max":16,"choices":[{id,label}]}`.
  `GET /api/ui/panels/{id}?sel=a&sel=b` renders the panel for the selection:
  only IDs that match the panel's own choices reach `Select`, a well-formed
  unknown ID is dropped, and when every ID is dropped `View` answers. A
  selection holds at most 16 IDs, each matching `^[A-Za-z0-9_.:-]{1,64}$`
  with no duplicate. `Choices` accepts at most 256 entries with labels of 1 to
  128 characters; a duplicate choice ID or label is refused. `Choices` and
  `Select` run under the same one-at-a-time flag and timeout as `View`. A panel
  with no `Picker` keeps its wire shape.
  ([#848](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/848))
- **Picker control in the admin shell.** A panel that declares a picker shows
  a search box and checkboxes, with Clear, Select all and Apply. The applied
  selection is kept in the browser's local storage per panel, not in the URL.
  A saved ID that has left the choices is not sent, and the panel says how
  many saved choices are no longer available. If a refreshed selection is
  refused with 400, the last good view stays on screen with a message.
  ([#849](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/849))

### Changed

- **Breaking.** A request to `GET /api/ui/panels/{id}` that carries a
  non-empty query string is refused with 400 and the body
  `{"error":"invalid selection"}` when the panel has no `Picker`, where v0.8.0
  ignored the query and answered 200. On a panel that has a picker, a query
  with a key other than `sel`, a query over 2048 bytes, an ID outside the
  pattern, a duplicate ID or more than 16 IDs is refused the same way. A
  request with no query is unchanged. One case, read from the code and not
  exercised: a panel read authenticated by a one-time `?ticket=` parameter has
  its ticket consumed and is then answered 400. The bridge sends no query and
  is not affected. To adapt, send no query string to a panel that has no
  picker, and send only `sel` to one that has. Authenticate panel reads with
  the admin client certificate, the `Authorization: Bearer` header or the
  session cookie, not `?ticket=`; the shell uses a ticket only for
  `/dashboard/events`.
  ([#848](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/848))

## [0.8.0] - 2026-10-01

This entry covers `v0.7.0..v0.8.0` (63 merged pull requests). It is a MINOR
release under the 0.x carve-out: the range adds new routes, packages and
admin UI panes (`feature`) and changes several exported signatures
(`breaking`), neither of which can be a PATCH. Requires
`ieee-2030_5-core-go` v0.21.0.

### Added

- **Flow reservation as a DERMS workflow.** A flow reservation request is held
  for the operator's answer or a deadline fallback, answered, revised
  (cancel-and-create) or cancelled through new admin routes, and cancelled by
  the requesting client. Response list subscribers are notified, the list
  advertises a short `pollRate` while a request is pending, ended reservations
  are removed after a grace period, and pending requests and interrupted writes
  are recovered at startup. Requests, responses and cancel marks persist, and
  pending requests are recovered, only when `SEP2_DATA_DIR` is set; the default
  is in-memory and loses them on restart.
  ([#736](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/736),
  [#755](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/755),
  [#768](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/768),
  [#770](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/770),
  [#778](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/778),
  [#781](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/781),
  [#782](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/782),
  [#789](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/789),
  [#796](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/796),
  [#811](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/811))
- **Commitment ledger.** Fleet windows, grant fit rules and a ledger that
  serializes check-then-write per fleet and reads grants and controls from
  their own stores each time; it keeps no copy of any commitment. Every admin
  DER control create, and every flow reservation grant whose interval has a
  positive duration, is checked against it. A grant can be cancelled or
  revised through it, and a read route serves each fleet's current
  commitments.
  ([#741](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/741),
  [#747](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/747),
  [#749](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/749),
  [#750](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/750),
  [#753](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/753),
  [#809](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/809))
- **DER controls.** DERControls and their lifecycle records persist;
  `EventStatus` and `DERControlListLink.all` are derived at serve time; a
  control links to a grant and carries a target power; admin routes create,
  list and cancel controls; and each admin-issued control reports metered
  delivery.
  ([#725](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/725),
  [#726](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/726),
  [#742](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/742),
  [#745](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/745),
  [#808](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/808))
- **Fleet read API.** Admin routes for aggregator status and measurements,
  now carrying each fleet device's EndDevice id and href.
  ([#719](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/719),
  [#795](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/795))
- **Admin UI.** The DERMS tab gains a fleet pane, a request queue pane with
  answer, revise and cancel actions, and a dispatch pane that executes a live
  grant or sends a plain dispatch and shows metered delivery; the Send DER
  Control card is wired to the admin API; the fleet, request queue and dispatch
  panes show `Source:` labels and show each fleet's commitments; entering the Devices or FSAs tab reloads
  the FSA list and topology; and a chart section renders in panels. The admin UI type check now
  runs in CI.
  ([#730](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/730),
  [#748](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/748),
  [#765](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/765),
  [#769](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/769),
  [#790](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/790),
  [#792](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/792),
  [#807](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/807),
  [#812](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/812),
  [#814](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/814),
  [#816](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/816),
  [#838](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/838))
- **Embeddable admin plane.** New public package `pkg/sep2adminplane`: a
  facade over the admin plane with a loopback bypass switch, a `ReadOnly`
  mode that mounts no admin write route except `POST /auth/login` and
  `POST /auth/ticket`, and an exported `SettingsFromEnv` with its `Settings`
  type. An embedder can register tabs that the shell renders.
  ([#835](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/835),
  [#837](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/837),
  [#840](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/840),
  [#843](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/843))
- A generic persistent scoped store in `pkg/store/memory`, and a retention
  bound on mirror meter readings.
  ([#771](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/771),
  [#823](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/823))

### Changed

- **Breaking.** `subscription.HandleCreateSubscription` takes a
  `subscription.ReadCheck` as its third argument; nil refuses every create,
  and `BuildProtocolRouter` passes its own. Only `/edev` resources can now be
  subscribed to: `/mup`, `/tm`, `/dcap` and every other non-`/edev` route are
  refused. An embedder that calls the handler must update its call.
  ([#830](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/830))
- **Breaking.** `flow_reservation.HandlePostResponse` takes a
  `ResponseSenderAuthorizer`. A posted DERControlResponse with no
  `endDeviceLFDI`, or a malformed one, is now refused with 400, and a Response
  whose `endDeviceLFDI` names neither the sender nor a device the sender
  currently manages is refused with 403, where v0.7.0 accepted both. Other Response types that name no device are still stored.
  ([#742](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/742))
- **Breaking.** The five mirror handlers `HandleCreateMirrorUsagePoint`,
  `HandleMirrorUsagePoint`, `HandlePutMirrorUsagePoint`,
  `HandleDeleteMirrorUsagePoint` and `HandlePostMirrorMeterReading` take an
  `EndDeviceManagementReader`. An embedder that calls them must update its
  calls.
  ([#722](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/722))
- **Breaking.** `NewFlowReservationLinkedEndDeviceStore` and
  `NewLogEventLinkedEndDeviceStore` take additional stores.
  ([#718](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/718))
- **Breaking.** The `flow_reservation.FRPCreator` interface is removed, and
  `HandlePostFlowReservationRequest` takes a `Submitter` in place of the store.
  ([#736](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/736))
- **Breaking.** The admin UI descriptor in `pkg/sep2admin` is version 2:
  `CurrentDescriptorVersion` is 2, `Row` is `[]Cell` (was `[]Value`),
  `Descriptor.Body` became `Descriptor.Sections`, `DefinitionEntry.Value` is
  now a `Cell`, and `ErrUnhandledBodyKind` now names `Section.Body`. A consumer
  that builds or reads descriptors must update.
  ([#835](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/835))
- The admin plane moves into `internal/adminplane`; embedders use the new
  `pkg/sep2adminplane` facade.
  ([#834](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/834))
- Adopts `ieee-2030_5-core-go` v0.21.0.
  ([#832](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/832))
- Change notifications carry status 0 where v0.7.0 carried 2.
  ([#780](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/780))

### Fixed

- Flow reservation: every server-built `FlowReservationResponse` gets a minted
  mRID; a request with a blank mRID is refused with 400 and one with an
  invalid `RequestStatus` is refused, where v0.7.0 accepted both; an answer-record conflict is told apart
  from an existing response; `potentiallySuperseded` is edition-aware and
  status times are ordered; a refused relink rolls back cleanly and a stored
  revision is named on retry; and a cancel-log line names the control when a
  DER cancel runs unlocked.
  ([#717](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/717),
  [#723](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/723),
  [#759](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/759),
  [#767](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/767),
  [#819](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/819),
  [#822](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/822))
- Deleting an EndDevice now removes its flow reservation records, log events,
  configuration, device status, power status, FSA and FSA link records and leftover
  registrations. Its DER records and its subscriptions are still left behind;
  that is not fixed in this release and is tracked in
  [#721](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/721).
  ([#718](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/718),
  [#724](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/724))
- An aggregator's mirror usage point is attributed to the managed device, and
  seeded DER programs get the runtime href shape.
  ([#722](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/722),
  [#746](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/746))
- Fleet reads fail with 500 when a store read fails, flag a sum whose
  direction is unknown, and map Net `flowDirection` for 2023 DER readings; the
  dashboard device list reports store errors and every device.
  ([#758](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/758),
  [#774](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/774),
  [#787](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/787),
  [#818](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/818))
- Admin UI: the fleet pane bounds its fetch, the queue pane shows every
  failure and the cancel-requested flag, and delivery shows small values and
  open windows truthfully.
  ([#757](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/757),
  [#786](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/786),
  [#817](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/817))
- Two flaky tests are made deterministic, and a test now fails when a
  sensitive admin write is listed as non-sensitive. No runtime change.
  ([#788](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/788),
  [#820](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/820))

### Security

- A subscription's `subscribedResource` is now checked against the same read
  decision the GET routes use. On create, a resource the caller could not GET
  is refused with 400; at delivery, each stored subscription is re-checked, so
  a subscriber that can no longer read the resource is not notified. Only
  `/edev` resources can be subscribed to. Versions 0.7.0 and earlier are
  affected; 0.8.0 fixes it. The subscription route is mounted whenever the subscription
  store is present, which is the default store set, so no non-default
  configuration is needed to be affected. See GHSA-95gm-c948-4xxm
  (https://github.com/GRIDAPPSD/ieee-2030_5-server-go/security/advisories/GHSA-95gm-c948-4xxm).
  ([#830](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/830))

## [0.7.0] - 2026-09-25

This entry covers `v0.6.0..v0.7.0` (3 merged pull requests).

### Changed

- **Breaking.** Adopts `ieee-2030_5-core-go` v0.20.0's CCM-8-only `sep2tls`.
  The protocol listener now negotiates only
  `TLS_ECDHE_ECDSA_WITH_AES_128_CCM_8`; the GCM cipher-suite fallback is gone.
  A client, monitoring probe, or test harness that only offered GCM can no
  longer complete a TLS handshake against the protocol listener; a client
  offering CCM-8 (the standard's mandatory suite) now connects under this
  server's default configuration, having already connected when
  `SEP2_CCM=true` was set. `make run-ccm` is now an alias for `make run`,
  since the two modes
  became identical. The Python client and the stress load generator's `-ccm`
  flag cannot yet reach a CCM-8-only server; not fixed in this release.
  ([#709](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/709),
  [#707](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/707),
  [#708](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/708))
- `pkg/adminui/web` (formerly `internal/server/web`) is now a public package:
  the embedded FS is unexported in favor of an `Assets()` accessor. No
  behavior change; no known consumer currently imports it.
  ([#705](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/705))

### Removed

- **Breaking.** The `SEP2_CCM` environment variable and the `EnableCCM`
  configuration field (`pkg/sep2server.Config`, `pkg/sep2srv.Options`,
  `internal/config.Config`) are removed, not deprecated. Setting `SEP2_CCM`
  in the environment now has no effect.
  ([#709](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/709))

### Fixed

- Two false README claims are corrected (development on GitLab; core
  consumed via a local-path `replace` directive), and the dead
  `.gitlab-ci.yml` is removed. No runtime change.
  ([#706](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/706))

## [0.6.0] - 2026-09-24

This entry covers `v0.5.0..v0.6.0` (12 merged pull requests; two,
[#574](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/574) (an
intermediate core hop folded into the #690 citation) and
[#697](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/697) (a
regression test, no server-go runtime change), are not cited separately
below). `CHANGELOG.md` carries no entries for `v0.4.0` or `v0.5.0`. See the
published GitHub Releases for
[v0.4.0](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/releases/tag/v0.4.0)
and
[v0.5.0](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/releases/tag/v0.5.0),
each with a per-commit table. Two breaking changes live only there: the
default certificate directory moved outside the working tree (v0.4.0), and
admin write routes began requiring a real credential, closing a loopback
bypass (v0.5.0). A reader upgrading from `v0.3.0` on this file alone should
read both releases first.

### Added

- `FlowReservationRequestListLink` and `FlowReservationResponseListLink` are
  now advertised on every served `EndDevice`, mounted at `/edev/{id}/frq` and
  `/edev/{id}/frp`. A client that discovers resources by following links can
  now reach the flow reservation lists; a client that hardcodes the address
  needed no change.
  ([#699](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/699),
  [#693](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/693))
- CI now fails when the vendored tree differs from the pinned modules.
  CI-only gate; no runtime change.
  ([#694](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/694))
- The admin plane can provision EndDevice management pairs through new
  `EndDeviceManagementStore.RekeyManager` / `RekeyManaged` methods on
  `*memory.EndDeviceManagementStore`. Purely additive; no existing signature
  changed.
  ([#677](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/677),
  [#440](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/440))
- Admin UI: renders a descriptor's table and definition-list bodies.
  Frontend-only; no Go API surface.
  ([#610](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/610))
- `Config.ServingCAFile` and `Config.DeviceCAFile` separate the serving CA
  from the device CA, each falling back to the legacy `CAFile` when unset. A
  deployment that never sets the new variables behaves exactly as before.
  ([#638](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/638),
  [#622](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/622))

### Changed

- **Breaking.** `ieee-2030_5-core-go` bumped `v0.17.0` -> `v0.19.0`. This
  range retypes `RequestStatus`. It was an optional pointer to a bare
  integer; it is now a mandatory struct of `dateTime` and `requestStatus`,
  the complex type the schema declares. `DERAvailability` gains
  `reserveChargePercent` and `reservePercent`, which round-trip unchanged
  through this server's DER handler, and loses `omitempty` on
  `readingTime`, which is now always emitted, including as a literal zero;
  no test in this repository observes that field. A consumer that reads or
  constructs `RequestStatus` values, directly or through server-go's
  exported types that embed it, must rebuild against core v0.19.0 and
  re-check that code. A consumer that reads `DERAvailability.readingTime`
  should re-check it against the new always-emitted zero; any other
  consumer needs no change.
  ([#690](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/690))

### Fixed

- **Breaking.** The manager write-delegation rule is replaced with an
  explicit allow-list: only the four DER PUT sub-resources and the LogEvent
  POST are now delegated to a manager on a device it manages. Every other
  write below `/edev/{id}` that the previous wildcard rule permitted is now
  refused. An aggregator or manager client that wrote to a sub-resource
  outside that list must make that write with the device owner's own
  credential instead; it now gets refused where it previously succeeded
  with the manager's.
  ([#679](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/679),
  [#510](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/510))

### Security

- **Breaking.** The admin listener's client trust anchor now defaults to the
  serving CA rather than the host root store. A deployment running
  `AdminTLS` with an operator certificate signed by a public CA, and no
  explicit setting, previously verified against the host root store; it now
  verifies against the serving CA and fails the handshake unless
  `SEP2_ADMIN_CLIENT_CA=system` is set explicitly.
  ([#657](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/657),
  [#624](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/624),
  [#418](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/418))
- `GET /api/certs/ca` previously echoed the stored CA file's raw bytes; a
  combined-PEM layout leaked the CA private key. It now serves only
  certificate DER the server re-encodes itself.
  ([#652](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/652),
  [#644](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/644))
- A one-time admin ticket could mint its own successor, making a single
  leaked ticket an unbounded credential. Now refused.
  ([#653](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/pull/653),
  [#641](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/641))

## [0.3.0] - 2026-09-17

### Added

- `assembly.Stores.EndDeviceManagers` (`store.EndDeviceManagementStore`), with the in-memory
  `memory.EndDeviceManagementStore`: provisioned (manager, managed) LFDI pairs through which an
  aggregator reaches the EndDevices it manages. The server binary and `sep2server.NewStores` wire an
  empty store; admin-plane provisioning and persistence are tracked in
  [#440](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/440). See
  [docs/enddevice-access.md](docs/enddevice-access.md).
  ([#354](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/354))
- `store.ErrInvalidManagementPair`, returned when a management pair has an empty or non-canonical
  LFDI or names a device as its own manager.
  ([#354](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/354))
- A log line for ownership refusals on `/edev/{id}` (route, caller LFDI, requested id, reason class),
  budgeted at 5 lines per caller and 100 total per one-minute window, shared by all callers. A window
  that suppressed at least one line reports the suppressed count, by reason, when it closes.
  ([#354](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/354),
  [#447](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/447))
- `internal/dercontrol`, the server-side DER control issuer: turns an operator's DER control request
  into a `DERControl` event and keeps its lifecycle record (issue, supersede, cancel). No HTTP route
  yet; the route, served status, and persistence are tracked in
  [#419](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/419).
  ([#563](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/563))
- The admin UI frontend toolchain: a Svelte source tree, a built bundle embedded via `go:embed`, an
  SPA handler at `GET /ui/`, and a stale-bundle gate (`make ui-check`).
  ([#363](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/363))
- `CSIP_SUNSPEC_REQUIRED`: demands the SunSpec CSIP fixture material and fails the run instead of
  skipping it when unset.
  ([#348](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/348))
- `DERCurveSpec.creation_time` (optional): a curve whose spec sets it is served with exactly that
  value; a curve that leaves it out is served with the fixture's load time, never `0`.
  ([#539](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/539),
  [#555](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/555))
- `make ci-local` and `make ci-local-drift-check`: run the same gates `ci.yml` runs, locally, and fail
  if a CI gate has no local counterpart.
  ([#410](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/410))

### Changed

- **Breaking for embedders and clients.** Every route under `/edev/{id}` now answers only the device
  whose certificate LFDI is stored on the EndDevice, or its provisioned manager. Other callers get
  `403` (not owner or manager, no identity, or a record with no LFDI) or `404` (no such EndDevice, for a
  caller with an identity);
  a store failure, or no EndDevice store wired, is `500`. A manager may `GET`/`HEAD` the record and use
  every route below it except the Registration; it may not `PUT` or `DELETE` the record. `GET /edev`
  lists only the caller's own and managed EndDevices, with `all` counting that set and `results` the page.
  Deployments that relied on any certificate reaching any EndDevice, or on `GET /edev` listing the
  fleet, must change.
  ([#354](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/354))
- `BuildProtocolRouter` logs when it substitutes a deny-all stub for a nil `AuthPolicy.Identity`.
  ([#354](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/354))
- `subscription.HandleCreateSubscription` takes a notificationURI validator as
  its second argument: pass `(*subscription.Manager).ValidateNotificationURI`,
  or nil for the default policy. `subscription.NewManager` accepts
  `ManagerOption`s, including `WithDestinationPolicy`.
  ([#427](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/427))
- **Breaking.** The admin credential model is split: `?ticket=` stays strictly single-use, while a new
  `admin_ticket` cookie is validated without being consumed, on a sliding idle timeout with a
  non-extendable absolute cap. An integration that assumed the cookie was consumed per request, or
  reused a query ticket across requests, must move to the cookie.
  ([#365](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/365))
- The operator dashboard's nine working capabilities are rewritten as Svelte panels served at
  `GET /ui/`; the previous single-string-constant page stays available behind a rollback flag.
  **Corrected during verification: not breaking.** `GET /` is unchanged and the prior placeholder
  page remains reachable behind the rollback flag; no protocol client or wire contract is affected.
  ([#364](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/364))
- The admin dashboard's shared state (SSE connection, activity history, FSA list, topology tree) moved
  into a shell component rendered once for every admin UI path, so a client-side route change no
  longer closes the event stream or drops the activity history.
  ([#560](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/560))
- An unauthenticated top-level browser navigation now gets a `303` redirect to `/login` instead of a
  JSON `401`; every other unauthenticated request keeps the JSON `401`.
  ([#402](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/402))
- **Breaking.** `ieee-2030_5-core-go` bumped `v0.15.0` -> `v0.16.0`. `opModFixedW` and `opModMaxLimW`
  on DER control resources are now hundredths-of-percent (`SignedPerCent`/`PerCent`) rather than the
  previous multiplier-and-value shape; a fixture still in the old shape fails to load, and an
  out-of-range percent value is refused at load.
  ([#535](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/535))
- **Breaking.** `ieee-2030_5-core-go` bumped `v0.16.0` -> `v0.17.0`. `curve_type` in the committed
  BASIC-004, BASIC-005, BASIC-006, BASIC-011, BASIC-012 and BASIC-015 CSIP fixtures is renumbered to
  core's mode-based numbering (table in
  [GRIDAPPSD/ieee-2030_5-core-go#162](https://github.com/GRIDAPPSD/ieee-2030_5-core-go/issues/162)).
  An operator with a custom boot fixture file must renumber it the same way, and only once every
  client reading this server has moved to core v0.17.0 semantics.
  ([#539](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/539),
  [#555](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/555))

### Deprecated

### Removed

- **Breaking.** `PUT` on the `DefaultDERControl` route
  (`/edev/{id}/fsa/{fsaId}/derp/{derpId}/dderc`) is no longer mounted on the protocol router; the
  handler also refuses `PUT` itself with `405 Allow: GET, HEAD`. Default controls are set only by the
  server (boot fixture today).
  ([#456](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/456))

### Fixed

- The subscription notifier returns an error instead of panicking when a notification is attempted
  after the notifier has shut down.
  ([#460](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/460))
- Boot fixture records are seeded once against persisted state, rather than being re-seeded (and
  potentially duplicated or reset) on every restart.
  ([#352](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/352))
- The EndDevice ownership gate now refuses (`500`) when the EndDevices store is absent or mis-wired,
  instead of behaving as if every device were absent.
  ([#359](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/359))
- `DERProgramStore.Update` now persists to disk, matching the read path; previously an update was
  silently lost on restart.
  ([#495](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/495))
- Protocol and admin-plane `4xx` responses no longer echo raw decoder/parse error text to the client;
  the client gets a fixed message and the detail is logged with the route pattern.
  ([#360](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/360))

### Security

- Routes under `/edev/{id}` no longer let a device holding a CA-signed client certificate reach
  another device's EndDevice or the resources under it, and `GET /edev` no longer discloses every
  device's LFDI and SFDI. ([#354](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/354))
  Two cross-device paths that were open at the time of that change are now both closed, in this same
  release: `DELETE /edev/{id}/sub/{subId}` is scoped to the EndDevice named in the path (see Fixed,
  [#435](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/435)), and `POST /edev` refuses
  with `409` instead of returning another device's record on an index or SFDI collision (see Fixed,
  [#443](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/443)).
- **Breaking, corrected during verification (was unmarked).** `DELETE /edev/{id}/sub/{subId}` now
  compares the subscription's stored `href` against the path, so a `subId` belonging to a different
  EndDevice returns `404` and the subscription is left in place, instead of being deleted with a
  `204`.
  ([#435](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/435))
- **Breaking, corrected during verification (was unmarked).** `POST /edev` now answers `409 Conflict`,
  instead of returning the existing record, when the allocated index or the computed SFDI is already
  held by a different EndDevice; the in-memory index is seeded from the store on startup so a restart
  cannot hand out an already-occupied index.
  ([#443](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/443))
- `PUT /edev/{id}` no longer takes the LFDI or SFDI from the request body. A device could rewrite its
  own record with another device's identity, redirecting that device's `GET /edev` and `POST /edev`
  and its manager's access to the rewritten record, or erase its own identity and lock itself out.
  ([#434](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/434))
- **Breaking, corrected during verification (was unmarked).** Subscription `notificationURI`
  destinations are validated.
  `POST /edev/{id}/sub` refuses non-http(s) URIs, hosts that do not resolve,
  and loopback, link-local, unspecified, local multicast, and known cloud
  metadata addresses (including their IPv4-mapped, IPv4-compatible, and NAT64
  forms) with `400 Bad Request`. Delivery re-checks the address at connect
  time, bounds the lookup and shares its connect time across a host's
  addresses, does not follow redirects, ignores proxy environment variables,
  and redacts userinfo, query values, and fragments from logs. `SEP2_NOTIFICATION_ALLOW_LOOPBACK=true` allows loopback for test
  harnesses.
  ([#427](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/427))
- Admin-plane hardening: every response now carries `Content-Security-Policy: frame-ancestors 'none'`,
  `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff` and `Referrer-Policy: no-referrer`; a
  failed admin credential attempt (login form or Bearer) is logged; and a bug where the login page's
  own headers were silently dropped by a premature `WriteHeader` is fixed.
  ([#413](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/413))
- **Breaking.** A state-changing admin request declaring cross-origin provenance (`Sec-Fetch-Site`
  other than same-origin/none, or a mismatched `Origin`) is refused with `403` before any handler
  runs; an admin write route that decodes a body now refuses an undeclared or mismatched Content-Type
  with `415`.
  ([#416](https://github.com/GRIDAPPSD/ieee-2030_5-server-go/issues/416))

[0.3.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.2.0...v0.3.0
[0.6.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.5.0...v0.6.0
[0.7.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.6.0...v0.7.0
[0.8.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.7.0...v0.8.0
[0.9.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.8.0...v0.9.0
[0.10.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.9.0...v0.10.0
[0.11.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.10.0...v0.11.0
[0.11.1]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.11.0...v0.11.1
[0.12.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.11.1...v0.12.0
[0.13.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.12.0...v0.13.0
[0.14.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.13.0...v0.14.0
[0.15.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.14.0...v0.15.0
[0.16.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.15.0...v0.16.0
[0.16.1]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.16.0...v0.16.1
[0.17.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.16.1...v0.17.0
[0.18.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.17.0...v0.18.0
[0.19.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.18.0...v0.19.0
[0.20.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.19.0...v0.20.0
[0.21.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.20.0...v0.21.0
[0.22.0]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.21.0...v0.22.0
[0.22.1]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.22.0...v0.22.1
[Unreleased]: https://github.com/GRIDAPPSD/ieee-2030_5-server-go/compare/v0.22.1...HEAD
