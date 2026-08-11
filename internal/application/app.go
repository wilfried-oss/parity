package application

import (
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"bitnoises.com/parity/internal"
)

type App struct {
	Config    Config
	Logger    *slog.Logger
	Templates *template.Template
}

func New(cfg Config, log *slog.Logger) (*App, error) {
	tmpl, err := template.ParseFS(internal.TemplatesFS, "templates/*.html")
	if err != nil {
		return nil, err
	}

	return &App{
		Config:    cfg,
		Logger:    log,
		Templates: tmpl,
	}, nil
}

func (app *App) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", app.HomeHandler)
	mux.HandleFunc("POST /", app.ParityHandler)
	mux.HandleFunc("GET /healthz", app.HealthHandler)

	return app.loggingMiddleware(mux)
}

func (app *App) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rw, r)

		app.Logger.Info("request handled",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rw.status),
			slog.String("remote_addr", r.RemoteAddr),
			slog.Float64("duration", float64(time.Since(start).Seconds())),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (rw *statusRecorder) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}
