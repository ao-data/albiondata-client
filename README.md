<!-- [![CircleCI](https://circleci.com/gh/broderickhyman/albiondata-client/tree/master.svg?style=svg)](https://circleci.com/gh/broderickhyman/albiondata-client/tree/master) [![Go Report Card](https://goreportcard.com/badge/github.com/broderickhyman/albiondata-client)](https://goreportcard.com/report/github.com/broderickhyman/albiondata-client)
-->

# Albion Data - Client
Distributed client for the [Albion Online Data](https://www.albion-online-data.com/)
project.

A quick note on the legality of this application and if it
violates the Terms and Conditions for Albion Online. Here is
the response from SBI when asked if we are allowed to do
monitor network packets relating to Albion Online:
> Our position is quite simple. As long as you just look and
analyze we are ok with it. The moment you modify or manipulate
something or somehow interfere with our services we will react
(e.g. perma-ban, take legal action, whatever).

~ MadDave - Technical Lead for Albion Online

Source: https://forum.albiononline.com/index.php/Thread/51604-Is-it-allowed-to-scan-your-internet-trafic-and-pick-up-logs/?postID=512670#post512670

This client monitors local network traffic, identifies UDP packets
that contain relevant data for Albion Online, and ships the information
off to a central NATS server that anyone can subscribe to.

The client also creates a random ID for your install and sends it with uploads
to the Albion Online Data Project's own servers, so that abusive data can be
traced to one client and ignored. It isn't derived from your computer, account
or character. It is stored in a file named `albiondata-client-id`, next to the
client or in your user config directory (on Windows, normally both). Delete
every copy to get a new ID.

It runs as a desktop app with a tray icon. The dashboard shows whether the
client is capturing, which player and server it has detected, how much data it
has uploaded, and a live log. Closing the window only hides it; reopen or quit
the client from the tray icon.

If you start the client while already in game, change zones once so it can
detect your player and location.

<!--
[Client download stats](https://www.somsubhra.com/github-release-stats/?username=broderickhyman&repository=albiondata-client)
-->

<!-- 
### Contributing
This process is run on a [DigitalOcean Droplet](https://www.digitalocean.com) in order to ensure almost perfect uptime and high performance for the users. If you find this project beneficial to you then please consider a donation, thanks!!

-->

# Contributions
Many thanks to the original developers:
- [Regner](https://github.com/Regner)
- [pcdummy](https://github.com/pcdummy)
- [Ultraporing](https://github.com/Ultraporing)


Many thanks also to [broderickhyman](https://github.com/broderickhyman) for picking up development and funding for the the last few years of the project!

As of 2023-01-01, [Stanx](https://github.com/phendryx) is the primary maintainer and provides funding of the related projects.  

[Walkynn](https://github.com/walkeralencar) has been a long time maintainer of different aspets of the project as well.

# Downloads
Downloads can be found here: https://github.com/ao-data/albiondata-client/releases

Stats for the client releases can be viewed [here](https://tooomm.github.io/github-release-stats/?username=ao-data&repository=albiondata-client).

Release builds check for updates every hour and update themselves.

## Running on Windows
1. Install [Npcap](https://npcap.com/#download), leaving "WinPcap API-compatible Mode" enabled. The client's installer doesn't include it. If you turn on "Restrict Npcap driver's access to Administrators only", you'll need to run the client as Administrator.
2. Download and run `albiondata-client-amd64-installer.exe` from [the Releases page](https://github.com/ao-data/albiondata-client/releases)

The dashboard warns you if Npcap is missing or if only the old, unsupported WinPcap is installed.

## Running on Mac

Releases are built for Intel. On Apple Silicon they run through Rosetta 2.

### Running from the Finder
1. Download the latest `albiondata-client-amd64-mac.zip` file from [the Releases page](https://github.com/ao-data/albiondata-client/releases)
2. Unzip that file from the Finder
3. Enter the `albiondata-client` folder.
4. Double click the `run.command` file. It will ask for your password for permissions reasons.

### Running from the Terminal
1. Download the latest `update-darwin-amd64.gz` file from [the Releases page](https://github.com/ao-data/albiondata-client/releases)
2. Unzip it: `gunzip -c update-darwin-amd64.gz > albiondata-client`
3. Make it executable: `chmod +x albiondata-client`
4. Run it with `sudo ./albiondata-client`. Capturing network traffic needs root unless your user already has access to the capture devices (`/dev/bpf*`), for example through Wireshark's ChmodBPF.

## Running on Debian or Debian based distros

### Install app binary
<sup>`~/.local/bin` requires systemd. If you don't roll with systemd use something else. </sup>

1. Create ~/.local/bin folder: `mkdir -p ~/.local/bin`
2. Download latest `update-linux-amd64.gz` version from [the Releases page](https://github.com/ao-data/albiondata-client/releases)  
`curl -L https://github.com/ao-data/albiondata-client/releases/latest/download/update-linux-amd64.gz -o - | gzip -d > ~/.local/bin/albiondata-client`
3. Give user execution permission: `chmod u+x ~/.local/bin/albiondata-client`

### Install dependencies

libpcap captures the traffic; GTK 4 and WebKitGTK 6.0 display the dashboard.

```bash
sudo apt install libpcap-dev libgtk-4-1 libwebkitgtk-6.0-4
```

### Give binary permission to capture network traffic

To allow binary to capture data without using sudo

```bash
sudo setcap cap_net_raw,cap_net_admin=eip ~/.local/bin/albiondata-client
```

# Related Projects
- [albiondata-server-rails](https://github.com/ao-data/albiondata-server-rails): the backend that receives, deduplicates and stores uploaded data, and serves it through the API
- [ao-bin-dumps](https://github.com/ao-data/ao-bin-dumps): data extracted from the game's files, including the location names this client uses
- [go-githubupdate](https://github.com/ao-data/go-githubupdate): the library this client uses to update itself from GitHub releases

# Contact Us
The best way to get in touch with us is on the Albion Online Fansites Discord server in either the #proj-albiondata or the #developers channel. A permanent invite link can be found here: [https://discord.gg/TjWdq24](https://discord.gg/TjWdq24)

# Developer Setup

You need:
- Go (the version in `go.mod` or newer)
- Node.js 22 and npm, for the dashboard
- The libraries for your OS:
  - **macOS:** Xcode Command Line Tools (`xcode-select --install`)
  - **Debian/Ubuntu:** `sudo apt install libpcap-dev libgtk-4-dev libwebkitgtk-6.0-dev`
  - **Windows:** [Npcap](https://npcap.com/#download) in "WinPcap API-compatible Mode", to run the client. See also the [Windows Setup Guide](https://github.com/ao-data/albiondata-client/wiki/Building-in-Windows).

## Building

Build the dashboard first. It is embedded in the client, so Go can't compile
without it. Run this again whenever something in `frontend/` changes:

```bash
make frontend
```

Then build the client for the machine you're on:

```bash
go build -ldflags "-X main.version=dev" -o albiondata-client albiondata-client.go
```

On Windows, use `-o albiondata-client.exe`. Builds with the version `dev` don't
update themselves.

`make run` builds the dashboard and runs the client in one step.

## Cross-compiling

| Target | Build from |
|---|---|
| Windows | Any OS |
| macOS (Intel) | macOS, including Apple Silicon |
| Linux | Linux |

The macOS and Linux builds use cgo and system libraries, so they need to be
built on that OS. Run `make frontend` before either of these.

**Windows, from macOS or Linux:**

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=dev" -o albiondata-client.exe albiondata-client.go
```

To add the icon and version details to the `.exe`:

```bash
go install github.com/tc-hib/go-winres@v0.3.1
go-winres patch --no-backup albiondata-client.exe
```

**Intel macOS, from Apple Silicon:**

```bash
GOARCH=amd64 CGO_ENABLED=1 CC="clang -arch x86_64" CGO_LDFLAGS="-arch x86_64" \
  go build -ldflags "-X main.version=dev" -o albiondata-client albiondata-client.go
```

## Release builds

`make build-windows`, `make build-linux` and `make build-darwin` create the
files attached to a release. They are what CI runs. The Windows and Linux ones
install packages with `apt-get`, so run them on Debian or Ubuntu;
`build-darwin` needs macOS. Set `GITHUB_REF_NAME` to the version you're building.

More detail: [docs/build-and-release.md](docs/build-and-release.md).

## Checking your changes

```bash
make fmt        # needs goimports: go install golang.org/x/tools/cmd/goimports@latest
go vet ./...
go test ./...
```

## Updating location names

The client shows locations by name, such as `Bridgewatch (2000)`, using
`internal/locations/locations.txt`. After a game update adds or renames
locations, refresh the list from
[ao-bin-dumps](https://github.com/ao-data/ao-bin-dumps) and commit the result:

```bash
scripts/update-locations.sh
```

The list is embedded when you compile, so keep the file in the repository: the
build fails without it. Locations missing from the list are shown by ID only.

# License
This project, and all contributed code, are licensed under the MIT
License. A copy of the MIT License may be found in the repository.
