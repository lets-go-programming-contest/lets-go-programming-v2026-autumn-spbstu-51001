package conveyer_test

import (
	"context"
	"testing"
	"time"

	"github.com/sonnesso/task-5/pkg/conveyer"
	"github.com/sonnesso/task-5/pkg/handlers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type runner interface {
	Run(ctx context.Context) error
}

func startPipeline(ctx context.Context, pipe runner) chan error {
	done := make(chan error, 1)

	go func() {
		done <- pipe.Run(ctx)
	}()

	return done
}

func TestPipelineFullFlow(t *testing.T) {
	t.Parallel()

	pipe := conveyer.New(4)
	pipe.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "decorated")
	pipe.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"a", "b"})
	pipe.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"a", "b"}, "out")

	ctx, cancel := context.WithCancel(context.Background())
	done := startPipeline(ctx, pipe)

	inputs := []string{"one", "decorated: two", "no multiplexer here", "three"}
	for _, value := range inputs {
		require.NoError(t, pipe.Send("in", value))
	}

	received := make([]string, 0, 3)

	for range 3 {
		value, err := pipe.Recv("out")
		require.NoError(t, err)

		received = append(received, value)
	}

	assert.ElementsMatch(t,
		[]string{"decorated: one", "decorated: two", "decorated: three"}, received)

	cancel()
	require.NoError(t, <-done)

	value, err := pipe.Recv("out")
	require.NoError(t, err)
	assert.Equal(t, "undefined", value)
}

func TestPipelineSeparatorOrder(t *testing.T) {
	t.Parallel()

	pipe := conveyer.New(2)
	pipe.RegisterSeparator(handlers.SeparatorFunc, "in", []string{"first", "second"})

	ctx, cancel := context.WithCancel(context.Background())
	done := startPipeline(ctx, pipe)

	for _, value := range []string{"1", "2", "3", "4"} {
		require.NoError(t, pipe.Send("in", value))
	}

	for _, expected := range [][2]string{{"first", "1"}, {"second", "2"}, {"first", "3"}, {"second", "4"}} {
		value, err := pipe.Recv(expected[0])
		require.NoError(t, err)
		assert.Equal(t, expected[1], value)
	}

	cancel()
	require.NoError(t, <-done)
}

func TestPipelineHandlerError(t *testing.T) {
	t.Parallel()

	pipe := conveyer.New(1)
	pipe.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "out")
	pipe.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"other"}, "merged")

	done := startPipeline(context.Background(), pipe)

	require.NoError(t, pipe.Send("in", "no decorator"))

	select {
	case err := <-done:
		require.Error(t, err)
		assert.Contains(t, err.Error(), "can't be decorated")
	case <-time.After(5 * time.Second):
		t.Fatal("pipeline did not stop after handler error")
	}

	value, err := pipe.Recv("merged")
	require.NoError(t, err)
	assert.Equal(t, "undefined", value)
}

func TestPipelineMissingChannel(t *testing.T) {
	t.Parallel()

	pipe := conveyer.New(1)
	pipe.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "out")

	err := pipe.Send("absent", "value")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "chan not found")

	_, err = pipe.Recv("absent")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "chan not found")
}

func TestPipelineBlockedSendUnblocksOnStop(t *testing.T) {
	t.Parallel()

	pipe := conveyer.New(0)
	pipe.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "out")

	ctx, cancel := context.WithCancel(context.Background())
	done := startPipeline(ctx, pipe)

	sendResult := make(chan error, 1)

	go func() {
		assert.NoError(t, pipe.Send("in", "first"))
		sendResult <- pipe.Send("in", "second")
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()
	require.NoError(t, <-done)

	select {
	case <-sendResult:
	case <-time.After(5 * time.Second):
		t.Fatal("send stayed blocked after stop")
	}
}
