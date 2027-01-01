// Everything the site says about installing: the steps for each system, with the small picture that goes with each one, and
// what to do when something goes wrong. {size} becomes the size of the download from config.js.
//
// A picture is a small window of 190 by 104 cells. Its parts: icon, text, button, link, slab, bar. "hot" marks the part
// to press, and the eye looks at it.

const install = {
  title: 'Press INSTALL',
  text: 'FleshCraft opens. Press INSTALL and wait until PLAY appears. It takes about a minute.',
  picture: { name: 'FleshCraft', parts: [['word', 25, 24], ['slab', 25, 62, 140, 'INSTALL', 'hot']] },
};
const signIn = [
  {
    title: 'Press PLAY, then SIGN IN',
    text: 'Minecraft has to know that you own it. That is why a program called Prism opens. It only asks this the first time.',
    picture: { name: 'FleshCraft', parts: [['word', 25, 24], ['slab', 25, 62, 140, 'SIGN IN', 'hot']] },
  },
  {
    title: 'Add your account',
    text: 'In the Prism window, press Add Microsoft account.',
    picture: { name: 'Prism Launcher', parts: [['icon', 14, 30], ['text', 44, 34, 'Add Microsoft account'], ['button', 14, 64, 162, 'Add Microsoft account', 'hot']] },
  },
  {
    title: 'Sign in with Microsoft',
    text: 'Press Sign in with Microsoft. Your browser opens. Sign in there with the account that has Minecraft: Java Edition, then go back to FleshCraft.',
    picture: { name: 'Add Microsoft Account', parts: [['button', 14, 34, 162, 'Sign in with Microsoft', 'hot'], ['small', 14, 66, 'FleshCraft never sees'], ['small', 14, 78, 'your password.']] },
  },
];
const play = (rest) => ({
  title: 'Press PLAY',
  text: `The first start fetches Minecraft, so it takes a few minutes. Next time, open FleshCraft on your Desktop. ${rest}`,
  picture: { name: 'FleshCraft', parts: [['word', 25, 24], ['slab', 25, 62, 140, 'PLAY', 'hot']] },
});
const downloading = (file, more) => ({
  title: 'It is downloading',
  text: `Wait until your browser has finished ${file}. It is {size}, so this can take a few minutes.${more}`,
  picture: { name: 'Downloads', parts: [['icon', 14, 34], ['text', 44, 33, file], ['small', 44, 47, '{size}'], ['bar', 14, 72, 162]] },
});

const anyone = [
  ['It says that a file is damaged or missing.', 'The download was cut off. Delete it and download it again.'],
  ['Do I download it again for a new version?', 'No. PLAY brings FleshCraft and the launcher up to date by itself, then starts the game.'],
  ['The shader could not be downloaded.', 'FleshCraft works without it. With internet, open Options in the launcher, then Game files, and choose the file you downloaded. That adds it.'],
  ['Minecraft says that you do not own it.', 'Sign in with the Microsoft account that bought Minecraft: Java Edition. Bedrock and Xbox editions do not count.'],
  ['The Add Microsoft account button is gone.', 'Press SIGN IN in FleshCraft once more. That opens it again.'],
  ['There is no internet.', 'After the first start, PLAY still starts single-player without it.'],
  ['Something else is wrong.', 'Press Copy details in the launcher. That text says what went wrong, so send it along when you ask for help.'],
];

