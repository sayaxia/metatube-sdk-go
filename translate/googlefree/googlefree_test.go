package googlefree

import (
	"net/http"
	"testing"
	"time"
)

func TestGoogleFreeClientHasTimeout(t *testing.T) {
	// The upstream client defaults to http.DefaultClient, which has no
	// timeout: an unreachable Google would hang the translation request
	// forever. The engine must always carry a bounded client.
	client := googleFreeClient()
	if client.Timeout <= 0 {
		t.Fatalf("google free client has no timeout: %v", client.Timeout)
	}
	if client.Timeout > 30*time.Second {
		t.Fatalf("google free client timeout is too long: %v", client.Timeout)
	}
	// The default transport carries the server-wide proxy selector, so the
	// engine must not swap it out for a proxy-less one.
	if client.Transport != http.DefaultTransport {
		t.Fatal("google free client must keep the default transport")
	}
}

func TestGoogleFreeTranslate(t *testing.T) {
	for _, unit := range []struct {
		text, from, to string
	}{
		{"Oh yeah!\nI'm a translator!", "", "zh-CN"},
		{"Oh yeah!\nI'm a translator!", "", "zh-TW"},
		{"Oh yeah!\nI'm a translator!", "", "ja"},
		{"Oh yeah!\nI'm a translator!", "", "de"},
		{"Oh yeah!\nI'm a translator!", "", "fr"},
	} {
		result, err := (&GoogleFree{}).Translate(unit.text, unit.from, unit.to)
		if err != nil {
			t.Fatal(err)
		}
		t.Log(result)
	}
}
