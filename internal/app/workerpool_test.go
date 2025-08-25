package app

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

var testMutex sync.Mutex

func resetGlobalPool() {
	testMutex.Lock()
	defer testMutex.Unlock()
	globalPool = nil
	globalPoolOnce = sync.Once{}
}

func TestGetGlobalPool(t *testing.T) {
	resetGlobalPool()

	got := GetGlobalPool()
	assert.NotNil(t, got, "GetGlobalPool() should return non-nil pool")
}

func TestWorkerPoolBasicFunctionality(t *testing.T) {
	resetGlobalPool()
	pool := GetGlobalPool()

	task := Task{
		Job: func() Result {
			return Result{Payload: "test", Err: nil}
		},
		ReplyCh: make(chan Result, 1),
	}

	pool.Submit(task)
	result := <-task.ReplyCh

	assert.Equal(t, "test", result.Payload, "Pool should execute task correctly")
	assert.NoError(t, result.Err, "Pool should not return error")
}

func TestWorkerPoolResize(t *testing.T) {
	type testCase struct {
		name           string
		prepare        func()
		newWorkerCount int
		expectedResult string
		expectedErr    error
	}

	tests := []testCase{
		{
			name: "resize up",
			prepare: func() {
				resetGlobalPool()
			},
			newWorkerCount: 6,
			expectedResult: "test",
			expectedErr:    nil,
		},
		{
			name: "resize down",
			prepare: func() {
				resetGlobalPool()
			},
			newWorkerCount: 2,
			expectedResult: "test",
			expectedErr:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.prepare()
			pool := GetGlobalPool()

			pool.Resize(tt.newWorkerCount)

			task := Task{
				Job: func() Result {
					return Result{Payload: "test", Err: nil}
				},
				ReplyCh: make(chan Result, 1),
			}

			pool.Submit(task)
			result := <-task.ReplyCh

			assert.Equal(t, tt.expectedResult, result.Payload, "Pool should work after resize")
			if tt.expectedErr != nil {
				assert.ErrorIs(t, result.Err, tt.expectedErr)
			} else {
				assert.NoError(t, result.Err)
			}
		})
	}
}

func TestWorkerPoolShutdown(t *testing.T) {
	resetGlobalPool()
	pool := GetGlobalPool()

	task := Task{
		Job: func() Result {
			return Result{Payload: "test", Err: nil}
		},
		ReplyCh: make(chan Result, 1),
	}

	pool.Submit(task)
	result := <-task.ReplyCh

	assert.Equal(t, "test", result.Payload, "Pool should work before shutdown")

	ShutdownGlobalPool()

	assert.Nil(t, globalPool, "Global pool should be nil after shutdown")
}