export const systems = {
  windows: {
    name: 'Windows', needs: 'Windows 10 or 11, 64-bit, and about 3 GB of free space.',
    steps: [
      downloading('FleshCraft-Windows.exe', ' If the browser asks, choose Keep.'),
      {
        title: 'Open the file', text: 'Open your Downloads folder and double-click FleshCraft-Windows.exe.',
        picture: { name: 'Downloads', twice: true, parts: [['icon', 14, 40], ['text', 44, 40, 'FleshCraft-Windows.exe', 'hot'], ['small', 44, 54, 'Application, {size}']] },
      },
      {
        title: 'Press More info', text: 'Windows shows a blue window, because it does not know this program yet. Press the words More info. If no window appears, go on.',
        picture: { name: '', parts: [['text', 12, 20, 'Windows protected your PC'], ['small', 12, 36, 'Microsoft Defender SmartScreen'], ['small', 12, 47, 'prevented an unrecognized app...'], ['link', 12, 64, 'More info', 'hot'], ['button', 112, 78, 66, "Don't run"]] },
      },
      {
        title: 'Press Run anyway', text: 'A new button appears in the same window. Press Run anyway.',
        picture: { name: '', parts: [['text', 12, 20, 'Windows protected your PC'], ['small', 12, 38, 'App: FleshCraft-Windows.exe'], ['small', 12, 50, 'Publisher: Unknown publisher'], ['button', 34, 78, 74, 'Run anyway', 'hot'], ['button', 114, 78, 66, "Don't run"]] },
      },
      install, ...signIn, play('You can delete the file you downloaded.'),
    ],
    help: [
      ['The browser does not keep the file.', 'In Edge, open the list of downloads, point at the file, press the three dots and choose Keep. In the next window, press the small arrow next to Delete, then Keep anyway.'],
      ['There is no Run anyway.', 'Press More info first. The button only appears after that.'],
      ...anyone,
    ],
  },
  mac: {
    name: 'Mac', needs: 'macOS 13 Ventura or newer, with an Apple chip or Intel, and about 3 GB of free space.',
    steps: [
      downloading('FleshCraft-Mac.zip', ''),
      {
        title: 'Open the file', text: 'Open Downloads in the Finder and double-click FleshCraft-Mac.zip. FleshCraft Launcher appears next to it. Safari may have done this for you already.',
        picture: { name: 'Downloads', twice: true, parts: [['icon', 14, 30], ['text', 44, 34, 'FleshCraft Launcher'], ['text', 44, 66, 'FleshCraft-Mac.zip', 'hot'], ['file', 18, 60]] },
      },
      {
        title: 'Open it, press Done', text: 'Double-click FleshCraft Launcher. Your Mac stops it, because it does not come from the App Store. Press Done, not the blue button.',
        picture: { name: '', parts: [['text', 16, 22, '\u201cFleshCraft Launcher\u201d'], ['text', 16, 36, 'Not Opened'], ['button', 16, 56, 158, 'Move to Trash'], ['button', 16, 78, 158, 'Done', 'hot']] },
      },
      {
        title: 'Press Open Anyway', text: 'Open the Apple menu, then System Settings, then Privacy & Security. Scroll all the way down. Next to FleshCraft Launcher, press Open Anyway.',
        picture: { name: 'Privacy & Security', parts: [['small', 12, 28, '\u201cFleshCraft Launcher\u201d'], ['small', 12, 40, 'was blocked to protect your Mac.'], ['button', 88, 66, 90, 'Open Anyway', 'hot']] },
      },
      {
        title: 'Once more', text: 'Your Mac asks again. Press Open Anyway, not the blue button. Then use Touch ID or type the password of your Mac. It only asks this once.',
        picture: { name: '', parts: [['text', 16, 23, 'Open \u201cFleshCraft Launcher\u201d?'], ['button', 16, 42, 158, 'Move to Trash'], ['button', 16, 62, 158, 'Open Anyway', 'hot'], ['button', 16, 82, 158, 'Done']] },
      },
      install, ...signIn, play('You can delete what you downloaded.'),
    ],
    help: [
      ['There is no Open Anyway.', 'It only shows for about an hour after the warning. Double-click FleshCraft Launcher again, press Done, and go straight back to Privacy & Security.'],
      ['Your Mac says that it is damaged.', 'The download was cut off. Move FleshCraft Launcher and the zip to the Trash and download it again.'],
      ['Your Mac asks about your Desktop.', 'Press Allow. FleshCraft puts its icon there.'],
      ...anyone.slice(1),
    ],
  },
  linux: {
    name: 'Linux', needs: '64-bit Linux on an Intel or AMD processor, and about 3 GB of free space.',
    steps: [
      downloading('FleshCraft-Linux.tar.gz', ''),
      {
        title: 'Extract it', text: 'Open your Downloads folder, right-click FleshCraft-Linux.tar.gz and choose Extract. A folder called FleshCraft appears.',
        picture: { name: 'Downloads', parts: [['file', 18, 32], ['text', 44, 36, 'FleshCraft-Linux.tar.gz'], ['button', 60, 58, 84, 'Extract', 'hot']] },
      },
      {
        title: 'Run it', text: 'Open that folder, right-click the file FleshCraft and choose Run as a Program. On some systems you double-click it and choose Execute.',
        picture: { name: 'FleshCraft', parts: [['icon', 14, 32], ['text', 44, 36, 'FleshCraft'], ['button', 44, 58, 116, 'Run as a Program', 'hot']] },
      },
      install, ...signIn, play('You can delete what you downloaded.'),
    ],
    help: [
      ['There is no Run as a Program.', 'Right-click the file, open Properties, and allow it to run as a program. Or open a terminal in that folder and type ./FleshCraft'],
      ['It opens in a normal browser tab.', 'That works too. With Chrome, Chromium, Edge or Brave installed it gets a window of its own.'],
      ...anyone,
    ],
  },
};

