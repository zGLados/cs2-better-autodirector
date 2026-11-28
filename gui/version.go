package main

// Version is set at build time by CI:
//
//	wails build -ldflags "-X main.Version=0.4.1"
//
// Local builds keep "dev" (the update check is skipped for them).
var Version = "dev"
