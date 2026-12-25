package erratum

func Use(opener ResourceOpener, input string) (err error) {
	resource, err := opener()
	for _, ok := err.(TransientError); ok; _, ok = err.(TransientError) {
		resource, err = opener()
	}

	if err != nil {
		return
	}

	defer resource.Close()

	defer func() {
		panicErr := recover()
		if panicErr == nil {
			return
		}

		if e, ok := panicErr.(error); ok {
			if frobErr, ok := panicErr.(FrobError); ok {
				resource.Defrob(frobErr.defrobTag)
			}

			err = e
		}
	}()

	resource.Frob(input)

	return
}
