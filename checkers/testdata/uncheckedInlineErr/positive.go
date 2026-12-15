package checker_test

func work() error { return nil }

func workTuple() (int, error) { return 0, nil }

func wrap(err error) error { return err }

func wrapWithContext(_ string, err error, _ int) error { return err }

func positive(other error, holder struct{ err error }) {
	/*! err error is unchecked, maybe intended to check it instead of other */
	if err := work(); other != nil {
		_ = err
	}
	/*! err error is unchecked, maybe intended to check it instead of wrap(other) */
	if _, err := workTuple(); wrap(other) != nil {
		_ = err
	}
	var err error
	/*! err error is unchecked, maybe intended to check it instead of holder.err */
	if err = work(); holder.err != nil {
		_ = err
	}
	/*! err error is unchecked, maybe intended to check it instead of wrap(holder.err) */
	if _, err = workTuple(); wrap(holder.err) != nil {
		_ = err
	}
}
