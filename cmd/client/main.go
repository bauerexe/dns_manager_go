package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	baseURL := flag.String("url", "http://localhost:8080", "server url")
	action := flag.String("action", "", "action: list|add|delete")
	server := flag.String("server", "", "dns server ip for add/delete")
	flag.Parse()

	if *action == "" {
		fmt.Println("usage: client --action list|add|delete [--server IP] [--url URL]")
		flag.PrintDefaults()
		os.Exit(2)
	}

	if err := run(*baseURL, *action, *server); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(baseURL, action, server string) error {
	switch action {
	case "list":
		resp, err := http.Get(baseURL + "/dns")
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Println(string(body))
		return nil
	case "add":
		return send(baseURL, http.MethodPost, server)
	case "delete":
		return send(baseURL, http.MethodDelete, server)
	default:
		return fmt.Errorf("unknown action %q", action)
	}
}

func send(baseURL, method, server string) error {
	if server == "" {
		return fmt.Errorf("--server is required")
	}
	payload, _ := json.Marshal(map[string]string{"server": server})
	req, err := http.NewRequest(method, baseURL+"/dns", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("status=%d body=%s", resp.StatusCode, string(body))
	}
	fmt.Printf("ok status=%d\n", resp.StatusCode)
	return nil
}
