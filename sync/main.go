package sync

import (
	"context"
	"time"
)

type Looper interface {
}

type Op interface {
	Run()
}

type SyncOp struct {
	ctx      context.Context
	waitTime time.Duration
}
