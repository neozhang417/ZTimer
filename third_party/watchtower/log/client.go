package log

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Fields struct {
	Trace, Span, Parent, User, Agent, Function, Resource, Task, Code string
}
type Event struct {
	Fields
	Project, Service, Kind, Name, Level, Message string
	At                                           int64
	Value                                        float64
	Failed                                       bool
}
type Config struct {
	Project, Service, Endpoint, Level, LocalLevel string
	Capacity                                      int
}
type Client struct {
	cfg              Config
	normal, critical chan *Event
	fallback         chan string
	stop, done       chan struct{}
	mu               sync.RWMutex
	closed           bool
	dropped          atomic.Uint64
	queuedBytes      atomic.Int64
	http             *http.Client
}

var global atomic.Pointer[Client]

func Init(project, service string) func() {
	c := New(Config{Project: project, Service: service, Endpoint: os.Getenv("WATCHTOWER_URL"), Level: os.Getenv("WATCHTOWER_LEVEL"), LocalLevel: os.Getenv("WATCHTOWER_LOCAL_LEVEL")})
	global.Store(c)
	return func() { global.CompareAndSwap(c, nil); c.Close() }
}
func New(cfg Config) *Client {
	if cfg.Capacity < 1 {
		cfg.Capacity = 32768
	}
	if cfg.Endpoint == "" {
		cfg.Endpoint = "http://127.0.0.1:8787"
	}
	if cfg.Level == "" {
		cfg.Level = "INFO"
	}
	if cfg.LocalLevel == "" {
		cfg.LocalLevel = "OFF"
	}
	c := &Client{cfg: cfg, fallback: make(chan string, 64), normal: make(chan *Event, cfg.Capacity), critical: make(chan *Event, 256), stop: make(chan struct{}), done: make(chan struct{}), http: &http.Client{Timeout: 650 * time.Millisecond}}
	go func() {
		for {
			select {
			case msg := <-c.fallback:
				fmt.Fprintln(os.Stderr, "[watchtower] ERROR", msg)
			case <-c.done:
				return
			}
		}
	}()
	go c.loop()
	return c
}
func (c *Client) Dropped() uint64 { return c.dropped.Load() }
func (c *Client) Close() {
	c.mu.Lock()
	if !c.closed {
		c.closed = true
		close(c.stop)
	}
	c.mu.Unlock()
	select {
	case <-c.done:
	case <-time.After(2 * time.Second):
		fmt.Fprintf(os.Stderr, "Watchtower flush timeout, queued=%d\n", len(c.normal)+len(c.critical))
	}
	if n := c.Dropped(); n > 0 {
		fmt.Fprintf(os.Stderr, "Watchtower dropped=%d\n", n)
	}
}
func id() string { var b [12]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }

type key struct{}

func With(ctx context.Context, f Fields) context.Context { return context.WithValue(ctx, key{}, f) }
func Get(ctx context.Context) Fields                     { f, _ := ctx.Value(key{}).(Fields); return f }

type Logger struct {
	c *Client
	f Fields
}

func FromContext(ctx context.Context) Logger             { return global.Load().FromContext(ctx) }
func (c *Client) FromContext(ctx context.Context) Logger { return Logger{c, Get(ctx)} }
func rank(s string) int {
	switch strings.ToUpper(s) {
	case "OFF":
		return 9
	case "ERROR":
		return 3
	case "WARN":
		return 2
	case "INFO":
		return 1
	}
	return 0
}
func (l Logger) Write(level, format string, args ...any) {
	if l.c == nil {
		return
	}
	r := rank(level)
	remote, local := r >= rank(l.c.cfg.Level), r >= rank(l.c.cfg.LocalLevel)
	if !remote && !local {
		return
	}
	msg := format
	if len(args) > 0 {
		msg = fmt.Sprintf(format, args...)
	}
	if local {
		fmt.Fprintln(os.Stderr, "[watchtower]", level, msg)
	}
	if remote {
		l.c.enqueue(Event{Fields: l.f, Kind: "log", Level: level, Message: msg})
	}
}
func (l Logger) Debugf(s string, a ...any) { l.Write("DEBUG", s, a...) }
func (l Logger) Warnf(s string, a ...any)  { l.Write("WARN", s, a...) }
func (l Logger) Infof(s string, a ...any)  { l.Write("INFO", s, a...) }
func (l Logger) Errorf(s string, a ...any) { l.Write("ERROR", s, a...) }
func Metric(ctx context.Context, name string, v float64) {
	if c := global.Load(); c != nil {
		c.enqueue(Event{Fields: Get(ctx), Kind: "metric", Name: name, Value: v})
	}
}
func Start(ctx context.Context, kind, name string) (context.Context, func(error)) {
	f := Get(ctx)
	if f.Trace == "" {
		f.Trace = id()
	}
	f.Parent, f.Span = f.Span, id()
	if kind == "agent" {
		f.Agent = name
	}
	if kind == "function" {
		f.Function = name
	}
	ctx = With(ctx, f)
	start := time.Now()
	c := global.Load()
	return ctx, func(err error) {
		if c == nil {
			return
		}
		e := Event{Fields: f, Name: name, Kind: kind, Value: float64(time.Since(start)) / 1e6, Failed: err != nil}
		if err != nil {
			e.Code = "ERROR"
			if code, ok := err.(Code); ok {
				e.Code = string(code)
			}
		}
		c.enqueue(e)
		e.Kind = "log"
		e.Level = "INFO"
		if err != nil {
			e.Level = "ERROR"
		}
		if rank(e.Level) >= rank(c.cfg.Level) {
			e.Message = fmt.Sprintf("%s %s %.2f ms", kind, name, e.Value)
			c.enqueue(e)
		}
	}
}

