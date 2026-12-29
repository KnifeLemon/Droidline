# Changelog

What changed in each version of Droidline, for the people using it. The release workflow puts the section of the
version it publishes under "What's Changed" in the GitHub release notes, above the list of pull requests.

Add a `## <version>` section before tagging a release. Write what someone using Droidline notices: what's new, how to
call it, what it does and doesn't do.

## 0.1.14

### Fixed

- `droidline mcp` reconnects when its connection to the server has closed. Before, if no tool was called within
  30 seconds of startup, or `droidline serve` restarted, every later call failed with "broken pipe" until the MCP
  server was restarted. A command that was already sent is not repeated.
- `droidline inspect` and `droidline webdriver` had the same problem and reconnect too. A recording in the inspector
  goes on after `droidline serve` restarts, without the actions made in between.
- The phone stays connected with the screen off. A sleeping phone used to stop sending its keepalive, so the server
  dropped it after 75 seconds, and a text message or notification that arrived then could reach the PC late. While it
  is paired, the app now keeps the phone's processor awake. The screen can stay off. This uses more battery. Leave
  **Battery optimization** on **Not restricted**, because many phone brands still stop apps in the background.

## 0.1.13

### New, all optional

More commands for the phone's own data and functions, each behind its own card on the Setup tab and left out of
`droidline mcp` unless `--tools` names it. Until you allow one, the phone answers `NO_PERMISSION`.

- `wait_sms` waits for a new text message that matches `address` or `contains` and returns it. The PC checks the
  inbox every second, so it needs only the SMS permission, not notification access.
- `sms_send(number, text)` sends a text message from the default SIM and answers once the network accepted every
  part, with `parts`, or with the new error `SEND_FAILED`. Carrier charges may apply.
- `dial(number)` starts a call in the phone app, and `hang_up()` ends the current call or rejects a ringing one.
- `files(path)` lists a folder in shared storage, sorted by `name` or `time`, and `pull(file, path)` copies a file of
  up to 32 MB to the PC. Paths outside shared storage are refused.
- `location()` returns `lat`, `lon`, `accuracy`, `time` and `provider`. A fix from the last `max_age` seconds comes
  back at once. The new error `LOCATION_OFF` means location is turned off on the phone. Location needs "Allow all the
  time", because commands run while the app is in the background.
- The **Messaging app** switch on the Status tab, or `@sms` in `notify_filter`, sends the notifications of whichever
  app is the default messaging app.
- `droidline mcp` marks `sms_send`, `dial` and `hang_up` as destructive.

### Fixed

- `sms` with `address` or `contains` read the text and sender of each MMS one by one, which took over a minute on a
  phone with 5,000 MMS and made `wait_sms` time out. It now loads them in bulk, and the same search takes a few
  seconds.
- The generated SDKs and the CLI no longer treat every parameter called `path` as a local file. Only the
  client-only `path` of `screenshot`, `dump` and `pull` is.

## 0.1.12

### New, optional

- `sms` reads the text messages stored on the phone, newest first, with `box` (`inbox`, `sent` or `all`),
  `address`, `contains`, `within` (seconds) and `max`. Each message has `address`, `text`, `time`, `box`, `read` and
  `mms`. It covers SMS and the text of MMS. Chat (RCS) messages stay inside the messaging app and are not included.
- `calls` reads the call history, newest first, with `type` (`all`, `incoming`, `outgoing`, `missed`, `rejected`,
  `blocked`), `number`, `within` and `max`. Each call has `number`, `name`, `type`, `time` and `duration`. Only calls
  made through the phone app are listed.
- `contacts` reads saved contacts sorted by name, each with `name`, `numbers` and `emails`. `query` matches the
  name, a number or an email.
- Each one is off until you tap **Allow** on its card (**SMS**, **Call history**, **Contacts**) on the app's Setup tab.
  Before that the answer is `NO_PERMISSION`. The `MISSING` column of `droidline devices` does not list them.
- `droidline mcp` leaves all three out unless `--tools` names them, also with `--read-only`.

