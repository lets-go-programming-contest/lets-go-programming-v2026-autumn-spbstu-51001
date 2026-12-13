package handlers_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/uncharted-bread/task-5/pkg/handlers"
)

func TestDecoratorStopsOnClosedInput(t *testing.T) {
	t.Parallel()

	input := make(chan string, 1)
	output := make(chan string, 1)

	input <- "data"

	close(input)

	require.NoError(t, handlers.PrefixDecoratorFunc(context.Background(), input, output))
	require.Equal(t, "decorated: data", <-output)
}

func TestSeparatorWithoutOutputs(t *testing.T) {
	t.Parallel()

	require.Error(t, handlers.SeparatorFunc(context.Background(), make(chan string), nil))
}

func TestMultiplexerWorksUntilAllInputsClosed(t *testing.T) {
	t.Parallel()

	closed := make(chan string)
	close(closed)

	input := make(chan string, 2)
	output := make(chan string, 2)

	input <- "no multiplexer"
	input <- "data"

	close(input)

	require.NoError(t, handlers.MultiplexerFunc(context.Background(), []chan string{closed, input}, output))
	require.Len(t, output, 1)
	require.Equal(t, "data", <-output)
}
