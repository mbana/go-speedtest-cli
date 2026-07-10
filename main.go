package main

import (
	"bytes"
	"crypto/md5"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path"
	"runtime"
	"strconv"
	"time"

	"github.com/mbana/go-speedtest-cli/types/ipinfo"
	"github.com/mbana/go-speedtest-cli/types/speedtest"
	"github.com/mbana/go-speedtest-cli/types/upload"
)

const (
	URLIPInfo        = `https://ipinfo.io/json`
	URLUploadResult  = `https://www.speedtest.net/api/results.php`
	URLResultsPrefix = `https://www.speedtest.net/api/result/c` // Example: 'https://www.speedtest.net/api/result/c/9a35d671-7781-4664-8686-bf82bbf1273d'
)

var (
	headers = map[string]string{
		"Content-Type":       "application/json;charset=UTF-8",
		"dnt":                "1",
		"origin":             "https://www.speedtest.net",
		"pragma":             "no-cache",
		"priority":           "u=1, i",
		"referer":            "https://www.speedtest.net/run",
		"cache-control":      "no-cache",
		"sec-ch-ua":          `"Google Chrome";v="149", "Chromium";v="149", "Not)A;Brand";v="24"`,
		"sec-ch-ua-mobile":   "?0",
		"sec-ch-ua-platform": `"Windows"`,
		"sec-fetch-dest":     "empty",
		"sec-fetch-mode":     "cors",
		"sec-fetch-site":     "same-origin",
		"user-agent":         "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36",
		"accept-language":    "en-GB,en-US;q=0.9,en;q=0.8",
		"accept":             "application/json, text/plain, */*",
		// "accept-encoding":    "gzip, deflate, br, zstd", // do not add this, the upload request will fail.

	}
)

// GetIPInformation - retrieves the IP information from ipinfo.io and returns it as a Response struct.
// Mainly used to get the latitude and longitude of the client, which is required for uploading results to speedtest.net.
func GetIPInformation() *ipinfo.Response {
	request, err := http.NewRequest(http.MethodGet, URLIPInfo, nil)
	if err != nil {
		fmt.Printf("Failed to create request, err=%v\n", err)
		return nil
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		fmt.Printf("http.DefaultClient.Do failed, err=%v\n", err)
		return nil
	}

	if response.Body == nil {
		fmt.Printf("Client failed to provide a non-nil Body\n")
		return nil
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			fmt.Printf("error from Close on Response.Body, err=%v\n", err)
		}
	}()

	ipInfoResponse := &ipinfo.Response{}
	if err := json.NewDecoder(response.Body).Decode(ipInfoResponse); err != nil {
		fmt.Printf("Failed to decode JSON response, err=%v\n", err)
		return nil
	}
	return ipInfoResponse
}

func RunSpeedtest(ipInfo *ipinfo.Response) *speedtest.Output {
	arch := runtime.GOARCH
	switch arch {
	case "amd64":
		arch = "x86_64"
	case "arm64":
		arch = "aarch64"
	default:
		fmt.Printf("Unsupported architecture: %s\n", arch)
		os.Exit(1)
	}
	command := fmt.Sprintf("./binaries/%s/speedtest", arch)

	data := make(chan []byte)
	go func() {
		// output, err := exec.Command(command, "--accept-license", "--accept-gdpr", "--format=json-pretty").CombinedOutput()
		output, err := exec.Command(command, "--format=json-pretty").CombinedOutput()
		if err != nil {
			fmt.Printf("\n%v\n", string(output))
			log.Fatalf("Failed to run speedtest, err=%v\n", err)
		}
		fmt.Printf("\n")
		data <- output
	}()

	fmt.Printf("Waiting for speedtest to complete ")

	for {
		select {
		case outputBytes := <-data:
			output := &speedtest.Output{}
			if err := json.Unmarshal(outputBytes, output); err != nil {
				fmt.Printf("Failed to capture speedtest output, err=%v\n", err)
			}
			fmt.Printf("%q -> %s\n", command, string(outputBytes))
			return output
		default:
			fmt.Printf(".")
			time.Sleep(1 * time.Second)
		}
	}
}

