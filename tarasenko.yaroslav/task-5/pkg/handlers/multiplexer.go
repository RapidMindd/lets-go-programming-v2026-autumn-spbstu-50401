package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup
	for _, input := range inputs {
		workers.Add(1)
		go func(input chan string) {
			defer workers.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case inputString, ok := <-input:
					if !ok {
						return
					}
					if strings.Contains(inputString, "no multiplexer") {
						continue
					}
					select {
					case <-ctx.Done():
						return
					case output <- inputString:
					}
				}
			}
		}(input)
	}
	workers.Wait()
	return nil
}
