package googlefree

import (
	"errors"
	"math/rand"
	"net/http"
	"time"

	translator "github.com/zijiren233/google-translator"

	"github.com/metatube-community/metatube-sdk-go/translate"
)

var _ translate.Translator = (*GoogleFree)(nil)

// googleFreeTimeout bounds a single attempt against Google's free endpoint.
//
// The upstream client falls back to http.DefaultClient, which carries no
// timeout at all: a blackholed connection would keep the translation
// request - and with it the Plex refresh that triggered it - waiting until
// the operating system gave up. Eight seconds is far above the normal
// latency (well under a second) and far below the point where a stalled
// refresh becomes a visible hang. The upstream retry policy is kept, so a
// single unreachable host still falls back to the next attempt.
const googleFreeTimeout = 8 * time.Second

// googleFreeClient keeps the default transport, so the server-wide proxy
// selector installed by fetch.InstallDefaultTransport() still applies, and
// only bounds how long one attempt may take.
func googleFreeClient() *http.Client {
	return &http.Client{
		Transport: http.DefaultTransport,
		Timeout:   googleFreeTimeout,
	}
}

type GoogleFree struct{}

func (*GoogleFree) Translate(q, source, target string) (string, error) {
	data, err := translator.Translate(q, target, translator.TranslationParams{
		From:       source,
		Retry:      2,
		RetryDelay: 3 * time.Second,
		Client:     googleFreeClient(),
	})
	if err != nil /* fallback */ {
		if data, err = translator.TranslateWithClienID(q, target, translator.TranslationWithClienIDParams{
			From:       source,
			Retry:      2,
			ClientID:   rand.Intn(5) + 1,
			RetryDelay: 3 * time.Second,
			Client:     googleFreeClient(),
		}); err != nil {
			return "", err
		}
	}
	if data == nil {
		return "", errors.New("data is nil")
	}
	return data.Text, nil
}

func init() {
	translate.Register(&GoogleFree{})
}
