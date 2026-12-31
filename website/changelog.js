// What changed in each version, newest first. For a new version, add its entry at the top: a version, its date, one or two
// sentences, and groups of changes, each change as [short name, what it does]. A change that is one sentence is [that
// sentence, '']. A group may end with a sentence that comes before its changes.
export const changelog = [
  {
    version: '1.0.2', date: 'December 31, 2026',
    about: 'The first big patch. Servers and players both need 1.0.2.',
    groups: [
      ['New', [
        ['The Gulper.', 'A huge, eyeless sea monster in the deep ocean. It hunts by movement, so keep still to lose it. When it comes up from below, the sea turns into a deep whirlpool with its open mouth at the bottom. It has its own boss bar, guide page and drop, the Gulper Gullet.'],
        ['Flesh Phantoms.', 'Phantoms are now Flesh Phantoms. They sometimes drop Sleepless Wings, which give you a wing beat in mid-air. The beat is stronger the longer you\u2019ve gone without sleep.'],
        ['The Crawling Sack.', 'The silverfish spawner by the End portal is now a breathing sack of flesh that lets Flesh Mites out.'],
        ['FleshCraft Fast.', 'A lighter shader option you can pick with one click under FleshCraft Shaders.'],
        ['A prettier End in FleshCraft Fast.', 'A full sky of stars and soft clouds of light, deeper reds and far islands that fade into the distance.'],
        ['New spiders.', 'Spiders and cave spiders have real jointed legs that step, climb walls and curl up when they die. Now and then one rears back and shoots a web that slows you for two seconds. Sidestep it or raise a shield.'],
        ['See what others have open.', 'On servers, when a player opens a chest, a furnace or their own inventory, a see-through picture of it floats in front of them for everyone close by. It works through the mod What is going on (WIGO), which the FleshCraft download already includes. Each player can change or stop it in WIGO\u2019s menu.'],
      ]],
      ['Changed', [
        ['New main menu music.', ''],
        ['Bosses are only found at their own places.', 'There are no more keepers out in the wild, and any already in your world are gone.'],
        ['New installs start on the Potato shader profile.', 'If you changed your shader settings, they\u2019re kept.'],
        ['Boss health bars show only the name and the bar.', 'The map still rates each boss, and now rates the Rotting Templar 5/5 and the Mad Survivor 1/5.'],
        ['Boss music plays only near the boss or while you fight it, and it fades in and out.', ''],
        ['A boss that hasn\u2019t seen anyone for two minutes walks home and waits.', 'A sleeping lair boss that catches you looting its chests turns, warns you twice, then attacks.'],
        ['Night Raids find you.', 'Raiders split up between players, break wooden doors, gates and trapdoors, and dig in where there is no door. Cannibals hunting you also break wooden doors.'],
        ['Club swings feel heavier.', 'The Spiked Club does 6 damage, Hunter\u2019s Bow arrows fly 30% faster, and a worn Cannibal Head gives +0.5 armour.'],
        ['The anvil has a key slot.', 'Enchanting at an anvil takes an Enchantment Key from its own slot, left of the first item. Keys in your inventory no longer count there. Repairing and renaming need no key.'],
        ['The Crucified heals again when it changes between cross and spider, and the summoned Crucified\u2019s blood spray now shows how wide it reaches.', ''],
        ['Maws in the Blood Ocean come one at a time.', ''],
        ['Nether chests give about a fifth less, and the first layer of the Nether no longer hands out diamonds, netherite and top gear so freely.', ''],
        ['The Beast comes hunting sooner: the quiet time between hunts is about a third shorter.', ''],
        ['The Beast runs 12.5% faster when it chases you, and its violin chase music plays again.', ''],
        ['Some of the Beast\u2019s screams and its attack sound rougher and more broken, its hunt-start screams echo for longer, and its footsteps are heavier.', ''],
        ['Carrying a downed friend has its own animation.', 'You heave them onto your shoulder, carry them there and lower them to the ground again.'],
        ['New touches at the Host\u2019s farm, and the view through her door is smoother.', ''],
        ['The Rotting Templar\u2019s Helm has a new look, and waypoints hide while you fight him.', ''],
        ['Advancement messages in chat show the advancement\u2019s icon.', ''],
        ['31 items have new pictures.', ''],
        ['The guide says where to look in a Hunter\u2019s Shack.', ''],
        ['All sounds are rebalanced.', 'The birdsong uses real recordings, the Witness chase music loops cleanly, and the Obsidian Pyramid has a new ambience with a little quiet music drifting through it.'],
        ['A whole Dead Forest.', 'The Dead Forest around the Gravedigger\u2019s graveyard is now a biome of its own, about 500 blocks across, with an uneven edge, dead right up to the walls of every building. Your own builds in it are left as they are. New worlds get it by themselves; existing worlds keep the old one until an operator runs /magiclives deadforest start (copy the world first).'],
      ]],
      ['Fixed', [
        ['Bosses:', 'Bosses reset properly after a wipe and no longer wake through walls, get stuck, hit through walls or duplicate. They no longer lose keys or loot. The Sunken Colossus fight starts and ends cleanly and runs much faster.'],
        ['Playing together:', 'You no longer lose your items falling off the End island. You can carry downed friends through Nether portals and revive them in deep water. Everyone in a boss fight gets the advancement. Spawns no longer appear beside or in view of your friends.'],
        ['Animations:', 'No more twisted heads and limbs on other players, sideways-walking creatures, flipping bosses or convulsing drowned. The Wicked Sawer has his body back.'],
        ['Items:', 'The anvil can no longer copy enchanted gear, food no longer rots in chests, and death tips, spells and helpers behave.'],
        ['Sound:', 'No more endless baby crying in caves or replayed key sounds, and looping sounds come back properly.'],
        ['Visuals:', 'Big creatures no longer vanish at the edge of the screen, and blood water stays red with shaders.'],
        ['The old backup guide no longer closes the game when it opens.', ''],
        ['The Beast no longer stops hunting in some parts of the Nether maze, and /magiclives nether hunt now says what keeps a hunt from starting.', ''],
        ['Fixes and polish for the ending.', ''],
      ], 'Well over 200 bugs, including:'],
    ],
  },
  {
    version: '1.0.1', date: 'December 31, 2026',
    about: 'A fresh coat of flesh for the menus. Nothing changes in your worlds, and players on 1.0.1 and 1.0.0 can still play together on either version\u2019s servers.',
    groups: [
      ['New', [
        ['Main menu music.', 'FleshCraft has its own music on the title screen. It plays on through the menus, fades out as you enter a world, and follows the Music slider.'],
        ['Bosses behind the options.', 'Options and its menus show the title screen\u2019s scene with the bosses, softly blurred, instead of dirt.'],
        ['In-game changelog.', 'A Changelog button on the title screen shows what changed in each update.'],
      ]],
      ['Changed', [
        ['New logo and red menus.', 'The title says FLESHCRAFT. Buttons, sliders, lists and tabs are dark red and light up under the pointer, lists glide when you scroll, and menus fade into each other.'],
        ['Red menu background.', 'The dirt behind the world list, the server list and other menus is now a deep flesh red.'],
        ['Title screen text.', 'The text in the corners is smaller, and the yellow taglines are all new.'],
        ['Eye of All.', 'The Tracker, Info and Lives tabs are redrawn: faces and a trail in the Tracker, the sky, moon and biome in Info, hearts, vials and blessings in Lives. Locking on to a player has its own heartbeat.'],
      ]],
    ],
  },
  {
    version: '1.0.0', date: 'December 30, 2026',
    about: 'The first public release of FleshCraft.',
    groups: [],
  },
];
