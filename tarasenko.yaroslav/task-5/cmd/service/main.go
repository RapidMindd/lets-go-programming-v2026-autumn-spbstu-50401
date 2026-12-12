package main

import (
	"context"
	"fmt"

	"github.com/RapidMindd/lets-go-programming-v2026-autumn-spbstu-50401/tarasenko.yaroslav/task-5/pkg/handlers"
)

func main() {
	inCh := make(chan string, 3)
	outCh := make(chan string, 3)
	ctx := context.Background()
	errCh := make(chan error, 1)
	go func() {
		errCh <- handlers.PrefixDecoratorFunc(ctx, inCh, outCh)
	}()
	inCh <- "hello"
	inCh <- "decorated: hi"
	inCh <- "lalala no decorator lalala"
	for range 2 {
		fmt.Println(<-outCh)
	}
	fmt.Println(<-errCh)
}
