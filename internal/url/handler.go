package url

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type UrlService interface {
	SaveShorten(ctx context.Context, url string) (string, error)
	GetURLForRedirect(ctx context.Context, short string) (string, error)
}

type Handler struct {
	service UrlService
}

func NewHandler(service UrlService) Handler {
	return Handler{
		service: service,
	}
}

func (h *Handler) RedirectByShort() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		short := r.PathValue("short")

		url, err := h.service.GetURLForRedirect(r.Context(), short)
		if err != nil {
			if errors.Is(err, ErrInvalidAlias) {
				http.Error(w, "Invalid alias", http.StatusBadRequest)
				return
			}
			if errors.Is(err, ErrURLNotFound) {
				http.Error(w, "No such url", http.StatusNotFound)
				return
			}

			log.Println("Redirect error:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		log.Println("Redirect to", url)
		http.Redirect(w, r, url, http.StatusFound)
	}
}

func (h *Handler) Shorten() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		decoder := json.NewDecoder(r.Body)

		var request UrlShortenRequest

		if err := decoder.Decode(&request); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			log.Print("Decoding error: ", err)
			return
		}
		shorten, err := h.service.SaveShorten(r.Context(), request.Url)
		if err != nil {
			if errors.Is(err, ErrInvalidUrl) {
				http.Error(w, "Invalid url", http.StatusBadRequest)
				return
			}
			log.Println("Saving error:", err)
			http.Error(w, "Error while saving url", http.StatusInternalServerError)
			return
		}

		log.Println("Saved url", request.Url, "as", shorten)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"short_url": shorten,
		})
	}
}
