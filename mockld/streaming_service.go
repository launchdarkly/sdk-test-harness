package mockld

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/launchdarkly/sdk-test-harness/v3/framework"

	"github.com/launchdarkly/eventsource"

	"github.com/gorilla/mux"
)

const (
	StreamingPathServerSide         = "/sdk/stream"
	StreamingPathRokuHandshake      = "/handshake"
	StreamingPathRokuEvaluate       = "/mevalalternate"
	StreamingPathMobileGet          = "/meval/{context}"
	StreamingPathMobileReport       = "/meval"
	StreamingPathFDv2ClientGet      = "/sdk/stream/eval/{context}"
	StreamingPathFDv2ClientPost     = "/sdk/stream/eval"
	StreamingPathContextBase64Param = "{context}"
)

const errClientSideStreamCanOnlyUseFlags = `A client-side test attempted to reference a namespace other than` +
	` "flags" in the mock streaming service.` +
	` This is a test logic error, since client-side streams have nowhere to put any data other than flag data.`

type eventSourceDebugLogger struct {
	logger framework.Logger
}

func (l eventSourceDebugLogger) Println(args ...interface{}) {
	l.logger.Printf("%s", fmt.Sprintln(args...))
}

func (l eventSourceDebugLogger) Printf(fmt string, args ...interface{}) {
	l.logger.Printf(fmt, args)
}

type StreamingService struct {
	sdkKind      SDKKind
	initialData  SDKData
	streams      *eventsource.Server
	queuedEvents []eventsource.Event
	started      bool
	omitInitial  bool
	handler      http.Handler
	debugLogger  framework.Logger
	lock         sync.RWMutex
}

type eventImpl struct {
	event string
	data  interface{}
}

const (
	allDataChannel = "all"
)

func NewStreamingService(
	initialData SDKData,
	sdkKind SDKKind,
	debugLogger framework.Logger,
) *StreamingService {
	streams := eventsource.NewServer()
	streams.ReplayAll = true
	streams.Logger = eventSourceDebugLogger{debugLogger}

	s := &StreamingService{
		sdkKind:     sdkKind,
		initialData: initialData,
		streams:     streams,
		debugLogger: debugLogger,
	}

	streamHandler := streams.Handler(allDataChannel)
	router := mux.NewRouter()
	switch sdkKind {
	case ServerSideSDK:
		router.HandleFunc(StreamingPathServerSide, streamHandler).Methods("GET")
	case RokuSDK:
		(&RokuServer{}).Route(router, s)
		router.HandleFunc(StreamingPathMobileGet, streamHandler).Methods("GET")
		router.HandleFunc(StreamingPathMobileReport, streamHandler).Methods("REPORT")
		router.HandleFunc(StreamingPathFDv2ClientGet, streamHandler).Methods("GET")
		router.HandleFunc(StreamingPathFDv2ClientPost, streamHandler).Methods("POST", "REPORT")
	case MobileSDK, JSClientSDK:
		router.HandleFunc(StreamingPathFDv2ClientGet, streamHandler).Methods("GET")
		router.HandleFunc(StreamingPathFDv2ClientPost, streamHandler).Methods("POST", "REPORT")
	}
	s.handler = router

	streams.Register(allDataChannel, s)

	return s
}