func UploadResults(ipInfo *ipinfo.Response, output *speedtest.Output, cookies string, username string, password string) *upload.Response {
	ping := strconv.FormatFloat(output.Ping.Latency, 'f', 0, 64)
	uploadSpeed := output.Upload.Bandwidth / 100
	downloadSpeed := output.Download.Bandwidth / 100
	data := fmt.Sprintf("%s-%d-%d-297aae72", ping, uploadSpeed, downloadSpeed)
	hash := fmt.Sprintf("%x", md5.Sum([]byte(data)))

	result := &upload.Request{}

	result.Hash = hash
	result.Serverid = output.Server.Id
	result.IspName = output.Isp
	result.Download = downloadSpeed
	result.Upload = uploadSpeed
	pingInt, err := strconv.Atoi(ping)
	if err != nil {
		log.Fatalf("Failed to convert ping to integer, err=%v\n", err)
	}
	result.Ping = float64(pingInt)
	result.Jitter = output.Ping.Jitter
	result.Clientip = output.Interface.ExternalIp
	result.Location.Latitude = ipInfo.Latitude()
	result.Location.Longitude = ipInfo.Longitude()

	body := bytes.NewBuffer(nil)

	if err := json.NewEncoder(body).Encode(result); err != nil {
		fmt.Printf("Failed to encode as JSON, err=%v\n", err)
	}
	if data, err := json.MarshalIndent(result, "", "    "); err == nil {
		fmt.Printf("%q -> %s\n", URLUploadResult, string(data))
	}

	request, err := http.NewRequest(http.MethodPost, URLUploadResult, body)
	if err != nil {
		fmt.Printf("Failed to create request, err=%v\n", err)
	}

	for key, value := range headers {
		request.Header.Set(key, value)
	}

	if len(username) > 0 && len(password) > 0 {
		request.SetBasicAuth(username, password)
	}

	if len(cookies) > 0 {
		if cookie, err := http.ParseSetCookie(cookies); err != nil {
			fmt.Printf("http.ParseSetCookie failed, err=%v\n", err)
		} else {
			request.AddCookie(cookie)
		}

		cookies, err := http.ParseCookie(cookies)
		if err != nil {
			fmt.Printf("http.ParseCookie failed, err=%v\n", err)
		}

		for _, cookie := range cookies {
			request.AddCookie(cookie)
		}
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		fmt.Printf("http.DefaultClient.Do failed, err=%v\n", err)
	}

	if response.Body == nil {
		fmt.Printf("Client failed to provide a non-nil Body\n")
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			fmt.Printf("error from Close on Response.Body, err=%v\n", err)
		}
	}()

	uploadResponse := &upload.Response{}
	if err := json.NewDecoder(response.Body).Decode(uploadResponse); err != nil {
		fmt.Printf("Upload failed and could not decode JSON response, err=%v\n", err)
		if body, err := io.ReadAll(response.Body); err != nil {
			fmt.Printf("Upload failed and could not read body, err=%v\n", err)
		} else {
			fmt.Printf("Upload failed, body=%q\n", string(body))
		}
		return nil
	}
	return uploadResponse
}

func main() {
	var cookies string
	var username string
	var password string

	flag.Usage = usage
	flag.StringVar(&cookies, "cookies", "", "The cookies retrieved from https://www.speedtest.net after signing in. For example 'stnetsid=a1aaaaaaaaaa11aaaaaaa1a1aa', that is, you just want the `stnetsid` cookie value.")
	flag.StringVar(&username, "username", "", "The username used to login to https://www.speedtest.net.")
	flag.StringVar(&password, "password", "", "The password used to login to https://www.speedtest.net.")
	flag.Parse()

	if (len(username) == 0 || len(password) == 0) && len(cookies) == 0 {
		fmt.Printf("You must provide either a username and password, or cookies to upload results to https://www.speedtest.net\n")
		os.Exit(1)
	}
	if (len(username) != 0 || len(password) != 0) && len(cookies) != 0 {
		fmt.Printf("Conflicting options: you must provide either a username and password, or cookies to upload results to https://www.speedtest.net, but not both.\n")
		os.Exit(1)
	}

	ipInfo := GetIPInformation()
	if ipInfo == nil {
		fmt.Printf("Failed to retrieve IP information\n")
		os.Exit(1)
	}

	if data, err := json.MarshalIndent(ipInfo, "", "    "); err != nil {
		log.Fatalf("Failed to marshal IP information into JSON, err=%v\n", err)
	} else {
		fmt.Printf("%q -> %+v\n", URLIPInfo, string(data))
	}

	output := RunSpeedtest(ipInfo)
	uploadResponse := UploadResults(ipInfo, output, cookies, username, password)
	if data, err := json.MarshalIndent(uploadResponse, "", "    "); err != nil {
		log.Fatalf("Failed to marshal upload response into JSON, err=%v\n", err)
	} else if uploadResponse != nil {
		fmt.Printf("%q -> %+v\n", URLUploadResult, string(data))
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `usage: %s [options]

Command line interface for testing internet bandwidth using speedtest.net.
--------------------------------------------------------------------------
https://github.com/mbana/go-speedtest-cli
https://github.com/bana-io/go-speedtest-cli

options:
`, path.Base(os.Args[0]))
	flag.PrintDefaults()
	os.Exit(2)
}
