package taskiq

import "errors"

// ErrResultNotFound is returned when a result is not found.
var ErrResultNotFound = errors.New("result not found")

// ErrMaxResultsReached is returned when the maximum number of results is reached.
var ErrMaxResultsReached = errors.New("maximum number of results reached")

// ErrTaskAlreadyRegistered is returned when a task is already registered.
var ErrTaskAlreadyRegistered = errors.New("task already registered")

// ErrTaskNotFound is returned when a task is not found.
var ErrTaskNotFound = errors.New("task not found")

// ErrBrokerAlreadyRunning is returned when a broker is already running.
var ErrBrokerAlreadyRunning = errors.New("broker already running")

// ErrTaskHandlerIsNil is returned when a task handler is nil.
var ErrTaskHandlerIsNil = errors.New("task handler is nil")
