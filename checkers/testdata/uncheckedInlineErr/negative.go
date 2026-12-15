package checker_test

func negative() {
	if err := work(); err != nil {
	}
	if err := work(); wrap(err) != nil {
	}
	if _, err := workTuple(); wrap(wrap(err)) != nil {
	}
	var err error
	if err = work(); wrapWithContext("work", err, 0) != nil {
	}
	if _, err = workTuple(); wrap(err) != nil {
	}
}
