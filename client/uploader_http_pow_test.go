package client

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestAcceptsClientID(t *testing.T) {
	tests := map[string]bool{
		"https://pow.west.albion-online-data.com":     true,
		"https://albion-online-data.com":              true,
		"https://POW.East.Albion-Online-Data.com:443": true,
		"http://west.aodp.local:3000":                 true,

		"http://pow.west.albion-online-data.com":     false,
		"https://albion-online-data.com.example.org": false,
		"https://evilalbion-online-data.com":         false,
		"https://example.org/albion-online-data.com": false,
		"http://west.aodp.local:4000":                false,
		"://bad":                                     false,
	}
	for baseURL, want := range tests {
		if got := acceptsClientID(baseURL); got != want {
			t.Errorf("acceptsClientID(%q) = %v, want %v", baseURL, got, want)
		}
	}
}

func TestNewHTTPUploaderPow_SetsSendClientID(t *testing.T) {
	tests := map[string]bool{
		"https+pow://pow.west.albion-online-data.com": true,
		"https+pow://example.com":                     false,
	}
	for target, want := range tests {
		if got := newHTTPUploaderPow(target).(*httpUploaderPow).sendClientID; got != want {
			t.Errorf("newHTTPUploaderPow(%q).sendClientID = %v, want %v", target, got, want)
		}
	}
}

func TestSendToIngest_ClientID(t *testing.T) {
	const id = "11111111-1111-4111-8111-111111111111"

	tests := []struct {
		name         string
		sendClientID bool
		getClientID  func() string
		want         string // "" means client_id must not be sent at all
	}{
		{"allowed", true, func() string { return id }, id},
		{"no ID", true, func() string { return "" }, ""},
		{"other target", false, func() string {
			t.Error("the client ID was fetched for a target that must not receive it")
			return id
		}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := getClientID
			getClientID = tt.getClientID
			t.Cleanup(func() { getClientID = original })

			var getQuery, postPath, postBody string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet {
					getQuery = r.URL.RawQuery
					io.WriteString(w, `{"key":"k","wanted":"0"}`)
					return
				}
				body, _ := io.ReadAll(r.Body)
				postPath, postBody = r.URL.Path, string(body)
			}))
			defer server.Close()

			u := &httpUploaderPow{baseURL: server.URL, client: server.Client(), sendClientID: tt.sendClientID}
			u.sendToIngest([]byte("{}"), "topic", &albionState{}, "ident")

			if getQuery != "" {
				t.Errorf("GET /pow query = %q, want none", getQuery)
			}
			if postPath != "/pow/topic" {
				t.Fatalf("POST path = %q, want /pow/topic", postPath)
			}
			form, err := url.ParseQuery(postBody)
			if err != nil {
				t.Fatalf("parsing POST body: %v", err)
			}
			if form.Get("natsmsg") != "{}" || form.Get("identifier") != "ident" {
				t.Errorf("existing fields changed: %v", form)
			}
			if form.Get("client_id") != tt.want || form.Has("client_id") != (tt.want != "") {
				t.Errorf("client_id = %q, want %q", form["client_id"], tt.want)
			}
		})
	}
}
