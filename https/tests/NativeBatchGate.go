// Independent local two-node TLS1.3 WebHDFS peer; no production auth.
package main

import (
	"bufio"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"time"
)

const path = "/webhdfs/v1/%E4%BB%93%E5%BA%93/large"
const rpc = "nn-fixture:8020"
const offset = "1099511627772"
const length = "4"

func require(ok bool) {
	if !ok {
		panic("synthetic HDFS peer contract failed")
	}
}
func config(cert, key string) *tls.Config {
	pair, e := tls.LoadX509KeyPair(cert, key)
	require(e == nil)
	return &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{"http/1.1"}}
}
func listen() (*net.TCPListener, string, string) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	require(e == nil)
	tcp := l.(*net.TCPListener)
	endpoint := l.Addr().String()
	_, port, e := net.SplitHostPort(endpoint)
	require(e == nil)
	return tcp, endpoint, port
}
func noConnection(listener *net.TCPListener, ms time.Duration) {
	listener.SetDeadline(time.Now().Add(ms))
	socket, e := listener.Accept()
	if e == nil {
		socket.Close()
		panic("unexpected node dial or retry")
	}
}
func accept(listener *net.TCPListener, cfg *tls.Config) (*tls.Conn, error) {
	listener.SetDeadline(time.Now().Add(2 * time.Second))
	socket, e := listener.Accept()
	require(e == nil)
	socket.SetDeadline(time.Now().Add(2 * time.Second))
	peer := tls.Server(socket, cfg)
	e = peer.Handshake()
	return peer, e
}
func read(peer *tls.Conn, expectedName, expectedHost string) (*http.Request, url.Values) {
	state := peer.ConnectionState()
	require(state.Version == tls.VersionTLS13 && state.ServerName == expectedName && state.NegotiatedProtocol == "http/1.1")
	req, e := http.ReadRequest(bufio.NewReader(peer))
	require(e == nil)
	defer req.Body.Close()
	require(req.Method == "GET" && req.Host == expectedHost && req.ContentLength <= 0 && req.Header.Get("Authorization") == "" && req.Header.Get("Cookie") == "")
	values, e := url.ParseQuery(req.URL.RawQuery)
	require(e == nil)
	for _, v := range values {
		require(len(v) == 1)
	}
	return req, values
}
func status(suffix string, n int64) map[string]any {
	return map[string]any{"pathSuffix": suffix, "type": "FILE", "length": n, "modificationTime": 1320173277227, "accessTime": 0, "blockSize": 134217728, "replication": 3, "permission": "644", "owner": "fixture", "group": "users", "fileId": int64(9007199254740993)}
}
func reply(peer *tls.Conn, status, media string, body []byte, declared int) {
	if declared < 0 {
		declared = len(body)
	}
	wire := fmt.Sprintf("HTTP/1.1 %s\r\nContent-Type: %s\r\nContent-Length: %d\r\n\r\n", status, media, declared)
	_, e := peer.Write(append([]byte(wire), body...))
	require(e == nil)
}
func batch(rows []any, remaining int64) []byte {
	data, e := json.Marshal(map[string]any{"DirectoryListing": map[string]any{"partialListing": map[string]any{"FileStatuses": map[string]any{"FileStatus": rows}}, "remainingEntries": remaining}})
	require(e == nil)
	return data
}
func main() {
	require(len(os.Args) == 2)
	nc := config("nn.pem", "nn.key")
	for _, mode := range []string{"complete", "bad_order", "empty_more", "remaining_overflow", "duplicate_json", "redirect", "truncate", "wrong_ca", "wrong_name", "scope"} {
		nn, endpoint, port := listen()
		name := "nn.fixture"
		if mode == "wrong_name" {
			name = "wrong.fixture"
		}
		host := name + ":" + port
		ca := "nn.der"
		if mode == "wrong_ca" {
			ca = "dn.der"
		}
		child := exec.Command(os.Args[1], mode, endpoint, ca)
		if os.Getenv("CWANG") == "0" {
			child.Env = []string{"CWANG=0", "PATH="}
		}
		require(child.Start() == nil)
		if mode == "scope" {
			noConnection(nn, 350*time.Millisecond)
			require(child.Wait() == nil)
			nn.Close()
			fmt.Println(mode, "PASS")
			continue
		}
		count := 1
		if mode == "complete" {
			count = 2
		}
		for index := 0; index < count; index++ {
			n, e := accept(nn, nc)
			if mode == "wrong_ca" || mode == "wrong_name" {
				require(e != nil)
				n.Close()
				continue
			}
			require(e == nil)
			req, params := read(n, "nn.fixture", host)
			require(req.URL.EscapedPath() == "/webhdfs/v1/%E4%BB%93%E5%BA%93" && params.Get("op") == "LISTSTATUS_BATCH" && params.Get("user.name") == "fixture")
			if index == 0 {
				require(len(params) == 2 && req.URL.RawQuery == "op=LISTSTATUS_BATCH&user.name=fixture")
			} else {
				require(len(params) == 3 && params.Get("startAfter") == "空+%&" && req.URL.RawQuery == "op=LISTSTATUS_BATCH&user.name=fixture&startAfter=%E7%A9%BA%2B%25%26")
			}
			data := batch([]any{status("alpha", 0), status("空+%&", 9007199254740993)}, 1)
			if index == 1 {
				data = batch([]any{status("龙", 7)}, 0)
			}
			if mode == "bad_order" {
				data = batch([]any{status("z", 0), status("a", 0)}, 1)
			}
			if mode == "empty_more" {
				data = batch([]any{}, 1)
			}
			if mode == "remaining_overflow" {
				data = batch([]any{status("a", 0)}, 2147483648)
			}
			if mode == "duplicate_json" {
				data = []byte(`{"DirectoryListing":{"partialListing":{"FileStatuses":{"FileStatus":[]}},"remainingEntries":0,"remainingEntrie\u0073":1}}`)
			}
			if mode == "redirect" {
				_, e = n.Write([]byte("HTTP/1.1 307 Temporary Redirect\r\nLocation: https://" + host + "/forbidden\r\nContent-Length: 0\r\n\r\n"))
				require(e == nil)
			} else if mode == "truncate" {
				reply(n, "200 OK", "application/json", data[:10], len(data))
			} else {
				reply(n, "200 OK", "application/json", data, -1)
			}
			n.Close()
		}
		require(child.Wait() == nil)
		noConnection(nn, 200*time.Millisecond)
		nn.Close()
		fmt.Println(mode, "PASS")
	}
}
