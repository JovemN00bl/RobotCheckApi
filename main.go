package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"
)

type UrlDestination struct {
	Name    string
	urll    string
	timeOut time.Duration
}

type Result struct {
	Name      string
	Status    int
	TotalTime time.Duration
	Err       error
}

func CheckApi(target UrlDestination, channel chan Result) {

	res := Result{Name: target.Name}

	ctx, cancel := context.WithTimeout(context.Background(), target.timeOut*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.urll, nil)
	if err != nil {
		log.Fatal(err)
	}
	start := time.Now()

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		res.Err = err
		channel <- res
		return
	} else {
		res.Err = nil
	}
	defer resp.Body.Close()
	res.TotalTime = time.Since(start)
	res.Status = resp.StatusCode

	channel <- res

}

func main() {

	targets := []UrlDestination{
		{Name: "warframe1", urll: "https://api.warframestat.us/pc/cetusCycle", timeOut: 5},
		{Name: "warframe2", urll: "https://api.warframestat.us/pc/cetusCycle", timeOut: 5},
		{Name: "apiDelay1", urll: "https://httpbin.org/delay/10", timeOut: 15},
		{Name: "apiDelay2", urll: "https://httpbin.org/delay/4", timeOut: 15},
		{Name: "apiDelay3", urll: "https://httpbin.org/delay/6", timeOut: 3},
		{Name: "warframe3", urll: "https://api.warframestat.us/pc/cetusCycle", timeOut: 5},
		{Name: "warframe4", urll: "https://api.warframestat.us/pc/cetusCycle", timeOut: 5},
		{Name: "apiDelay4", urll: "https://httpbin.org/delay/8", timeOut: 15},
		{Name: "apiDelay5", urll: "https://httpbin.org/delay/4", timeOut: 15},
		{Name: "apiDelay6", urll: "https://httpbin.org/delay/16", timeOut: 15},
		{Name: "warframe5", urll: "https://api.warframestat.us/pc/cetusCycle", timeOut: 5},
		{Name: "warframe6", urll: "https://api.warframestat.us/pc/cetusCycle", timeOut: 5},
		{Name: "apiDelay7", urll: "https://httpbin.org/delay/14", timeOut: 15},
		{Name: "apiDelay8", urll: "https://httpbin.org/delay/4", timeOut: 15},
		{Name: "apiDelay9", urll: "https://httpbin.org/delay/8", timeOut: 15},
		{Name: "warframe7", urll: "https://api.warframestat.us/pc/cetusCycle", timeOut: 5},
		{Name: "warframe8", urll: "https://api.warframestat.us/pc/cetusCycle", timeOut: 5},
		{Name: "apiDelay10", urll: "https://httpbin.org/delay/10", timeOut: 15},
		{Name: "apiDelay11", urll: "https://httpbin.org/delay/4", timeOut: 15},
		{Name: "apiDelay12", urll: "https://httpbin.org/delay/7", timeOut: 15},
		{Name: "warframe9", urll: "https://api.warframestat.us/pc/cetusCycle", timeOut: 5},
		{Name: "warframe10", urll: "https://api.warframestat.us/pc/cetusCycle", timeOut: 5},
		{Name: "apiDelay13", urll: "https://httpbin.org/delay/2", timeOut: 15},
		{Name: "apiDelay14", urll: "https://httpbin.org/delay/4", timeOut: 15},
		{Name: "apiDelay5", urll: "https://httpbin.org/delay/1", timeOut: 15},
	}
	channel := make(chan Result, len(targets))

	for _, value := range targets {
		go CheckApi(value, channel)
	}

	for i := 0; i < len(targets); i++ {
		res := <-channel
		if res.Err != nil {
			fmt.Printf("Fail to acess %s: %v\n", res.Name, res.Err)
		} else {
			fmt.Printf("Success: %s | Status: %d | Time: %v\n", res.Name, res.Status, res.TotalTime)
		}
	}

}
