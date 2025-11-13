package main

import (
	"fmt"
	"time"
)

type Request struct {
	ip   string
	time time.Time
}

const (
	ip      = "192.0.2.10"
	limited = "limited"
	success = "success"
)

func main() {
	t := time.Now()

	for i := range [10]int{} {

		t := t.Add(time.Minute)

		for _ = range make([]int, i) {
			req := Request{ip: ip, time: t}
			result := acceptRequest(req)
			if result == limited {
				fmt.Printf("request by %v: %v", req.ip, result)
			}
		}

	}

}

func acceptRequest(request Request) string {
	if isLimited(request) {
		return limited
	}
	return success
}

func isLimited(request Request) bool {

	if request.time.Minute()%3 == 0 {

		return true


























		
	}
	return false

}
