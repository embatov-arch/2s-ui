package core

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/sagernet/quic-go/http3"
	M "github.com/sagernet/sing/common/metadata"
	"golang.org/x/net/http2"
)

func TestNaiveHotUsersLive(t *testing.T) {
	target := echoServer(t)
	certPath, keyPath := writeTestCert(t)

	for _, network := range []string{"tcp", "udp"} {
		t.Run(network, func(t *testing.T) {
			var port int
			var inbound map[string]any

			server := startTestCore(t, func() map[string]any {
				port = freeTCPPort(t)
				if network == "udp" {
					port = freeUDPPort(t)
				}

				inbound = map[string]any{
					"type":        "naive",
					"tag":         "naive-hot",
					"listen":      "127.0.0.1",
					"listen_port": port,
					"network":     network,
					"users": []map[string]string{
						{"username": "stable", "password": "keep"},
						{"username": "removed", "password": "old"},
					},
				}

				if network == "udp" {
					inbound["tls"] = map[string]any{
						"enabled":          true,
						"certificate_path": certPath,
						"key_path":         keyPath,
					}
				}

				return map[string]any{
					"log":      map[string]any{"disabled": true},
					"inbounds": []any{inbound},
					"outbounds": []any{
						map[string]any{
							"type": "direct",
							"tag":  "direct",
						},
					},
				}
			})

			box := server.GetInstance()
			original, found := box.Inbound().Get("naive-hot")
			if !found {
				t.Fatal("inbound not found")
			}

			address := M.ParseSocksaddrHostPort(
				"127.0.0.1", uint16(port),
			)

			var transport http.RoundTripper
			scheme := "http"

			if network == "tcp" {
				tr := &http2.Transport{
					AllowHTTP: true,
					DialTLSContext: func(
						ctx context.Context,
						network, addr string,
						_ *tls.Config,
					) (net.Conn, error) {
						var d net.Dialer
						return d.DialContext(ctx, network, addr)
					},
				}
				transport = tr
				t.Cleanup(tr.CloseIdleConnections)
			} else {
				scheme = "https"
				tr := &http3.Transport{
					TLSClientConfig: &tls.Config{
						InsecureSkipVerify: true,
						NextProtos:         []string{http3.NextProtoH3},
					},
				}
				transport = tr
				t.Cleanup(func() { _ = tr.Close() })
			}

			connect := func(
				username, password string,
				wantStatus int,
			) io.ReadWriter {
				t.Helper()

				ctx, cancel := context.WithTimeout(
					context.Background(), 20*time.Second,
				)
				t.Cleanup(cancel)

				body, writer := io.Pipe()
				t.Cleanup(func() { _ = writer.Close() })

				req, err := http.NewRequestWithContext(
					ctx,
					http.MethodConnect,
					scheme+"://"+address.String(),
					body,
				)
				if err != nil {
					t.Fatal(err)
				}

				req.Host = target.String()
				req.Header.Set("-connect-authority", target.String())
				naiveHeaders(req.Header)
				req.SetBasicAuth(username, password)
				req.Header.Set(
					"Proxy-Authorization",
					req.Header.Get("Authorization"),
				)
				req.Header.Del("Authorization")

				resp, err := transport.RoundTrip(req)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = resp.Body.Close() })

				if resp.StatusCode != wantStatus {
					t.Fatalf(
						"%s: status %d, want %d",
						username,
						resp.StatusCode,
						wantStatus,
					)
				}

				return struct {
					io.Reader
					io.Writer
				}{resp.Body, writer}
			}

			stable := connect("stable", "keep", http.StatusOK)
			removed := connect("removed", "old", http.StatusOK)

			naivePing(t, stable)
			naivePing(t, removed)

			update := func(users []map[string]string) {
				t.Helper()

				inbound["users"] = users

				raw, err := json.Marshal(inbound)
				if err != nil {
					t.Fatal(err)
				}

				handled, err := server.UpdateInboundUsers(raw)
				if err != nil || !handled {
					t.Fatalf(
						"hot update: handled=%v error=%v",
						handled, err,
					)
				}

				current, found := box.Inbound().Get("naive-hot")
				if !found || current != original {
					t.Fatal("inbound was recreated")
				}

				if server.GetInstance() != box {
					t.Fatal("core was recreated")
				}
			}

			update([]map[string]string{
				{"username": "stable", "password": "keep"},
				{"username": "added", "password": "new"},
			})

			// Revocation must close the tunnel without help from ConnTracker.
			naivePing(t, stable)

			done := make(chan error, 1)
			go func() {
				var b [1]byte
				_, err := removed.Read(b[:])
				done <- err
			}()

			select {
			case err := <-done:
				if err == nil {
					t.Fatal("removed tunnel still readable")
				}
			case <-time.After(5 * time.Second):
				t.Fatal("removed tunnel was not closed")
			}

			connect(
				"removed", "old",
				http.StatusProxyAuthRequired,
			)

			added := connect(
				"added", "new", http.StatusOK,
			)
			naivePing(t, added)

			update([]map[string]string{
				{"username": "stable", "password": "rotated"},
				{"username": "added", "password": "new"},
			})

			connect(
				"stable", "keep",
				http.StatusProxyAuthRequired,
			)

			rotated := connect(
				"stable", "rotated", http.StatusOK,
			)
			naivePing(t, rotated)

			// An unrelated user's tunnel must remain alive.
			naivePing(t, added)

			update([]map[string]string{})

			connect(
				"stable", "rotated",
				http.StatusProxyAuthRequired,
			)

			t.Log("listener preserved; user updates verified")
		})
	}
}
