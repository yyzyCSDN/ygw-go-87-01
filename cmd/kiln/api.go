package main

type StatusResponse struct {
	ProcessState   string  `json:"process_state"`
	FanState       string  `json:"fan_state"`
	InterlockState string  `json:"interlock_state"`
	Emission       float64 `json:"emission"`
	OverLimit      bool    `json:"over_limit"`
	DedustCycles   int     `json:"dedust_cycles"`
	DesulfSeq      int     `json:"desulf_seq"`
	DenoxSeq       int     `json:"denox_seq"`
	RecordSeq      uint64  `json:"record_seq"`
}

type BypassResponse struct {
	Bypassed bool   `json:"bypassed"`
	Error    string `json:"error,omitempty"`
}

type UnitResponse struct {
	ID       string  `json:"id"`
	State    string  `json:"state"`
	Emission float64 `json:"emission"`
}
