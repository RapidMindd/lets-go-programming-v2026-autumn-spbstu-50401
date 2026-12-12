package handlers

import (
	"context"
	"errors"
)

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errors.New("empty output array")
	}
	index := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case inputString, ok := <-input:
			if !ok {
				return nil
			}
			select {
			case <-ctx.Done():
				return nil
			case outputs[index] <- inputString:
				index += 1
				index %= len(outputs)
			}
		}
	}
}
