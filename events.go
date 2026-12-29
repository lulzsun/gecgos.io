package gecgosio

import (
	"reflect"
	"sync"
)

type IEventEmitter interface {
	On(evt string, listener interface{}) IEventEmitter
	Off(e string, listener interface{}) bool
	Emit(evt string, args ...interface{}) bool
}

type EventEmitter struct {
	mu             sync.RWMutex
	eventListeners map[string][]interface{}
}

func CreateEventEmitter() IEventEmitter {
	em := &EventEmitter{
		eventListeners: make(map[string][]interface{}),
	}

	return em
}

func (em *EventEmitter) On(e string, listener interface{}) IEventEmitter {
	em.mu.Lock()
	defer em.mu.Unlock()

	em.eventListeners[e] = append(em.eventListeners[e], listener)
	return em
}

func (em *EventEmitter) Off(e string, listener interface{}) bool {
	em.mu.Lock()
	defer em.mu.Unlock()

	listeners := em.eventListeners[e]
	for i, evt := range listeners {
		if reflect.ValueOf(evt) != reflect.ValueOf(listener) {
			continue
		}
		if len(listeners) == 1 {
			delete(em.eventListeners, e)
			return true
		}

		// Emit may still be iterating the old slice. Copy on removal so
		// dispatching a message doesn't have to copy the listener list.
		remaining := make([]interface{}, 0, len(listeners)-1)
		remaining = append(remaining, listeners[:i]...)
		em.eventListeners[e] = append(remaining, listeners[i+1:]...)
		return true
	}

	return false
}

// Emit calls the listeners registered at the start of this emission.
// Callbacks may register or remove listeners, or emit another event.
func (em *EventEmitter) Emit(evt string, args ...interface{}) bool {
	em.mu.RLock()
	listeners := em.eventListeners[evt]
	em.mu.RUnlock()

	for _, listener := range listeners {
		l := reflect.ValueOf(listener)
		rargs := make([]reflect.Value, len(args))
		for i, a := range args {
			rargs[i] = reflect.ValueOf(a)
		}
		l.Call(rargs)
	}

	return len(listeners) > 0
}
