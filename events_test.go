package gecgosio

import (
	"reflect"
	"sync"
	"testing"
)

func TestListenerChangesDuringEmit(t *testing.T) {
	em := CreateEventEmitter()
	var calls []string
	second := func() { calls = append(calls, "second") }
	em.On("event", func() {
		calls = append(calls, "first")
		if em.Off("event", second) {
			em.On("event", func() { calls = append(calls, "new") })
		}
	})
	em.On("event", second)
	em.On("event", func() { calls = append(calls, "third") })

	em.Emit("event")
	if want := []string{"first", "second", "third"}; !reflect.DeepEqual(calls, want) {
		t.Fatalf("first emission called %v, want %v", calls, want)
	}

	calls = nil
	em.Emit("event")
	if want := []string{"first", "third", "new"}; !reflect.DeepEqual(calls, want) {
		t.Fatalf("next emission called %v, want %v", calls, want)
	}
}

func TestListenerCanRemoveItselfBeforeNestedEmit(t *testing.T) {
	em := CreateEventEmitter()
	var once func(string)
	once = func(message string) {
		if !em.Off("ping", once) {
			t.Fatal("failed to unregister listener")
		}
		if em.Emit("ping", message) {
			t.Error("nested emission used the removed listener")
		}
	}
	em.On("ping", once)
	if !em.Emit("ping", "hello") {
		t.Error("initial emission should report a listener")
	}
}

func TestConcurrentEventListeners(t *testing.T) {
	em := CreateEventEmitter()
	listener := func() {}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			em.On("event", listener)
			if !em.Off("event", listener) {
				t.Error("could not remove registered listener")
			}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			em.Emit("event")
		}
	}()
	wg.Wait()

	if em.Emit("event") {
		t.Error("listener still registered after Off")
	}
}
