package handlers

import (
	"context"
	"errors"
	"strings"
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case inputString, ok := <-input:
			if !ok {
				return nil
			}
			if strings.Contains(inputString, "no decorator") {
				return errors.New("can't be decorated")
			}
			if !strings.HasPrefix(inputString, "decorated: ") {
				inputString = "decorated: " + inputString
			}
			select {
			case <-ctx.Done():
				return nil
			case output <- inputString:
			}
		}
	}
}
