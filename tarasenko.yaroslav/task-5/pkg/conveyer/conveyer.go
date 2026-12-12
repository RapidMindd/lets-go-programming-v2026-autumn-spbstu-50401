package conveyer

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	stopped  chan struct{}
	started  atomic.Bool
	sendMu   sync.RWMutex
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		stopped:  make(chan struct{}),
	}
}

func (c *Conveyer) RegisterDecorator(
	fn func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	inputChannel := c.getChannel(input)
	outputChannel := c.getChannel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	inputChannels := c.getChannels(inputs)
	outputChannel := c.getChannel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	inputChannel := c.getChannel(input)
	outputChannels := c.getChannels(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return errors.New("conveyer already started")
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	firstError := make(chan error, 1)
	var workers sync.WaitGroup
	for _, handler := range c.handlers {
		workers.Add(1)
		go func(handler func(context.Context) error) {
			defer workers.Done()
			err := handler(ctx)
			if err != nil {
				select {
				case firstError <- err:
					cancel()
				default:
				}
			}
		}(handler)
	}

	<-ctx.Done()
	close(c.stopped)
	workers.Wait()
	c.sendMu.Lock()
	for _, ch := range c.channels {
		close(ch)
	}
	c.sendMu.Unlock()

	select {
	case err := <-firstError:
		return err
	default:
		return nil
	}
}

func (c *Conveyer) Send(input string, data string) error {
	ch, exists := c.channels[input]
	if !exists {
		return errors.New("chan not found")
	}
	c.sendMu.RLock()
	defer c.sendMu.RUnlock()
	select {
	case <-c.stopped:
		return errors.New("conveyer stopped")
	default:
	}

	select {
	case <-c.stopped:
		return errors.New("conveyer stopped")
	case ch <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, exists := c.channels[output]
	if !exists {
		return "", errors.New("chan not found")
	}
	data, ok := <-ch
	if !ok {
		return "undefined", nil
	}
	return data, nil
}

func (c *Conveyer) getChannel(name string) chan string {
	ch, exists := c.channels[name]
	if !exists {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}
	return ch
}

func (c *Conveyer) getChannels(names []string) []chan string {
	channels := make([]chan string, len(names))
	for index, name := range names {
		channels[index] = c.getChannel(name)
	}
	return channels
}
