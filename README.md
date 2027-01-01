<p align="center">
  <img src="docs/icon.png" width="128" height="128" alt="WeeJ icon">
</p>

<h1 align="center">WeeJ</h1>

<h3 align="center">Real knobs for your PC.</h3>

<p align="center">
  The Windows client for <a href="https://github.com/omriharel/deej">deej</a>. Volume for Windows and your apps, brightness and more,<br>
  straight from the mixers on your desk: a deej Arduino, an SMC-Mixer or any MIDI controller.
</p>

<p align="center">
  <a href="https://github.com/zolferfigueiredo/weej/releases/latest"><img src="https://img.shields.io/github/v/release/zolferfigueiredo/weej" alt="Latest release"></a>
  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.27-00ADD8" alt="Go 1.27"></a>
  <img src="https://img.shields.io/badge/Platform-Windows%2010%20%7C%2011%20(x64%20%7C%20x86)-blue" alt="Windows 10 or 11, 64-bit or 32-bit">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-yellow" alt="MIT license"></a>
  <a href="https://github.com/zolferfigueiredo/weej/actions/workflows/ci.yml"><img src="https://github.com/zolferfigueiredo/weej/actions/workflows/ci.yml/badge.svg" alt="CI status"></a>
</p>

<p align="center">
  <a href="https://github.com/zolferfigueiredo/weej/releases/latest"><b>Download for Windows</b></a> (64-bit and 32-bit)
  &nbsp;·&nbsp;
  <a href="https://weej.zolfer.com">Website</a>
  &nbsp;·&nbsp;
  <a href="https://github.com/zolferfigueiredo/theej">TheeJ, on macOS</a>
</p>

<p align="center">
  <img src="docs/screenshots/boards-draw-light.png" width="900" alt="WeeJ's window: two boards across the top, the open one's profiles at the side, its five knobs and four buttons drawn large, and below them what Knob B does and could do">
</p>
<p align="center">
  <sub>The new window, in the beta <a href="https://github.com/zolferfigueiredo/weej/releases/tag/v4.0.0-beta.1">4.0.0-beta.1</a>. The latest release, 3.1.3, still has the old one, with the tabs General, Boards and About.</sub>
</p>

## Install

