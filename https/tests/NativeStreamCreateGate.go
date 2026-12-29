// Independent local two-node TLS1.3 WebHDFS peer; no production auth.
package main

import (
	"bufio"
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
func request(peer *tls.Conn, expectedName, expectedHost string, length int64) (*http.Request, url.Values) {
	state := peer.ConnectionState()
	require(state.Version == tls.VersionTLS13 && state.ServerName == expectedName && state.NegotiatedProtocol == "http/1.1")
	req, e := http.ReadRequest(bufio.NewReader(peer))
	require(e == nil)
	require(req.Method == "PUT" && req.Host == expectedHost && req.URL.Path == "/webhdfs/v1/data/file" && req.ContentLength == length && req.Header.Get("Authorization") == "" && req.Header.Get("Cookie") == "" && req.Header.Get("Expect") == "")
	values, e := url.ParseQuery(req.URL.RawQuery)
	require(e == nil)
	for _, v := range values {
		require(len(v) == 1)
	}
	require(values.Get("op") == "CREATE" && values.Get("user.name") == "fixture" && values.Get("permission") == "600" && values.Get("overwrite") == "false" && values.Get("createparent") == "false" && values.Get("createflag") == "CREATE" && len(values) == 7)
	return req, values
}
func makeSource() {
	f, e := os.OpenFile("source.bin", os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	require(e == nil)
	require(f.Truncate(1048577) == nil)
	_, e = f.WriteAt([]byte{255}, 1048576)
	require(e == nil)
	require(f.Close() == nil)
}
func checkSource(req *http.Request) {
	buf := make([]byte, 16384)
	var received int64
	for {
		n, e := req.Body.Read(buf)
		for _, b := range buf[:n] {
			if received == 1048576 {
				require(b == 255)
			} else {
				require(b == 0)
			}
			received++
		}
		if e == io.EOF {
			break
		}
		require(e == nil)
	}
	require(received == 1048577)
}
func main() {
	require(len(os.Args) == 2)
	nc := config("/bench/nn.pem", "/bench/nn.key")
	dc := config("/bench/dn.pem", "/bench/dn.key")
	for _, mode := range []string{"valid", "final_only", "wrong_final", "exists", "truncate", "wrong_host", "overwrite", "token", "wrong_nn_ca", "wrong_dn_ca", "scope", "size_mismatch", "missing", "source_before_data", "source_after_head"} {
		makeSource()
		nn, ne, np := listen()
		dn, de, dp := listen()
		dh := "dn.fixture:" + dp
		child := exec.Command(os.Args[1], mode, ne, de)
		if os.Getenv("CWANG") == "0" {
			child.Env = []string{"CWANG=0", "PATH="}
		}
		child.Stdout = os.Stdout
		child.Stderr = os.Stderr
		require(child.Start() == nil)
		if mode == "scope" || mode == "size_mismatch" || mode == "missing" {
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
				req, q := request(n, "nn.fixture", "nn.fixture:"+np, 0)
				require(q.Get("noredirect") == "true")
				req.Body.Close()
				q.Del("noredirect")
				q.Set("namenoderpcaddress", "nn:8020")
				loc := "https://" + dh + "/webhdfs/v1/data/file?" + q.Encode()
				switch mode {
				case "wrong_host":
					loc = strings.Replace(loc, dh, "other.fixture:"+dp, 1)
				case "overwrite":
					loc = strings.Replace(loc, "overwrite=false", "overwrite=true", 1)
				case "token":
					loc += "&delegation=synthetic"
				case "source_before_data":
					require(os.Truncate("source.bin", 2) == nil)
				}
				body, e := json.Marshal(map[string]string{"Location": loc})
				require(e == nil)
				_, e = n.Write(append([]byte(fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n", len(body))), body...))
				require(e == nil)
				n.Close()
				if mode == "wrong_host" || mode == "overwrite" || mode == "token" || mode == "source_before_data" {
					noConnection(dn, 150*time.Millisecond)
				} else {
					// Source mutation during TLS handshake, after caller admitted source size
					// and chose the DataNode but before sending any application bytes.
					if mode == "source_after_head" {
						dn.SetDeadline(time.Now().Add(2 * time.Second))
						raw, e := dn.Accept()
						require(e == nil)
						require(os.Truncate("source.bin", 2) == nil)
						raw.SetDeadline(time.Now().Add(2 * time.Second))
						secure := tls.Server(raw, dc)
						require(secure.Handshake() == nil)
						req, q := request(secure, "dn.fixture", dh, 1048577)
						require(q.Get("namenoderpcaddress") == "nn:8020")
						payload, e := io.ReadAll(io.LimitReader(req.Body, 5))
						require(e != nil && len(payload) == 0)
						raw.Close()
					} else {
						d, e := accept(dn, dc)
						if mode == "wrong_dn_ca" {
							require(e != nil)
							d.Close()
						} else {
							require(e == nil)
							req, q = request(d, "dn.fixture", dh, 1048577)
							require(q.Get("namenoderpcaddress") == "nn:8020")
							if mode != "final_only" {
								_, e = d.Write([]byte("HTTP/1.1 100 Continue\r\n\r\n"))
								require(e == nil)
							}
							checkSource(req)
							req.Body.Close()
							final := "HTTP/1.1 201 Created\r\nLocation: hdfs://nn:8020/data/file\r\n"
							switch mode {
							case "wrong_final":
								final = "HTTP/1.1 201 Created\r\nLocation: hdfs://nn:8020/other\r\n"
							case "exists":
								final = "HTTP/1.1 403 Forbidden\r\n"
							case "truncate":
								final = ""
							}
							if final != "" {
								final += "Content-Length: 0\r\n\r\n"
								_, e = d.Write([]byte(final))
								require(e == nil)
							}
							d.Close()
						}
					}
				}
			}
		}
		require(child.Wait() == nil)
		noConnection(nn, 80*time.Millisecond)
		noConnection(dn, 80*time.Millisecond)
		nn.Close()
		dn.Close()
		require(os.Remove("source.bin") == nil)
	}
	fmt.Println("Verified held-source WebHDFS CREATE 15 modes; no replay, source scratch removed")
}
