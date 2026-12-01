package event_

import (
	"unsafe"

	"github.com/anton2920/gofa/bits"
	"github.com/anton2920/gofa/cpu"
	"github.com/anton2920/gofa/errors"
	"github.com/anton2920/gofa/event"
	"github.com/anton2920/gofa/os"
	"github.com/anton2920/gofa/time"
)

type Queue struct {
	KernelQueue os.Handle
	LastSync    cpu.Cycles

	events [64]os.Event
	head   int
	tail   int
}

func (q *Queue) Init(err *errors.Error) bool {
	kq, ok := os.CreateNewEventQueue(err)
	if !ok {
		return false
	}

	q.KernelQueue = kq
	return true
}

func (q *Queue) AddFile(fd os.Handle, request bits.Flags, trigger bits.Flags, userData unsafe.Pointer, err *errors.Error) bool {
	var flags bits.Flags16
	if trigger.Have(event.TriggerEdge) {
		flags |= os.EventQueueActionResetStateAfterRetrieval
	}

	events := make([]os.Event, 0, 2)
	if request.Has(event.RequestRead) {
		events = append(events, os.Event{Identifier: uintptr(fd), EventType: os.EventTypeRead, ActionFlags: os.EventQueueActionAdd | flags, UserData: userData})
	}
	if request.Has(event.RequestWrite) {
		events = append(events, os.Event{Identifier: uintptr(fd), EventType: os.EventTypeWrite, ActionFlags: os.EventQueueActionAdd | flags, UserData: userData})
	}

	return os.RegisterEventsWithQueue(q.KernelQueue, events, err)
}

func (q *Queue) AddSignals(sigs []os.Signal, err *errors.Error) bool {
	events := make([]os.Event, 0, 64)

	for len(sigs) > 0 {
		events = events[:0]

		var i int
		for i < len(sigs) {
			events = append(events, os.Event{Identifier: uintptr(sigs[i]), EventType: os.EventTypeSignal, ActionFlags: os.EventQueueActionAdd})
			i++
		}

		if !os.RegisterEventsWithQueue(q.KernelQueue, events, err) {
			return false
		}

		sigs = sigs[i:]
	}

	return true
}

func (q *Queue) AddAndIgnoreSignals(sigs []os.Signal, err *errors.Error) bool {
	for i := 0; i < len(sigs); i++ {
		if !os.InstallSignalHandler(sigs[i], os.IgnoreSignalHandler, err) {
			return false
		}
	}

	if !q.AddSignals(sigs, err) {
		return false
	}

	return true
}

func (q *Queue) AddAndIgnoreTerminationSignals(err *errors.Error) bool {
	return q.AddAndIgnoreSignals([]os.Signal{os.SignalHangup, os.SignalInterrupt, os.SignalTerminate}, err)
}

func units2flags(units int) bits.Flags32 {
	switch units {
	case time.Second:
		return os.EventNoteSeconds
	case time.Millisecond:
		return os.EventNoteMilliseconds
	case time.Microsecond:
		return os.EventNoteMicroseconds
	case time.Nanosecond:
		return os.EventNoteNanoseconds
	}
	return 0
}

func (q *Queue) AddTimer(id uintptr, quantity int, units int, userData unsafe.Pointer, err *errors.Error) bool {
	var events [1]os.Event
	events[0] = os.Event{Identifier: id, EventData: int64(quantity), EventType: os.EventTypeTimer, ActionFlags: os.EventQueueActionAdd | os.EventQueueActionShootOnce, EventFlags: units2flags(units), UserData: userData}
	return os.RegisterEventsWithQueue(q.KernelQueue, events[:], err)
}

func (q *Queue) AddPeriodicTimer(id uintptr, quantity int, units int, userData unsafe.Pointer, err *errors.Error) bool {
	var events [1]os.Event
	events[0] = os.Event{Identifier: id, EventData: int64(quantity), EventType: os.EventTypeTimer, ActionFlags: os.EventQueueActionAdd, EventFlags: units2flags(units), UserData: userData}
	return os.RegisterEventsWithQueue(q.KernelQueue, events[:], err)
}

