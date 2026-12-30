# Changes: Xaero's Minimap and The Man From The Fog are out

**Ship this together with the mod build that contains job 62's in-world waypoints.** On its own, this change leaves
players without a minimap and without the boss-site markers that Xaero's Minimap showed.

## For players

- Both mods are gone from the pack, together with the settings files the pack shipped for them.
- A new install does not get them. An existing install loses them at its next update. The launcher does not delete
  them for good: it moves them into the `replaced` folder next to the game.
- Worlds, your own mods and other settings stay. So does anything the two mods saved themselves, such as Xaero
  waypoints you set; nothing reads it now.

## In the files

- Removed: both mod entries, `config/man_config.toml` and `config/xaero/`.
- `index.toml` and `pack.toml` have new checksums. `FleshCraft-Files` is made from these, so a newly made kit no longer
  holds either mod. A kit made earlier still does: make a new one.
- Removed the credits in the README and the note in `launcher/README.md` about permission to pass the two mods on.
- No library was removed. GeckoLib is required by the FleshCraft mod. XaeroLib was inside the minimap's own file.
- Old release notes still mention Xaero's: they record what earlier versions did.

## Left for the FleshCraft mod (not part of this change)

The mod still has code for both removed mods. The game runs, with warnings in its log that these parts are not there.
Some of its texts may still name Xaero's (for example the message about boss sites near spawn).
