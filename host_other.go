//go:build !linux

package main

import "time"

// Development hosts cannot supply a Linux server estimate.
func inspectHost(dir string) hostResources { return defaultHost() }
func readHostSample(string) hostReading    { return hostReading{at: time.Now()} }
