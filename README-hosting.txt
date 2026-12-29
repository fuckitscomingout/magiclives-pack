Push this folder's contents to github.com/fuckitscomingout/magiclives-pack (public, branch main).
pack.toml URL: https://raw.githubusercontent.com/fuckitscomingout/magiclives-pack/main/pack.toml
To ship an update: replace mods/magiclives-*.jar, bump version in pack.toml, run `packwiz refresh`, commit + push.
Keep the four shaderpacks/ entries at the end of index.toml, and put them back if `packwiz refresh` drops them.
The pack has no shaders any more. Without these entries the updater would delete the shaders that players already have.
