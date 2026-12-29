Push this folder's contents to github.com/fuckitscomingout/magiclives-pack (public, branch main).
pack.toml URL: https://raw.githubusercontent.com/fuckitscomingout/magiclives-pack/main/pack.toml
To ship an update: replace mods/magiclives-*.jar, bump version in pack.toml, run `packwiz refresh`, commit + push.
The shader is Complementary Reimagined. The pack only has its Modrinth entry (shaderpacks/complementary-reimagined.pw.toml).
Never upload the zip itself, change it or add a settings file for it: its license forbids handing the file out.
When you move to a newer version of it, test an update first: players' config/oculus.properties still names the old file.
Keep the four entries at the end of index.toml that have an alias, and put them back if `packwiz refresh` drops them.
Without them the updater would delete the Spooklementary and Hysteria files that players still have from earlier versions.
