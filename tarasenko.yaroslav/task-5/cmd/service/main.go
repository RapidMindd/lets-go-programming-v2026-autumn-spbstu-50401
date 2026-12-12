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

	input := make(chan string, 3)
	first := make(chan string, 2)
	second := make(chan string, 2)
	input <- "one"
	input <- "two"
	input <- "three"
	close(input)
	err := handlers.SeparatorFunc(ctx, input, []chan string{first, second})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("First output:", <-first, <-first)
	fmt.Println("Second output:", <-second)

	first <- "one"
	second <- "two"
	second <- "no multiplexer"
	close(first)
	close(second)
	merged := make(chan string, 3)
	err = handlers.MultiplexerFunc(ctx, []chan string{first, second}, merged)
	if err != nil {
		fmt.Println(err)
		return
	}
	close(merged)
	for value := range merged {
		fmt.Println(value)
	}
}
