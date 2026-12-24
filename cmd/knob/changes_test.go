package main

import (
	"errors"
	"testing"
	"testing/synctest"
)

func TestChanges(t *testing.T) {
	t.Run("do runs the change and returns its error", func(t *testing.T) {
		var c changes
		boom := errors.New("boom")
		if err := c.do(func() error { return boom }); !errors.Is(err, boom) {
			t.Errorf("do() error = %v, want %v", err, boom)
		}
	})
	t.Run("close waits for a change in progress", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var c changes
			started := make(chan struct{})
			release := make(chan struct{})
			go func() {
				_ = c.do(func() error {
					close(started)
					<-release
					return nil
				})
			}()
			<-started

			closed := make(chan struct{})
			go func() {
				c.close()
				close(closed)
			}()
			synctest.Wait()
			select {
			case <-closed:
				t.Fatal("close() returned while a change was in progress")
			default:
			}

			close(release)
			<-closed
		})
	})
	t.Run("do after close refuses without running the change", func(t *testing.T) {
		var c changes
		c.close()
		ran := false
		err := c.do(func() error {
			ran = true
			return nil
		})
		if err == nil {
			t.Error("do() after close error = nil, want an error")
		}
		if ran {
			t.Error("the change ran after close")
		}
	})
}
