package application

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

type parityRequest struct {
	Number *int64 `json:"number"`
}

type parityResponse struct {
	Number int64  `json:"number"`
	Parity string `json:"parity"`
}

type errorResponse struct {
	Error string `json:"error"`
}

const maxBodyBytes = 1 << 20 // 1 MiB, generous for a single-field payload

func (app *App) HomeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := app.Templates.ExecuteTemplate(w, "index.html", nil); err != nil {
		app.Logger.Error("failed to render index template", slog.Any("error", err))
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func (app *App) HealthHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (app *App) ParityHandler(w http.ResponseWriter, r *http.Request) {
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		app.writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	var req parityRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		msg := classifyDecodeError(err)
		app.Logger.Warn("rejected malformed parity request", slog.Any("error", err))
		app.writeError(w, http.StatusBadRequest, msg)
		return
	}

	if dec.More() {
		app.writeError(w, http.StatusBadRequest, "body must contain a single JSON object")
		return
	}

	if req.Number == nil {
		app.writeError(w, http.StatusBadRequest, `number is required`)
		return
	}

	n := *req.Number
	if n <= 0 {
		app.writeError(w, http.StatusUnprocessableEntity, `number must be a positive integer`)
		return
	}

	parity := "even"
	if n%2 != 0 {
		parity = "odd"
	}

	app.Logger.Info("computed parity",
		slog.Int64("number", n),
		slog.String("parity", parity),
	)

	app.writeJSON(w, http.StatusOK, parityResponse{Number: n, Parity: parity})
}

func classifyDecodeError(err error) string {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError

	switch {
	case errors.Is(err, io.EOF):
		return "request body must not be empty"

	case errors.Is(err, io.ErrUnexpectedEOF):
		return "request body contains malformed JSON"

	case errors.As(err, &syntaxErr):
		return "request body contains malformed JSON"

	case errors.As(err, &typeErr):
		if typeErr.Field == "number" {
			return `number must be a valid integer`
		}
		return fmt.Sprintf("invalid value for field %q", typeErr.Field)

	case strings.Contains(err.Error(), "unknown field"):
		return "request body contains unknown field(s)"

	case strings.Contains(err.Error(), "http: request body too large"):
		return "request body is too large"

	default:
		return "invalid request body"
	}
}

func (app *App) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		app.Logger.Error("failed to encode json response", slog.Any("error", err))
	}
}

func (app *App) writeError(w http.ResponseWriter, status int, msg string) {
	app.writeJSON(w, status, errorResponse{Error: msg})
}