func (s *StreamingService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

func (s *StreamingService) SetInitialData(data SDKData) {
	s.lock.Lock()
	s.initialData = data
	s.lock.Unlock()
}

func (s *StreamingService) RefreshAll() {
	events := s.makeXferFull()
	for _, event := range events {
		s.logEvent(event)
		s.streams.Publish([]string{allDataChannel}, event)
	}
}

func (s *StreamingService) makeXferFull() []eventsource.Event {
	s.lock.RLock()
	defer s.lock.RUnlock()

	fdv2SdkData, ok := s.initialData.(FDv2SDKData)
	if !ok {
		s.debugLogger.Println("streamer cannot handle non-fdv2 sdk data at this time")
		return nil
	}

	events := make([]eventsource.Event, 0, len(fdv2SdkData.events)+2)
	events = append(events, eventImpl{
		event: "server-intent",
		data: framework.ServerIntent{
			Payloads: []framework.Payload{
				{
					ID:     fdv2SdkData.payloadID(),
					Target: fdv2SdkData.payloadVersion(),
					Code:   fdv2SdkData.intentCode,
					Reason: fdv2SdkData.intentReason,
				},
			},
		},
	})

	for _, obj := range fdv2SdkData.events {
		events = append(events, eventImpl{
			event: "put-object",
			data:  obj,
		})
	}

	events = append(events, eventImpl{
		event: "payload-transferred",
		data: framework.PayloadTransferred{
			State:   fdv2SdkData.state,
			Version: fdv2SdkData.payloadVersion(),
		},
	})

	return events
}

func (s *StreamingService) PushServerIntent(intentCode, intentReason string) {
	event := eventImpl{
		event: "server-intent",
		data: framework.ServerIntent{
			Payloads: []framework.Payload{
				{
					ID:     "payloadID",
					Target: 1,
					Code:   intentCode,
					Reason: intentReason,
				},
			},
		},
	}

	s.lock.Lock()
	alreadyStarted := s.started
	if !alreadyStarted {
		s.queuedEvents = append(s.queuedEvents, event)
	}
	s.lock.Unlock()

	if alreadyStarted {
		s.logEvent(event)
		s.streams.Publish([]string{allDataChannel}, event)
	} else {
		s.debugLogger.Println("Will send server-intent event after connection has started")
	}
}

// PushEvent sends an SSE event to all clients that are currently connected to the stream-- or, if no client
// has connected yet, queues the event so that it will be sent (after the initial data) to the
// first client that connects. (The latter is necessary to avoid race conditions, since even after
// a connection is received on the stream endpoint, it is hard for the test logic to know when the
// HTTP handler has actually created a stream subscription for that connection. If we called
// the eventsource Publish method before a subscription existed, the event would be lost.)
func (s *StreamingService) PushEvent(eventName string, eventData interface{}) {
	event := eventImpl{
		event: eventName,
		data:  eventData,
	}

	s.lock.Lock()
	alreadyStarted := s.started
	if !alreadyStarted {
		s.queuedEvents = append(s.queuedEvents, event)
	}
	s.lock.Unlock()

	if alreadyStarted {
		s.logEvent(event)
		s.streams.Publish([]string{allDataChannel}, event)
	} else {
		s.debugLogger.Printf("Will send %q event after connection has started", eventName)
	}
}

func (s *StreamingService) PushUpdate(namespace, key string, version int, data json.RawMessage) {
	var eventData interface{}
	if s.sdkKind.IsServerSide() {
		eventData = framework.BaseObject{
			Version: version,
			Kind:    namespace,
			Key:     key,
			Object:  data,
		}
	} else {
		if namespace != "flag" {
			panic(errClientSideStreamCanOnlyUseFlags)
		}
		// Client FDv2 put-object must use the same envelope as initial payload events
		// (see ClientSDKDataToFDv2Events): kind "flag-eval" plus key/version/object.
		eventData = framework.BaseObject{
			Version: version,
			Kind:    "flag-eval",
			Key:     key,
			Object:  data,
		}
	}
	s.PushEvent("put-object", eventData)
}

// OmitInitialData makes the service send no initial data when a client connects. The client gets
// only the events that the test sends. This simulates the client-side stream of the Relay Proxy,
// which sends only "ping" events.
func (s *StreamingService) OmitInitialData() {
	s.lock.Lock()
	s.omitInitial = true
	s.lock.Unlock()
}

// PushPing sends a "ping" event. The Relay Proxy sends this event on client-side streams when a
// client connects and each time it has new data. An SDK that receives it must make an FDv2 poll request and
// use the result. The event data is a single space, as in the Relay Proxy, because an SSE event with
// no data is not dispatched.
func (s *StreamingService) PushPing() {
	s.PushEvent("ping", json.RawMessage(" "))
}

func (s *StreamingService) PushHeartbeat() {
	s.PushEvent("heartbeat", framework.Heartbeat{})
}

func (s *StreamingService) PushError(payloadID, reason string) {
	s.PushEvent("error", framework.ErrorEvent{
		PayloadID: payloadID,
		Reason:    reason,
	})
}

func (s *StreamingService) PushGoodbye(reason string, silent, catastrophe bool) {
	s.PushEvent("goodbye", framework.Goodbye{
		Reason:      reason,
		Silent:      silent,
		Catastrophe: catastrophe,
	})
}

// PushGoodbyeWithFallback sends a goodbye event carrying a protocolFallbackTTL
// field, which signals the SDK to fall back from FDv2 to FDv1 (see FDV2PL spec
// §3.7 and CSFDV2 spec §8.3.4). ttlSeconds is the duration in seconds the SDK
// should remain on FDv1 before attempting recovery; 0 means indefinite.
func (s *StreamingService) PushGoodbyeWithFallback(reason string, ttlSeconds int) {
	s.PushEvent("goodbye", framework.Goodbye{
		Reason:              reason,
		ProtocolFallbackTTL: &ttlSeconds,
	})
}

func (s *StreamingService) PushPayloadTransferred(state string, version int) {
	eventData := framework.PayloadTransferred{
		State:   state,
		Version: version,
	}
	s.PushEvent("payload-transferred", eventData)
}

func (s *StreamingService) PushDelete(namespace, key string, version int) {
	var eventData interface{}
	if s.sdkKind.IsServerSide() {
		eventData = framework.BaseObject{
			Version: version,
			Kind:    namespace,
			Key:     key,
		}
	} else {
		if namespace != "flag" {
			panic(errClientSideStreamCanOnlyUseFlags)
		}
		eventData = framework.BaseObject{
			Version: version,
			Kind:    "flag-eval",
			Key:     key,
		}
	}
	s.PushEvent("delete-object", eventData)
}

func (s *StreamingService) Replay(channel, id string) chan eventsource.Event {
	s.lock.RLock()
	omitInitial := s.omitInitial
	s.lock.RUnlock()
	var events []eventsource.Event
	if !omitInitial {
		events = s.makeXferFull()
	}

	// The use of a channel here is just part of how the eventsource server API works-- the Replay
	// method is expected to return a channel, which could be either pre-populated or pushed to
	// by another goroutine. In this case we're just pre-populating it with the same initial data
	// that we provide to every incoming connection, plus any events that were queued by test logic
	// before the connection actually started.

	s.lock.Lock()
	queued := s.queuedEvents
	eventsCh := make(chan eventsource.Event, len(queued)+len(events))
	if !s.started {
		s.started = true
		s.queuedEvents = nil
	}
	s.lock.Unlock()

	for _, event := range events {
		s.logEvent(event)
		eventsCh <- event
	}

	for _, qe := range queued {
		s.logEvent(qe)
		eventsCh <- qe
	}

	close(eventsCh)
	return eventsCh
}

func (s *StreamingService) logEvent(e eventsource.Event) {
	s.debugLogger.Printf("Sending %s event with data: %s", e.Event(), e.Data())
}

func (e eventImpl) Event() string { return e.event }
func (e eventImpl) Id() string    { return "" } //nolint:revive // required by interface
func (e eventImpl) Data() string {
	if raw, ok := e.data.(json.RawMessage); ok {
		return string(raw) // this allows us to pass malformed data that json.Marshal wouldn't allow
	}
	bytes, _ := json.Marshal(e.data)
	return string(bytes)
}
