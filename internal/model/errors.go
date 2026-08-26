package model

import "errors"

var (
	ErrUnitNotFound     = errors.New("unit not found")
	ErrFanFault         = errors.New("fan fault")
	ErrFanTimeout       = errors.New("fan ready timeout")
	ErrFanBusy          = errors.New("fan already ramping")
	ErrBypassFailed     = errors.New("bypass action failed")
	ErrNotStable        = errors.New("emission reading not stable")
	ErrStableTimeout    = errors.New("emission stable wait timeout")
	ErrInterlockHeld    = errors.New("interlock held")
	ErrWritebackFailed  = errors.New("state writeback failed")
	ErrRecordClosed     = errors.New("run record closed")
	ErrStaleSnapshot    = errors.New("stale snapshot")
	ErrInvalidDose      = errors.New("invalid dose")
	ErrManualOverridden = errors.New("manual overridden by auto control")
)
