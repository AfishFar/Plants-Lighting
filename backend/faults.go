//go:build !faultinject

package main

func ignorePong() bool     { return false }
func discardApplied() bool { return false }
