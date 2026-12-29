# Serverus

A self-hosted, single-binary app to manage, request and sync your **Clone Hero** song library across several PCs.

## What it does

- **P2P library sync.** Every PC is an equal peer: no master server, no cloud. Songs, users, requests and play history sync between peers, with SHA-256 verification of song files.
- **Song search and downloads** from [enchor.us](https://www.enchor.us), queued in the background.
- **5-fret downcharter.** A clean-room generator that adds missing Hard, Medium and Easy difficulties.
- **Phones, TVs and handhelds.** Mobile-friendly web app with a QR code, `serverus.local` (mDNS) access and Xbox gamepad navigation.
- **Accounts and moderation.** Users request songs; admins approve them.

## Build

Requires Windows (x64), [Go](https://go.dev/dl/) 1.26+ and [Node.js](https://nodejs.org/) with npm.

```powershell
.\scripts\build.ps1
```

This builds the web UI and produces `dist\Serverus.exe`, a standalone executable. If PowerShell blocks the script, run `powershell -ExecutionPolicy Bypass -File .\scripts\build.ps1`.

The icons and Windows version info are committed. To regenerate them after changing the design or version, run `go run ./scripts/genassets` from the repository root.

## First-time setup

1. Install Clone Hero and launch it once, so Serverus can find your songs folder.
2. Put `Serverus.exe` in its own folder and run it. It keeps `config.json`, its database and logs in the folder it is started from. Keep the console window open while you use it.
3. Your browser opens <http://localhost:8080> automatically. Launching Serverus again while it is running just reopens that page. Start it with `--no-browser` to skip opening the browser.
4. In the setup wizard, choose **Create Network** (your first PC) or **Join Network** (every other PC), then pick your songs folder and sync mode:
   - **Read and write** (default): publishes and receives changes.
   - **Read only (mirror)**: receives changes and never publishes its own.

### Windows Firewall

When Windows asks, allow Serverus on **Private networks**. Without this, phones and LAN peers cannot connect. Make sure your home network is set to *Private* in Windows; you do not need to allow Public networks.

## Using Serverus

### Pair another PC

- **Request to Join (recommended).** On the new PC, pick the network found on your LAN, or enter its address. Then, on the admin's device, open **Network** and approve the request only if the pairing codes match.
- **Join Code.** Paste the code shown under **Network**. This also works while the other peers are off; the new PC syncs when it can reach one. Treat the code like a password.
- **Remote peers.** Over a VPN such as NordVPN Meshnet, add the peer by address under **Network → Peers**, for example `http://my-pc.nord:8080`.

If 5 or more songs disappear at once, Serverus pauses the deletion and asks an admin to confirm it or restore the songs from peers.

### Open on a phone or TV

Select **Phone / QR** and scan the code from a device on the same Wi-Fi. To install it like an app:

- **iPhone:** Share → Add to Home Screen
- **Android:** ⋮ → Add to Home screen

### Downcharter

- **Generate missing difficulties** (in the account menu and in Search): **Ask**, **Always** or **Off** for new downloads.
- **Generate Difficulties** on a song in the Library runs it for that song and shows what will be created first.

Generating changes the chart file, so existing Clone Hero high scores for that song may not carry over. Rescan songs in Clone Hero afterwards.

### Forgot a password

Stop Serverus, then run this from its folder:

```powershell
.\Serverus.exe -reset-password -user <name>
```
