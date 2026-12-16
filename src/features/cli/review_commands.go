package cli

func (operation *commands) showPullRequestBoard(current *call) (any, error) {
	if err := current.parse(0); err != nil {
		return nil, err
	}
	return operation.ports.Reviews.Board()
}

func (operation *commands) showReview(current *call) (any, error) {
	if err := current.parse(1); err != nil {
		return nil, err
	}
	task, err := operation.findTask(current, current.positional(0))
	if err != nil {
		return nil, err
	}
	return operation.ports.Reviews.Review(task)
}
