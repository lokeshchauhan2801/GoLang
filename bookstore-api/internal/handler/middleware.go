package handler

import (
	"time"

	"github.com/gin-gonic/gin"
)

// RequestTimer sets an X-Response-Time header with the time the handler took.
//
// Gin sends headers as soon as a handler writes its response (c.JSON), so a
// header set only after c.Next() would be too late. The wrapped writer sets
// the header at the moment the response is written; the call after c.Next()
// covers handlers that wrote nothing.
func RequestTimer() gin.HandlerFunc {
	return func(c *gin.Context) {
		tw := &timedWriter{ResponseWriter: c.Writer, start: time.Now()}
		c.Writer = tw
		c.Next()
		tw.setHeader()
	}
}

// timedWriter fills in X-Response-Time right before the headers are sent.
type timedWriter struct {
	gin.ResponseWriter
	start time.Time
	done  bool
}

func (w *timedWriter) setHeader() {
	if !w.done {
		w.done = true
		w.Header().Set("X-Response-Time", time.Since(w.start).String())
	}
}

func (w *timedWriter) WriteHeader(code int) {
	w.setHeader()
	w.ResponseWriter.WriteHeader(code)
}

func (w *timedWriter) WriteHeaderNow() {
	w.setHeader()
	w.ResponseWriter.WriteHeaderNow()
}

func (w *timedWriter) Write(b []byte) (int, error) {
	w.setHeader()
	return w.ResponseWriter.Write(b)
}
