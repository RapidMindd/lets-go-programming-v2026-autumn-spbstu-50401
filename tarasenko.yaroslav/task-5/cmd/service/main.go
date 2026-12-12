package main

import (
	"context"
	"fmt"

	"github.com/RapidMindd/lets-go-programming-v2026-autumn-spbstu-50401/tarasenko.yaroslav/task-5/pkg/handlers"
)

func main() {
	inCh := make(chan string, 1)
	str := "hello"
	inCh <- str
	outCh := make(chan string, 1)
	ctx := context.Background()
	handlers.PrefixDecoratorFunc(ctx, inCh, outCh)
	str = <-outCh
	fmt.Println(str)
	inCh <- str
	handlers.PrefixDecoratorFunc(ctx, inCh, outCh)
	fmt.Println(<-outCh)
	inCh <- "no decorator" + str
	err := handlers.PrefixDecoratorFunc(ctx, inCh, outCh)
	fmt.Println(err)
}
