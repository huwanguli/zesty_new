package assertx

import (
	"sync"

	"Zest/internal/model"
)

type Handler interface {
	Name() string
	Assert(args []interface{}, resp *model.GenericResponse) error
}

var (
	mu       sync.RWMutex
	handlers = map[string]Handler{}
)

func Register(h Handler) {
	mu.Lock()
	defer mu.Unlock()
	handlers[h.Name()] = h
}

func Get(name string) (Handler, bool) {
	mu.RLock()
	defer mu.RUnlock()
	h, ok := handlers[name]
	return h, ok
}