type Code string

func (e Code) Error() string { return string(e) }

var pool = sync.Pool{New: func() any { return new(Event) }}

func size(e *Event) int64 {
	return int64(len(e.Message) + len(e.Name) + len(e.User) + len(e.Resource) + len(e.Agent) + len(e.Function) + len(e.Task) + len(e.Trace) + len(e.Code) + len(e.Parent) + len(e.Span) + 320)
}
func (c *Client) release(e *Event) {
	c.queuedBytes.Add(-size(e))
	*e = Event{}
	pool.Put(e)
}
func (c *Client) enqueue(e Event) {
	if c.cfg.Endpoint == "off" {
		return
	}
	e.Project, e.Service, e.At = c.cfg.Project, c.cfg.Service, time.Now().UnixMilli()
	if len(e.Message) > 16384 {
		e.Message = e.Message[:16384] + "…"
	}
	q := c.normal
	if e.Failed || e.Level == "ERROR" {
		q = c.critical
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	if !c.closed {
		budget := int64(32 << 20)
		if q == c.critical {
			budget += 4 << 20
		}
		n := size(&e)
		if c.queuedBytes.Add(n) <= budget {
			item := pool.Get().(*Event)
			*item = e
			select {
			case q <- item:
				return
			default:
				c.release(item)
			}
		} else {
			c.queuedBytes.Add(-n)
		}
	}
	c.dropped.Add(1)
	if e.Level == "ERROR" && rank(c.cfg.LocalLevel) > 3 {
		select {
		case c.fallback <- e.Message:
		default:
		}
	}
}
func (c *Client) loop() {
	defer close(c.done)
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	batch := make([]*Event, 0, 256)
	var blockedUntil time.Time
	flush := func() {
		if len(batch) == 0 {
			return
		}
		defer func() {
			for i, e := range batch {
				c.release(e)
				batch[i] = nil
			}
			batch = batch[:0]
		}()
		if time.Now().After(blockedUntil) {
			data, err := json.Marshal(batch)
			if err == nil {
				token := id()
				for i := 0; i < 2; i++ {
					req, err := http.NewRequest("POST", c.cfg.Endpoint+"/api/ingest", bytes.NewReader(data))
					if err != nil {
						break
					}
					req.Header.Set("Content-Type", "application/json")
					req.Header.Set("X-Batch", token)
					res, err := c.http.Do(req)
					if err == nil {
						io.Copy(io.Discard, res.Body)
						res.Body.Close()
						if res.StatusCode/100 == 2 {
							return
						}
					}
					if i == 0 {
						time.Sleep(80 * time.Millisecond)
					}
				}
			}
			blockedUntil = time.Now().Add(300 * time.Millisecond)
		}
		c.dropped.Add(uint64(len(batch)))
		for _, e := range batch {
			if e.Level == "ERROR" && rank(c.cfg.LocalLevel) > 3 {
				fmt.Fprintln(os.Stderr, "[watchtower] ERROR", e.Message)
			}
		}
	}
	for {
		var e *Event
		select {
		case e = <-c.critical:
		default:
			select {
			case e = <-c.critical:
			case e = <-c.normal:
			case <-tick.C:
				flush()
				continue
			case <-c.stop:
				for len(c.normal)+len(c.critical) > 0 {
					select {
					case x := <-c.critical:
						batch = append(batch, x)
					case x := <-c.normal:
						batch = append(batch, x)
					}
					if len(batch) == cap(batch) {
						flush()
					}
				}
				flush()
				return
			}
		}
		batch = append(batch, e)
		if len(batch) == cap(batch) {
			flush()
		}
	}
}