1. [Download `WeeJ-<version>-x64-setup.exe`](https://github.com/zolferfigueiredo/weej/releases/latest), or `WeeJ-<version>-x86-setup.exe` on 32-bit Windows 10, and run it. It installs for your user only, so it needs no administrator rights, and it can launch WeeJ at login and add a desktop shortcut.
2. The installer isn't code-signed, so SmartScreen may say "Windows protected your PC". Click **More info**, then **Run anyway**.
3. Open WeeJ. It asks which language to use, starting from Windows' own. Its icon sits in the tray: if you don't see it, open **Show hidden icons** on the taskbar and drag it next to the clock.
4. Plug in your boards. WeeJ asks how many you have, then adds each in turn: its name and type, and for an Arduino or another MIDI controller, its port and a short calibration. An SMC-Mixer needs none. Then click a knob, fader or button on the drawing, or move it on your board, and pick what it does below.

Coming from deej? Add your Arduino, click **Add a profile**, and **Import…** on its card reads your `config.yaml`, each slider's jobs on the knob of its input.

Coming from WeeJ 1.x? 2.0 starts fresh: it doesn't read 1.x settings, so add your boards again.

Or take the portable [`WeeJ-<version>-x64.zip`](https://github.com/zolferfigueiredo/weej/releases/latest) (or `-x86.zip`) and unzip it anywhere.

You need:

- Windows 10 or 11, 32-bit or 64-bit.
- Any deej board, over USB. Your Arduino sketch stays as it is.
- Or an M-VAVE SMC-Mixer, or any other MIDI controller Windows lists as a MIDI input, over USB or Bluetooth. Use as many boards as you like.
- The Microsoft Edge WebView2 Runtime, for the window. Windows 11 has it, and on Windows 10 it comes with Edge. WeeJ tells you if it's missing.
- For an external screen's own brightness and contrast: a monitor with DDC/CI turned on in its own menu. WeeJ dims the picture of any other instead.

**Quit deej first.** Only one app can open a board's port at a time; while another one has it, WeeJ shows the port as in use by another app. **Quit Twinkle Tray, Monitorian or any similar app** before you give a knob a screen: two apps writing the same screen over DDC/CI fight over the value.

## Features

- **Any number of boards.** deej Arduinos, M-VAVE SMC-Mixers and other MIDI controllers side by side, each with its own port, settings, profiles and calibration, and each switched on or off on its own.
- **Your board, drawn.** The window shows each board as it sits on your desk, and the drawing moves as the board does. Click a control to pick what it does, drag it onto another to move its jobs there, and undo any of it.
- **One knob, several jobs.** The volume of Windows, your mic, one app, the focused app or every other app, a screen's brightness or contrast, Night light, a keyboard backlight, screen zoom. Tick several, of any kind, and they all follow the knob. A fader does the same.
- **Buttons that do things.** Play, pause and skip, mute an app or the mic, press a shortcut, open an app or a website, lock the PC, turn off the screens, answer Claude, open its panels or switch profiles, from any button on a board.
- **An on-screen indicator.** A flyout in the style of Windows 11's own shows up on the display the knob controls, with the app's own icon for an app's volume. Switching profiles shows the new profile's name, and a button that mutes the mic, turns Night light on or off or changes the button lights shows that too.
- **A short calibration.** Adding an Arduino or a MIDI board takes every knob and fader to 0%, then to 100%, then each back to 0% in turn, and each button pressed three times. WeeJ learns which input each one is, which way it turns and where its ends are.
- **Profiles on a shortcut.** Each board has its own profiles, switched from the tray or with a shortcut from any app. One shortcut can switch several boards at once.
- **A volume response to pick.** Linear or Logarithmic, for a board's faders and for its knobs. Logarithmic gives quiet volumes more of the travel. An SMC-Mixer starts with it, other boards with Linear, and only volumes follow it.
- **No jumps.** A knob takes up a new job the next time you move it, so switching profiles or plugging a board in never jumps the volume or a screen. An SMC-Mixer's endless knobs carry on from where their job is.
- **Real per-app volume.** Windows keeps a volume for every app, and WeeJ turns that same slider you see in the Volume mixer. Nothing is captured or delayed.
- **Follows your audio device.** Switch outputs or inputs, Bluetooth headphones included, and the knobs follow.
- **Button lights on the SMC-Mixer.** 29 patterns, from Fire and Rain to a binary clock, and three EQs that move with whatever your PC plays. A button lights up while you hold it, and a strip's LED blinks while you turn its knob, once its fader has moved since you plugged the mixer in.
- **Any number of knobs.** As many as your sketch sends, named A to Z, then A2, B2 and on. Pots wired the other way round need nothing: calibration sees which way each one turns.
- **Same firmware.** Speaks the deej serial protocol, unchanged, at 9600 baud or whatever your sketch uses.
- **Speaks 12 languages.** Deutsch, English, Español, Français, Italiano, Polski, Português, Русский, Українська, 中文, 日本語 and 한국어. **Language** in General changes it at once.
- **Lives in the tray.** A left click opens the window and a right click opens the menu. It reconnects on its own, can launch at login, and installs updates by itself.

## What a knob can do

- **Master volume**: the default output device, through Windows Core Audio. Turning it unmutes the speaker, as the volume keys do.
- **Microphone volume**: the default input device, the same level as in Sound settings.
- **System sounds**: Windows' own notification and alert sounds.
- **An app's volume**: an app picked under Apps, through its own Windows audio session, the slider the Volume mixer shows. Apps lists the apps that make sound: the ones playing right now, well-known players, browsers and call apps you have installed, open or not, and any app already on a knob. **Other…** at its end finds any other app by name. A game whose program WeeJ can't tell is missing there until it plays a sound. An app that starts playing gets the knob's level within a second.
- **Focused app**: whichever app owns the window in front, as deej's `deej.current` does. An app keeps its level when another comes to the front, and with WeeJ's own window in front the knob does nothing.
- **Other apps**: every app with no volume of its own, as deej's `deej.unmapped` does: none from a knob in the active profiles, nor from Focused app.
- **Built-in display brightness**: a laptop's panel, through WMI. Desktops have none.
- **Screen brightness** and **Screen contrast**: each external screen over DDC/CI, one entry per screen Windows reports. Screens count left to right by their position in Display settings. A screen that DDC/CI can't reach, such as a virtual one, is dimmed by WeeJ instead, until WeeJ quits, and has no contrast.
- **Night light warmth** (Experimental): off at the bottom of the knob, then from least to most warm. It is Windows' own Night light, so a schedule still switches it on and off at its set times.
- **External keyboard backlight**: a QMK keyboard with VIA, such as a Keychron K8 Pro, on its USB cable (not Bluetooth). Nothing is saved to the keyboard, so unplugging it brings back its own level. The knob sets brightness only.
- **Screen zoom**: 1x at the bottom of the knob, up to 10x at the top, with the pointer kept in view as it moves. It's the Windows full-screen magnifier, driven directly. Quitting WeeJ zooms back out.

The volumes follow the knob as it turns. Everything else waits for the knob to settle, as described under On-screen feedback.

## What a button can do

- **Media**: Play/pause, Play, Pause, Stop, Previous track, Next track, Volume up, Volume down and Mute all sound.
- **Apps**: open an app, close an app, or open a website. You pick the app by name from everything in your Start menu, Store apps and Steam games included, with the running ones first; a few letters or its initials find it. One that is already open comes to the front instead of starting again. **Browse for a file…** picks one that isn't in the list.
- **System**: mute the microphone, press a shortcut, turn Night light on or off, turn off the screens, lock the PC or put it to sleep.
- **Claude**: allow a request or accept Claude's main suggested next step, always allow, deny, stop Claude, dictate, start a new session, go to the previous or next one, show or hide the Changes, Files, Terminal and Browser panels, open a side chat, and open the permission mode and model menus. They press the Claude app's own keys, such as Ctrl+Enter to allow and Esc to deny or stop, so have Claude in front. Some of its buttons take no key, such as **Commit changes** or the answers when Claude asks to work in a folder. WeeJ finds those in Claude's window and clicks them, which can take a second or two the first time. A request the Claude app keeps for the mouse on purpose stays with the mouse.
- **WeeJ**: the previous or next profile, a profile by name, open WeeJ's settings, and on an SMC-Mixer the next, previous, on or off button lights.
- **Function keys**: F13 to F24, keys no keyboard has, so another app can bind one without a clash.
- **Mute**: what one of the board's knobs or faders controls.

## How it works

Upstream deej already runs on Windows; WeeJ is a different take on the same idea. It's the Windows sibling of [TheeJ](https://github.com/zolferfigueiredo/theej): one Go program that speaks the same serial protocol and adds MIDI mixers, profiles, calibration, more jobs and a window to set them up.

- It reads the deej serial protocol at 9600 baud by default (a board's settings set another speed), however many values the sketch sends. Automatic finds the board among the USB serial ports no other board uses, and it reconnects when it's unplugged.
- **MIDI boards** go through Windows' own MIDI, each on an input of its own, and an SMC-Mixer on Automatic takes whichever SMC-Mixer no other board has. An SMC-Mixer's controls are known; any other controller's are learned by calibration. The SMC-Mixer's button lights are MIDI notes sent back to it, and its EQ patterns listen to what your output device plays.
- The **volumes** go through Windows Core Audio: the endpoint volume for the output and input devices, and audio sessions for apps and system sounds.
- **External screens** go over DDC/CI through the Windows Monitor Configuration API, one write at a time. When a screen never takes one, a black window that lets clicks through dims it, so screenshots of that screen come out dimmed too, and the Start menu and a game in exclusive full screen stay bright. The **built-in display** goes through WMI.
- **Night light** is stored by Windows in an undocumented setting, so a future Windows update could break it. That's why it's marked Experimental.
- **Screen zoom** uses the Magnification API, and a **VIA keyboard's backlight** goes over USB HID.
- The tray icon, its menu and the indicator are native Win32. The window and the update screen are pages in WebView2, in Windows' own font, and follow its light or dark theme, accent color and contrast themes.
- It counts the copies in use: a random ID made for this copy, that it was installed, updated or used that week, WeeJ's version, the Windows version and the chip type go to `stats.zolfer.com`: when it's first opened, when it's updated and otherwise once a week. No name, board, profile or app is sent, your IP address isn't stored with it, and the data is deleted after 2 years. **Send usage data** in General turns it off, which also deletes the ID.
- **Check for updates…** asks GitHub for the newest release and sends nothing about you. Once a beta, such as 4.0.0-beta.1, has run on your PC, About has the switch **Check for beta releases**, and keeps it in final versions too. While it is on, WeeJ looks among the betas as well, so it moves on to the next beta or to the release. An update downloads that release's zip, checks it against the release's SHA-256, and installs only into the installed copy (`%LOCALAPPDATA%\Programs\WeeJ`). Then WeeJ closes for a moment and opens again as the new version, which says so in a notification. With **Install updates automatically** on in General, as it is by default, this happens as soon as an automatic check finds a new version, after the window is closed if it is open; with it off, the update screen opens by itself, once per version, and **Install version … now** in the menu does it in one click. The update screen lists what's new in each version since yours, in WeeJ's language: when **Check for updates…** finds one and asks, while it installs, and, after an update, when you click the notification.
- Only one copy runs at a time. Opening WeeJ again while it runs brings up its window, which is the way back with the tray icon hidden.

<details>
<summary><b>The tray icon</b></summary>

The icon is WeeJ's app icon, drawn in code in [internal/draw](internal/draw). Pointing at it names each connected board with its profile.

A left click, or Enter on the focused icon, opens the window. A right click opens the menu: Settings, which opens it too, then each board that is on, with its name and port or status, its profiles with a check by the active one and each one's shortcut, or a line saying there is none. Then Launch at startup, About WeeJ, which opens the window on About, Check for updates… with Check automatically (daily, weekly by default, or never), and Quit WeeJ. **General** can leave the profiles out of the menu, or hide the icon altogether.

</details>

<details>
<summary><b>The window and calibration</b></summary>

**The window** has your boards across the top, each with its status, and **Add board** after them. At the side are the profiles of the open board, with **General** and **About** below. The button left of the boards makes this sidebar thin, with each profile's first letter, and wide again. On the right are **Arrange**, the open board's pages (**Controls**, **Lights** on an SMC-Mixer, and **Settings**), Undo and Redo.

Every change is saved as you make it. **Undo** (Ctrl+Z) takes back up to 50 of them, one at a time, and **Redo** (Ctrl+Y) brings them back, until the window closes. A knob given a new job, by you or by switching profiles, takes it over the next time you move it.

**Controls** shows the open board, connected or not, so you can set one up without plugging it in: an SMC-Mixer as itself, and a DIY or MIDI board with the controls it was set up with. The drawing shows each level as the board moves, what is muted, and **Needs calibration** on a control calibration hasn't found yet. Click a control, or move or press it on the board, and the panel below shows what it does on the left and what it could do on the right: the jobs under [What a knob can do](#what-a-knob-can-do) or the actions under [What a button can do](#what-a-button-can-do), in groups, with a search box. Clicking one ticks it and clicking it again unticks it, so one knob can do several at once, of any kind: two screens' brightness, or an app's volume and a keyboard backlight. **Clear** unticks them all.

Drag a knob or fader onto another of its kind to move its jobs there, the ones in between moving along by one. With the keyboard, the arrow keys go from control to control, Enter picks one, and Shift with an arrow key moves its jobs. **Arrange** moves the controls themselves, on a DIY or MIDI board: drag each one, or use the arrows, to where it sits on your desk.

**Profiles.** Click one to use it. The pencil beside it opens its card, with its name, its keyboard shortcut, **Export…** and a button that removes it, and **Add a profile** opens the card of a new one, with **Import…**. To set a shortcut, click **Record Shortcut** and press it: it needs Ctrl or Alt with a key, Delete clears it and Escape cancels. One that another app already holds can't be used, since Windows gives a combination to one app only, and the card says so until you press another. Several boards can share a shortcut, and one press then switches all of them; each one notes "Also used by" and the other boards. **Export…** saves the profile to a file, which TheeJ on a Mac reads too, and **Import…** reads such a file, TheeJ's included, or a deej `config.yaml`. One whose name the board already has gets a number, such as Default 2. The board's settings travel along: speed, volume response, button lights, and the shortcuts for the next and previous profile. Its name, device, baud rate and calibration don't, as they belong to the one board. Jobs land on the same controls, and buttons and settings only come from the same type of board. When a shortcut in the file is already used on the board, the board keeps its own two. From a Mac, its apps, its shortcuts, and the buttons that open or close an app or press keys stay behind, since they name a Mac's apps and keys. A deej config's sliders land on the knobs on their inputs (its `com_port` is left out on purpose, because WeeJ finds the board by itself and Windows can renumber ports). A line in the window says what was left out.

**Lights** picks one of the SMC-Mixer's patterns, each shown as a still picture.

**Settings** is about the open board: its name, its type (fixed once added), **Use this board**, which turns it on or off, its status with **Reconnect**, and its **Device**. That is Automatic, which finds the board among the ports no other board uses, or a fixed one. On an SMC-Mixer, Automatic finds whichever SMC-Mixer is plugged in, over USB or Bluetooth, and one set to an input that isn't there finds it the same way. A Bluetooth bridge's port, such as Bt Midi Connector's SMC-Mixer-bt, is listed even with no mixer behind it, so Automatic uses it only while no other SMC-Mixer is free, and moves to the mixer once you plug it in. A DIY board adds **Baud rate**, which must match `Serial.begin()` in your sketch, and **Speed**, how long a knob has to be still before its change lands: Slow (0.3 seconds, recommended), Medium (0.22), Fast (0.18) or Super fast (0.15). The volumes are not affected; they always follow the knob. **Next profile** and **Previous profile** take a shortcut each. **Calibrate** runs the calibration again (not on an SMC-Mixer), and **Remove board** asks first, since the board's profiles and calibration go with it.

**Add board** asks for a name and a type: **DIY (Arduino)**, **SMC-Mixer** or **Other MIDI**. A DIY board also asks for its COM port and baud rate, an Other MIDI board for its MIDI input, and both for how many knobs, faders and buttons it has; calibration follows. A port or input another board uses says so. An SMC-Mixer's input is Automatic unless you pick one, and its controls are known, so it is ready at once.

**General** has **Language**, **Launch at startup** (the installed copy only), **Check automatically** (daily, weekly or never; daily by default in a beta, weekly in a final version; a beta also has hourly, which stays once you pick it) and **Install updates automatically**, which installs a new version as soon as it is found and opens WeeJ again (on by default), and **Send usage data** (on). Under **Tray** come **Show icon**, which removes the icon when off (open WeeJ again to get back here), and **Profile list**, which puts each board's profiles in the tray menu.

**About** shows the version, with Check for updates… and, once a beta has run on this PC, a switch to look for newer betas, and links to the website, to zolfer.com and to TheeJ, WeeJ's sibling on macOS.

**Calibration** learns each control of a DIY or MIDI board: which input it is, which way it turns and where its ends are. It runs on the drawing after Add board, and **Calibrate** in the board's Settings runs it again. A board that connects with a control not found yet opens it by itself, for those controls, once each time WeeJ starts:

1. Turn every knob and fader to 0%, and press **Next**.
2. Turn every knob and fader to 100%, and press **Next**. Each one's two ends give its travel and which way it turns, so a pot wired the other way round just works.
3. Then one control at a time: turn a knob or fader back to 0%, which tells WeeJ which one it is, or press a button three times. A press on another button starts the count again.

A sound plays as each control is found and each press counts, so you can keep your eyes on the board. Moving a control that is already found says which one it is. On a DIY board with a control not found yet, **Skip calibration** at the first step takes the controls in the order the board sends them, over their whole travel. Skip leaves a control as it was, Start again goes back to the 0% step, and Cancel leaves everything as it was. Once every control is found, Finish keeps them. The board's controls hold still for the whole run.

</details>

<details>
<summary><b>On-screen feedback</b></summary>

Turning a knob shows a flyout like the one Windows shows for its own volume keys, on the display that knob controls: a speaker, microphone, sun, half-filled circle, moon, keyboard or magnifying glass, or the app's own icon, with the level. It follows the light or dark theme. A knob with several jobs shows one per screen, its first job's there. Switching profiles shows the profile's name the same way, on the screen with the pointer. A button that mutes the microphone shows it muted, or its level once unmuted, one that turns Night light on or off shows a moon, full or empty, and one that changes an SMC-Mixer's button lights names the new pattern.

The indicator tracks the knob live. Everything but the volumes only changes once the knob has been still for a moment (the Speed setting), so a turn lands as one clean change when you let go instead of flickering a screen through every position on the way. The volumes follow the knob immediately.

</details>

<details>
<summary><b>Jumpy knobs</b></summary>

If a knob's level jumps around while you turn it, the pot's track is oxidised. The wiper loses contact for anywhere from 15ms to a few hundred ms and the Arduino reads a stray value, often near the ends of travel. It builds up on knobs that rarely move, which is why the volume knob stays clean.

Sweep the knob slowly from end to end a dozen or so times. A drop of potentiometer contact cleaner makes it last. Screens and lights are protected meanwhile: everything but the volumes only applies once the knob settles, so a stray reading shorter than the Speed setting's wait never reaches them. If a screen flashes on a faster Speed, go back to Slow.

</details>

## Build from source

Needs Windows 10 or 11 and Go 1.27 (`winget install GoLang.Go`).

```bash
run.bat
```

`run.bat` quits any running copy it built, builds with `scripts\build.bat --console --fast` (without the tests) and runs the new build in the terminal, where it prints live knob values so you can see which physical knob is which input. Its first run also turns on the repository's git hook, which refuses commits made directly on `main`. `scripts\build.bat` runs the tests, draws the icons, embeds them and the version into the exe and produces `build\WeeJ.exe`.

```bash
run.bat COM6                  # force a specific port
go test ./...                 # run the tests
scripts\installer.bat         # build dist\WeeJ-<version>-x64-setup.exe on this PC
```

`scripts\installer.bat` needs Inno Setup 6 (`winget install JRSoftware.InnoSetup`).

**Run at login.** The installed copy turns this on with **Launch at startup** in the menu or in General. For a build run from this folder, `scripts\install.bat` starts it at login and restarts it if it crashes, logging to `%TEMP%\weej.log`; `scripts\install.bat --uninstall` removes it. Quit from the menu really does quit.

**Release.** Raise `AppVersion` in [version.go](internal/core/version.go), write its notes in `release-notes/<version>.json` (its `version`, its `date` and, for each of the 12 languages, the same lines saying what changed), and merge to `main` (pull requests go to `dev`, and `dev` merges to `main`). A version with a dash, such as `2.7.0-beta.1`, is a beta: merged to `dev`, it is published as a pre-release, which GitHub never calls the latest, so only betas update to it. `main` never publishes a beta, and `dev` publishes nothing else. Changing `version.go` is what starts the [release workflow](.github/workflows/release.yml), and no other merge does. It builds the installers and zips for 64-bit and 32-bit Windows, `latest.json` and checksums, and publishes them as a GitHub release, tagging the merged commit `v<version>`. The release's text is the English notes, and `latest.json` carries the notes of every version (betas only in a beta), which WeeJ shows before it updates. They are built into the app too, for after. A pull request that changes the installer builds everything without publishing. After a failed release, `release.bat` on `main` starts the workflow again and prints the installer's download link. It publishes only from `main` and `dev`, so a release is always merged code. It runs on a Windows runner, so it also runs the tests of the Windows-only packages.

**CI** runs on Linux for every pull request that changes more than texts and helper scripts: the tests, and golangci-lint and a build for 64-bit and 32-bit Windows. It also checks the git hook with shellcheck, keeps em and en dashes out of the translations, fails a pull request that changes the app without raising `AppVersion`, and fails one whose version has no release notes.

<details>
<summary><b>Tuning</b></summary>

Your boards, what each control does and which input it is on are set in the window, not in source. A fresh install has no boards, and WeeJ asks for them. All of it is stored as JSON in `%APPDATA%\WeeJ\settings.json`: delete it and restart WeeJ to start over. The log is `%LOCALAPPDATA%\WeeJ\weej.log`.

Constants, then rebuild:

- `Speed.Settle`, in [setup.go](internal/core/setup.go): `0.3`, `0.22`, `0.18` and `0.15` seconds, the waits behind the Speed setting. Every knob but the volumes applies only once it has been still this long. This is also what hides wiper contact bounce, where a moving pot briefly reports its neighbour's value for up to about 0.11s, so keep every one above that.
- The `cal…` constants, in [calwizard.go](internal/core/calwizard.go): how far apart an input's 0% and 100% readings have to be for calibration to take it as a knob or fader, and how far a control has to move to be found.

Turning a brightness knob fully down sets the backlight to 0, and a contrast knob at 0 leaves a screen close to black. The knob is the way back.

</details>

## Disclaimer

Unofficial, not affiliated with deej or Microsoft.

## License

[MIT](LICENSE)

---

<p align="center">
  If WeeJ is useful to you, please consider giving it a ⭐<br>
  It helps other deej builders find it. Thank you!
</p>

<p align="center">
  Made with ❤️ for the deej community by <a href="https://zolfer.com">zolfer.com</a>
</p>
