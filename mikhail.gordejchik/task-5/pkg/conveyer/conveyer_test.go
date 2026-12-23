package conveyer_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uncharted-bread/task-5/pkg/conveyer"
	"github.com/uncharted-bread/task-5/pkg/handlers"
)

const testTimeout = 100 * time.Millisecond

func TestRunOnlyOnce(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	conv := conveyer.New(1)

	require.NoError(t, conv.Run(ctx))
	require.ErrorContains(t, conv.Run(ctx), "already started")
}

func TestBlockedSendIsReleasedOnStop(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), testTimeout)
	defer cancel()

	// Nobody reads the output, so all unbuffered channels become blocked.
	conv := conveyer.New(0)
	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	sendErr := make(chan error, 1)

	go func() {
		for {
			if err := conv.Send("input", "data"); err != nil {
				sendErr <- err

				return
			}
		}
	}()

	require.NoError(t, conv.Run(ctx))
	require.ErrorContains(t, <-sendErr, "conveyer stopped")

	data, err := conv.Recv("output")
	require.NoError(t, err)
	require.Equal(t, "undefined", data)
}
