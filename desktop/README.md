# Runner Deck Desktop

Runs the Manager on your own computer, so runners work as normal processes with no Docker. On a Mac
that means Xcode and iOS builds. The same window can also open the panel of any Runner Deck server.

## Connections

Choose **Continue without signing in** to use only this Mac. This choice persists across
launches and keeps saved servers available under **Connections** (Cmd+K). It does not revoke
a separately approved device pairing. Disconnect the device under Connections to stop sharing.

Sign in to a server to see **All**, **This Mac** and **Server** in a single window.
The combined table labels each runner by host. Server summaries are read with the app's
existing server session. The server never receives the local inventory through this view.
Use **Manage** on a server row to open its Manager in the same window, then **All** to return.
System resources and events follow the selected host, using this Mac in the combined view.

Choose **Install on** in Quick Add before entering registration details. The selected host
owns the form and handles the registration. Switching hosts clears the form after confirmation.
Cmd+1 selects this Mac and Cmd+Shift+N focuses the local registration form.

The local Manager binds to loopback. Its random password lasts only for the current process.
The server list lives in `~/.runner-deck/desktop.json`. An optional `~/.runner-deck/server-url.txt`
can suggest an HTTPS panel URL without embedding a deployment address in the app.
OAuth-enabled servers open a browser for sign-in. Older panels use their own login page.

## Sharing runners between computers

1. Deploy the matching Manager behind HTTPS with authentication enabled. Keep its config
   directory persistent. Existing servers without the Devices page need this update first.
2. Sign in to the central panel, open **Devices**, name the computer and generate a pairing
   code. Keep it private. It expires after ten minutes and can only be exchanged once.
3. On that Mac, press Cmd+K and expand **Pair this Mac with a server**, verify the HTTPS origin, enter the
   code and allow management. The device credential stays in the macOS Keychain. The Manager
   receives it through a private pipe. One Mac can share with one central Manager at a time.
4. Repeat for other Macs. Open the same central panel on any authorised computer. The server's
   own runners remain under Runners. Paired machines and their runners appear under Devices.
5. Disconnect on the Mac to stop sharing and delete the local credential. Remove the computer
   under Devices to revoke the credential on the server. Neither operation unregisters a GitHub runner.

The Mac initiates outbound requests every eight seconds. The server stores device names and
credential digests in `devices.json`. Runner state and queued actions are transient. Reports include
platform, runner names, repositories, installation state and available busy/running status.
An administrator can request start or stop for existing runners only. The Mac rechecks each
request against the reported inventory. A reported busy runner cannot be stopped. If busy state
is unavailable, stopping may interrupt a job. Commands expire after 25 seconds and are delivered
at most once. Check the next report to confirm the resulting state. Offline devices cannot be
controlled. There is no remote shell, file access or unattended runner installation.

A non-desktop Manager can also poll the hub. Exchange a fresh pairing code as a bearer credential
with an empty JSON object at `POST /api/device-sync` on the HTTPS hub. Pass the returned
`device` value through the service secret environment variable `RUNNER_DECK_DEVICE_TOKEN`
and the hub origin through `RUNNER_DECK_HUB`. The device credential is filtered out of job environments.

Closing the connection window leaves the application in the menu bar. Quit from the menu to stop
the local Manager and its runners.

## Install

Download for [Apple Silicon](https://github.com/sharkpaw/runner-deck/releases/download/desktop-latest/RunnerDeck-macos-arm64.dmg) or [Intel](https://github.com/sharkpaw/runner-deck/releases/download/desktop-latest/RunnerDeck-macos-x64.dmg), and drag the app to Applications.

The app is not notarized by Apple yet, so macOS refuses to open it the first time. Allow it once:

```sh
xattr -dr com.apple.quarantine "/Applications/Runner Deck.app"
```

Or open it, then choose Open Anyway under System Settings → Privacy & Security.

The app updates itself from GitHub Releases, checking at launch and every 6 hours. It installs when no
job is running, because an update restarts the runners.

## Release

Raise `version` in `src-tauri/tauri.conf.json` and merge to `main`. The workflow builds both Macs and
publishes the release, and the links above then give the new version. Installed apps pick it up from
its `latest.json`. Publishing needs the `TAURI_SIGNING_PRIVATE_KEY` repository secret; losing that key
means installed apps can no longer update.

`APPLE_CERTIFICATE` (the `.p12` in base64) and `APPLE_CERTIFICATE_PASSWORD` sign the build with a
Developer ID. `APPLE_ID` and `APPLE_PASSWORD` (an app-specific password) also notarize it; the team defaults to
`83J44NL7FG`, and an `APPLE_TEAM_ID` secret overrides it.

## Build

Needs Go, Rust and Bun.

```sh
cd desktop
bun install
bun run build
```

The `.dmg` lands in `src-tauri/target/release/bundle/dmg/`.
