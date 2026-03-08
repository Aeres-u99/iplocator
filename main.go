package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

type IPData struct {
	IP           string `json:"ip"`
	HostName     string `json:"hostname"`
	City         string `json:"city"`
	Region       string `json:"region"`
	Country      string `json:"country"`
	Location     string `json:"loc"`
	Organization string `json:"org"`
	Postal       string `json:"postal"`
	TZ           string `json:"timezone"`
}

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s --ip <ip to lookup>\n", os.Args[0])
		flag.PrintDefaults()
	}
	var ip string
	var url = "https://ipinfo.io"
	flag.StringVar(&ip, "ip", "", "Provide the ip Address for Lookup")
	flag.Parse()
	if ip != "" {
		url = url + "/" + ip
		fmt.Println(url)
	}
	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Unexpected Status: %s", resp.Status)
	}
	defer resp.Body.Close()
	var ipd IPData
	err = json.NewDecoder(resp.Body).Decode(&ipd)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Parsed IP: %+v\n", ipd.IP)
	fmt.Printf("Parsed Hostname: %+v\n", ipd.HostName)
	fmt.Printf("Parsed City: %+v\n", ipd.City)
	fmt.Printf("Parsed Region: %+v\n", ipd.Region)
	fmt.Printf("Parsed Country: %+v\n", ipd.Country)
	fmt.Printf("Parsed Location: %+v\n", ipd.Location)
	fmt.Printf("Parsed Organization: %+v\n", ipd.Organization)
	fmt.Printf("Parsed Postal: %+v\n", ipd.Postal)
	fmt.Printf("Parsed TZ: %+v\n", ipd.TZ)
}
