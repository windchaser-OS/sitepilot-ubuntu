//go:build !linux

package main

// Development hosts cannot supply a Linux server estimate.
func inspectHost(dir string) hostResources { return defaultHost() }
