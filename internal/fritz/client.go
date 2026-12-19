package fritz

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/icholy/digest"
)

type Client struct {
	base     string
	http     *http.Client
	services map[string]service
}

func New(base, user, password string) (*Client, error) {
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("FRITZ_URL must be an HTTP or HTTPS origin")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	h := &http.Client{Timeout: 4 * time.Second, Transport: &digest.Transport{Username: user, Password: password, Transport: transport}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &Client{base: strings.TrimRight(base, "/"), http: h}, nil
}

type service struct {
	Type string `xml:"serviceType"`
	Path string `xml:"controlURL"`
}
type device struct {
	Services []service `xml:"serviceList>service"`
	Children []device  `xml:"deviceList>device"`
}

var ErrAuth = errors.New("check FRITZ!Box credentials and permissions")

func (c *Client) request(req *http.Request, out any) error {
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		return ErrAuth
	}
	if res.StatusCode != 200 {
		return errors.New(res.Status)
	}
	return xml.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(out)
}

func (c *Client) discover(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.base+"/tr64desc.xml", nil)
	if err != nil {
		return err
	}
	var root struct {
		Device device `xml:"device"`
	}
	if err = c.request(req, &root); err != nil {
		return err
	}
	services := map[string]service{}
	var visit func(device)
	visit = func(d device) {
		for _, s := range d.Services {
			parts := strings.Split(s.Type, ":")
			if len(parts) == 5 && parts[1] == "dslforum-org" && parts[2] == "service" && strings.HasPrefix(s.Path, "/") {
				services[parts[3]] = s
			}
		}
		for _, child := range d.Children {
			visit(child)
		}
	}
	visit(root.Device)
	if len(services) == 0 {
		return errors.New("no TR-064 services discovered")
	}
	c.services = services
	return nil
}

type reading struct {
	Model      string `xml:"NewModelName"`
	Firmware   string `xml:"NewSoftwareVersion"`
	Uptime     *int64 `xml:"NewUpTime"`
	Status     string `xml:"NewConnectionStatus"`
	WANSeconds *int64 `xml:"NewUptime"`
	IP         string `xml:"NewExternalIPAddress"`
	Hosts      *int64 `xml:"NewHostNumberOfEntries"`
	Received   *int64 `xml:"NewTotalBytesReceived"`
	Sent       *int64 `xml:"NewTotalBytesSent"`
	Fault      string `xml:"faultstring"`
}

func (c *Client) call(ctx context.Context, name, action string) (reading, error) {
	var envelope struct {
		Body struct {
			Result reading `xml:",any"`
		}
	}
	s, ok := c.services[name]
	if !ok {
		return reading{}, errors.New("service unavailable")
	}
	body := fmt.Sprintf(`<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/"><s:Body><u:%s xmlns:u="%s"/></s:Body></s:Envelope>`, action, s.Type)
	req, err := http.NewRequestWithContext(ctx, "POST", c.base+s.Path, strings.NewReader(body))
	if err != nil {
		return reading{}, err
	}
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SOAPAction", fmt.Sprintf("%q", s.Type+"#"+action))
	err = c.request(req, &envelope)
	r := envelope.Body.Result
	if r.Fault != "" {
		err = errors.New(r.Fault)
	}
	if err == nil {
		for _, n := range []*int64{r.Uptime, r.WANSeconds, r.Hosts, r.Received, r.Sent} {
			if n != nil && *n < 0 {
				return reading{}, fmt.Errorf("%s: negative router measurement", action)
			}
		}
	}
	return r, err
}
