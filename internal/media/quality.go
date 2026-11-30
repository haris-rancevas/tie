package media

import (
	"sync/atomic"

	"ide/config"
)

var quality atomic.Int64

func init() { SetQuality(config.Default().Settings.MediaQuality) }

func SetQuality(longestSide int) { quality.Store(int64(max(1, longestSide))) }

func Quality() int { return int(quality.Load()) }
