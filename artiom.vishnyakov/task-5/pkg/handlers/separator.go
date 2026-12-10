package handlers

import "context"

// SeparatorFunc распределяет данные по выходным каналам по кругу.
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

			target := outputs[index%len(outputs)]
			index++

			select {
			case <-ctx.Done():
				return nil
			case target <- data:
			}
		}
	}
}
