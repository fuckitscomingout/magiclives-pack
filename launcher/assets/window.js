// The launcher's window on macOS, run by osascript. It shows one page, from this computer, and nothing else.
ObjC.import('Cocoa'); ObjC.import('WebKit');
function run(argv) {
  const [url, title, wide, high, icon] = argv; let w = parseInt(wide), h = parseInt(high);
  $.NSBundle.mainBundle.infoDictionary.setObjectForKey('FleshCraft', 'CFBundleName'); // otherwise the menu bar says "osascript"
  const app = $.NSApplication.sharedApplication, no = $.NSNumber.numberWithBool(false), yes = $.NSNumber.numberWithBool(true);
  app.setActivationPolicy(0);
  const bar = $.NSMenu.alloc.init, first = $.NSMenuItem.alloc.init, menu = $.NSMenu.alloc.initWithTitle('FleshCraft');
  for (const [name, does, key] of [['Hide FleshCraft', 'hide:', 'h'], ['Minimize', 'performMiniaturize:', 'm'], ['Close', 'performClose:', 'w'], ['Quit FleshCraft', 'terminate:', 'q']])
    menu.addItem($.NSMenuItem.alloc.initWithTitleActionKeyEquivalent(name, does, key));
  first.submenu = menu; bar.addItem(first); app.mainMenu = bar;
  try { const img = $.NSImage.alloc.initWithContentsOfFile(icon); if (img) app.applicationIconImage = img; } catch (e) {}
  ObjC.registerSubclass({ name: 'FCWinDelegate', protocols: ['NSWindowDelegate'],
    methods: { 'windowWillClose:': { types: ['void', ['id']], implementation() {
      try { win.orderOut(null); $.NSRunLoop.currentRunLoop.runUntilDate($.NSDate.dateWithTimeIntervalSinceNow(0.35)); } catch (e) {} // gone at once, but the page has a moment to let its hum fade
      $.NSApp.terminate(null);
    } } } });
  try { const f = $.NSScreen.mainScreen.visibleFrame; w = Math.min(w, Math.floor(f.size.width * 0.94)); h = Math.min(h, Math.floor(f.size.height - 28)); } catch (e) {}
  const win = $.NSWindow.alloc.initWithContentRectStyleMaskBackingDefer($.NSMakeRect(0, 0, w, h), 1 | 2 | 4 | 8, 2, false); // titled, closable, miniaturizable, resizable
  win.contentMinSize = $.NSMakeSize(Math.min(760, w), Math.min(520, h));
  win.collectionBehavior = 128; // the green button means full screen
  win.title = title;
  try { win.appearance = $.NSAppearance.appearanceNamed('NSAppearanceNameDarkAqua'); } catch (e) {}
  win.backgroundColor = $.NSColor.colorWithSRGBRedGreenBlueAlpha(7 / 255, 2 / 255, 4 / 255, 1);
  win.titlebarAppearsTransparent = true; // the title bar takes the page's own dark colour
  const del = $.FCWinDelegate.alloc.init; win.delegate = del;
  const cfg = $.WKWebViewConfiguration.alloc.init;
  try { cfg.websiteDataStore = $.WKWebsiteDataStore.nonPersistentDataStore; } catch (e) {}
  try { cfg.preferences.setValueForKey(no, 'fraudulentWebsiteWarningEnabled'); } catch (e) {} // that check would ask a list on the internet
  try { cfg.mediaTypesRequiringUserActionForPlayback = 0; } catch (e) {} // the hum begins with the window, not with the first click
  ObjC.registerSubclass({ name: 'FCWebView', superclass: 'WKWebView', // a click counts even when another window was in front
    methods: { 'acceptsFirstMouse:': { types: ['bool', ['id']], implementation() { return true; } } } });
  const view = $.FCWebView.alloc.initWithFrameConfiguration($.NSMakeRect(0, 0, w, h), cfg);
  try { view.setValueForKey(no, 'drawsBackground'); } catch (e) {} // no white flash before the first picture
  view.loadRequest($.NSURLRequest.requestWithURL($.NSURL.URLWithString(url)));
  view.autoresizingMask = 18; // width and height follow the window
  // the page passes on where this window is, so the game's first window can open in the same place. Counted from the top of the main screen
  const tell = () => { try {
    const r = win.contentRectForFrameRect(win.frame), top = $.NSScreen.screens.objectAtIndex(0).frame.size.height, big = win.isZoomed || (win.styleMask & 16384) !== 0;
    view.evaluateJavaScriptCompletionHandler(`window.place = [${r.origin.x}, ${top - r.origin.y - r.size.height}, ${r.size.width}, ${r.size.height}, ${big ? 1 : 0}]`, () => {}); // with null, WebKit calls nothing and the window dies
  } catch (e) {} };
  ObjC.registerSubclass({ name: 'FCTeller', methods: { 'tell:': { types: ['void', ['id']], implementation() { tell(); } } } });
  $.NSTimer.scheduledTimerWithTimeIntervalTargetSelectorUserInfoRepeats(0.25, $.FCTeller.alloc.init, 'tell:', null, true);
  win.contentView = view; win.center; win.makeKeyAndOrderFront(null); win.makeFirstResponder(view);
  app.activateIgnoringOtherApps(true);
  app.run;
}
