package main

import (
	"context"
	"fmt"

	"github.com/RapidMindd/lets-go-programming-v2026-autumn-spbstu-50401/tarasenko.yaroslav/task-5/pkg/conveyer"
	"github.com/RapidMindd/lets-go-programming-v2026-autumn-spbstu-50401/tarasenko.yaroslav/task-5/pkg/handlers"
)

func main() {
	c := conveyer.New(1)
	c.RegisterSeparator(handlers.SeparatorFunc, "input", []string{"smth", "smth2"})
	c.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"decorated", "smth2"}, "output")
	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "smth", "decorated")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runErr := make(chan error, 1)
	go func() {
		runErr <- c.Run(ctx)
	}()

	for _, input := range []string{"cute", "not so cute"} {
		err := c.Send("input", input)
		if err != nil {
			fmt.Println(err)
			return
		}

		result, err := c.Recv("output")
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println("Output:", result)
	}

	err := c.Send("input", "no decorator")
	if err != nil {
		fmt.Println(err)
		return
	}

	err = <-runErr
	fmt.Println("Run error:", err)
}
