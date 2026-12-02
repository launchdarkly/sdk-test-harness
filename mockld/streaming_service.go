package mockld

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/launchdarkly/sdk-test-harness/v2/framework"

	"github.com/launchdarkly/eventsource"

	"github.com/gorilla/mux"
)

const (
	StreamingPathServerSide         = "/all"
	StreamingPathMobileGet          = "/meval/{context}"
	StreamingPathMobileReport       = "/meval"
	StreamingPathRokuHandshake      = "/handshake"
	StreamingPathRokuEvaluate       = "/mevalalternate"
	StreamingPathJSClientGet        = "/eval/{env}/{context}"
	StreamingPathJSClientReport     = "/eval/{env}"
	StreamingPathContextBase64Param = "{context}"
	StreamingPathEnvIDParam         = "{env}"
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
	name string
	data interface{}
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
		fallthrough
	case MobileSDK:
		router.HandleFunc(StreamingPathMobileGet, streamHandler).Methods("GET")
		router.HandleFunc(StreamingPathMobileReport, streamHandler).Methods("REPORT")
	case JSClientSDK:
		router.HandleFunc(StreamingPathJSClientGet, streamHandler).Methods("GET")
		router.HandleFunc(StreamingPathJSClientReport, streamHandler).Methods("REPORT")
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
	event := s.makePutEvent()
	if event != nil {
		s.logEvent(event)
		s.streams.Publish([]string{allDataChannel}, event)
	}
}

func (s *StreamingService) makePutEvent() eventsource.Event {
	s.lock.RLock()
	var data []byte
	if s.initialData == nil {
		data = []byte("{}")
	} else {
		data = s.initialData.Serialize()
	}
	s.lock.RUnlock()

	if data == nil {
		return nil
	}
	var eventData interface{} = json.RawMessage(data)
	if s.sdkKind.IsServerSide() {
		// the schema of this message is slightly different for server-side vs. client-side
		eventData = map[string]interface{}{
			"data": eventData,
		}
	}

	return eventImpl{
		name: "put",
		data: eventData,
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
		name: eventName,
		data: eventData,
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

// PushComment sends an SSE comment line (a colon followed by the text) to all clients that are
// connected to the stream. LaunchDarkly sends comments as keep-alive heartbeats, and SDKs must ignore
// them. Unlike PushEvent, a comment is not queued if no client has connected yet, so test logic should
// only call this after the SDK has received its initial data.
func (s *StreamingService) PushComment(text string) {
	s.debugLogger.Printf("Sending SSE comment: %q", text)
	s.streams.PublishComment([]string{allDataChannel}, text)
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
// client connects and each time it has new data. An SDK that receives it must make a poll request and
// use the result. The event data is a single space, as in the Relay Proxy, because an SSE event with
// no data is not dispatched.
func (s *StreamingService) PushPing() {
	s.PushEvent("ping", json.RawMessage(" "))
}

func (s *StreamingService) PushUpdate(namespace, key string, data json.RawMessage) {
	var eventData interface{}
	if s.sdkKind.IsServerSide() {
		eventData = map[string]interface{}{
			"path": fmt.Sprintf("/%s/%s", namespace, key),
			"data": data,
		}
	} else {
		if namespace != "flags" {
			panic(errClientSideStreamCanOnlyUseFlags)
		}
		eventData = data
	}
	s.PushEvent("patch", eventData)
}

func (s *StreamingService) PushDelete(namespace, key string, version int) {
	var eventData interface{}
	if s.sdkKind.IsServerSide() {
		eventData = map[string]interface{}{
			"path":    fmt.Sprintf("/%s/%s", namespace, key),
			"version": version,
		}
	} else {
		if namespace != "flags" {
			panic(errClientSideStreamCanOnlyUseFlags)
		}
		eventData = map[string]interface{}{
			"key":     key,
			"version": version,
		}
	}
	s.PushEvent("delete", eventData)
}

func (s *StreamingService) Replay(channel, id string) chan eventsource.Event {
	s.lock.RLock()
	omitInitial := s.omitInitial
	s.lock.RUnlock()
	var e eventsource.Event
	if !omitInitial {
		e = s.makePutEvent()
	}

	// The use of a channel here is just part of how the eventsource server API works-- the Replay
	// method is expected to return a channel, which could be either pre-populated or pushed to
	// by another goroutine. In this case we're just pre-populating it with the same initial data
	// that we provide to every incoming connection, plus any events that were queued by test logic
	// before the connection actually started.

	s.lock.Lock()
	queued := s.queuedEvents
	eventsCh := make(chan eventsource.Event, len(queued)+1)
	if !s.started {
		s.started = true
		s.queuedEvents = nil
	}
	s.lock.Unlock()

	if e != nil {
		s.logEvent(e)
		eventsCh <- e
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

func (e eventImpl) Event() string { return e.name }
func (e eventImpl) Id() string    { return "" } //nolint:revive // required by interface
func (e eventImpl) Data() string {
	if raw, ok := e.data.(json.RawMessage); ok {
		return string(raw) // this allows us to pass malformed data that json.Marshal wouldn't allow
	}
	bytes, _ := json.Marshal(e.data)
	return string(bytes)
}
