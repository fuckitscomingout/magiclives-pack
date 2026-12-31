//go:build !darwin

package main

import "slices"

// engineFlags is how we start the browser engine that draws our window.
var engineFlags = slices.Concat(noNetwork, alwaysDraw, mayHum)

// browserFlags is the same for a whole browser that serves as our window. A browser warns about --host-resolver-rules
// with a white bar across the top of the window; --test-type leaves that bar out.
var browserFlags = append([]string{"--test-type"}, engineFlags...)

// alwaysDraw lets the engine draw the eye on the processor when it does not trust the graphics driver. Browsers forbid
// that for strange web pages; ours is the only page here.
var alwaysDraw = []string{"--ignore-gpu-blocklist", "--enable-unsafe-swiftshader"}

// mayHum lets the page's hum begin with the window. Browsers keep a page silent until something in it is pressed.
var mayHum = []string{"--autoplay-policy=no-user-gesture-required"}

// noNetwork keeps the browser engine that draws our window (WebView2, Edge or Chrome) to itself. Such an engine looks
// for updates and reports statistics on its own; here every address except this computer leads nowhere.
var noNetwork = []string{
	"--proxy-server=127.0.0.1:9", "--proxy-bypass-list=127.0.0.1",
	"--host-resolver-rules=MAP * ~NOTFOUND , EXCLUDE 127.0.0.1",
	"--disable-background-networking", "--disable-component-update", "--disable-domain-reliability", "--disable-sync",
	"--disable-default-apps", "--disable-extensions", "--no-pings", "--no-first-run", "--no-default-browser-check",
	"--disable-features=msSmartScreenProtection,OptimizationHints,MediaRouter,Translate,CertificateTransparencyComponentUpdater",
}
