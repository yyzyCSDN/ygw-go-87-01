package fan

import "kilnoffgas/internal/model"

type StateListener interface {
	OnFanStateChange(old, next model.FanState)
}
