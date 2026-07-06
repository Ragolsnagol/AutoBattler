package handlers

import (
	"log"
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

type SocketServer struct {
	// controls the max number of messages
	// that are queued for a Subscriber before
	// it is kicked
	subscriberMessageBuffer int

	// controls the rate limit applied to the publish endpoint
	publishLimiter *rate.Limiter

	// controls where logs are sent
	logf func(f string, v ...any)

	// routes the endpoints to the correct handler
	serveMux http.ServeMux

	// Global subscriber list for any system messages
	// Don't use this for now, might end up going back to it down the line but don't have a current
	// plan for any global chat rooms
	//subscribersMu sync.Mutex
	//subscribers   map[string]*models.Subscriber

	//roomsMu sync.Mutex
	//rooms   map[string]*models.DraftRoom
}

func NewSocketServer() *SocketServer {

	ss := &SocketServer{
		subscriberMessageBuffer: 16,
		logf:                    log.Printf,
		publishLimiter:          rate.NewLimiter(rate.Every(time.Millisecond*100), 8),
	}

	ss.serveMux.Handle("/api/socket/", ss.socketMux())

	return ss
}

func (ss *SocketServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ss.serveMux.ServeHTTP(w, r)
}
