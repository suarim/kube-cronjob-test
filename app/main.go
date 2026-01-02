package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Cron job started")
	time.Sleep(2 * time.Second)
	fmt.Println("Cron job finished successfully")
}