// Whose work FleshCraft is made of. A block is a heading, its text, and links as [label, short name of the place, address].
export const credits = [
  ['Shader', 'Complementary Shaders (Complementary Reimagined) by EminGT, unmodified, under the Complementary License Agreement 1.8. Any shader problem in FleshCraft is FleshCraft\u2019s responsibility. Please report it to us, not to EminGT.',
    [['Complementary', 'Website', 'https://www.complementary.dev/'], ['Its license', '1.8', 'https://github.com/ComplementaryDevelopment/ComplementaryReimagined/blob/main/License.txt']]],
  ['Shader loader', 'Oculus by Asek3, with Embeddium by embeddedt.',
    [['Oculus', 'CurseForge', 'https://www.curseforge.com/minecraft/mc-mods/oculus'], ['Embeddium', 'CurseForge', 'https://www.curseforge.com/minecraft/mc-mods/embeddium']]],
  ['Panels', 'What is going on (WIGO) by EyeCrasher, unmodified, under GPL-3.0. Nearby players see your open menus as floating panels within 8 blocks. Press F8 for its settings, where you can turn sharing off.',
    [['What is going on', 'Source', 'https://github.com/eyecrasher0/what-is-going-on']]],
  ['Also inside', 'GeckoLib, Curios API by TheIllusiveC4, and FerriteCore by malte0811. Prism Launcher starts the game, with Java from Eclipse Temurin.',
    [['Prism Launcher', 'Website', 'https://prismlauncher.org/'], ['Eclipse Temurin', 'Website', 'https://adoptium.net/']]],
  ['Sound', 'The occult hum is adapted from \u201cUndertone singing.ogg\u201d by Cassa342, under CC BY-SA 4.0.',
    [['Undertone singing', 'Wikimedia', 'https://commons.wikimedia.org/wiki/File:Undertone_singing.ogg'], ['CC BY-SA 4.0', 'License', 'https://creativecommons.org/licenses/by-sa/4.0/']]],
  ['Letters', 'Made from Redaction, New Century Schoolbook and Times.', [['Their licenses', 'Open', 'art/licenses.txt']]],
  ['Licenses and source code', 'Every part of the downloads, its license, and where its source code is.', [['The full list', 'Open', 'licenses.txt']]],
  ['Not official', 'FleshCraft is not an official Minecraft product. It is not approved by or associated with Mojang or Microsoft.', []],
];
