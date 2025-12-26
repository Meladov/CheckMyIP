package main

import (
	"fmt"
	"net/http"
)

type IPInfo struct {
	Ip     string `json:"ip"`
	City   string `json:"city"`
	Region string `json:"region"`
}

func main() {

	resp, err := http.Get("https://ipapi.co/json/")
	if err != nil {
		fmt.Println("Error network", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK{
		fmt.Printf("Server send error: %d\n", resp.StatusCode)
		return
	} 



}
