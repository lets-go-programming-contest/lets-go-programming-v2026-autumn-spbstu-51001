package handlers

import "context"

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, opened := <-input:
			if !opened {
				return nil
			}

			target := outputs[index]

			index++
			if index == len(outputs) {
				index = 0
			}

			select {
			case <-ctx.Done():
				return nil
			case target <- data:
			}
		}
	}
}
