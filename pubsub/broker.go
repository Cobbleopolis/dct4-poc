package pubsub

import (
	"context"
	"sync"

	"github.com/cobbleopolis/dragoncontimer/ent"
)

type Broker[T any] struct {
	mu   sync.RWMutex
	subs map[chan T]struct{}
}

func NewBroker[T any]() *Broker[T] {
	return &Broker[T]{subs: make(map[chan T]struct{})}
}

func (b *Broker[T]) Subscribe(ctx context.Context) <-chan T {
	ch := make(chan T, 16)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()

	go func() {
		<-ctx.Done()
		b.mu.Lock()
		if _, ok := b.subs[ch]; ok {
			delete(b.subs, ch)
			close(ch)
		}
	}()

	return ch
}

func (b *Broker[T]) Publish(item T) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for ch := range b.subs {
		select {
		case ch <- item:
		default:
			//This will drop the item if the buffer is full so mutations don't stall.
		}
	}
}

type ModelBrokers struct { //TODO Generate This
	StationCreate *Broker[*ent.Station]
	StationUpdate *Broker[*ent.Station]
}

func NewModelBrokers() *ModelBrokers {
	return &ModelBrokers{
		StationCreate: NewBroker[*ent.Station](),
		StationUpdate: NewBroker[*ent.Station](),
	}
}
