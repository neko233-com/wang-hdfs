// Independent local two-node TLS1.3 WebHDFS peer; no production auth.
package main

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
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
func read(peer *tls.Conn, expectedName, expectedHost string, expectedBody []byte) (*http.Request, url.Values) {
	state := peer.ConnectionState()
	require(state.Version == tls.VersionTLS13 && state.ServerName == expectedName && state.NegotiatedProtocol == "http/1.1")
	req, e := http.ReadRequest(bufio.NewReader(peer))
	require(e == nil)
	defer req.Body.Close()
	require(req.Method == "PUT" && req.Host == expectedHost && req.URL.Path == "/webhdfs/v1/data/file" && req.ContentLength == int64(len(expectedBody)) && req.Header.Get("Authorization") == "" && req.Header.Get("Cookie") == "" && req.Header.Get("Expect") == "")
	payload, e := io.ReadAll(io.LimitReader(req.Body, 5))
	require(e == nil && bytes.Equal(payload, expectedBody))
	values, e := url.ParseQuery(req.URL.RawQuery)
	require(e == nil)
	for _, v := range values {
		require(len(v) == 1)
	}
	require(values.Get("op") == "CREATE" && values.Get("user.name") == "fixture" && values.Get("permission") == "600" && values.Get("overwrite") == "false" && values.Get("createparent") == "false" && values.Get("createflag") == "CREATE" && len(values) == 7)
	return req, values
}
func main() {
	require(len(os.Args) == 2)
	nc := config("nn.pem", "nn.key")
	dc := config("dn.pem", "dn.key")
	for _, mode := range []string{"valid", "final_only", "wrong_final", "duplicate_final", "body_final", "exists", "truncate", "wrong_host", "wrong_path", "overwrite", "token", "wrong_nn_ca", "wrong_dn_ca", "wrong_dn_name", "scope"} {
		nn, ne, np := listen()
		dn, de, dp := listen()
		dh := "dn.fixture:" + dp
		if mode == "wrong_dn_name" {
			dh = "wrong.fixture:" + dp
		}
		child := exec.Command(os.Args[1], mode, ne, de)
		if os.Getenv("CWANG") == "0" {
			child.Env = []string{"CWANG=0", "PATH="}
		}
		child.Stdout = os.Stdout
		child.Stderr = os.Stderr
		require(child.Start() == nil)
		if mode == "scope" {
			noConnection(nn, 150*time.Millisecond)
			noConnection(dn, 150*time.Millisecond)
		} else {
			n, e := accept(nn, nc)
			if mode == "wrong_nn_ca" {
				require(e != nil)
				n.Close()
				noConnection(dn, 150*time.Millisecond)
			} else {
				require(e == nil)
				_, q := read(n, "nn.fixture", "nn.fixture:"+np, nil)
				require(q.Get("noredirect") == "true")
				q.Del("noredirect")
				q.Set("namenoderpcaddress", "nn:8020")
				loc := "https://" + dh + "/webhdfs/v1/data/file?" + q.Encode()
				switch mode {
				case "wrong_host":
					loc = strings.Replace(loc, dh, "other.fixture:"+dp, 1)
				case "wrong_path":
					loc = strings.Replace(loc, "/data/file", "/other", 1)
				case "overwrite":
					loc = strings.Replace(loc, "overwrite=false", "overwrite=true", 1)
				case "token":
					loc += "&delegation=synthetic"
				}
				body, e := json.Marshal(map[string]string{"Location": loc})
				require(e == nil)
				_, e = n.Write(append([]byte(fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n", len(body))), body...))
				require(e == nil)
				n.Close()
				if mode == "wrong_host" || mode == "wrong_path" || mode == "overwrite" || mode == "token" {
					noConnection(dn, 150*time.Millisecond)
				} else {
					d, e := accept(dn, dc)
					if mode == "wrong_dn_ca" || mode == "wrong_dn_name" {
						require(e != nil)
						d.Close()
					} else {
						require(e == nil)
						_, q = read(d, "dn.fixture", dh, []byte{0, 255, 128, 127})
						require(q.Get("namenoderpcaddress") == "nn:8020")
						if mode != "final_only" {
							_, e = d.Write([]byte("HTTP/1.1 100 Continue\r\n\r\n"))
							require(e == nil)
						}
						final := "HTTP/1.1 201 Created\r\nLocation: hdfs://nn:8020/data/file\r\n"
						switch mode {
						case "wrong_final":
							final = "HTTP/1.1 201 Created\r\nLocation: hdfs://nn:8020/other\r\n"
						case "duplicate_final":
							final += "location: hdfs://nn:8020/other\r\n"
						case "exists":
							final = "HTTP/1.1 403 Forbidden\r\n"
						case "truncate":
							final = ""
						}
						if final != "" {
							if mode == "body_final" {
								final += "Content-Length: 1\r\n\r\nx"
							} else {
								final += "Content-Length: 0\r\n\r\n"
							}
							_, e = d.Write([]byte(final))
							require(e == nil)
						}
						d.Close()
					}
				}
			}
		}
		require(child.Wait() == nil)
		noConnection(nn, 100*time.Millisecond)
		noConnection(dn, 100*time.Millisecond)
		nn.Close()
		dn.Close()
	}
	fmt.Println("Verified WebHDFS CREATE 15 modes; no replay")
}
