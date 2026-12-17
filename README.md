# Garden Railway Control

*Web control for LGB MTS II / MZS II via the 55060 PC interface*

[Deutsche Fassung](README.de.md)

Garden Railway Control runs an LGB garden railway from any phone, tablet or
computer on your home network. A single program talks to the LGB 55060 PC
interface — the *MTS PC Interface* in English-speaking markets, part of the
*Mehrzugsteuerung* (MZS) in German — and serves the user interface to every
browser on the network. Nothing needs to be installed on the phones.

> The user interface and the detailed documentation are in German. This
> page gives an overview in English.

## Features

- **Five throttles** modelled on the LGB universal remote 55015: STOP key,
  takeover LED, display, F1–F8, light and direction keys, all on one screen.
- **Shares the layout with the handhelds.** By default the app drives as a
  co-pilot that any handheld can take over; a single loco can also be locked
  exclusively. It always knows who is driving which loco, and a loco keeps
  running when a phone drops off the Wi-Fi.
- **Double heading** in software, including locos coupled the wrong way round.
- **Locomotive roster** with names and your own pictures.
- **Interlocking panel**: track plan editor, areas, turnouts and routes, styled
  after a German relay interlocking. Turnouts thrown on a handheld show up too.
- **Start page** with Go/Stop of the whole layout, connection state, and the
  app's address as a QR code for the phones.
- **Simulator**: a virtual 55060 with virtual handhelds, so everything can be
  tried without hardware.
- Backup and restore of the whole setup, a custom app logo, and a bus monitor
  showing every telegram.

| Throttle | Interlocking panel |
|---|---|
| <img src="docs/bilder/fahrpult.png" alt="Throttle" width="300"> | <img src="docs/bilder/stellwerk.png" alt="Interlocking panel" width="300"> |

## What you need

- An LGB MTS II / MZS II central station with the 55060 PC interface, and a
  USB–serial adapter if the computer has no serial port (an FTDI adapter is
  known to work).
- A computer that stays on near the layout: a Mac with Apple silicon, a Linux
  PC or Raspberry Pi, or Windows 10/11. **The app has never been tested on
  Windows or on ARM Linux (Raspberry Pi).**
- Phones or tablets with a current browser.

> **Note:** The app has been tested with the 55005 central station (MTS II). It
> should also work with the 55006 (MTS III), but I have not tried that.

## Quick start

1. **Download** the file for your system:

   | System | Download |
   |---|---|
   | Mac (Apple silicon) | [download](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-macos-arm64.zip) |
   | Windows 10/11 \* | [download](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-windows-amd64.exe) |
   | Linux PC | [download](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-linux-amd64) |
   | Raspberry Pi \* | [64-bit](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-linux-arm64) · [32-bit](https://github.com/d3kardolino/garden-railway-control/releases/latest/download/garden-railway-control-linux-armv7) |

2. **Start it.** The app is not signed, so macOS and Windows warn once.
   - **Mac:** unzip and double-click, then allow it under *System Settings ·
     Privacy & Security · Open Anyway*.
   - **Windows:** double-click, then *More info · Run anyway*.
   - **Linux:** `chmod +x` the file and run it in a terminal.

3. **Open** <http://localhost:8099> in a browser. The app starts with a
   simulator, so no layout is needed to try it.

For the real layout, open *Einrichtung · Interface* (Setup · Interface),
choose *Interface*, pick the serial port and save.

\* **Never tested:** the app has not yet run on Windows or on a Raspberry Pi
(ARM Linux).

## No password, by design

The app deliberately has no password, because it is meant to stay simple:
pick up a phone, choose a loco, drive.

In return, anyone on your network can run trains and change settings. So make
sure the network is secure:

- **Protect your Wi-Fi** with a strong password and share it only with people
  who may drive. A guest network suits other visitors.
- **Keep it off the internet:** do not set up port forwarding for the app on
  your router.

## Development

Only needed if you want to work on the code or build the app yourself.
Building needs Go 1.27 or newer and Node.js 20.19 or newer.

```bash
make build                  # build for this computer
./garden-railway-control    # serves http://localhost:8099
make dist                   # build for all platforms, into dist/
```

`make dist` has to run on a Mac, because the macOS binary can only be built
there.

## The protocol in brief

The 55060 speaks 9600 baud, 8N1. Every telegram is four bytes,
`CMD ADR DATA XOR`, with `XOR = CMD ^ ADR ^ DATA`. In loco commands, bit 7
of the address decides whether the handhelds are locked out (bit clear) or
may take over (bit set).

| CMD | Meaning |
|---|---|
| `0x01` / `0x02` | drive / function |
| `0x03` | turnouts and other solenoid accessories |
| `0x06` | loco status, from the central station |
| `0x07` | Go and Stop of the whole layout |
| `0x10` / `0x11` | challenge–response check of the interface |
| `0x12` / `0x13` | hardware query |

Loco addresses 0–22, 14 speed steps, light and F1–F8, accessories 1–128.
The full description, measured on a real layout, is in
[docs/mzs2-protokoll.md](docs/mzs2-protokoll.md) (German).

## Documentation (German)

| Document | Content |
|---|---|
| [docs/entwicklung.md](docs/entwicklung.md) | building, code structure, publishing a release |
| [docs/installation-macos.md](docs/installation-macos.md) | setup on a Mac |
| [docs/installation-linux.md](docs/installation-linux.md) | setup on Linux and Raspberry Pi |
| [docs/installation-windows.md](docs/installation-windows.md) | setup on Windows |
| [docs/mzs2-protokoll.md](docs/mzs2-protokoll.md) | the protocol of the 55060 |
| [docs/messprotokoll.md](docs/messprotokoll.md) | all measurements on the real layout |
| [docs/inbetriebnahme.md](docs/inbetriebnahme.md) | checklist for a new layout |
| [docs/universalhandy.md](docs/universalhandy.md) | the universal remote 55015 as model for the throttles |
| [docs/stellwerk.md](docs/stellwerk.md) | design of the interlocking panel |

## Status

In daily use and verified on a real layout. All four planned stages are
done; the few open points are listed in the [German README](README.de.md).

## How this app was made

Most of the code was written by an AI (Claude). The idea, the requirements
and the measurements are mine, and I run the app on my own layout. This is a
hobby project without any warranty: try new things in the simulator first and
keep an eye on your trains.

## License

Copyright (C) 2026 d3kardolino

GNU General Public License version 3 (GPL-3.0), see [LICENSE](LICENSE).

The bundled libraries carry their own open-source licenses. The app shows them
under *Einrichtung · Lizenzen* (Setup · Licenses); in the repository they are
in [licenses.txt](web/public/licenses.txt).

LGB is a registered trademark of Gebr. Märklin & Cie. GmbH. This project is
independent and not affiliated with Märklin; product names and article
numbers are only used to name the matching hardware.
