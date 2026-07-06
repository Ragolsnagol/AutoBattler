package handlers

import "net/http"

func (ss *SocketServer) socketMux() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/test", ss.testEndpoint)

	return http.StripPrefix("/api/socket", mux)
}

func (ss *SocketServer) testEndpoint(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Test endpoint"))
}
