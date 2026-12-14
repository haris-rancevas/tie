package media

import (
	"sync/atomic"
)

var quality atomic.Int64

func SetQuality(longestSide int) { quality.Store(int64(max(1, longestSide))) }

func Quality() int { return int(quality.Load()) }
