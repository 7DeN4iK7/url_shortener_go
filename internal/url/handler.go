package url

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
)

type UrlService interface {
	SaveShorten(ctx context.Context, url string) (string, error)
	GetFullUrl(ctx context.Context, short string) (string, error)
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

		url, err := h.service.GetFullUrl(r.Context(), short)
		if err != nil {
			w.Write([]byte("No such url"))
			w.WriteHeader(http.StatusNotFound)
			return
		}

		http.Redirect(w, r, url, http.StatusFound)
	}
}

func (h *Handler) Shorten() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		decoder := json.NewDecoder(r.Body)

		var request UrlShortenRequest

		if err := decoder.Decode(&request); err != nil {
			log.Print("Decoding error: ", err)
			return
		}
		shorten, err := h.service.SaveShorten(r.Context(), request.Url)
		if err != nil {
			log.Println("Saving error:", err)
			w.Write([]byte("Error while saving url"))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Write([]byte(shorten))
	}
}
