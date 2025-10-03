package contextPackage

import (
	"context"
	"time"
)

func CreateContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	return ctx, cancel

}
