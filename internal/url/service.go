package url

import (
	"context"
	"errors"
	"net/url"
	"strings"
)

type UrlRepository interface {
	SaveUrl(ctx context.Context, url string) (int64, error)
	GetURLForRedirect(ctx context.Context, id int64) (string, error)
}

type Service struct {
	rep UrlRepository
}

func NewService(rep UrlRepository) *Service {
	return &Service{
		rep: rep,
	}
}

var (
	ErrInvalidAlias = errors.New("Invalid alias")
	ErrInvalidUrl   = errors.New("Invalid url")
)

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func encode(num int64) string {
	if num == 0 {
		return string(alphabet[0])
	}

	result := make([]byte, 0)

	for num > 0 {
		remainder := num % 62
		result = append(result, alphabet[remainder])
		num /= 62
	}

	// переворачиваем result
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return string(result)
}

func decode(short string) (int64, error) {
	if short == "" || len(short) > 10 {
		return 0, ErrInvalidAlias
	}

	var res int64

	for i := range short {
		index := strings.IndexByte(alphabet, short[i])
		if index == -1 {
			return 0, ErrInvalidAlias
		}

		res = res*62 + int64(index)
	}

	return res, nil
}

func isValidURL(rawURL string) bool {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return false
	}

	return (u.Scheme == "http" || u.Scheme == "https") &&
		u.Host != ""
}

func (s *Service) GetURLForRedirect(
	ctx context.Context,
	short string,
) (string, error) {
	id, err := decode(short)
	if err != nil {
		return "", err
	}

	return s.rep.GetURLForRedirect(ctx, id)
}

func (s *Service) SaveShorten(ctx context.Context, url string) (string, error) {

	if !isValidURL(url) {
		return "", ErrInvalidUrl
	}

	id, err := s.rep.SaveUrl(ctx, url)
	if err != nil {
		return "", err
	}

	return encode(id), nil
}
