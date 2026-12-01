package os

import "github.com/anton2920/gofa/errors"

func RegisterEventsWithQueue(q Handle, chlist []Event, err *errors.Error) bool {
	_, ok := RegisterAndReturnPendingEventsFromQueue(q, chlist, nil, nil, err)
	return ok
}

func ReturnPendingEventsFromQueue(q Handle, evlist []Event, t *SecondsWithNanoseconds, err *errors.Error) (int, bool) {
	return RegisterAndReturnPendingEventsFromQueue(q, nil, evlist, t, err)
}
