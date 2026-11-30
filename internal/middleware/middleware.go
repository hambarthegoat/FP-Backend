// Package middleware berisi request_id, access log terstruktur, pemulihan panic,
// autentikasi JWT, dan pemeriksaan peran.
package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/hambarthegoat/FP-Backend/internal/apperr"
	"github.com/hambarthegoat/FP-Backend/internal/model"
	"github.com/hambarthegoat/FP-Backend/internal/token"
)

type kunciKonteks int

const (
	kunciRequestID kunciKonteks = iota
	kunciPrincipal
	kunciInfoLog
)

const HeaderRequestID = "X-Request-ID"

var polaRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// RequestID memakai X-Request-ID dari klien bila formatnya aman, atau membuat yang baru.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(HeaderRequestID)
		if !polaRequestID.MatchString(id) {
			id = buatID()
		}
		w.Header().Set(HeaderRequestID, id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), kunciRequestID, id)))
	})
}

func AmbilRequestID(ctx context.Context) string {
	id, _ := ctx.Value(kunciRequestID).(string)
	return id
}

func buatID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type infoLog struct{ userID string }

type perekam struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (p *perekam) WriteHeader(s int) {
	if p.status == 0 {
		p.status = s
	}
	p.ResponseWriter.WriteHeader(s)
}

func (p *perekam) Write(b []byte) (int, error) {
	if p.status == 0 {
		p.status = http.StatusOK
	}
	n, err := p.ResponseWriter.Write(b)
	p.bytes += n
	return n, err
}

// Log mencatat satu baris JSON per request, selalu memuat request_id.
func Log(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mulai := time.Now()
			info := &infoLog{}
			ctx := context.WithValue(r.Context(), kunciInfoLog, info)
			rec := &perekam{ResponseWriter: w}
			next.ServeHTTP(rec, r.WithContext(ctx))
			if rec.status == 0 {
				rec.status = http.StatusOK
			}
			level := slog.LevelInfo
			switch {
			case rec.status >= 500:
				level = slog.LevelError
			case rec.status >= 400:
				level = slog.LevelWarn
			}
			log.LogAttrs(ctx, level, "http_request",
				slog.String("request_id", AmbilRequestID(ctx)),
				slog.String("metode", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rec.status),
				slog.Int("bytes", rec.bytes),
				slog.Float64("durasi_ms", float64(time.Since(mulai).Microseconds())/1000),
				slog.String("user_id", info.userID),
			)
		})
	}
}

// Pulihkan mengubah panic menjadi 500 berformat standar dan mencatatnya.
func Pulihkan(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					log.ErrorContext(r.Context(), "panic",
						slog.String("request_id", AmbilRequestID(r.Context())),
						slog.Any("nilai", v),
						slog.String("stack", string(debug.Stack())),
					)
					apperr.Tulis(w, apperr.Baru(http.StatusInternalServerError, "INTERNAL", "Terjadi kesalahan pada server", nil))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// Autentikasi memverifikasi Bearer JWT dan menaruh principal ke context.
func Autentikasi(tok *token.Issuer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			const prefix = "bearer "
			if len(h) <= len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
				apperr.Tulis(w, apperr.TidakTerautentikasi("Token tidak ditemukan, silakan masuk"))
				return
			}
			p, err := tok.Periksa(strings.TrimSpace(h[len(prefix):]))
			if err != nil {
				apperr.Tulis(w, apperr.TidakTerautentikasi("Sesi berakhir, silakan masuk lagi"))
				return
			}
			if info, ok := r.Context().Value(kunciInfoLog).(*infoLog); ok {
				info.userID = p.UserID
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), kunciPrincipal, p)))
		})
	}
}

// WajibPeran membatasi endpoint ke peran tertentu. Tanpa argumen, semua peran boleh.
func WajibPeran(peran ...model.Peran) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if len(peran) == 0 {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := AmbilPrincipal(r.Context())
			if !ok || !slices.Contains(peran, p.Peran) {
				apperr.Tulis(w, apperr.Dilarang())
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func AmbilPrincipal(ctx context.Context) (model.Principal, bool) {
	p, ok := ctx.Value(kunciPrincipal).(model.Principal)
	return p, ok
}
