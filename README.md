# rslnk

_persistent and place-specific Roblox Studio shortcuts_

[![GitHub Release](https://img.shields.io/github/v/release/robinskaba/rslnk?style=flat-square)](https://github.com/robinskaba/rslnk/releases/latest)

Roblox Studio updates change the path of its executables, breaking pinned shortcuts. It also lacks a built-in way to open a specific place directly. With rslnk, you can create persistent shortcuts that survive updates and optionally target them to individual places to save time.

## Installation and setup

1. Download the executables from the releases
2. Open a terminal inside the downloaded folder and run `.\rslnk.exe setup`
3. Reopen the terminal and verify by running `rslnk`

## Usage

- `rslnk add "Roblox Studio"` - creates a Roblox Studio shortcut in the current directory
- `rslnk add "Custom Place" --places PLACE_ID --universe UNIVERSE_ID` - creates a shortcut to a specific place in the current directory
- `rslnk add "Place A and Place B" --places PLACE_A_ID,PLACE_B_ID --universe UNIVERSE_ID` - shortcut opens multiple places
- `rslnk add "Place as Alt" --places PLACE_ID --universe UNIVERSE_ID --user USER_ID` - shortcut opens the place as a specific Roblox account

`--user` takes the account's user id (the number in `roblox.com/users/USER_ID/profile`). The account must already be signed in through Roblox Studio's account switcher. Works without `--places` too, to open Roblox Studio itself as that account.

Created shortcuts can then be pinned to Start or TaskBar and will persist across Roblox Studio updates.

<hr>

> [!NOTE]
> Available only for Windows.
