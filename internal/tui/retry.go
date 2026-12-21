package tui

import "context"

// TaskRetrier starts a person's next-model retry through the runner.
type TaskRetrier interface {
	RetryTask(context.Context, string, string) error
}
type taskRetriedMsg struct {
	short, task string
	err         error
}

func retryTask(plans Plans, short, task string) taskRetriedMsg {
	return taskRetriedMsg{short: short, task: task, err: plans.(TaskRetrier).RetryTask(context.Background(), short, task)}
}
