// Where a normal browser serves as the window, its own keys would open its search, its print window, its zoom, a new tab
// or its task manager, all in the browser's look. They stay shut here and in the message window (message.go puts this
// file into its page). What is left are the launcher's own keys and those that close or hide the window.
addEventListener('keydown', (e) => {
  const k = e.key.toLowerCase(), closes = 'qw'.includes(k) || e.metaKey && 'hm'.includes(k);
  if ((e.ctrlKey || e.metaKey) && !closes || /^f\d/.test(k) && k !== 'f4' || k === 'escape' && e.shiftKey) { e.preventDefault(); e.stopImmediatePropagation(); }
}, true);
addEventListener('wheel', (e) => { if (e.ctrlKey) e.preventDefault(); }, { passive: false }); // also two fingers on a touchpad
for (const kind of ['contextmenu', 'dragstart', 'selectstart', 'drop']) addEventListener(kind, (e) => e.preventDefault());
addEventListener('dragover', (e) => { e.preventDefault(); e.dataTransfer.dropEffect = 'none'; }); // a file dropped here would be shown instead of the launcher
