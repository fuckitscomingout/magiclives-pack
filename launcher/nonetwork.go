//go:build !darwin

package main

// noNetwork keeps the browser engine that draws our window (WebView2, Edge or Chrome) to itself. Such an engine looks
// for updates and reports statistics on its own; here every address except this computer leads nowhere.
var noNetwork = []string{
	"--proxy-server=127.0.0.1:9", "--proxy-bypass-list=127.0.0.1",
	"--host-resolver-rules=MAP * ~NOTFOUND , EXCLUDE 127.0.0.1",
	"--disable-background-networking", "--disable-component-update", "--disable-domain-reliability", "--disable-sync",
	"--disable-default-apps", "--disable-extensions", "--no-pings", "--no-first-run", "--no-default-browser-check",
	"--disable-features=msSmartScreenProtection,OptimizationHints,MediaRouter,Translate,CertificateTransparencyComponentUpdater",
}
