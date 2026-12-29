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
func main() {
	require(len(os.Args) == 2)
	nc := config("nn.pem", "nn.key")
	dc := config("dn.pem", "dn.key")
	for _, mode := range []string{"status", "list", "range", "status_wrong_ca", "wrong_name_ca", "wrong_data_ca", "wrong_data_name", "scope", "downgrade", "bad_host", "token", "duplicate_json", "redirect", "truncate", "short"} {
		nn, ne, np := listen()
		dn, de, dp := listen()
		nh := "nn.fixture:" + np
		dh := "dn.fixture:" + dp
		nca := "nn.der"
		dca := "dn.der"
		if mode == "status_wrong_ca" || mode == "wrong_name_ca" {
			nca = "dn.der"
		}
		if mode == "wrong_data_ca" {
			dca = "nn.der"
		}
		if mode == "wrong_data_name" {
			dh = "wrong.fixture:" + dp
		}
		child := exec.Command(os.Args[1], mode, ne, nh, de, dh, nca, dca)
		if os.Getenv("CWANG") == "0" {
			child.Env = []string{"CWANG=0", "PATH="}
		}
		require(child.Start() == nil)
		if mode == "scope" {
			noConnection(nn, 350*time.Millisecond)
			noConnection(dn, 100*time.Millisecond)
			require(child.Wait() == nil)
			nn.Close()
			dn.Close()
			fmt.Println(mode, "PASS")
			continue
		}
		n, e := accept(nn, nc)
		if mode == "status_wrong_ca" || mode == "wrong_name_ca" {
			require(e != nil)
			n.Close()
			require(child.Wait() == nil)
			noConnection(dn, 100*time.Millisecond)
			nn.Close()
			dn.Close()
			fmt.Println(mode, "PASS")
			continue
		}
		require(e == nil)
		req, params := read(n, "nn.fixture", nh)
		if mode == "status" || mode == "list" {
			op := "GETFILESTATUS"
			target := path
			var obj any = map[string]any{"FileStatus": status("", 9007199254740993)}
			if mode == "list" {
				op = "LISTSTATUS"
				target = "/webhdfs/v1/%E4%BB%93%E5%BA%93"
				obj = map[string]any{"FileStatuses": map[string]any{"FileStatus": []any{status("first", 0), status("second", 1099511627776)}}}
			}
			require(req.URL.EscapedPath() == target && len(params) == 2 && params.Get("op") == op && params.Get("user.name") == "fixture")
			body, e := json.Marshal(obj)
			require(e == nil)
			reply(n, "200 OK", "application/json", body, -1)
			n.Close()
			require(child.Wait() == nil)
			noConnection(dn, 100*time.Millisecond)
			nn.Close()
			dn.Close()
			fmt.Println(mode, "PASS")
			continue
		}
		require(req.URL.EscapedPath() == path && len(params) == 5 && params.Get("op") == "OPEN" && params.Get("offset") == offset && params.Get("length") == length && params.Get("user.name") == "fixture" && params.Get("noredirect") == "true")
		scheme := "https"
		target := dh
		query := url.Values{"op": {"OPEN"}, "offset": {offset}, "length": {length}, "user.name": {"fixture"}, "namenoderpcaddress": {rpc}}
		if mode == "downgrade" {
			scheme = "http"
		}
		if mode == "bad_host" {
			target = "wrong.fixture:9870"
		}
		if mode == "token" {
			query.Set("delegation", "disallowed-fixture-token")
		}
		location := scheme + "://" + target + path + "?" + query.Encode()
		body, e := json.Marshal(map[string]string{"Location": location})
		require(e == nil)
		if mode == "duplicate_json" {
			v, _ := json.Marshal(location)
			body = []byte("{\"Location\":" + string(v) + ",\"Locati\\u006fn\":" + string(v) + "}")
		}
		if mode == "redirect" {
			_, e = n.Write([]byte("HTTP/1.1 307 Temporary Redirect\r\nLocation: " + location + "\r\nContent-Length: 0\r\n\r\n"))
			require(e == nil)
		}
		if mode != "redirect" {
			reply(n, "200 OK", "application/json", body, -1)
		}
		n.Close()
		if mode == "downgrade" || mode == "bad_host" || mode == "token" || mode == "duplicate_json" || mode == "redirect" {
			require(child.Wait() == nil)
			noConnection(dn, 150*time.Millisecond)
			nn.Close()
			dn.Close()
			fmt.Println(mode, "PASS")
			continue
		}
		d, e := accept(dn, dc)
		if mode == "wrong_data_ca" || mode == "wrong_data_name" {
			require(e != nil)
			d.Close()
			require(child.Wait() == nil)
			nn.Close()
			dn.Close()
			fmt.Println(mode, "PASS")
			continue
		}
		require(e == nil)
		req, params = read(d, "dn.fixture", dh)
		require(req.URL.EscapedPath() == path && len(params) == 5 && params.Get("op") == "OPEN" && params.Get("offset") == offset && params.Get("length") == length && params.Get("user.name") == "fixture" && params.Get("namenoderpcaddress") == rpc)
		data := []byte{0, 255, 128, 127}
		declared := -1
		if mode == "truncate" {
			data = data[:1]
			declared = 4
		}
		if mode == "short" {
			data = data[:2]
		}
		reply(d, "200 OK", "application/octet-stream", data, declared)
		d.Close()
		require(child.Wait() == nil)
		noConnection(nn, 100*time.Millisecond)
		noConnection(dn, 100*time.Millisecond)
		nn.Close()
		dn.Close()
		fmt.Println(mode, "PASS")
	}
}