### Changed

- `droidline mcp` now checks the steps of a `batch` against `--tools` and `--read-only` too, so `batch` can no
  longer run a tool the agent was not given.

## 0.1.11

### New, all optional

Picture search for games and other screens without elements. Nothing changes until you use these.

- `image_exists(image)` answers `true` or `false` at once and never fails, for an `if`.
- `find_images(image)` returns every place the picture appears, best first and without overlaps, each with `x`, `y`,
  `bounds` and `score`. It answers at once unless `timeout` is set, and `max` caps the count (20 by default).
- `wait_image_gone(image)` waits until the picture leaves the screen, such as a loading spinner.
- `find_image`, `tap_image` and the three commands above take three options:
  - `region` searches only inside left, top, right, bottom, which is faster and keeps matches inside the box.
  - `scales` also tries the picture at other sizes, such as `[0.8, 1, 1.25]`, for phones with another screen density.
  - `color` also requires the average color to agree, so a red and a green button of the same shape differ.

## 0.1.10

### New

- On Windows, `droidline doctor` checks whether the agent, client and discovery ports fall in a range Windows keeps
  for itself, which often happens with Hyper-V, WSL or Docker. A port there cannot be opened even though nothing uses
  it. Doctor names the range and suggests a free port to put in `config.toml`.

### Fixes

- Doctor no longer says "another program uses it" for an agent port that Windows has reserved.
- The release workflow downloads only the release files, so a Docker build record can no longer stop the GitHub
  release from being published.

## 0.1.9

### Fixes

