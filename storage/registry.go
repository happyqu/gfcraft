package storage

import (
	"context"
	"fmt"
	"sync"
)

type Factory func(ctx context.Context, config DiskConfig) (Driver, error)

var factories = map[string]Factory{}
var factoryMu sync.RWMutex

func Register(name string, factory Factory) {
	if !diskNamePattern.MatchString(name) || factory == nil {
		panic("storage: invalid driver registration")
	}
	factoryMu.Lock()
	defer factoryMu.Unlock()
	if _, exists := factories[name]; exists {
		panic("storage: duplicate driver " + name)
	}
	factories[name] = factory
}

func newDriver(ctx context.Context, config DiskConfig) (Driver, error) {
	factoryMu.RLock()
	factory := factories[config.Driver]
	factoryMu.RUnlock()
	if factory == nil {
		return nil, fmt.Errorf("%w: %s", ErrDriverNotFound, config.Driver)
	}
	return factory(ctx, config)
}
