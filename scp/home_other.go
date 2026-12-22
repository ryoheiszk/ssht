//go:build !windows

package scp

// [[SPEC-7]]

func Downloads() string { return home() }
