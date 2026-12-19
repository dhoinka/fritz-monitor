package fritz

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPoll(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/tr64desc.xml" {
			fmt.Fprint(w, "<root><device><deviceList><device><serviceList>")
			for _, name := range []string{"DeviceInfo", "WANIPConnection", "Hosts", "WANCommonInterfaceConfig"} {
				fmt.Fprintf(w, "<service><serviceType>urn:dslforum-org:service:%s:1</serviceType><controlURL>/control</controlURL></service>", name)
			}
			fmt.Fprint(w, "</serviceList></device></deviceList></device></root>")
			return
		}
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Digest ") {
			w.Header().Set("WWW-Authenticate", `Digest realm="box", nonce="abcdef", qop="auth"`)
			w.WriteHeader(401)
			return
		}
		_, action, _ := strings.Cut(strings.Trim(r.Header.Get("SOAPAction"), `"`), "#")
		fields := map[string]string{
			"GetInfo":                "<NewUpTime>123</NewUpTime><NewModelName>7590</NewModelName>",
			"GetStatusInfo":          "<NewConnectionStatus>Connected</NewConnectionStatus><NewUptime>45</NewUptime>",
			"GetExternalIPAddress":   "<NewExternalIPAddress>192.0.2.1</NewExternalIPAddress>",
			"GetHostNumberOfEntries": "<NewHostNumberOfEntries>3</NewHostNumberOfEntries>",
			"GetTotalBytesReceived":  "<NewTotalBytesReceived>900</NewTotalBytesReceived>",
			"GetTotalBytesSent":      "<NewTotalBytesSent>100</NewTotalBytesSent>",
		}
		fmt.Fprintf(w, `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><%sResponse>%s</%sResponse></s:Body></s:Envelope>`, action, fields[action], action)
	}))
	defer server.Close()
	c, err := New(server.URL, "user", "pass")
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.Poll(t.Context(), Status{})
	if err != nil || len(s.Warnings) > 0 || s.Model != "7590" || *s.Uptime != 123 || s.WANSeconds == nil || *s.WANSeconds != 45 || s.IP != "192.0.2.1" || *s.Hosts != 3 || *s.Received != 900 || *s.Sent != 100 || s.Download != nil {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestCounterWrapAndReset(t *testing.T) {
	old, current := int64(1<<32-500000), int64(500000)
	if got := rate(&old, &current, 2); got == nil || *got != 4 {
		t.Fatal(got)
	}
	old = 600000
	if rate(&old, &current, 2) != nil {
		t.Fatal("counter reset produced traffic")
	}
}

func TestNegativeCounter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "<Envelope><Body><GetTotalBytesSentResponse><NewTotalBytesSent>-1</NewTotalBytesSent></GetTotalBytesSentResponse></Body></Envelope>")
	}))
	defer server.Close()
	c, err := New(server.URL, "user", "pass")
	if err != nil {
		t.Fatal(err)
	}
	c.services = map[string]service{"WAN": {Type: "WAN", Path: "/control"}}
	if _, err := c.call(t.Context(), "WAN", "GetTotalBytesSent"); err == nil {
		t.Fatal("accepted negative counter")
	}
}
