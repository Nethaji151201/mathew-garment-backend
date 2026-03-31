package utils

import (
	"log"
	"net/http"
)

const (
	INFO  = "INFO"
	ERROR = "ERROR"
)

type Logger struct {
	Sid string
}

func (l *Logger) SetSid(r *http.Request) {
	l.Sid = r.RemoteAddr
}

func (l *Logger) Log(pLevel string, pMessage string) {
	log.Printf("[%s] [%s] %s\n", l.Sid, pLevel, pMessage)
}
