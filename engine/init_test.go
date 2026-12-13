package engine

import "testing"

// FANZA serves its catalogue from video.dmm.co.jp while www.dmm.co.jp remains
// the base URL, so both hosts must resolve back to the provider.  Before the
// MultiHostProvider hook every digital homepage came back as
// "provider not found" and reviews silently kept the existing empty values.
func TestGetMovieProviderByURL_FANZAExtraHosts(t *testing.T) {
	e := New(nil)

	urls := []string{
		"https://video.dmm.co.jp/av/content/?id=jux00109",
		"https://video.dmm.co.jp/amateur/content/?id=abcdef",
		"https://video.dmm.co.jp/anime/content/?id=xyz00123",
		"https://www.dmm.co.jp/digital/videoa/-/detail/=/cid=jux00109/",
		"https://www.dmm.co.jp/mono/dvd/-/detail/=/cid=jux00109/",
	}
	for _, rawURL := range urls {
		p, err := e.GetMovieProviderByURL(rawURL)
		if err != nil {
			t.Fatalf("GetMovieProviderByURL(%q): %v", rawURL, err)
		}
		if p.Name() != "FANZA" {
			t.Fatalf("GetMovieProviderByURL(%q) = %s, want FANZA", rawURL, p.Name())
		}
	}

	// The host is claimed once by URL() and once by ExtraHostnames(); a
	// duplicate registration would make every lookup return FANZA twice.
	for _, host := range []string{"www.dmm.co.jp", "video.dmm.co.jp"} {
		if got := len(e.movieHostProviders.GetOrDefault(host, nil)); got != 1 {
			t.Fatalf("%s registered %d times, want 1", host, got)
		}
	}
}

// A host no provider claims still has to answer ErrProviderNotFound.
func TestGetMovieProviderByURL_UnknownHost(t *testing.T) {
	e := New(nil)
	if _, err := e.GetMovieProviderByURL("https://example.com/foo"); err == nil {
		t.Fatal("expected an error for an unregistered host")
	}
}
