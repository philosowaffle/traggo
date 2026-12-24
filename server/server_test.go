package server

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/phayes/freeport"
	"github.com/stretchr/testify/assert"
)

func TestShutdownOnErrorWhileShutdown(t *testing.T) {
	ctrl, disposeSignals := fakeSignal(t)
	defer disposeSignals()

	shutdownError := errors.New("shutdown error")
	disposeShutdown := fakeShutdownError(shutdownError)
	defer disposeShutdown()

	finished := make(chan error)
	go func() {
		finished <- Start(mux.NewRouter(), Options{Port: freeport.GetPort()})
	}()

	ctrl.send(t, os.Interrupt)

	select {
	case <-time.After(1 * time.Second):
		t.Fatal("Server should be closed")
	case err := <-finished:
		assert.Equal(t, shutdownError, err)
	}
}

func TestShutdownAfterError(t *testing.T) {
	finished := make(chan error)
	go func() {
		finished <- Start(mux.NewRouter(), Options{Port: -5})
	}()

	select {
	case <-time.After(1 * time.Second):
		t.Fatal("Server should be closed")
	case err := <-finished:
		assert.NotNil(t, err)
	}
}

func TestShutdown_signals(t *testing.T) {
	tests := []struct {
		name string
		sig  os.Signal
	}{
		{name: "SIGINT", sig: os.Interrupt},
		{name: "SIGTERM", sig: syscall.SIGTERM},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl, dispose := fakeSignal(t)
			defer dispose()

			finished := make(chan error)
			go func() {
				finished <- Start(mux.NewRouter(), Options{Port: freeport.GetPort()})
			}()

			ctrl.send(t, tt.sig)

			select {
			case <-time.After(1 * time.Second):
				t.Fatal("Server should be closed")
			case err := <-finished:
				assert.Nil(t, err)
			}
		})
	}
}

func TestShutdown_drainsInFlightRequests(t *testing.T) {
	ctrl, dispose := fakeSignal(t)
	defer dispose()

	port := freeport.GetPort()
	entered := make(chan struct{})
	release := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-release
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "done")
	})

	finished := make(chan error)
	go func() {
		finished <- Start(handler, Options{Port: port, ShutdownTimeout: 5 * time.Second})
	}()
	waitForListening(t, port)

	clientDone := make(chan error, 1)
	go func() {
		resp, err := http.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/")
		if err != nil {
			clientDone <- err
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err == nil && (resp.StatusCode != http.StatusOK || string(body) != "done") {
			err = errors.New("unexpected response")
		}
		clientDone <- err
	}()

	select {
	case <-entered:
	case <-time.After(1 * time.Second):
		t.Fatal("Request did not reach handler")
	}

	ctrl.send(t, syscall.SIGTERM)

	select {
	case err := <-finished:
		t.Fatalf("Start returned before request drained: %v", err)
	case <-time.After(150 * time.Millisecond):
	}

	close(release)

	select {
	case err := <-clientDone:
		assert.NoError(t, err)
	case <-time.After(1 * time.Second):
		t.Fatal("Client request did not complete")
	}

	select {
	case err := <-finished:
		assert.NoError(t, err)
	case <-time.After(1 * time.Second):
		t.Fatal("Start did not return after drain")
	}
}

func TestShutdown_timesOutAndReturnsNil(t *testing.T) {
	ctrl, dispose := fakeSignal(t)
	defer dispose()

	port := freeport.GetPort()
	entered := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-release
	})

	finished := make(chan error)
	go func() {
		finished <- Start(handler, Options{Port: port, ShutdownTimeout: 100 * time.Millisecond})
	}()
	waitForListening(t, port)

	go func() {
		resp, err := http.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/")
		if err == nil {
			_ = resp.Body.Close()
		}
	}()

	select {
	case <-entered:
	case <-time.After(1 * time.Second):
		t.Fatal("Request did not reach handler")
	}

	ctrl.send(t, syscall.SIGTERM)

	select {
	case err := <-finished:
		assert.NoError(t, err)
	case <-time.After(1 * time.Second):
		t.Fatal("Start did not return after shutdown timeout")
	}
}

type signalController struct {
	registered chan struct{}
	once       sync.Once
	chMu       sync.Mutex
	ch         chan<- os.Signal
}

func fakeSignal(t *testing.T) (*signalController, func()) {
	oldNotify := notifySignal
	oldStop := stopSignal
	ctrl := &signalController{
		registered: make(chan struct{}),
	}
	notifySignal = func(c chan<- os.Signal, sig ...os.Signal) {
		assert.Contains(t, sig, os.Interrupt)
		assert.Contains(t, sig, syscall.SIGTERM)
		ctrl.chMu.Lock()
		ctrl.ch = c
		ctrl.chMu.Unlock()
		ctrl.once.Do(func() { close(ctrl.registered) })
	}
	stopSignal = func(c chan<- os.Signal) {}
	return ctrl, func() {
		select {
		case <-ctrl.registered:
		case <-time.After(1 * time.Second):
		}
		notifySignal = oldNotify
		stopSignal = oldStop
	}
}

func (c *signalController) send(t *testing.T, sig os.Signal) {
	t.Helper()
	select {
	case <-c.registered:
	case <-time.After(1 * time.Second):
		t.Fatal("signal handler was not registered")
	}
	c.chMu.Lock()
	ch := c.ch
	c.chMu.Unlock()
	ch <- sig
}

func waitForListening(t *testing.T, port int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	addr := "127.0.0.1:" + strconv.Itoa(port)
	for {
		conn, err := net.DialTimeout("tcp", addr, 50*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("server did not start listening: %v", err)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func fakeShutdownError(err error) func() {
	old := serverShutdown
	serverShutdown = func(server *http.Server, ctx context.Context) error {
		return err
	}
	return func() {
		serverShutdown = old
	}
}
