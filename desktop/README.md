# Runner Deck Desktop

Runs the Manager on your own computer, so runners work as normal processes with no Docker. On a Mac
that means Xcode and iOS builds. The same window can also open the panel of any Runner Deck server.

## Connections

Choose **Continue without signing in** to use only this Mac. This choice persists across
launches and keeps saved servers available under **Connections** (Cmd+K). It does not revoke
a separately approved device pairing. Disconnect the device under Connections to stop sharing.

Sign in to see one **Runners** table. Each row shows the computer name or server hostname.
Local runners also carry a **This Mac** badge. Search by runner, target or computer name.
The active computer is matched by its pairing ID so changing a device name does not duplicate
its rows. A runner name can appear on more than one computer.

Quick Add defaults to this Mac. When connected, the **Install on** field also offers the
server. Choose before entering registration details. Switching destinations clears the form
after confirmation. Cmd+1 returns to Runners and Cmd+Shift+N focuses local registration.
Use **Manage** for server operations in the same window.

With a GitHub registration token, Quick Add downloads the matching macOS runner, verifies
its SHA-256 digest, registers it and starts it. Keep Runner Deck open during setup.
If an earlier attempt only saved the configuration, choose **Finish setup** on that row
and enter a fresh registration token from the same GitHub repository or organization.
The saved name, folder and labels are reused.

The local Manager binds to loopback. Its random password lasts only for the current process.
The server list lives in `~/.runner-deck/desktop.json`. An optional `~/.runner-deck/server-url.txt`
can suggest an HTTPS panel URL without embedding a deployment address in the app.
OAuth-enabled servers open a browser for sign-in. Older panels use their own login page.

## Sharing runners between computers

1. Deploy the matching Manager behind HTTPS with authentication enabled. Keep its config
   directory persistent. Existing servers without the Devices page need this update first.
2. Sign in from the desktop. Choose **Link this Mac**, check the displayed server, enter a
   computer name and approve sharing. The app exchanges a one-use code using your existing
   session. The device credential stays in the macOS Keychain. The Manager receives it through
   a private pipe. Each Mac can share with one central Manager at a time.
3. Alternatively, create a pairing code on the server under **Devices**, then open Connections
   (Cmd+K) on the Mac and enter the code. It expires after ten minutes and can only be used once.
4. Repeat on other computers. The web and desktop **Runners** tables include paired computers.
   Use **Devices** to rename or disconnect a computer. Offline reports are marked as such.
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
