ObjC.import('Cocoa'); ObjC.import('WebKit');
function run(argv) {
  var url = argv[0], title = argv[1], w = parseInt(argv[2]), h = parseInt(argv[3]), icon = argv[4];
  var app = $.NSApplication.sharedApplication;
  app.setActivationPolicy(0);
  try { var img = $.NSImage.alloc.initWithContentsOfFile(icon); if (img) app.applicationIconImage = img; } catch (e) {}
  ObjC.registerSubclass({ name: 'FCWinDelegate', protocols: ['NSWindowDelegate'],
    methods: { 'windowWillClose:': { types: ['void', ['id']], implementation: function (n) { $.NSApp.terminate(null); } } } });
  // fit on small screens (92% of the visible area), resizable, full screen allowed, with a minimum size
  try { var vf = $.NSScreen.mainScreen.visibleFrame; w = Math.min(w, Math.floor(vf.size.width * 0.92)); h = Math.min(h, Math.floor(vf.size.height * 0.92 - 28)); } catch (e) {}
  var minW = w < 600 ? 340 : 520, minH = w < 600 ? 240 : 360;
  var style = 1 | 2 | 4 | 8; // titled, closable, miniaturizable, resizable
  var win = $.NSWindow.alloc.initWithContentRectStyleMaskBackingDefer($.NSMakeRect(0, 0, w, h), style, 2, false);
  win.contentMinSize = $.NSMakeSize(Math.min(minW, w), Math.min(minH, h));
  win.collectionBehavior = 128; // NSWindowCollectionBehaviorFullScreenPrimary: green button = full screen
  win.title = title;
  try { win.appearance = $.NSAppearance.appearanceNamed('NSAppearanceNameDarkAqua'); } catch (e) {}
  win.backgroundColor = $.NSColor.colorWithSRGBRedGreenBlueAlpha(0.04, 0.016, 0.024, 1);
  var del = $.FCWinDelegate.alloc.init; win.delegate = del;
  var wv = $.WKWebView.alloc.initWithFrameConfiguration($.NSMakeRect(0, 0, w, h), $.WKWebViewConfiguration.alloc.init);
  try { wv.setValueForKey($.NSNumber.numberWithBool(false), 'drawsBackground'); } catch (e) {}
  wv.loadRequest($.NSURLRequest.requestWithURL($.NSURL.URLWithString(url)));
  wv.autoresizingMask = 18; // width + height follow the window
  win.contentView = wv;
  win.center;
  win.makeKeyAndOrderFront(null);
  app.activateIgnoringOtherApps(true);
  app.run;
}