- `droidline pair` and the other `droidline` commands, including `droidline mcp`, now reach the server on the port set
  in `[client] listen` in `config.toml`. They used `127.0.0.1:8780` unless `--addr` or `DROIDLINE_ADDR` said
  otherwise, so a changed port looked like no server was running. `--addr` and the `DROIDLINE_*` variables still win.
  (#1)
- When no server answers, the message names the address that was tried.

## 0.1.8

### New

- The app's Status tab ends with a card that opens the sponsor page: Fairy when the phone is in Korean, GitHub
  Sponsors otherwise. The repository has a Sponsor button, and the README links to the same pages.

## 0.1.7

### New

- Notifications have a `lines` field with the separate lines of a notification that gathers several alerts into
  one, where `text` is often only a summary. It is an empty list for ordinary notifications. Update the app to get it.
- Notification events have an `update` field: `true` when the app changed a notification that was already showing,
  `false` when it is new. The `key` stays the same across updates, so code that should act once per deposit or code
  can skip updates.

## 0.1.6

### New, all optional

- `droidline mcp --tools dump,screenshot,touch` lists and allows only those tools. A call to any other tool is refused,
  and a misspelled tool name stops the server from starting.
- `droidline mcp --read-only` keeps only the tools that look at the phone, such as `dump`, `screenshot`, `ocr`,
  `exists` and `notifications`. With both options, a tool has to pass each. Without them nothing changes.

### Fixes

- `tap_image` and `ocr_tap` were marked read-only in their MCP annotations although they tap. They are now marked as
  actions, so clients that ask before an action ask for these too.

## 0.1.5

### New

- `droidline.mcpb` on each release: a bundle for Claude Desktop and other MCP clients that carries `droidline` for
  Windows x64, macOS (Intel and Apple silicon) and Linux x64. Open it and the phone's commands appear as tools, with no
  separate install. On Linux arm64, use the release archive and `droidline mcp`.
- Droidline is listed in the MCP Registry as `io.github.KnifeLemon/droidline`.

## 0.1.4

### Changed

- The NuGet package shows the Droidline icon, and the package pages on PyPI, npm and NuGet open with the Droidline
  banner.

## 0.1.3

### New

- A .NET SDK on NuGet: `dotnet add package Droidline`, with the same commands as the Python and Node.js SDKs.

## 0.1.2

### New

- The SDKs are on the package registries: `pip install droidline` for Python and `npm install droidline` for
  Node.js. Both are published from this repository's release workflow.

## 0.1.1

### New, all optional

Nothing below runs or changes until you call it.

- Query selectors: pass an object as `by` to combine conditions, or to name an element by its neighbours, such as
  `{"class": "android.widget.Switch", "row": {"text": "Wi-Fi"}}`. The keys are `has`, `inside`, `row`, `below`,
  `above`, `left_of`, `right_of`, regular expressions on text and desc, the element flags, and `visible`, which skips
  list items Android keeps just past the edge of the screen.
- `find` and `find_all` return elements you can click, type into and search inside. `wait_idle` waits until the
  screen stops changing.
- `intent` opens any screen other apps may open, such as a Settings page.
- `batch` takes `cuts_network` for steps that drop the phone's link, such as Wi-Fi off and on again. The phone runs
  the steps while offline and the result arrives after it reconnects.
- `droidline inspect` shows the phone's screen and elements in a browser, suggests selectors with code in Python,
  Node.js and the CLI, and records a script while you use the phone.
- `droidline webdriver` lets Appium clients and Appium scripts drive your phones, with XPath, UiSelector, ids and
  accessibility ids. There is no ADB behind it, so `adb shell`, installing apps and force stop are not there.
- Leases: `droidline lease` and `lease()` borrow a free phone so two scripts never act on the same one.
- Pictures and text on screens without elements, such as games: `find_image` and `tap_image` match a picture, and
  `ocr` reads text with Tesseract, which you install on the PC yourself.
- A pytest plugin (`pytest -p droidline.pytest_plugin`) with a phone fixture, and for each failed test the commands
  it sent, a screenshot and the screen tree. Node.js has the same report helpers in `droidline/testing`.
- Device owner mode: set up once from a computer, and `clear_data` wipes an app directly. The guide on droidline.dev
  shows how to set it up and how to turn it off.
- A new symbol and app colours.

### Changed

- `wifi`, `data`, `airplane` and `kill` are removed. They pressed buttons in Android's Settings app, and every phone
  maker, Android version and language needed its own labels. The recipes page on droidline.dev shows how to do the
  same with `intent`, `touch` and `batch`, checked on Samsung phones.
- `clear_data` works only in device owner mode. Without it the answer is `NO_PERMISSION`, and the recipes page shows
  the Settings route.
- The WebDriver bridge answers `terminate_app` with "unsupported operation", for the same reason.

### Fixes

- `droidline rename` and `revoke` failed with `BAD_ARGS`. The app now shows a new name as soon as you rename the phone.
- On Android 15, `wait_idle` returned while a new page was still sliding in, so coordinates read right after it
  pointed off screen. It now waits until elements stop moving.
- Reading a field right after `input` or `clear` could return the old text.
- `scroll_to` could stop on a list item just past the edge of the screen, and tapping its centre hit the navigation
  bar. It now scrolls until the item is on screen.
- `proxy` answered `TIMEOUT` and turned the proxy off again even when the VPN had started.
- On Android 9 and 10, the first screenshot without screen capture permission blocked the phone for 60 seconds
  instead of answering `NO_PERMISSION`, and a second screenshot of a screen that had not changed could time out.
- `current` could name the app under the notification shade, or an empty activity for Droidline's own app.

## 0.1.0

The first release.

- `droidline serve` on the PC, and the Droidline app on the phone: an accessibility service, a keyboard and an
  optional per-app VPN. The phone connects out to the PC, so nothing on the phone listens and no USB cable or ADB is
  needed.
- Python and Node.js SDKs, a CLI, a local HTTP API and an MCP server for AI agents, with one name per command in all
  of them.
- Pairing by QR code or by a 6-digit code on the same Wi-Fi.
- The phone can be on the same Wi-Fi, behind a forwarded port or a tunnel, or on mobile data through a relay you
  deploy. Every line is encrypted end to end past the handshake.
- Commands for elements, text input, gestures, screenshots, apps, notifications, the clipboard and a per-app proxy.
- `droidline-fakephone`, a simulated phone with a small demo app, to try the SDKs without a phone.
