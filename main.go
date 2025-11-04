package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/beevik/ntp"
)

func main() {
	server := flag.String("server", "time.google.com", "NTP server hostname")
	layout := flag.String("layout", time.RFC3339Nano, "time format for output")
	flag.Parse()

	t, err := ntp.Time(*server)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(t.Format(*layout))
}
