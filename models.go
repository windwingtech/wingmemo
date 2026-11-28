package main

type StartupInfo struct {
	Mode   string `json:"mode"`   // "list" | "new" | "last"
	LastID string `json:"lastId"`
}