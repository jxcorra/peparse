package worker

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"sync"
	"syscall"
	"time"

	"golang.org/x/net/html"

	common "github.com/jxcorra/peparse/internal/common"
	parse "github.com/jxcorra/peparse/internal/parse"
)

const maxBodyBytes = 10 << 20

const maxRedirects = 5

// client refuses internal addresses at dial time, so the check also covers
// redirects and DNS answers.
var client = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		DialContext: (&net.Dialer{Timeout: 10 * time.Second, Control: refuseInternal}).DialContext,
	},
	CheckRedirect: func(_ *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return errors.New("too many redirects")
		}
		return nil
	},
}

func refuseInternal(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return fmt.Errorf("refusing to connect to internal address %s", host)
	}
	for _, network := range nonPublicNetworks {
		if network.Contains(ip) {
			return fmt.Errorf("refusing to connect to internal address %s", host)
		}
	}
	return nil
}

// nonPublicNetworks are ranges net.IP does not classify: "this network",
// carrier-grade NAT, benchmarking and NAT64.
var nonPublicNetworks = parseNetworks("0.0.0.0/8", "100.64.0.0/10", "198.18.0.0/15", "64:ff9b::/96")

func parseNetworks(cidrs ...string) []*net.IPNet {
	networks := make([]*net.IPNet, 0, len(cidrs))
	for _, cidr := range cidrs {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			panic(err)
		}
		networks = append(networks, network)
	}
	return networks
}

// hostOf returns only the host of a configured url, so that credentials or
// tokens embedded in it never reach the diagnostics.
func hostOf(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "invalid url"
	}
	return parsed.Host
}

func RunPeriodicTask(parameters common.Parameters) {
	for i := 0; i < parameters.NumOfWorkers; i++ {
		parameters.Wg.Add(1)
		go worker(parameters.Tasks, parameters.Output, parameters.Wg, parameters.Communication)
	}

	parameters.Wg.Add(1)
	go printer(parameters.Output, parameters.Wg, parameters.Communication)

	ticker := time.NewTicker(time.Millisecond * time.Duration(parameters.Period))

	for {
		select {
		case <-ticker.C:
			for _, resource := range parameters.Resources.Resources {
				parameters.Tasks <- resource
			}
		case <-parameters.Communication.Done:
			for i := 0; i < parameters.NumOfWorkers; i++ {
				parameters.Communication.WorkerDone <- true
			}
			parameters.Communication.PrinterDone <- true
			return
		}

	}
}

func worker(resources chan common.ResourceConfig, output chan common.Parsed, wg *sync.WaitGroup, communication *common.Communication) {
	defer wg.Done()
	for {
		select {
		case resource, more := <-resources:
			if !more {
				return
			}
			response, err := client.Get(resource.Url)
			if err != nil {
				var urlErr *url.Error
				if errors.As(err, &urlErr) {
					err = urlErr.Err
				}
				fmt.Fprintf(os.Stderr, "cannot get %s: %s\n", hostOf(resource.Url), err.Error())
				continue
			}
			if response.StatusCode < 200 || response.StatusCode > 299 {
				_ = response.Body.Close()
				fmt.Fprintf(os.Stderr, "%s: status %d\n", hostOf(resource.Url), response.StatusCode)
				continue
			}

			body := io.LimitReader(response.Body, maxBodyBytes+1).(*io.LimitedReader)
			data, err := parse.ParsePage(html.NewTokenizer(body), &resource.Search)
			_ = response.Body.Close()

			if err != nil {
				fmt.Fprintf(os.Stderr, "%s: %s\n", hostOf(resource.Url), err.Error())
				continue
			}
			if body.N == 0 {
				fmt.Fprintf(os.Stderr, "%s: page is larger than %d bytes\n", hostOf(resource.Url), maxBodyBytes)
				continue
			}

			output <- data
		case workerDone := <-communication.WorkerDone:
			if workerDone {
				return
			}
		}
	}
}

func printer(output chan common.Parsed, wg *sync.WaitGroup, communication *common.Communication) {
	defer wg.Done()
	for {
		select {
		case message, more := <-output:
			if !more {
				return
			}
			serialized, err := parse.Serialize(&message)
			if err != nil {
				fmt.Fprintln(os.Stderr, err.Error())
				continue
			}
			fmt.Println(serialized)
		case printerDone := <-communication.PrinterDone:
			if printerDone {
				return
			}
		}

	}
}
