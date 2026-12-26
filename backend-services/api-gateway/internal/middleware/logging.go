package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"time"

	"github.com/labstack/echo/v4"
)

const HeaderRequestID = "X-Request-ID"

// RequestIDMiddleware ensures every request carries an X-Request-ID header
// for tracing requests across the API gateway and downstream services.
func RequestIDMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			reqID := c.Request().Header.Get(HeaderRequestID)
			if reqID == "" {
				reqID = generateRequestID()
				c.Request().Header.Set(HeaderRequestID, reqID)
			}
			c.Response().Header().Set(HeaderRequestID, reqID)
			return next(c)
		}
	}
}

// SecurityHeadersMiddleware attaches standard hardening headers to gateway responses.
func SecurityHeadersMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			h := c.Response().Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			return next(c)
		}
	}
}

// RequestLoggerMiddleware logs method, path, status, latency, and request ID.
func RequestLoggerMiddleware(logger func(format string, args ...any)) echo.MiddlewareFunc {
	if logger == nil {
		logger = log.Printf
	}
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			if err != nil {
				c.Error(err)
			}
			req := c.Request()
			res := c.Response()
			logger("[gateway] id=%s method=%s path=%s status=%d duration=%s",
				req.Header.Get(HeaderRequestID),
				req.Method,
				req.URL.Path,
				res.Status,
				time.Since(start).Round(time.Microsecond),
			)
			return nil
		}
	}
}

func generateRequestID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return time.Now().UTC().Format("20060102150405.000000")
	}
	return hex.EncodeToString(b[:])
}