func (q *Queue) AddTimerAt(id uintptr, at int, units int, userData unsafe.Pointer, err *errors.Error) bool {
	var events [1]os.Event
	events[0] = os.Event{Identifier: id, EventData: int64(at), EventType: os.EventTypeTimer, ActionFlags: os.EventQueueActionAdd | os.EventQueueActionResetStateAfterRetrieval, EventFlags: units2flags(units) | os.EventNoteAbsoluteTime, UserData: userData}
	return os.RegisterEventsWithQueue(q.KernelQueue, events[:], err)
}

func (q *Queue) AddFileAndTimer(fd os.Handle, request bits.Flags, trigger bits.Flags, quantity int, units int, userData unsafe.Pointer, err *errors.Error) bool {
	var flags bits.Flags16
	if trigger.Have(event.TriggerEdge) {
		flags |= os.EventQueueActionResetStateAfterRetrieval
	}
	if trigger.Have(event.TriggerOnce) {
		flags |= os.EventQueueActionShootOnce
	}

	events := make([]os.Event, 0, 3)
	if request.Has(event.RequestRead) {
		events = append(events, os.Event{Identifier: uintptr(fd), EventType: os.EventTypeRead, ActionFlags: os.EventQueueActionAdd | flags, UserData: userData})
	}
	if request.Has(event.RequestWrite) {
		events = append(events, os.Event{Identifier: uintptr(fd), EventType: os.EventTypeWrite, ActionFlags: os.EventQueueActionAdd | flags, UserData: userData})
	}
	events = append(events, os.Event{Identifier: uintptr(fd), EventData: int64(quantity), EventType: os.EventTypeTimer, ActionFlags: os.EventQueueActionAdd | flags, EventFlags: units2flags(units), UserData: userData})

	return os.RegisterEventsWithQueue(q.KernelQueue, events, err)
}

func (q *Queue) DelTimer(id uintptr, err *errors.Error) bool {
	var events [1]os.Event
	events[0] = os.Event{Identifier: id, EventType: os.EventTypeTimer, ActionFlags: os.EventQueueActionDelete}
	return os.RegisterEventsWithQueue(q.KernelQueue, events[:], err)
}

func (q *Queue) Close(err *errors.Error) bool {
	return os.CloseHandle(q.KernelQueue, err)
}

func (q *Queue) GetEvents(events []os.Event, err *errors.Error) (int, bool) {
	if q.head < q.tail {
		n := copy(events, q.events[q.head:q.tail])
		q.head += n
		if q.head == q.tail {
			q.head = 0
			q.tail = 0
		}
		return n, true
	}
	return os.ReturnPendingEventsFromQueue(q.KernelQueue, events, nil, err)
}

func (q *Queue) requestNewEvents(t *os.SecondsWithNanoseconds, err *errors.Error) bool {
	n, ok := os.ReturnPendingEventsFromQueue(q.KernelQueue, q.events[:], t, err)
	if !ok {
		return false
	}

	q.tail += n
	return true
}

func (q *Queue) HasEvents(err *errors.Error) bool {
	if q.head < q.tail {
		return true
	}

	var t os.SecondsWithNanoseconds
	if !q.requestNewEvents(&t, err) {
		return false
	}

	return q.tail > 0
}

func (q *Queue) SyncFPS(fps int, err *errors.Error) {
	now := cpu.ReadPerformanceCounter()
	durationBetweenPauses := now - q.LastSync
	targetRate := int64(float64(time.Second/time.Millisecond) / float64(fps) * float64(time.Millisecond))

	duration := targetRate - durationBetweenPauses.ToNanosecondsTruncated()
	if duration > 0 {
		if q.head >= q.tail {
			t := os.SecondsWithNanoseconds{Seconds: int(duration / time.Second), Nanoseconds: int(duration % time.Second)}
			q.requestNewEvents(&t, err)
		}
		now = cpu.ReadPerformanceCounter()
	}
	q.LastSync = now
}
