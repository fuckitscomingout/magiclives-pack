// What changed in each version, newest first. For a new version, add its entry at the top: a version, its date, one or two
// sentences, and groups of changes, each change as [short name, what it does].
export const changelog = [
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
